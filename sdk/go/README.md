# Nexus API Client for Go

Standard-library Go client for the NexusMC Platform v1 HTTP API. The [coverage snapshot](https://github.com/NexusMC-CN/nexus-api-client/blob/main/contract/platform-v1.json) lists the API gateway routes used by the client.

## Install

Run this in your application directory that contains `go.mod`.

```sh
go get github.com/NexusMC-CN/nexus-api-client/sdk/go@v0.1.0
```

## Usage

`New` accepts the API gateway's HTTP(S) origin, an optional caller-owned `http.Client`, and an optional bearer token. `NewWithOptions` additionally accepts `Options{OAuthClientID, OAuthClientSecret, OAuthBasicAuth}` for confidential OAuth token and revoke calls. Those calls use form encoding and Basic authentication when configured. With Basic disabled, credentials stay in the form body. The client sends requests without cookies and refuses API redirects. `OAuth.AuthorizeOAuth` returns the provider's 3xx response and `Location` header for browser navigation. Failed API responses and writes that receive a response error are returned to the caller. A custom HTTP transport controls its own retry behavior.

OAuth form bodies accept `url.Values`, `map[string]string`, or `map[string]any` containing string values. Basic credentials use OAuth form encoding before base64, and are removed from the form body when Basic is enabled.

`Client.Site`, `Client.Personal`, `Client.OAuth`, and `Client.Bot` expose all 78 HTTP operations, including knowledge-base authoring and review. Each method accepts `Request` with path parameters, repeated query values, JSON body, and explicit headers. Responses preserve the operation JSON in `Response.Data`. Use `Response.Decode` to decode it into your own type. HTTP failures return `*Error` with status, code, message, `RetryAfterSeconds`, and the raw `HeaderRetryAfter`. The client reads the `Retry-After` header if the error body lacks a positive retry hint, including for `429 RATE_LIMITED` and `503 CAPACITY_EXCEEDED`.

Set `Idempotency-Key` in `Request.Headers` for personal writes. Bot operations require a bot bearer token. Send `event_id`, `action_key`, and `content` in `Request.Body` for `Client.Bot.ReplyBotEvent`. Reuse the same `action_key` when retrying a reply to the same event. The bot event stream uses a separate WebSocket endpoint.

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
	api, err := nexusapiclient.New("http://127.0.0.1:4520", nil, os.Getenv("NEXUS_TOKEN"))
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
