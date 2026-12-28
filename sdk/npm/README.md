# @nexusmc/nexus-api-client

ESM client for the NexusMC Platform v1 HTTP API in Node.js and browsers with Fetch. The [coverage snapshot](../../contract/platform-v1.json) lists all 78 operations under the API gateway's `/v1/site`, `/v1/personal`, `/v1/oauth2`, and `/v1/bots` routes.

From the repository root, install dependencies and create a tarball.

```sh
pnpm --dir sdk/npm install --frozen-lockfile
pnpm --dir sdk/npm pack
```

Install the generated `.tgz` in your application with `npm install /path/to/nexusmc-nexus-api-client-0.1.0.tgz`. Use your deployment's API gateway origin in `baseUrl`. The examples use the local gateway's default address.

```ts
import { buildAuthorizationUrl, createNexusApiClient } from '@nexusmc/nexus-api-client';

const api = createNexusApiClient({
  baseUrl: 'http://127.0.0.1:4520',
  token: () => process.env.NEXUS_TOKEN,
});

// In a browser, navigate directly so the consent redirect and session cookie
// are handled by the browser rather than by a fetch call.
window.location.href = buildAuthorizationUrl('http://127.0.0.1:4520', {
  client_id: 'client', response_type: 'code', redirect_uri: 'https://app.example.test/callback',
  scope: 'profile:read', code_challenge: '...', code_challenge_method: 'S256',
});

const page = await api.site.listResources<{ items: Array<{ id: string; slug: string }> }>({ query: { loader: 'fabric', tag: ['utility', 'vanilla-like'] } });
const resource = await api.site.getResource({ params: { slug: 'tab' } });
```

`baseUrl` must be an absolute origin (`https://host` or `https://host/`); path prefixes, credentials, query strings, and fragments are rejected. Requests use an injected or global `fetch`, `credentials: omit`, and `redirect: error` except the OAuth authorize operation, which uses a manual 302 response. Use `buildAuthorizationUrl` for browser navigation. A token may be a string or an async provider. Writes and OAuth calls are sent once without automatic retries.

Each successful operation returns the direct JSON body defined by the frozen contract. Resource update operations may return `{ notModified: true, etag }` for a conditional 304. ETag is also exposed as non-enumerable metadata on successful update responses. Non-2xx responses throw `NexusApiError` with `status`, API `code`, and `retryAfter` in seconds when supplied. Gateway responses such as `429 RATE_LIMITED` and `503 CAPACITY_EXCEEDED` may provide seconds or an HTTP date in `Retry-After`.

The `request({ method, path, query, body, params, signal, ifNoneMatch, idempotencyKey })` method is available for frozen paths. The `site`, `personal`, `oauth`, and `bot` namespaces provide access to each operation, including knowledge-base authoring and review. Each operation accepts a caller-supplied response type as a TypeScript assertion. Validate payloads at the application boundary when runtime assurance is needed.

Personal writes accept a nonblank `idempotencyKey` of up to 160 printable ASCII characters. Bot operations require a bot bearer token. Send `event_id`, `action_key`, and `content` in the body of `api.bot.replyBotEvent`. Reuse the same `action_key` when retrying a reply to the same event. The bot event stream uses a separate WebSocket endpoint.
