# Nexus API Client for Go

Small standard-library Go client for the NexusMC Platform v1 HTTP API. See the [coverage snapshot](../../contract/platform-v1.json) for supported routes.

`New` accepts an HTTP(S) origin, an optional caller-owned `http.Client`, and an optional bearer token. `NewWithOptions` additionally accepts `Options{OAuthClientID, OAuthClientSecret, OAuthBasicAuth}` for confidential OAuth token/revoke calls. Those calls use form encoding and Basic authentication when configured; body credentials remain in the form when Basic is disabled. The client never retries, never sends cookies, and refuses redirects for API operations. OAuth authorization is the exception: `OAuth.AuthorizeOAuth` returns the provider's 3xx response and `Location` header without following it so the caller can drive a browser flow.

OAuth form bodies accept `url.Values`, `map[string]string`, or `map[string]any` containing string values. Basic credentials use OAuth form encoding before base64, and are removed from the form body when Basic is enabled.

`Client.Site`, `Client.Personal`, and `Client.OAuth` expose the 51 operations in the snapshot, including public organization reads, the authenticated current-user read, and organization management. Each method accepts `Request` with path parameters, repeated query values, JSON body, and explicit headers. Responses preserve the exact operation JSON in `Response.Data`; use `Response.Decode` when a caller wants to decode it into its own type. HTTP failures are returned as `*Error` with status, code, message, retry-after seconds, and the raw `Retry-After` header.

The package is intentionally independent of server protobufs and does not validate business payloads locally. It enforces the origin, body size, redirect, bearer, cookie, and transport boundaries required by platform-v1.

```go
package main

import (
	"context"
	"encoding/json"
	"os"

	nexusapiclient "github.com/NexusMC-CN/nexus-api-client/sdk/go"
)

func main() {
	ctx := context.Background()
	api, err := nexusapiclient.New("https://api.example.test", nil, os.Getenv("NEXUS_TOKEN"))
	if err != nil {
		panic(err)
	}

	page, err := api.Site.ListResources(ctx, nexusapiclient.Request{
		Query: map[string]any{"limit": 20, "loader": []string{"fabric", "paper"}},
	})
	if err != nil {
		panic(err)
	}

	var result struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := page.Decode(&result); err != nil {
		panic(err)
	}
}
```

The SDK returns direct JSON without imposing generated business DTOs. Callers can decode into their own API versioned types with `Response.Decode`; the HTTP contract remains the source of truth.
