package nexusapiclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestClientValidatesOriginAndRejectsRedirects(t *testing.T) {
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/next", http.StatusFound)
	}))
	defer redirect.Close()
	c, err := New(redirect.URL, redirect.Client(), "token")
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Site.BrowseResources(context.Background(), Request{})
	if err == nil || !errors.Is(err, ErrRedirect) {
		t.Fatalf("expected redirect error, got %v", err)
	}
	for _, bad := range []string{"/relative", "https://user@example.com", "https://example.com/path", "https://example.com?a=1", "https://example.com?"} {
		if _, err := New(bad, nil, ""); err == nil {
			t.Fatalf("accepted bad origin %q", bad)
		}
	}
}

func TestClientInjectsBearerAndBuildsQuery(t *testing.T) {
	var got *http.Request
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(r.Context())
		w.Header().Set("ETag", `"v1"`)
		w.Write([]byte(`{"items":[]}`))
	}))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "secret")
	_, err := c.Site.ListResources(context.Background(), Request{Query: map[string]any{"limit": 10, "loader": []string{"fabric", "paper"}}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Header.Get("Authorization") != "Bearer secret" {
		t.Fatalf("auth header %q", got.Header.Get("Authorization"))
	}
	if got.Header.Get("Cookie") != "" {
		t.Fatal("client sent cookies")
	}
	if got.URL.RawQuery != "limit=10&loader=fabric&loader=paper" {
		t.Fatalf("query %q", got.URL.RawQuery)
	}
}

func TestClientDecodesFaultAndETagHelpers(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]any{"status": 429, "code": "RATE_LIMITED", "message": "slow down", "retryAfterSeconds": 7})
	}))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "")
	_, err := c.Site.BrowseResources(context.Background(), Request{})
	var fault *Error
	if !errors.As(err, &fault) || fault.Status != 429 || fault.Code != "RATE_LIMITED" || fault.RetryAfterSeconds != 7 {
		t.Fatalf("fault %#v %v", fault, err)
	}
	if got := MakeETag("abc"); got != `"abc"` {
		t.Fatalf("etag %q", got)
	}
	if got := MatchETag(`W/"abc", "def"`, "abc"); !got {
		t.Fatal("weak etag did not match")
	}
}

func TestClientDecodesNestedFaultEnvelope(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"INVALID_INPUT","message":"bad field","details":{"field":"slug"}}}`))
	}))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "")
	_, err := c.Site.BrowseResources(context.Background(), Request{})
	var fault *Error
	if !errors.As(err, &fault) || fault.Code != "INVALID_INPUT" || fault.Message != "bad field" {
		t.Fatalf("nested fault %#v %v", fault, err)
	}
}

func TestAuthorizeReturnsLocationWithoutFollowing(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://provider.example/consent", http.StatusFound)
	}))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "token")
	res, err := c.OAuth.AuthorizeOAuth(context.Background(), Request{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != http.StatusFound || res.Location != "https://provider.example/consent" || res.ETag != "" {
		t.Fatalf("unexpected response: %#v", res)
	}
}

func TestOAuthTokenUsesFormAndBasicWithoutSecretInBody(t *testing.T) {
	var gotBody url.Values
	var gotAuth string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Fatalf("content type %q", r.Header.Get("Content-Type"))
		}
		_ = r.ParseForm()
		gotBody = r.PostForm
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(`{"access_token":"a","token_type":"Bearer"}`))
	}))
	defer s.Close()
	c, _ := NewWithOptions(s.URL, s.Client(), "", Options{OAuthClientID: "client", OAuthClientSecret: "secret", OAuthBasicAuth: true})
	_, err := c.OAuth.ExchangeOAuthToken(context.Background(), Request{Body: map[string]string{"grant_type": "authorization_code", "code": "abc", "client_id": "client", "client_secret": "secret"}})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Basic Y2xpZW50OnNlY3JldA==" {
		t.Fatalf("auth %q", gotAuth)
	}
	if gotBody.Get("client_id") != "" || gotBody.Get("client_secret") != "" || gotBody.Get("grant_type") != "authorization_code" {
		t.Fatalf("form %v", gotBody)
	}
}

func TestOAuthBasicEncodesCredentialsAsFormValues(t *testing.T) {
	var gotAuth string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(`{"access_token":"a"}`))
	}))
	defer s.Close()
	c, err := NewWithOptions(s.URL, s.Client(), "", Options{OAuthClientID: "client id", OAuthClientSecret: "secret+value", OAuthBasicAuth: true})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.OAuth.ExchangeOAuthToken(context.Background(), Request{Body: url.Values{"grant_type": {"authorization_code"}, "client_id": {"client id"}, "client_secret": {"secret+value"}}})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(gotAuth, "Basic "))
	if err != nil || string(encoded) != "client+id:secret%2Bvalue" {
		t.Fatalf("encoded credentials %q err=%v", encoded, err)
	}
	if _, err := NewWithOptions(s.URL, s.Client(), "", Options{OAuthBasicAuth: true}); err == nil {
		t.Fatal("incomplete OAuth Basic config accepted")
	}
}

func TestOAuthTokenCanUseBodyClientCredentials(t *testing.T) {
	var gotBody url.Values
	var gotAuth string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotBody = r.PostForm
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(`{"access_token":"a","token_type":"Bearer"}`))
	}))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "")
	_, err := c.OAuth.ExchangeOAuthToken(context.Background(), Request{Body: map[string]any{"grant_type": "authorization_code", "code": "abc", "client_id": "client", "client_secret": "secret"}})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "" || gotBody.Get("client_id") != "client" || gotBody.Get("client_secret") != "secret" {
		t.Fatalf("body credentials were not preserved: auth=%q form=%v", gotAuth, gotBody)
	}
}

func TestGoMethodsMatchEveryFrozenContractOperation(t *testing.T) {
	type operation struct {
		Key    string `json:"key"`
		Method string `json:"method"`
		Path   string `json:"path"`
		Auth   string `json:"auth"`
	}
	type frozenContract struct {
		Operations []operation `json:"operations"`
	}
	content, err := os.ReadFile("../../contract/platform-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract frozenContract
	if err := json.Unmarshal(content, &contract); err != nil {
		t.Fatal(err)
	}
	if len(contract.Operations) != 78 {
		t.Fatalf("unexpected frozen operation count: got %d, want 78", len(contract.Operations))
	}
	var gotMethod, gotPath, gotAuthorization string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.EscapedPath()
		gotAuthorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer s.Close()
	c, err := New(s.URL, s.Client(), "test-token")
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range contract.Operations {
		namespace, key, ok := strings.Cut(operation.Key, ".")
		if !ok {
			t.Fatalf("invalid operation key %q", operation.Key)
		}
		methodName := strings.ToUpper(key[:1]) + key[1:]
		var receiver any
		switch namespace {
		case "site":
			receiver = c.Site
		case "personal":
			receiver = c.Personal
		case "oauth":
			receiver = c.OAuth
		case "bot":
			receiver = c.Bot
		default:
			t.Fatalf("unknown namespace %q", namespace)
		}
		method := reflect.ValueOf(receiver).MethodByName(methodName)
		if !method.IsValid() {
			t.Fatalf("missing Go method for %s (%s)", operation.Key, methodName)
		}
		params := map[string]string{}
		for _, match := range regexp.MustCompile(`\{([^}]+)\}`).FindAllStringSubmatch(operation.Path, -1) {
			params[match[1]] = "test-value"
		}
		request := Request{Params: params}
		if operation.Method != http.MethodGet && operation.Method != http.MethodHead && operation.Method != http.MethodDelete {
			request.Body = map[string]any{}
		}
		results := method.Call([]reflect.Value{reflect.ValueOf(context.Background()), reflect.ValueOf(request)})
		if !results[1].IsNil() {
			t.Fatalf("%s returned error: %v", operation.Key, results[1].Interface())
		}
		wantPath := regexp.MustCompile(`\{[^}]+\}`).ReplaceAllString(operation.Path, "test-value")
		if gotMethod != operation.Method || gotPath != wantPath {
			t.Fatalf("%s mapped to %s %s, want %s %s", operation.Key, gotMethod, gotPath, operation.Method, wantPath)
		}
		expectsBearer := operation.Auth == "optional-machine" || operation.Auth == "required-machine" || operation.Auth == "required-oauth" || operation.Auth == "required-bot"
		wantAuthorization := ""
		if expectsBearer {
			wantAuthorization = "Bearer test-token"
		}
		if gotAuthorization != wantAuthorization {
			t.Fatalf("%s sent authorization %q, want %q", operation.Key, gotAuthorization, wantAuthorization)
		}
	}
}

func TestNotModifiedReturnsResponseAndConditionalHeader(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") != `"v1"` {
			t.Fatalf("missing conditional header: %q", r.Header.Get("If-None-Match"))
		}
		w.Header().Set("ETag", `"v1"`)
		w.WriteHeader(http.StatusNotModified)
	}))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "")
	res, err := c.Site.ResourceUpdates(context.Background(), Request{Params: map[string]string{"slug": "demo"}}.WithIfNoneMatch(`"v1"`))
	if err != nil || res.Status != http.StatusNotModified || res.Data != nil || res.ETag != `"v1"` {
		t.Fatalf("304 result %#v err=%v", res, err)
	}
}

func TestRejectsUnsolicited304AndUnsupportedIfNoneMatch(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotModified) }))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "")
	if _, err := c.Site.ResourceUpdates(context.Background(), Request{Params: map[string]string{"slug": "demo"}}); err == nil {
		t.Fatal("unsolicited 304 accepted")
	}
	if _, err := c.Site.ListResources(context.Background(), Request{Headers: map[string]string{"if-none-match": `"v1"`}}); err == nil {
		t.Fatal("If-None-Match on unsupported operation accepted")
	}
}

func TestRejectsMissingPathAndOversizedBodies(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{}`)) }))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "token")
	if _, err := c.Site.GetResource(context.Background(), Request{}); err == nil {
		t.Fatal("missing slug accepted")
	}
	if _, err := c.Personal.CreatePost(context.Background(), Request{Body: strings.Repeat("x", 3<<20+1)}); err == nil {
		t.Fatal("oversized body accepted")
	}
}

func TestRejectsGatewayTransportLimitViolations(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{}`)) }))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "token")
	if _, err := c.Personal.CreatePost(context.Background(), Request{Body: strings.Repeat("x", (2<<20)+1)}); err == nil {
		t.Fatal("body over 2 MiB accepted")
	}
	if _, err := c.Site.ResourceUpdates(context.Background(), Request{Params: map[string]string{"slug": "demo"}}.WithIfNoneMatch(strings.Repeat("x", 4097))); err == nil {
		t.Fatal("If-None-Match over 4096 bytes accepted")
	}
	if _, err := c.Site.BrowseResources(context.Background(), Request{Query: map[string]any{"q": strings.Repeat("x", (16 << 10))}}); err == nil {
		t.Fatal("request URI over 16 KiB accepted")
	}
	if _, err := c.Site.BrowseResources(context.Background(), Request{Headers: map[string]string{"X-Large": strings.Repeat("x", (16 << 10))}}); err == nil {
		t.Fatal("headers over 16 KiB accepted")
	}
	longTokenClient, _ := New(s.URL, s.Client(), strings.Repeat("x", 4090))
	if _, err := longTokenClient.Site.ListResources(context.Background(), Request{}); err == nil {
		t.Fatal("Authorization header over 4096 bytes accepted")
	}
}

func TestPathParameterMayContainMissingMarkerText(t *testing.T) {
	var gotPath string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		w.Write([]byte(`{}`))
	}))
	defer s.Close()
	c, _ := New(s.URL, s.Client(), "")
	_, err := c.Site.GetResource(context.Background(), Request{Params: map[string]string{"slug": "name__missing_slug__part"}})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/site/resources/name__missing_slug__part" {
		t.Fatalf("unexpected path %q", gotPath)
	}
}

func TestGatewayOverloadExposesRetryHintWithoutRetrying(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("{\"error\":{\"code\":\"CAPACITY_EXCEEDED\",\"message\":\"busy\"}}"))
	}))
	defer s.Close()
	c, err := New(s.URL, s.Client(), "token")
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Personal.DeletePost(context.Background(), Request{Params: map[string]string{"id": "fixture"}, Headers: map[string]string{"Idempotency-Key": "fixture-once"}})
	var fault *Error
	if !errors.As(err, &fault) || fault.Status != 503 || fault.Code != "CAPACITY_EXCEEDED" || fault.RetryAfterSeconds != 1 || fault.HeaderRetryAfter != "1" {
		t.Fatalf("capacity fault = %#v, %v", fault, err)
	}
	if calls != 1 {
		t.Fatalf("request sent %d times", calls)
	}
}

func TestIdempotencyKeyIsOnlyAllowedOnPersonalWrites(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Idempotency-Key") != "fixture-once" {
			t.Error("missing idempotency key")
		}
		_, _ = w.Write([]byte("{}"))
	}))
	defer s.Close()
	c, err := New(s.URL, s.Client(), "token")
	if err != nil {
		t.Fatal(err)
	}
	for _, headers := range []map[string]string{
		{"Idempotency-Key": " "},
		{"Idempotency-Key": strings.Repeat("雪", 54)},
		{"Idempotency-Key": "bad\x7fvalue"},
		{"Idempotency-Key": "one", "idempotency-key": "two"},
	} {
		if _, err = c.Personal.CreatePost(context.Background(), Request{Headers: headers}); !errors.Is(err, ErrInvalidRequest) {
			t.Errorf("invalid key accepted: %v", err)
		}
	}
	valid := Request{Headers: map[string]string{"Idempotency-Key": "fixture-once"}}
	if _, err = c.Site.ListResources(context.Background(), valid); !errors.Is(err, ErrInvalidRequest) {
		t.Errorf("read allowed key: %v", err)
	}
	if _, err = c.OAuth.RevokeOAuthToken(context.Background(), valid); !errors.Is(err, ErrInvalidRequest) {
		t.Errorf("OAuth allowed key: %v", err)
	}
	if _, err = c.Personal.CreatePost(context.Background(), valid); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("got %d upstream requests, want 1", calls)
	}
}

func TestKeyedBodylessWritesUseFreshStandardTransportConnections(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Idempotency-Key") != "fixture-once" {
			t.Error("missing idempotency key")
		}
		_, _ = w.Write([]byte("{}"))
	}))
	defer server.Close()
	client, err := New(server.URL, server.Client(), "token")
	if err != nil {
		t.Fatal(err)
	}
	for _, request := range []func(context.Context, Request) (*Response, error){client.Personal.CreatePost, client.Personal.DeletePost} {
		for i := 0; i < 2; i++ {
			ctx := httptrace.WithClientTrace(context.Background(), &httptrace.ClientTrace{
				GotConn: func(info httptrace.GotConnInfo) {
					if info.Reused {
						t.Error("keyed bodyless write reused a connection")
					}
				},
			})
			if _, err := request(ctx, Request{Params: map[string]string{"id": "fixture"}, Headers: map[string]string{"Idempotency-Key": "fixture-once"}}); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestBotRequiresBearer(t *testing.T) {
	client, err := New("https://api.example.test", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Bot.ListBotEvents(context.Background(), Request{})
	var fault *Error
	if !errors.As(err, &fault) || fault.Code != "missing_bearer" {
		t.Fatalf("missing bot credentials: %v", err)
	}
}
