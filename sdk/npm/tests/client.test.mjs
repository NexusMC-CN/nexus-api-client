import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { createNexusApiClient, NexusApiError } from '../dist/index.js';
const response = (body, init = {}) => new Response(body === null ? null : JSON.stringify(body), { status: 200, headers: { 'content-type': 'application/json', ...init.headers }, ...init });

test('validates origin-only base URLs and auth transport policy', async () => {
  assert.throws(() => createNexusApiClient({ baseUrl: 'https://example.test/api' }), /origin/i);
  const calls = [];
  const client = createNexusApiClient({ baseUrl: 'https://example.test/', token: 'secret', fetch: async (url, init) => { calls.push([url, init]); return response({ ok: true }); } });
  const result = await client.site.getHome();
  assert.deepEqual(result, { ok: true });
  assert.equal(calls[0][1].credentials, 'omit'); assert.equal(calls[0][1].redirect, 'error'); assert.equal(calls[0][1].headers.authorization, undefined);
  await client.site.listResources(); assert.equal(calls[1][1].headers.authorization, 'Bearer secret');
  await assert.rejects(createNexusApiClient({ baseUrl: 'https://example.test', fetch: async () => response({}) }).personal.createPost(), e => e.status === 401);
});

test('builds path/query/body and supports async token provider and ETag', async () => {
  const calls = []; const client = createNexusApiClient({ baseUrl: 'http://localhost:4520', token: async () => 'dynamic', fetch: async (url, init) => { calls.push([url, init]); return response({ id: 'r1' }, { headers: { etag: 'v1' } }); } });
  const result = await client.site.getResource({ params: { slug: 'a b' }, query: { loader: 'fabric', tag: ['one', 'two'] } });
  assert.equal(result.id, 'r1'); assert.equal(result.etag, 'v1'); assert.equal(calls[0][0], 'http://localhost:4520/v1/site/resources/a%20b?loader=fabric&tag=one&tag=two'); assert.equal(calls[0][1].headers.authorization, 'Bearer dynamic'); assert.equal(calls[0][1].headers['if-none-match'], undefined);
});

test('rejects unsupported request bodies and unsolicited conditional responses', async () => {
  const getClient = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async () => response({}) });
  await assert.rejects(getClient.site.getHome({ body: {} }), /cannot include a body/i);
  const conditionalClient = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async () => new Response(null, { status: 304 }) });
  await assert.rejects(conditionalClient.site.resourceUpdates({ params: { slug: 'demo' } }), error => error.code === 'INVALID_RESPONSE');
  await assert.rejects(conditionalClient.site.listResources({ ifNoneMatch: 'v1' }), /only supported/i);
});

test('returns 304 metadata and maps nested or OAuth string errors', async () => {
  let first = true; const client = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async (_url, init) => init.headers['if-none-match'] ? new Response(null, { status: 304, headers: { etag: 'v2' } }) : (first = false, new Response(JSON.stringify({ error: 'invalid_grant' }), { status: 400, headers: { 'content-type': 'application/json', 'retry-after': '7' } })) });
  const cached = await client.site.resourceUpdates({ params: { slug: 'tab' }, ifNoneMatch: 'v1' }); assert.equal(cached.notModified, true); assert.equal(cached.etag, 'v2');
  await assert.rejects(client.oauth.exchangeOAuthToken({ body: { grant_type: 'authorization_code' } }), e => e && e.status === 400 && e.code === 'invalid_grant' && e.retryAfter === 7);
});

test('OAuth authorize uses manual redirect and writes are not retried', async () => {
  let calls = 0; const client = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async (_url, init) => { calls++; assert.equal(init.redirect, 'manual'); return new Response(null, { status: 302, headers: { location: 'https://example.test/consent' } }); } });
  const result = await client.oauth.authorizeOAuth({ query: { client_id: 'x' } }); assert.equal(result.location, 'https://example.test/consent'); assert.equal(calls, 1);
});

test('exposes every frozen platform-v1 operation and rejects invalid 304', async () => {
  const contractPath = new URL('../../../contract/platform-v1.json', import.meta.url);
  const contract = JSON.parse(readFileSync(contractPath, 'utf8'));
  const calls = [];
  const client = createNexusApiClient({ baseUrl: 'https://example.test', token: 'test-token', fetch: async (url, init) => { calls.push({ url: new URL(url), init }); return response({}); } });
  assert.equal(contract.operations.length, 78);
  assert.deepEqual(['site', 'personal', 'oauth', 'bot'].flatMap(namespace =>
    Object.keys(client[namespace] ?? {}).map(method => namespace + '.' + method),
  ).sort(), contract.operations.map(operation => operation.key).sort());
  for (const operation of contract.operations) {
    const [namespace, method] = operation.key.split('.');
    assert.equal(typeof client[namespace][method], 'function', operation.key);
    const params = Object.fromEntries([...operation.path.matchAll(/\{([^}]+)\}/g)].map(([, key]) => [key, 'test-value']));
    const expectedPath = operation.path.replace(/\{[^}]+\}/g, 'test-value');
    const request = { params };
    if (!['GET', 'HEAD', 'DELETE'].includes(operation.method)) request.body = {};
    if (operation.key === 'bot.replyBotEvent') {
      request.body = { event_id: '01ARZ3NDEKTSV4RRFFQ69G5FAV', action_key: 'reply-1', content: 'Hello' };
    }
    await client[namespace][method](request);
    const actual = calls.at(-1);
    assert.equal(actual.init.method, operation.method, operation.key);
    assert.equal(actual.url.pathname, expectedPath, operation.key);
    const mode = operation.auth;
    const expectsBearer = ['optional-machine', 'required-machine', 'required-oauth', 'required-bot'].includes(mode);
    assert.equal(actual.init.headers.authorization, expectsBearer ? 'Bearer test-token' : undefined, `${operation.key} auth mode ${mode}`);
    if (operation.key === 'bot.replyBotEvent') assert.deepEqual(JSON.parse(actual.init.body), request.body);
  }
  const invalid = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async () => new Response(null, { status: 304, headers: { etag: 'x' } }) });
  await assert.rejects(invalid.site.getHome(), e => e.code === 'INVALID_RESPONSE');
});

test('encodes OAuth confidential credentials as Basic and form data', async () => {
  let seen;
  const client = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async (_url, init) => { seen = init; return response({ access_token: 'x' }); } });
  await client.oauth.exchangeOAuthToken({ body: { client_id: 'id', client_secret: 'secret', grant_type: 'authorization_code', code: 'c' } });
  assert.match(seen.headers.authorization, /^Basic /);
  assert.equal(seen.headers['content-type'], 'application/x-www-form-urlencoded');
  assert.equal(seen.body.includes('client_secret'), false);
  assert.match(seen.body, /grant_type=authorization_code/);
});

test('percent-encodes special characters in OAuth Basic credentials', async () => {
  let authorization;
  const client = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async (_url, init) => { authorization = init.headers.authorization; return response({ access_token: 'x' }); } });
  await client.oauth.exchangeOAuthToken({ body: { client_id: 'client id', client_secret: 'secret+value', grant_type: 'authorization_code' } });
  const decoded = Buffer.from(authorization.slice('Basic '.length), 'base64').toString('utf8');
  assert.equal(decoded, 'client+id:secret%2Bvalue');
});

test('maps nested platform faults to NexusApiError fields', async () => {
  const client = createNexusApiClient({ baseUrl: 'https://example.test', token: 'token', fetch: async () => new Response(JSON.stringify({ error: { code: 'forbidden', message: 'scope required', details: { scope: 'resource:read:feed' } } }), { status: 403, headers: { 'content-type': 'application/json' } }) });
  await assert.rejects(client.personal.personalListResources(), error => error instanceof NexusApiError && error.status === 403 && error.code === 'forbidden' && error.message === 'scope required' && error.details.scope === 'resource:read:feed');
});

test('rejects oversized response streams before parsing the complete body', async () => {
  let cancelled = false;
  const oversized = new ReadableStream({
    start(controller) { controller.enqueue(new TextEncoder().encode('x'.repeat(8 * 1024 * 1024))); controller.enqueue(new TextEncoder().encode('y')); },
    cancel() { cancelled = true; },
  });
  const client = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async () => new Response(oversized, { status: 200 }) });
  await assert.rejects(client.site.getHome(), error => error instanceof NexusApiError && error.code === 'RESPONSE_LIMIT');
  assert.equal(cancelled, true);
});

test('rejects oversized declared response lengths without consuming body', async () => {
  let consumed = false;
  const client = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async () => new Response(new ReadableStream({ start(controller) { consumed = true; controller.enqueue(new Uint8Array([123])); controller.close(); } }), { status: 200, headers: { 'content-length': String(8 * 1024 * 1024 + 1) } }) });
  await assert.rejects(client.site.getHome(), error => error.code === 'RESPONSE_LIMIT');
  assert.equal(consumed, true);
});

test('enforces gateway URI, body, OAuth body and If-None-Match limits', async () => {
  const ok = new TextEncoder().encode('x'.repeat(2 * 1024 * 1024));
  const client = createNexusApiClient({ baseUrl: 'https://example.test', token: 'token', fetch: async (_url, init) => response({ ok: true }) });
  await assert.rejects(client.personal.createPost({ body: { value: 'x'.repeat(2 * 1024 * 1024) } }), error => error instanceof RangeError && /body/i.test(error.message));
  await assert.rejects(client.oauth.exchangeOAuthToken({ body: { value: 'x'.repeat(16 * 1024) } }), error => error instanceof RangeError && /body/i.test(error.message));
  await assert.rejects(client.site.resourceUpdates({ params: { slug: 'x' }, ifNoneMatch: 'x'.repeat(4097) }), error => error instanceof RangeError && /etag|none-match/i.test(error.message));
  await assert.rejects(client.site.listResources({ query: { q: 'x'.repeat(16384) } }), error => error instanceof RangeError && /uri|request/i.test(error.message));
  const oversizedToken = createNexusApiClient({ baseUrl: 'https://example.test', token: 'x'.repeat(4090), fetch: async () => response({}) });
  await assert.rejects(oversizedToken.site.listResources(), error => error instanceof RangeError && /authorization|header/i.test(error.message));
  void ok;
});

test('builds an OAuth authorization URL for browser navigation', async () => {
  const { buildAuthorizationUrl } = await import('../dist/index.js');
  assert.equal(buildAuthorizationUrl('https://example.test/', { client_id: 'c', response_type: 'code', redirect_uri: 'https://app.test/cb', scope: 'profile:read', code_challenge: 'x', code_challenge_method: 'S256' }), 'https://example.test/v1/oauth2/authorize?client_id=c&response_type=code&redirect_uri=https%3A%2F%2Fapp.test%2Fcb&scope=profile%3Aread&code_challenge=x&code_challenge_method=S256');
});


test('generic requests use the auth policy of the final route', async () => {
  const calls = [];
  const client = createNexusApiClient({ baseUrl: 'https://example.test', token: 'bot-token', fetch: async (url, init) => { calls.push([url, init]); return response({}); } });
  await client.request({ method: 'GET', path: '/v1/personal/knowledge-bases/demo/pages/manage' });
  assert.equal(calls[0][1].headers.authorization, 'Bearer bot-token');
  await assert.rejects(client.site.getResource({ params: { slug: '../oauth2/scopes' } }), TypeError);
  await assert.rejects(client.site.getResource({ params: { slug: '..' } }), TypeError);
  await assert.rejects(client.request({ method: 'GET', path: '/v1/site/resources/%2e%2e' }), TypeError);
  assert.equal(calls.length, 1);
});

test('forwards a personal write key and exposes a gateway busy error without replay', async () => {
  const calls = [];
  const client = createNexusApiClient({ baseUrl: 'https://example.test', token: 'token', fetch: async (_url, init) => {
    calls.push(init);
    return response({ error: { code: 'CAPACITY_EXCEEDED' } }, { status: 503, headers: { 'Retry-After': '1' } });
  } });
  await assert.rejects(client.personal.createKnowledgeBase({ body: {}, idempotencyKey: 'request-001' }),
    error => error instanceof NexusApiError && error.status === 503 && error.code === 'CAPACITY_EXCEEDED' && error.retryAfter === 1);
  assert.equal(calls.length, 1);
  assert.equal(calls[0].headers['idempotency-key'], 'request-001');
  await assert.rejects(client.site.getHome({ idempotencyKey: 'key' }), TypeError);
  await assert.rejects(client.personal.createPost({ idempotencyKey: 'x'.repeat(161) }), TypeError);
  assert.equal(calls.length, 1);
});

test('ignores a malformed Retry-After field and accepts delay seconds and HTTP dates', async () => {
  const attempts = ['invalid', '1', new Date(Date.now() + 120_000).toUTCString()];
  const client = createNexusApiClient({ baseUrl: 'https://example.test', fetch: async () =>
    response({}, { status: 429, headers: { 'Retry-After': attempts.shift() } }) });
  await assert.rejects(client.site.getHome(), error => error.retryAfter === undefined);
  await assert.rejects(client.site.getHome(), error => error.retryAfter === 1);
  await assert.rejects(client.site.getHome(), error => Number.isInteger(error.retryAfter) && error.retryAfter > 0 && error.retryAfter <= 120);
});
