export type JsonPrimitive = string | number | boolean | null;
export type JsonValue = JsonPrimitive | JsonObject | JsonValue[];
export interface JsonObject { [key: string]: JsonValue | undefined }
export type BearerTokenProvider = string | (() => string | undefined | Promise<string | undefined>);
export interface RequestOptions<TBody extends JsonValue = JsonValue> { params?: Record<string, string | number | boolean>; query?: Record<string, string | number | boolean | null | undefined | readonly (string | number | boolean)[]>; body?: TBody; signal?: AbortSignal; ifNoneMatch?: string; idempotencyKey?: string }
export interface GenericRequest extends RequestOptions { method: string; path: `/v1/${string}` }
export interface NotModifiedResult { notModified: true; etag?: string }
export interface NexusApiClientOptions { baseUrl: string; token?: BearerTokenProvider; tokenProvider?: BearerTokenProvider; fetch?: typeof globalThis.fetch }
export class NexusApiError extends Error { readonly status:number; readonly code?:string; readonly retryAfter?:number; readonly details?:JsonValue; constructor(message:string,status:number,code?:string,retryAfter?:number,details?:JsonValue){super(message);this.name='NexusApiError';this.status=status;this.code=code;this.retryAfter=retryAfter;this.details=details} }
type OperationCall = <T = unknown>(options?: RequestOptions) => Promise<T | NotModifiedResult | { location: string }>;
type AuthMode = 'anonymous' | 'optional' | 'required' | 'oauth' | 'protocol' | 'bot';
type Operation = { method: string; path: `/v1/${string}`; auth: AuthMode; redirect?: boolean };
const operations = {
  'site.searchContent': { method: 'GET', path: '/v1/site/search', auth: 'anonymous' },
  'site.suggestContent': { method: 'GET', path: '/v1/site/search/suggest', auth: 'anonymous' },
  'site.browseResources': { method: 'GET', path: '/v1/site/browse', auth: 'anonymous' },
  'site.getHome': { method: 'GET', path: '/v1/site/home', auth: 'anonymous' },
  'site.listCapabilities': { method: 'GET', path: '/v1/site/capabilities', auth: 'anonymous' },
  'site.listBlocks': { method: 'GET', path: '/v1/site/blocks', auth: 'anonymous' },
  'site.listGaps': { method: 'GET', path: '/v1/site/gaps', auth: 'anonymous' },
  'site.checkCompatibility': { method: 'GET', path: '/v1/site/check', auth: 'anonymous' },
  'site.listResources': { method: 'GET', path: '/v1/site/resources', auth: 'optional' },
  'site.findResourceNames': { method: 'GET', path: '/v1/site/resources/names', auth: 'optional' },
  'site.getResource': { method: 'GET', path: '/v1/site/resources/{slug}', auth: 'optional' },
  'site.resourceReleases': { method: 'GET', path: '/v1/site/resources/{slug}/releases', auth: 'optional' },
  'site.resourceUpdates': { method: 'GET', path: '/v1/site/resources/{slug}/updates', auth: 'optional' },
  'site.getResourceMentions': { method: 'GET', path: '/v1/site/resources/{slug}/mentions', auth: 'anonymous' },
  'site.listPosts': { method: 'GET', path: '/v1/site/posts', auth: 'optional' },
  'site.getPost': { method: 'GET', path: '/v1/site/posts/{id}', auth: 'optional' },
  'site.postReplies': { method: 'GET', path: '/v1/site/posts/{id}/replies', auth: 'optional' },
  'site.listTags': { method: 'GET', path: '/v1/site/tags', auth: 'anonymous' },
  'site.getTag': { method: 'GET', path: '/v1/site/tags/{slug}', auth: 'anonymous' },
  'personal.personalListResources': { method: 'GET', path: '/v1/personal/resources', auth: 'required' },
  'personal.createResource': { method: 'POST', path: '/v1/personal/resources', auth: 'required' },
  'personal.personalFindResourceNames': { method: 'GET', path: '/v1/personal/resources/names', auth: 'required' },
  'personal.personalGetResource': { method: 'GET', path: '/v1/personal/resources/{slug}', auth: 'required' },
  'personal.updateResource': { method: 'PATCH', path: '/v1/personal/resources/{slug}', auth: 'required' },
  'personal.deleteResource': { method: 'DELETE', path: '/v1/personal/resources/{slug}', auth: 'required' },
  'personal.personalResourceReleases': { method: 'GET', path: '/v1/personal/resources/{slug}/releases', auth: 'required' },
  'personal.personalResourceUpdates': { method: 'GET', path: '/v1/personal/resources/{slug}/updates', auth: 'required' },
  'personal.personalListPosts': { method: 'GET', path: '/v1/personal/posts', auth: 'required' },
  'personal.createPost': { method: 'POST', path: '/v1/personal/posts', auth: 'required' },
  'personal.personalGetPost': { method: 'GET', path: '/v1/personal/posts/{id}', auth: 'required' },
  'personal.updatePost': { method: 'PATCH', path: '/v1/personal/posts/{id}', auth: 'required' },
  'personal.deletePost': { method: 'DELETE', path: '/v1/personal/posts/{id}', auth: 'required' },
  'personal.personalPostReplies': { method: 'GET', path: '/v1/personal/posts/{id}/replies', auth: 'required' },
  'personal.listOwnResources': { method: 'GET', path: '/v1/personal/users/{id}/resources', auth: 'required' },
  'personal.createRelease': { method: 'POST', path: '/v1/personal/resources/{slug}/release', auth: 'required' },
  'personal.updateRelease': { method: 'PATCH', path: '/v1/personal/resources/{slug}/releases/{id}', auth: 'required' },
  'personal.listOwnPosts': { method: 'GET', path: '/v1/personal/users/{id}/posts', auth: 'required' },
  'personal.replyPost': { method: 'POST', path: '/v1/personal/posts/{id}/reply', auth: 'required' },
  'personal.changePostState': { method: 'PUT', path: '/v1/personal/posts/{id}/state', auth: 'required' },
  'oauth.listOAuthScopes': { method: 'GET', path: '/v1/oauth2/scopes', auth: 'anonymous' },
  'oauth.authorizeOAuth': { method: 'GET', path: '/v1/oauth2/authorize', auth: 'protocol', redirect: true },
  'oauth.exchangeOAuthToken': { method: 'POST', path: '/v1/oauth2/token', auth: 'protocol' },
  'oauth.revokeOAuthToken': { method: 'POST', path: '/v1/oauth2/revoke', auth: 'protocol' },
  'oauth.getOAuthUserinfo': { method: 'GET', path: '/v1/oauth2/userinfo', auth: 'oauth' },
  'site.listOrganizations': { method: 'GET', path: '/v1/site/organizations', auth: 'anonymous' },
  'site.getOrganization': { method: 'GET', path: '/v1/site/organizations/{slug}', auth: 'anonymous' },
  'personal.getMe': { method: 'GET', path: '/v1/personal/me', auth: 'required' },
  'personal.personalListOrganizations': { method: 'GET', path: '/v1/personal/organizations', auth: 'required' },
  'personal.personalGetOrganization': { method: 'GET', path: '/v1/personal/organizations/{slug}', auth: 'required' },
  'personal.createOrganization': { method: 'POST', path: '/v1/personal/organizations', auth: 'required' },
  'personal.updateOrganization': { method: 'PUT', path: '/v1/personal/organizations/{slug}', auth: 'required' },
  'bot.listBotEvents': { method: 'GET', path: '/v1/bots/me/events', auth: 'bot' },
  'bot.replyBotEvent': { method: 'POST', path: '/v1/bots/me/replies', auth: 'bot' },
  'site.listKnowledgeBases': { method: 'GET', path: '/v1/site/knowledge-bases', auth: 'optional' },
  'personal.personalListKnowledgeBases': { method: 'GET', path: '/v1/personal/knowledge-bases', auth: 'required' },
  'site.getKnowledgeBase': { method: 'GET', path: '/v1/site/knowledge-bases/{slug}', auth: 'optional' },
  'personal.personalGetKnowledgeBase': { method: 'GET', path: '/v1/personal/knowledge-bases/{slug}', auth: 'required' },
  'site.getKnowledgePage': { method: 'GET', path: '/v1/site/knowledge-bases/{slug}/pages/{page_id}', auth: 'optional' },
  'personal.personalGetKnowledgePage': { method: 'GET', path: '/v1/personal/knowledge-bases/{slug}/pages/{page_id}', auth: 'required' },
  'site.getKnowledgePageBySlug': { method: 'GET', path: '/v1/site/knowledge-bases/{slug}/page-slugs/{page_slug}', auth: 'optional' },
  'personal.personalGetKnowledgePageBySlug': { method: 'GET', path: '/v1/personal/knowledge-bases/{slug}/page-slugs/{page_slug}', auth: 'required' },
  'site.getKnowledgeTerm': { method: 'GET', path: '/v1/site/knowledge-terms/{name}', auth: 'optional' },
  'personal.personalGetKnowledgeTerm': { method: 'GET', path: '/v1/personal/knowledge-terms/{name}', auth: 'required' },
  'personal.listOwnKnowledgeBases': { method: 'GET', path: '/v1/personal/users/me/knowledge-bases', auth: 'required' },
  'personal.listOwnKnowledgeReviews': { method: 'GET', path: '/v1/personal/users/me/knowledge-reviews', auth: 'required' },
  'personal.manageKnowledgeBase': { method: 'GET', path: '/v1/personal/knowledge-bases/{slug}/manage', auth: 'required' },
  'personal.listKnowledgePages': { method: 'GET', path: '/v1/personal/knowledge-bases/{slug}/pages/manage', auth: 'required' },
  'personal.manageKnowledgePage': { method: 'GET', path: '/v1/personal/knowledge-bases/{slug}/pages/{page_id}/manage', auth: 'required' },
  'personal.createKnowledgeBase': { method: 'POST', path: '/v1/personal/knowledge-bases', auth: 'required' },
  'personal.updateKnowledgeBase': { method: 'PATCH', path: '/v1/personal/knowledge-bases/{slug}', auth: 'required' },
  'personal.createKnowledgePage': { method: 'POST', path: '/v1/personal/knowledge-bases/{slug}/pages', auth: 'required' },
  'personal.updateKnowledgePage': { method: 'PUT', path: '/v1/personal/knowledge-bases/{slug}/pages/{page_id}', auth: 'required' },
  'personal.updateKnowledgeStructure': { method: 'PUT', path: '/v1/personal/knowledge-bases/{slug}/structure', auth: 'required' },
  'personal.submitKnowledgeBase': { method: 'POST', path: '/v1/personal/knowledge-bases/{slug}/submit', auth: 'required' },
  'personal.submitKnowledgePage': { method: 'POST', path: '/v1/personal/knowledge-bases/{slug}/pages/{page_id}/submit', auth: 'required' },
  'personal.submitKnowledgeStructure': { method: 'POST', path: '/v1/personal/knowledge-bases/{slug}/structure/submit', auth: 'required' },
  'personal.requestKnowledgeTerm': { method: 'POST', path: '/v1/personal/knowledge-bases/{slug}/terms', auth: 'required' },
  'personal.withdrawKnowledgeReview': { method: 'POST', path: '/v1/personal/knowledge-bases/{slug}/reviews/{id}/withdraw', auth: 'required' },
} as const satisfies Record<string, Operation>;

type OperationKey = keyof typeof operations;
type Namespace<Kind extends string> = {
  [Key in OperationKey as Key extends `${Kind}.${infer Name}` ? Name : never]: OperationCall;
};
export interface SiteApi extends Namespace<'site'> {}
export interface PersonalApi extends Namespace<'personal'> {}
export interface OAuthApi extends Namespace<'oauth'> {}
export interface BotApi extends Namespace<'bot'> {}
export interface NexusApiClient {
  request<T extends JsonValue = JsonValue>(options: GenericRequest): Promise<T | NotModifiedResult | { location: string }>;
  site: SiteApi;
  personal: PersonalApi;
  oauth: OAuthApi;
  bot: BotApi;
}

type Route = Operation & { key: OperationKey; segments: string[]; specificity: number };
const routes: Route[] = (Object.keys(operations) as OperationKey[]).map(key => {
  const operation = operations[key];
  const segments = operation.path.split('/');
  const specificity = segments.filter(segment => !segment.startsWith('{')).length;
  return { ...operation, key, segments, specificity };
}).sort((a, b) => b.specificity - a.specificity);

function originOnly(value:string):string { let u:URL; try{u=new URL(value)}catch{throw new TypeError('baseUrl must be an absolute origin URL')} if(!/^https?:$/.test(u.protocol)||u.username||u.password||u.search||u.hash||(u.pathname!==''&&u.pathname!=='/')) throw new TypeError('baseUrl must be an origin-only URL'); return u.origin }
function pathOf(template: string, params?: RequestOptions['params']): string {
  const path = template.replace(/\{([^}]+)\}/g, (_, key: string) => {
    const value = params && Object.hasOwn(params, key) ? params[key] : undefined;
    if (value === undefined) throw new TypeError(`Missing path parameter: ${key}`);
    return encodeURIComponent(String(value));
  });
  if (!path.startsWith('/v1/') || /[?#]/.test(path)) throw new TypeError('Invalid platform-v1 path');
  for (const rawSegment of path.slice(1).split('/')) {
    let segment: string;
    try { segment = decodeURIComponent(rawSegment); }
    catch { throw new TypeError('Invalid platform-v1 path encoding'); }
    if (!segment || segment === '.' || segment === '..' || /[\/\\\x00-\x1f\x7f]/.test(segment)) {
      throw new TypeError('Invalid platform-v1 path segment');
    }
  }
  return path;
}
function queryOf(url:URL,q?:RequestOptions['query']):void{if(!q)return;for(const[k,v]of Object.entries(q)){if(v==null)continue;if(Array.isArray(v))for(const x of v)url.searchParams.append(k,String(x));else url.searchParams.append(k,String(v))}}
function isJsonValue(value:unknown):value is JsonValue { if(value===null||typeof value==='string'||typeof value==='number'||typeof value==='boolean')return true;if(Array.isArray(value))return value.every(isJsonValue);if(typeof value==='object')return Object.values(value as Record<string,unknown>).every(isJsonValue);return false }
function errorInfo(payload:unknown):{code?:string;message?:string;details?:JsonValue}{const root=payload&&typeof payload==='object'&&!Array.isArray(payload)?payload as Record<string,unknown>:undefined;const error=root&&'error'in root?root.error:payload;if(typeof error==='string')return{code:error,message:error};if(error&&typeof error==='object'&&!Array.isArray(error)){const record=error as Record<string,unknown>;const code=typeof record.code==='string'?record.code:typeof record.error==='string'?record.error:undefined;const message=typeof record.message==='string'?record.message:typeof record.error==='string'?record.error:undefined;return{code,message,details:isJsonValue(record.details)?record.details:undefined}}return{}}
function addMeta<T>(payload:T,etag?:string,location?:string):T { if(payload&&typeof payload==='object'){if(etag)Object.defineProperty(payload,'etag',{value:etag,enumerable:false});if(location)Object.defineProperty(payload,'location',{value:location,enumerable:false})} return payload }
function retryAfterSeconds(value: string | null): number | undefined {
  if (value === null) return undefined;
  if (/^\d+$/.test(value)) {
    const seconds = Number(value);
    return Number.isSafeInteger(seconds) ? seconds : undefined;
  }
  if (!/^[A-Za-z]{3}, \d{2} [A-Za-z]{3} \d{4} \d{2}:\d{2}:\d{2} GMT$/.test(value)) return undefined;
  const date = Date.parse(value);
  return Number.isFinite(date) ? Math.max(0, Math.ceil((date - Date.now()) / 1000)) : undefined;
}
const MAX_RESPONSE_BYTES = 8 * 1024 * 1024;
const MAX_REQUEST_URI_BYTES = 16 * 1024;
const MAX_HTTP_BODY_BYTES = 2 * 1024 * 1024;
const MAX_OAUTH_BODY_BYTES = 16 * 1024;
const MAX_IF_NONE_MATCH_BYTES = 4096;
const MAX_AUTHORIZATION_HEADER_BYTES = 4096;
const MAX_HTTP_HEADER_BYTES = 16 * 1024;
const FETCH_MANAGED_HEADER_ALLOWANCE = 1024;
function byteLength(value:string):number{return new TextEncoder().encode(value).byteLength}
function base64Utf8(value:string):string { const bytes=new TextEncoder().encode(value);if(typeof btoa!=='function')throw new TypeError('base64 encoding is unavailable');let binary='';for(const byte of bytes)binary+=String.fromCharCode(byte);return btoa(binary) }
function encodeBasicPart(value:string):string { return new URLSearchParams([['credential',value]]).toString().slice('credential='.length) }
function explicitHeaderBytes(url:URL,headers:Record<string,string>):number { let size=byteLength('Host')+byteLength(url.host)+4;for(const[name,value]of Object.entries(headers))size+=byteLength(name)+byteLength(value)+4;return size }
async function readBodyLimited(response: Response): Promise<string> {
  const declared = response.headers.get('content-length');
  if (declared !== null && Number.isFinite(Number(declared)) && Number(declared) > MAX_RESPONSE_BYTES) {
    await response.body?.cancel();
    throw new NexusApiError('response exceeds contract limit', 502, 'RESPONSE_LIMIT');
  }
  if (!response.body) return response.text();
  const reader = response.body.getReader();
  const chunks: Uint8Array[] = [];
  let size = 0;
  try {
    while (true) {
      const next = await reader.read();
      if (next.done) break;
      size += next.value.byteLength;
      if (size > MAX_RESPONSE_BYTES) {
        await reader.cancel('response limit');
        throw new NexusApiError('response exceeds contract limit', 502, 'RESPONSE_LIMIT');
      }
      chunks.push(next.value);
    }
  } finally { reader.releaseLock(); }
  const bytes = new Uint8Array(size);
  let offset = 0;
  for (const chunk of chunks) { bytes.set(chunk, offset); offset += chunk.byteLength; }
  return new TextDecoder().decode(bytes);
}
export interface AuthorizationUrlParams { client_id: string; response_type: 'code'; redirect_uri: string; scope: string; code_challenge: string; code_challenge_method: 'S256'; state?: string }
export function buildAuthorizationUrl(baseUrl: string, params: AuthorizationUrlParams): string {
  const origin = originOnly(baseUrl);
  const url = new URL('/v1/oauth2/authorize', origin);
  for (const [key, value] of Object.entries(params)) url.searchParams.set(key, value);
  return url.href;
}
export function createNexusApiClient(options: NexusApiClientOptions): NexusApiClient {
  if (!options || typeof options !== 'object') throw new TypeError('options are required');
  const origin = originOnly(options.baseUrl);
  const fetchImpl = options.fetch ?? globalThis.fetch;
  if (typeof fetchImpl !== 'function') throw new TypeError('fetch implementation is required');
  const bearer = options.token ?? options.tokenProvider;

  async function request<T extends JsonValue = JsonValue>(input: GenericRequest, expected?: OperationKey): Promise<T | NotModifiedResult | { location: string }> {
    const method = input.method.toUpperCase();
    const url = new URL(pathOf(input.path, input.params), origin);
    const segments = url.pathname.split('/');
    const op = routes.find(route => route.method === method && route.segments.length === segments.length &&
      route.segments.every((segment, index) => segment.startsWith('{') || segment === segments[index]));
    if (!op || (expected && op.key !== expected)) throw new TypeError('request must target a frozen platform-v1 operation');
    if (input.body !== undefined && ['GET', 'HEAD', 'DELETE'].includes(method)) throw new TypeError(`${method} requests cannot include a body`);

    queryOf(url, input.query);
    if (byteLength(url.pathname + url.search) > MAX_REQUEST_URI_BYTES) throw new RangeError('request URI exceeds 16 KiB');

    const usesBearer = op.auth !== 'anonymous' && op.auth !== 'protocol';
    const token = usesBearer && typeof bearer === 'function' ? await bearer() : usesBearer ? bearer : undefined;
    if (usesBearer && op.auth !== 'optional' && !token) throw new NexusApiError('Bearer token is required', 401, 'UNAUTHENTICATED');

    const headers: Record<string, string> = { accept: 'application/json' };
    let body: string | undefined;
    if (input.body !== undefined) {
      if (op.auth === 'protocol' && (op.key === 'oauth.exchangeOAuthToken' || op.key === 'oauth.revokeOAuthToken')) {
        const bodyInput = input.body as JsonObject;
        const form = new URLSearchParams();
        for (const [key, value] of Object.entries(bodyInput)) if (value !== undefined && value !== null) form.set(key, String(value));
        headers['content-type'] = 'application/x-www-form-urlencoded';

        const clientId = bodyInput.client_id;
        const clientSecret = bodyInput.client_secret;
        if (typeof clientId === 'string' && typeof clientSecret === 'string') {
          headers.authorization = `Basic ${base64Utf8(`${encodeBasicPart(clientId)}:${encodeBasicPart(clientSecret)}`)}`;
          form.delete('client_id');
          form.delete('client_secret');
        }
        body = form.toString();
      } else {
        body = JSON.stringify(input.body);
        headers['content-type'] = 'application/json';
      }
      const bytes = byteLength(body);
      const limit = op.auth === 'protocol' ? MAX_OAUTH_BODY_BYTES : MAX_HTTP_BODY_BYTES;
      if (bytes > limit) throw new RangeError(`request body exceeds ${limit} byte contract limit`);
    }

    const supportsEtag = op.key === 'site.resourceUpdates' || op.key === 'personal.personalResourceUpdates';
    if (input.ifNoneMatch !== undefined) {
      if (!supportsEtag) throw new TypeError('If-None-Match is only supported for resource updates');
      if (byteLength(input.ifNoneMatch) === 0 || byteLength(input.ifNoneMatch) > MAX_IF_NONE_MATCH_BYTES) throw new RangeError('If-None-Match must be between 1 and 4096 bytes');
      headers['if-none-match'] = input.ifNoneMatch;
    }

    if (token) headers.authorization = `Bearer ${token}`;
    if (input.idempotencyKey !== undefined) {
      if (!op.key.startsWith('personal.') || method === 'GET') throw new TypeError('Idempotency-Key requires a personal write');
      if (!/^[\x20-\x7e]{1,160}$/.test(input.idempotencyKey) || input.idempotencyKey.trim() === '') {
        throw new TypeError('Idempotency-Key must be 1 to 160 printable ASCII characters and nonblank');
      }
      headers['idempotency-key'] = input.idempotencyKey;
    }
    if (headers.authorization && byteLength(headers.authorization) > MAX_AUTHORIZATION_HEADER_BYTES) throw new RangeError('Authorization header exceeds 4096 bytes');
    if (explicitHeaderBytes(url, headers) + FETCH_MANAGED_HEADER_ALLOWANCE > MAX_HTTP_HEADER_BYTES) throw new RangeError('request headers exceed 16 KiB contract budget');

    const response = await fetchImpl(url.href, { method, headers, body, signal: input.signal, credentials: 'omit', redirect: op.redirect ? 'manual' : 'error' });
    const etag = response.headers.get('etag') ?? undefined;
    if (response.status === 304) {
      if (!supportsEtag || !input.ifNoneMatch) throw new NexusApiError('304 requires a conditional resource update request', 502, 'INVALID_RESPONSE');
      return { notModified: true, etag };
    }
    if (op.redirect && response.status === 302) return { location: response.headers.get('location') ?? '' };

    const text = await readBodyLimited(response);
    let payload: JsonValue = {};
    try {
      payload = text ? JSON.parse(text) as JsonValue : {};
    } catch {
      if (response.ok) throw new NexusApiError('response is not valid JSON', 502, 'INVALID_RESPONSE');
    }
    if (!response.ok) {
      const info = errorInfo(payload);
      const retry = retryAfterSeconds(response.headers.get('retry-after'));
      throw new NexusApiError(info.message ?? `Nexus API request failed with status ${response.status}`, response.status, info.code, retry, info.details);
    }
    return addMeta(payload, etag, response.headers.get('location') ?? undefined) as T;
  }

  const call = (key: OperationKey): OperationCall => {
    const invoke = async (input: RequestOptions = {}) => {
      const op = operations[key];
      return request({ ...input, method: op.method, path: op.path }, key);
    };
    return invoke as unknown as OperationCall;
  };
  const namespace = (kind: string) => Object.fromEntries((Object.keys(operations) as OperationKey[])
    .filter(key => key.startsWith(`${kind}.`))
    .map(key => [key.slice(kind.length + 1), call(key)]));

  return {
    request: request as NexusApiClient['request'],
    site: namespace('site') as unknown as SiteApi,
    personal: namespace('personal') as unknown as PersonalApi,
    oauth: namespace('oauth') as unknown as OAuthApi,
    bot: namespace('bot') as unknown as BotApi,
  };
}
