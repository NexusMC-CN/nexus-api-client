package nexusapiclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func pathValue(r Request, key string) string {
	v, ok := r.Params[key]
	if !ok || v == "" {
		return "\x00"
	}
	return url.PathEscape(v)
}
func requirePath(r Request, key string) error {
	if r.Params == nil || r.Params[key] == "" {
		return fmt.Errorf("%w: missing path parameter %q", ErrInvalidRequest, key)
	}
	return nil
}
func (s SiteClient) call(ctx context.Context, method, path string, r Request) (*Response, error) {
	return s.c.do(ctx, method, path, r)
}
func (s SiteClient) anon(ctx context.Context, method, path string, r Request) (*Response, error) {
	r.NoAuth = true
	return s.call(ctx, method, path, r)
}
func (s PersonalClient) call(ctx context.Context, method, path string, r Request) (*Response, error) {
	if s.c.token == "" {
		return nil, &Error{Code: "missing_bearer", Message: "bearer token required"}
	}
	return s.c.do(ctx, method, path, r)
}
func (b BotClient) call(ctx context.Context, method, path string, r Request) (*Response, error) {
	if b.c.token == "" || r.NoAuth {
		return nil, &Error{Code: "missing_bearer", Message: "bot bearer token required"}
	}
	return b.c.do(ctx, method, path, r)
}
func (s OAuthClient) call(ctx context.Context, method, path string, r Request) (*Response, error) {
	return s.c.do(ctx, method, path, r)
}

func (s SiteClient) SearchContent(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/search", r)
}
func (s SiteClient) SuggestContent(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/search/suggest", r)
}
func (s SiteClient) BrowseResources(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/browse", r)
}
func (s SiteClient) GetHome(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/home", r)
}
func (s SiteClient) ListCapabilities(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/capabilities", r)
}
func (s SiteClient) ListBlocks(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/blocks", r)
}
func (s SiteClient) ListGaps(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/gaps", r)
}
func (s SiteClient) CheckCompatibility(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/check", r)
}
func (s SiteClient) ListResources(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/resources", r)
}
func (s SiteClient) FindResourceNames(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/resources/names", r)
}
func (s SiteClient) GetResource(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/resources/"+pathValue(r, "slug"), r)
}
func (s SiteClient) ResourceReleases(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/resources/"+pathValue(r, "slug")+"/releases", r)
}
func (s SiteClient) ResourceUpdates(ctx context.Context, r Request) (*Response, error) {
	r.ETag = true
	return s.call(ctx, http.MethodGet, "/v1/site/resources/"+pathValue(r, "slug")+"/updates", r)
}
func (s SiteClient) GetResourceMentions(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/resources/"+pathValue(r, "slug")+"/mentions", r)
}
func (s SiteClient) ListPosts(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/posts", r)
}
func (s SiteClient) GetPost(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/posts/"+pathValue(r, "id"), r)
}
func (s SiteClient) PostReplies(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/posts/"+pathValue(r, "id")+"/replies", r)
}
func (s SiteClient) ListTags(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/tags", r)
}
func (s SiteClient) GetTag(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/tags/"+pathValue(r, "slug"), r)
}
func (s SiteClient) ListOrganizations(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/organizations", r)
}
func (s SiteClient) GetOrganization(ctx context.Context, r Request) (*Response, error) {
	return s.anon(ctx, http.MethodGet, "/v1/site/organizations/"+pathValue(r, "slug"), r)
}

func (s SiteClient) ListKnowledgeBases(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/knowledge-bases", r)
}

func (s SiteClient) GetKnowledgeBase(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/knowledge-bases/"+pathValue(r, "slug"), r)
}

func (s SiteClient) GetKnowledgePage(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/knowledge-bases/"+pathValue(r, "slug")+"/pages/"+pathValue(r, "page_id"), r)
}

func (s SiteClient) GetKnowledgePageBySlug(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/knowledge-bases/"+pathValue(r, "slug")+"/page-slugs/"+pathValue(r, "page_slug"), r)
}

func (s SiteClient) GetKnowledgeTerm(ctx context.Context, r Request) (*Response, error) {
	return s.call(ctx, http.MethodGet, "/v1/site/knowledge-terms/"+pathValue(r, "name"), r)
}

func (p PersonalClient) PersonalListResources(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/resources", r)
}
func (p PersonalClient) CreateResource(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/resources", r)
}
func (p PersonalClient) PersonalFindResourceNames(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/resources/names", r)
}
func (p PersonalClient) PersonalGetResource(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/resources/"+pathValue(r, "slug"), r)
}
func (p PersonalClient) UpdateResource(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPatch, "/v1/personal/resources/"+pathValue(r, "slug"), r)
}
func (p PersonalClient) DeleteResource(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodDelete, "/v1/personal/resources/"+pathValue(r, "slug"), r)
}
func (p PersonalClient) PersonalResourceReleases(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/resources/"+pathValue(r, "slug")+"/releases", r)
}
func (p PersonalClient) PersonalResourceUpdates(ctx context.Context, r Request) (*Response, error) {
	r.ETag = true
	return p.call(ctx, http.MethodGet, "/v1/personal/resources/"+pathValue(r, "slug")+"/updates", r)
}
func (p PersonalClient) PersonalListPosts(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/posts", r)
}
func (p PersonalClient) CreatePost(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/posts", r)
}
func (p PersonalClient) PersonalGetPost(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/posts/"+pathValue(r, "id"), r)
}
func (p PersonalClient) UpdatePost(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPatch, "/v1/personal/posts/"+pathValue(r, "id"), r)
}
func (p PersonalClient) DeletePost(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodDelete, "/v1/personal/posts/"+pathValue(r, "id"), r)
}
func (p PersonalClient) PersonalPostReplies(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/posts/"+pathValue(r, "id")+"/replies", r)
}
func (p PersonalClient) ListOwnResources(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/users/"+pathValue(r, "id")+"/resources", r)
}
func (p PersonalClient) CreateRelease(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/resources/"+pathValue(r, "slug")+"/release", r)
}
func (p PersonalClient) UpdateRelease(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPatch, "/v1/personal/resources/"+pathValue(r, "slug")+"/releases/"+pathValue(r, "id"), r)
}
func (p PersonalClient) ListOwnPosts(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/users/"+pathValue(r, "id")+"/posts", r)
}
func (p PersonalClient) ReplyPost(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/posts/"+pathValue(r, "id")+"/reply", r)
}
func (p PersonalClient) ChangePostState(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPut, "/v1/personal/posts/"+pathValue(r, "id")+"/state", r)
}
func (p PersonalClient) GetMe(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/me", r)
}
func (p PersonalClient) PersonalListOrganizations(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/organizations", r)
}
func (p PersonalClient) PersonalGetOrganization(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/organizations/"+pathValue(r, "slug"), r)
}
func (p PersonalClient) CreateOrganization(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/organizations", r)
}
func (p PersonalClient) UpdateOrganization(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPut, "/v1/personal/organizations/"+pathValue(r, "slug"), r)
}

func (p PersonalClient) PersonalListKnowledgeBases(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-bases", r)
}

func (p PersonalClient) PersonalGetKnowledgeBase(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-bases/"+pathValue(r, "slug"), r)
}

func (p PersonalClient) PersonalGetKnowledgePage(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/pages/"+pathValue(r, "page_id"), r)
}

func (p PersonalClient) PersonalGetKnowledgePageBySlug(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/page-slugs/"+pathValue(r, "page_slug"), r)
}

func (p PersonalClient) PersonalGetKnowledgeTerm(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-terms/"+pathValue(r, "name"), r)
}

func (p PersonalClient) ListOwnKnowledgeBases(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/users/me/knowledge-bases", r)
}

func (p PersonalClient) ListOwnKnowledgeReviews(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/users/me/knowledge-reviews", r)
}

func (p PersonalClient) ManageKnowledgeBase(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/manage", r)
}

func (p PersonalClient) ListKnowledgePages(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/pages/manage", r)
}

func (p PersonalClient) ManageKnowledgePage(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodGet, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/pages/"+pathValue(r, "page_id")+"/manage", r)
}

func (p PersonalClient) CreateKnowledgeBase(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/knowledge-bases", r)
}

func (p PersonalClient) UpdateKnowledgeBase(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPatch, "/v1/personal/knowledge-bases/"+pathValue(r, "slug"), r)
}

func (p PersonalClient) CreateKnowledgePage(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/pages", r)
}

func (p PersonalClient) UpdateKnowledgePage(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPut, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/pages/"+pathValue(r, "page_id"), r)
}

func (p PersonalClient) UpdateKnowledgeStructure(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPut, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/structure", r)
}

func (p PersonalClient) SubmitKnowledgeBase(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/submit", r)
}

func (p PersonalClient) SubmitKnowledgePage(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/pages/"+pathValue(r, "page_id")+"/submit", r)
}

func (p PersonalClient) SubmitKnowledgeStructure(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/structure/submit", r)
}

func (p PersonalClient) RequestKnowledgeTerm(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/terms", r)
}

func (p PersonalClient) WithdrawKnowledgeReview(ctx context.Context, r Request) (*Response, error) {
	return p.call(ctx, http.MethodPost, "/v1/personal/knowledge-bases/"+pathValue(r, "slug")+"/reviews/"+pathValue(r, "id")+"/withdraw", r)
}

func (b BotClient) ListBotEvents(ctx context.Context, r Request) (*Response, error) {
	return b.call(ctx, http.MethodGet, "/v1/bots/me/events", r)
}

func (b BotClient) ReplyBotEvent(ctx context.Context, r Request) (*Response, error) {
	return b.call(ctx, http.MethodPost, "/v1/bots/me/replies", r)
}

func (o OAuthClient) ListOAuthScopes(ctx context.Context, r Request) (*Response, error) {
	r.NoAuth = true
	return o.call(ctx, http.MethodGet, "/v1/oauth2/scopes", r)
}
func (o OAuthClient) AuthorizeOAuth(ctx context.Context, r Request) (*Response, error) {
	r.NoAuth = true
	r.AllowRedirect = true
	return o.call(ctx, http.MethodGet, "/v1/oauth2/authorize", r)
}
func (o OAuthClient) ExchangeOAuthToken(ctx context.Context, r Request) (*Response, error) {
	r.NoAuth = true
	r.Form = true
	r.OAuthBasic = true
	return o.call(ctx, http.MethodPost, "/v1/oauth2/token", r)
}
func (o OAuthClient) RefreshToken(ctx context.Context, r Request) (*Response, error) {
	r.NoAuth = true
	r.Form = true
	r.OAuthBasic = true
	return o.call(ctx, http.MethodPost, "/v1/oauth2/token", r)
}
func (o OAuthClient) RevokeOAuthToken(ctx context.Context, r Request) (*Response, error) {
	r.NoAuth = true
	r.Form = true
	r.OAuthBasic = true
	return o.call(ctx, http.MethodPost, "/v1/oauth2/revoke", r)
}
func (o OAuthClient) GetOAuthUserinfo(ctx context.Context, r Request) (*Response, error) {
	if o.c.token == "" {
		return nil, &Error{Code: "missing_bearer", Message: "oauth bearer token required"}
	}
	return o.call(ctx, http.MethodGet, "/v1/oauth2/userinfo", r)
}
