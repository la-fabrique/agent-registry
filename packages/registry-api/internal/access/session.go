// Package access lets each caller of the registry see only the agents meant for their groups and their roles, and
// lets only a publisher change the registry, apart from the company tools a resource admin prepares. The caller is the
// person a token of the company's identity provider designates: the chat asks on their behalf.
package access

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
	"github.com/coreos/go-oidc/v3/oidc"
)

// PublisherRole is the role of the services that declare, change and remove agents, and see all of
// them.
const PublisherRole = "agent-publisher"

// ResourceAdminRole is the role of the people who prepare the company tools.
const ResourceAdminRole = "resource-admin"

// Session is the caller a valid token designates. Groups are the teams of the company the caller belongs to, Roles
// what the caller may do on the platform.
type Session struct {
	Groups    []string
	Roles     []string
	Publisher bool
}

func (s *Session) preparesCompanyTools() bool { return slices.Contains(s.Roles, ResourceAdminRole) }

// Principal carries no permission of agentregistry's own model: the hooks of this package decide.
func (*Session) Principal() auth.Principal { return auth.Principal{} }

// ClaimNames says where the identity provider writes the caller's groups and roles in a token: each is the name of a
// claim, or a path of names separated by dots when the claim is nested, such as "access.roles".
type ClaimNames struct {
	Groups string
	Roles  string
}

// DefaultClaimNames are the most common names: neither claim is standard.
var DefaultClaimNames = ClaimNames{Groups: "groups", Roles: "roles"}

// discoveryTimeout bounds how long the calls wait while the identity provider does not answer.
const discoveryTimeout = 10 * time.Second

// Authn checks the token presented on every call: signature against the keys of the identity provider, issuer, audience
// and expiry.
type Authn struct {
	ctx        context.Context
	issuer     string
	audience   string
	claimNames ClaimNames

	discovery sync.Mutex
	verifier  *oidc.IDTokenVerifier
}

// NewAuthn calls the identity provider only when the first token arrives, so that the registry starts without waiting
// for it. ctx lives as long as the registry: the keys are refreshed with it.
func NewAuthn(ctx context.Context, issuer, audience string, claimNames ClaimNames) *Authn {
	return &Authn{ctx: ctx, issuer: issuer, audience: audience, claimNames: claimNames}
}

// discovered reads where the identity provider publishes its keys (OpenID Connect discovery). A failure is not kept:
// the next call asks again, the server may only be starting.
func (a *Authn) discovered() (*oidc.IDTokenVerifier, error) {
	a.discovery.Lock()
	defer a.discovery.Unlock()
	if a.verifier != nil {
		return a.verifier, nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, discoveryTimeout)
	defer cancel()
	provider, err := oidc.NewProvider(ctx, a.issuer)
	if err != nil {
		return nil, fmt.Errorf("discover the identity provider %s: %w", a.issuer, err)
	}
	a.verifier = provider.VerifierContext(a.ctx, &oidc.Config{ClientID: a.audience})
	return a.verifier, nil
}

func (a *Authn) Authenticate(ctx context.Context, header func(string) string, _ url.Values) (auth.Session, error) {
	token, found := strings.CutPrefix(header("Authorization"), "Bearer ")
	if !found || strings.TrimSpace(token) == "" {
		return nil, auth.ErrUnauthenticated
	}
	verifier, err := a.discovered()
	if err != nil {
		return nil, fmt.Errorf("%w: token not checked: %v", auth.ErrUnauthenticated, err)
	}
	verified, err := verifier.Verify(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, fmt.Errorf("%w: token refused: %v", auth.ErrUnauthenticated, err)
	}
	var claims map[string]any
	if err := verified.Claims(&claims); err != nil {
		return nil, fmt.Errorf("token claims unreadable: %w", err)
	}
	roles := namesIn(claims, a.claimNames.Roles)
	return &Session{
		Groups:    namesIn(claims, a.claimNames.Groups),
		Roles:     roles,
		Publisher: slices.Contains(roles, PublisherRole),
	}, nil
}

// namesIn is the list of names a claim holds, empty when the token does not carry it: a person in no group, or with
// no role, gets no claim at all. The whole name is tried first, since a claim may be named by a URL, dots included.
func namesIn(claims map[string]any, claim string) []string {
	value, found := claims[claim]
	if !found {
		value = valueAt(claims, strings.Split(claim, "."))
	}
	names := []string{}
	list, _ := value.([]any)
	for _, item := range list {
		if name, isName := item.(string); isName {
			names = append(names, name)
		}
	}
	return names
}

func valueAt(claims map[string]any, path []string) any {
	var value any = claims
	for _, name := range path {
		object, isObject := value.(map[string]any)
		if !isObject {
			return nil
		}
		value = object[name]
	}
	return value
}

// sessionOf is nil for a call that carries no session of this package.
func sessionOf(ctx context.Context) *Session {
	s, _ := auth.AuthSessionFrom(ctx)
	session, _ := s.(*Session)
	return session
}
