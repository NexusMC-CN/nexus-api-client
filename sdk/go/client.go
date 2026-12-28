// Package nexusapiclient is a small, dependency-free client for the frozen
// public platform-v1 HTTP contract. It does not retry failed API responses or follow redirects.
package nexusapiclient

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrRedirect = errors.New("nexus-api-client: redirect refused")
var ErrInvalidRequest = errors.New("nexus-api-client: invalid request")

const maxResponseBody = 8 << 20
const maxRequestHeaderBytes = 16 << 10
const maxIfNoneMatchBytes = 4096
const maxAuthorizationHeaderBytes = 4096
const maxIdempotencyKeyBytes = 160

type Error struct {
	Status            int `json:"status"`
	Code, Message     string
	RetryAfterSeconds float64
	HeaderRetryAfter  string
	OAuthError        string
	ErrorDescription  string
}

func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("nexus-api-client: %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("nexus-api-client: HTTP %d: %s", e.Status, e.Message)
}

type Request struct {
	Params        map[string]string
	Query         map[string]any
	Body          any
	Headers       map[string]string
	NoAuth        bool
	AllowRedirect bool
	Form          bool
	OAuthBasic    bool
	ETag          bool
}
type Options struct {
	OAuthClientID     string
	OAuthClientSecret string
	OAuthBasicAuth    bool
}

func (r Request) WithIfNoneMatch(etag string) Request {
	r.Headers = cloneHeaders(r.Headers)
	r.Headers["If-None-Match"] = etag
	return r
}
func cloneHeaders(in map[string]string) map[string]string {
	out := make(map[string]string, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}

type Response struct {
	Status   int
	ETag     string
	Location string
	Data     json.RawMessage
}

type Client struct {
	keyedWriteTransport *http.Transport
	base                string
	http                *http.Client
	token               string
	oauth               Options
	Site                SiteClient
	Personal            PersonalClient
	OAuth               OAuthClient
	Bot                 BotClient
}
type SiteClient struct{ c *Client }
type PersonalClient struct{ c *Client }
type OAuthClient struct{ c *Client }
type BotClient struct{ c *Client }

func New(baseURL string, httpClient *http.Client, bearerToken string) (*Client, error) {
	return NewWithOptions(baseURL, httpClient, bearerToken, Options{})
}
func NewWithOptions(baseURL string, httpClient *http.Client, bearerToken string, options Options) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") || strings.ContainsAny(baseURL, "\r\n\x00") {
		return nil, fmt.Errorf("nexus-api-client: invalid HTTP origin")
	}
	if options.OAuthBasicAuth && (options.OAuthClientID == "" || options.OAuthClientSecret == "") {
		return nil, fmt.Errorf("%w: OAuth Basic auth requires a client ID and secret", ErrInvalidRequest)
	}
	h := &http.Client{Timeout: 30 * time.Second}
	if httpClient != nil {
		cp := *httpClient
		h = &cp
	}
	h.Jar = nil
	u.Path = ""
	c := &Client{base: u.String(), http: h, token: bearerToken, oauth: options}
	c.Site = SiteClient{c}
	c.Personal = PersonalClient{c}
	c.OAuth = OAuthClient{c}
	c.Bot = BotClient{c}
	transport := h.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	if standard, ok := transport.(*http.Transport); ok {
		// A bodyless write with an Idempotency-Key otherwise looks replayable
		// to net/http. Use a fresh connection for that request.
		c.keyedWriteTransport = standard.Clone()
		c.keyedWriteTransport.DisableKeepAlives = true
	}
	return c, nil
}

func (c *Client) do(ctx context.Context, method, p string, r Request) (*Response, error) {
	if strings.ContainsRune(p, 0) {
		return nil, fmt.Errorf("%w: missing path parameter", ErrInvalidRequest)
	}
	etagAllowed := strings.HasSuffix(p, "/updates") && (strings.HasPrefix(p, "/v1/site/resources/") || strings.HasPrefix(p, "/v1/personal/resources/"))
	redirectAllowed := p == "/v1/oauth2/authorize"
	oauthFormAllowed := p == "/v1/oauth2/token" || p == "/v1/oauth2/revoke"
	keyed, err := checkIdempotencyKey(r.Headers, strings.HasPrefix(p, "/v1/personal/") && method != http.MethodGet)
	if err != nil {
		return nil, err
	}
	if r.ETag && !etagAllowed {
		return nil, fmt.Errorf("%w: ETag is only supported for resource updates", ErrInvalidRequest)
	}
	if !etagAllowed && hasHeader(r.Headers, "If-None-Match") {
		return nil, fmt.Errorf("%w: If-None-Match is only supported for resource updates", ErrInvalidRequest)
	}
	if etagAllowed {
		if value, ok := headerValue(r.Headers, "If-None-Match"); ok && (value == "" || len(value) > maxIfNoneMatchBytes) {
			return nil, fmt.Errorf("%w: If-None-Match must be between 1 and 4096 bytes", ErrInvalidRequest)
		}
	}
	if r.AllowRedirect && !redirectAllowed {
		return nil, fmt.Errorf("%w: redirects are only supported for OAuth authorization", ErrInvalidRequest)
	}
	if (r.Form || r.OAuthBasic) && !oauthFormAllowed {
		return nil, fmt.Errorf("%w: OAuth form options are only supported for token operations", ErrInvalidRequest)
	}
	u, err := url.Parse(c.base + p)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	for k, v := range r.Query {
		addQuery(q, k, v)
	}
	u.RawQuery = q.Encode()
	if len(u.RequestURI()) > 16<<10 {
		return nil, fmt.Errorf("%w: request URI exceeds 16 KiB", ErrInvalidRequest)
	}
	var body io.Reader
	if r.Body != nil {
		var b []byte
		var e error
		if r.Form {
			b, e = encodeForm(r.Body, r.OAuthBasic && c.oauth.OAuthBasicAuth)
		} else {
			b, e = json.Marshal(r.Body)
		}
		if e != nil {
			return nil, e
		}
		maxBody := 2 << 20
		if r.Form {
			maxBody = 16 << 10
		}
		if len(b) > maxBody {
			return nil, fmt.Errorf("%w: request body exceeds contract limit", ErrInvalidRequest)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	if method != http.MethodGet && method != http.MethodHead {
		// When a write has a body, clearing this hook keeps net/http from
		// replaying it on a stale pooled connection after a response error.
		req.GetBody = nil
	}
	req.Header.Set("Accept", "application/json")
	if r.Body != nil {
		if r.Form {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		} else {
			req.Header.Set("Content-Type", "application/json")
		}
	}
	if c.token != "" && !r.NoAuth {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for k, v := range r.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Del("Cookie")
	if r.OAuthBasic && c.oauth.OAuthBasicAuth {
		clientID := encodeBasicPart(c.oauth.OAuthClientID)
		clientSecret := encodeBasicPart(c.oauth.OAuthClientSecret)
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(clientID+":"+clientSecret)))
	}
	if len(req.Header.Get("Authorization")) > maxAuthorizationHeaderBytes {
		return nil, fmt.Errorf("%w: Authorization exceeds 4096 bytes", ErrInvalidRequest)
	}
	if r.ETag && len(req.Header.Get("If-None-Match")) > maxIfNoneMatchBytes {
		return nil, fmt.Errorf("%w: If-None-Match exceeds 4096 bytes", ErrInvalidRequest)
	}
	if requestHeaderBytes(req) > maxRequestHeaderBytes {
		return nil, fmt.Errorf("%w: request headers exceed 16 KiB", ErrInvalidRequest)
	}
	h := *c.http
	bodyless := req.Body == nil || req.Body == http.NoBody
	write := method != http.MethodGet && method != http.MethodHead
	if write && bodyless && c.keyedWriteTransport != nil && (keyed || hasHeader(r.Headers, "X-Idempotency-Key")) {
		h.Transport = c.keyedWriteTransport
	}
	h.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if r.AllowRedirect {
			return http.ErrUseLastResponse
		}
		return ErrRedirect
	}
	res, err := h.Do(req)
	if err != nil {
		if errors.Is(err, ErrRedirect) || strings.Contains(err.Error(), "redirect") {
			return nil, ErrRedirect
		}
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotModified {
		if !etagAllowed || req.Header.Get("If-None-Match") == "" {
			return nil, fmt.Errorf("%w: unexpected 304", ErrInvalidRequest)
		}
		return &Response{Status: res.StatusCode, ETag: res.Header.Get("ETag")}, nil
	}
	data, readErr := io.ReadAll(io.LimitReader(res.Body, maxResponseBody+1))
	if readErr != nil {
		return nil, readErr
	}
	if len(data) > maxResponseBody {
		return nil, fmt.Errorf("nexus-api-client: response exceeds 8 MiB")
	}
	if r.AllowRedirect && redirectAllowed && res.StatusCode >= 300 && res.StatusCode < 400 {
		return &Response{Status: res.StatusCode, Location: res.Header.Get("Location")}, nil
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, decodeError(res, data)
	}
	etag := ""
	if etagAllowed {
		etag = res.Header.Get("ETag")
	}
	out := &Response{Status: res.StatusCode, ETag: etag, Data: json.RawMessage(data)}
	return out, nil
}

func checkIdempotencyKey(headers map[string]string, allowed bool) (bool, error) {
	found := false
	for name, value := range headers {
		if !strings.EqualFold(name, "Idempotency-Key") {
			continue
		}
		if !allowed || found || strings.TrimSpace(value) == "" || len(value) > maxIdempotencyKeyBytes || !utf8.ValidString(value) {
			return false, fmt.Errorf("%w: invalid Idempotency-Key", ErrInvalidRequest)
		}
		for _, char := range value {
			if char < 32 || char == 127 {
				return false, fmt.Errorf("%w: invalid Idempotency-Key", ErrInvalidRequest)
			}
		}
		found = true
	}
	return found, nil
}

func encodeBasicPart(value string) string {
	return url.QueryEscape(value)
}

func hasHeader(headers map[string]string, name string) bool {
	for key := range headers {
		if strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}

func headerValue(headers map[string]string, name string) (string, bool) {
	for key, value := range headers {
		if strings.EqualFold(key, name) {
			return value, true
		}
	}
	return "", false
}

func encodeForm(body any, stripClientCredentials bool) ([]byte, error) {
	values := url.Values{}
	switch input := body.(type) {
	case url.Values:
		for key, entries := range input {
			values[key] = append([]string(nil), entries...)
		}
	case map[string]string:
		for key, value := range input {
			values.Set(key, value)
		}
	case map[string]any:
		for key, value := range input {
			if value == nil {
				continue
			}
			text, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf("%w: form field %q must be a string", ErrInvalidRequest, key)
			}
			values.Set(key, text)
		}
	default:
		return nil, fmt.Errorf("%w: form body must be url.Values or a string map", ErrInvalidRequest)
	}
	if stripClientCredentials {
		values.Del("client_id")
		values.Del("client_secret")
	}
	return []byte(values.Encode()), nil
}

func requestHeaderBytes(req *http.Request) int {
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	total := len("Host") + len(host) + 4
	userAgentSet := false
	for name, values := range req.Header {
		if strings.EqualFold(name, "Host") {
			continue
		}
		if strings.EqualFold(name, "User-Agent") {
			for _, value := range values {
				if value != "" {
					userAgentSet = true
				}
			}
		}
		for _, value := range values {
			total += len(name) + len(value) + 4
		}
	}
	if !userAgentSet {
		total += len("User-Agent") + len("Go-http-client/1.1") + 4
	}
	return total
}
func decodeError(res *http.Response, b []byte) error {
	var f struct {
		Status            int             `json:"status"`
		Code              string          `json:"code"`
		Message           string          `json:"message"`
		RetryAfterSeconds float64         `json:"retryAfterSeconds"`
		Error             json.RawMessage `json:"error"`
		ErrorDescription  string          `json:"error_description"`
	}
	_ = json.Unmarshal(b, &f)
	oauthError := ""
	if len(f.Error) > 0 && string(f.Error) != "null" {
		var nested struct {
			Code    string          `json:"code"`
			Message string          `json:"message"`
			Details json.RawMessage `json:"details"`
		}
		if json.Unmarshal(f.Error, &nested) == nil && (nested.Code != "" || nested.Message != "") {
			f.Code, f.Message = nested.Code, nested.Message
		} else {
			_ = json.Unmarshal(f.Error, &oauthError)
			f.Code, f.Message = oauthError, f.ErrorDescription
		}
	}
	if f.Status == 0 {
		f.Status = res.StatusCode
	}
	if f.Message == "" {
		f.Message = http.StatusText(res.StatusCode)
	}
	retryHeader := res.Header.Get("Retry-After")
	if f.RetryAfterSeconds <= 0 {
		if seconds, err := strconv.ParseUint(strings.TrimSpace(retryHeader), 10, 53); err == nil {
			f.RetryAfterSeconds = float64(seconds)
		} else if until, err := http.ParseTime(retryHeader); err == nil {
			f.RetryAfterSeconds = max(0, math.Ceil(time.Until(until).Seconds()))
		}
	}
	return &Error{Status: f.Status, Code: f.Code, Message: f.Message, RetryAfterSeconds: f.RetryAfterSeconds, HeaderRetryAfter: retryHeader, OAuthError: oauthError, ErrorDescription: f.ErrorDescription}
}
func addQuery(q url.Values, k string, v any) {
	switch x := v.(type) {
	case nil:
		return
	case []string:
		for _, s := range x {
			q.Add(k, s)
		}
	case []any:
		for _, s := range x {
			q.Add(k, fmt.Sprint(s))
		}
	case bool:
		q.Set(k, strconv.FormatBool(x))
	default:
		q.Add(k, fmt.Sprint(x))
	}
}
func (r *Response) Decode(v any) error {
	if r == nil || r.Data == nil {
		return nil
	}
	return json.Unmarshal(r.Data, v)
}
