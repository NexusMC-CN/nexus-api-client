# @nexusmc/nexus-api-client

ESM client for the NexusMC Platform v1 HTTP API in Node.js and browsers with Fetch. See the [coverage snapshot](../../contract/platform-v1.json) for supported `/v1/site`, `/v1/personal`, and `/v1/oauth2` routes.

```ts
import { buildAuthorizationUrl, createNexusApiClient } from '@nexusmc/nexus-api-client';

const api = createNexusApiClient({
  baseUrl: 'https://api.example.test',
  token: () => process.env.NEXUS_TOKEN,
});

// In a browser, navigate directly so the consent redirect and session cookie
// are handled by the browser rather than by a fetch call.
window.location.href = buildAuthorizationUrl('https://api.example.test', {
  client_id: 'client', response_type: 'code', redirect_uri: 'https://app.example.test/callback',
  scope: 'profile:read', code_challenge: '...', code_challenge_method: 'S256',
});

const page = await api.site.listResources<{ items: Array<{ id: string; slug: string }> }>({ query: { loader: 'fabric', tag: ['utility', 'vanilla-like'] } });
const resource = await api.site.getResource({ params: { slug: 'tab' } });
```

`baseUrl` must be an absolute origin (`https://host` or `https://host/`); path prefixes, credentials, query strings, and fragments are rejected. Requests use an injected or global `fetch`, `credentials: omit`, and `redirect: error` except the OAuth authorize operation, which uses a manual 302 response. Use `buildAuthorizationUrl` for browser navigation. A token may be a string or an async provider. Writes and OAuth calls are sent once without automatic retries.

Each successful operation returns the direct JSON body defined by the frozen contract. Resource update operations may return `{ notModified: true, etag }` for a conditional 304; ETag is also exposed as non-enumerable metadata on successful update responses. Non-2xx responses throw `NexusApiError` with `status`, API `code`, and numeric `retryAfter` when supplied.

The `request({ method, path, query, body, params, signal, ifNoneMatch })` method is available for frozen paths, and the `site`, `personal`, and `oauth` namespaces expose the 51 operations in the snapshot, including public organization reads, the authenticated current-user read, and organization management. Each operation accepts a caller-supplied response type, which is a TypeScript assertion only; response DTOs and request payload schemas are not generated per operation yet. Validate payloads at the application boundary when runtime assurance is needed.
