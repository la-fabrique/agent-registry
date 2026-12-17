// Package access lets each caller of the registry see only the agents meant for their groups and their roles, and
// lets only a publisher change the registry, apart from the company tools a resource admin prepares. The caller is the
// person a token of the company's identity provider designates: the chat asks on their behalf.
package access

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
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

// Authn checks the token presented on every call: signature against the keys of the identity provider, issuer, audience
// and expiry.
type Authn struct {
	discovery  *discovery
	claimNames ClaimNames
	// A token without one of the claims is warned about once per claim: it is the sign of a wrong claim name, and
	// also what a person in no group, or with no role, presents.
	withoutGroups sync.Once
	withoutRoles  sync.Once
}

// NewAuthn calls the identity provider only when the first token arrives, so that the registry starts without waiting
// for it. ctx lives as long as the registry: the keys are refreshed with it.
func NewAuthn(ctx context.Context, issuer, audience string, claimNames ClaimNames) *Authn {
	return &Authn{
		discovery: &discovery{
			ctx: ctx, issuer: issuer, audience: audience, timeout: discoveryTimeout, pause: discoveryPause,
		},
		claimNames: claimNames,
	}
}

func (a *Authn) Authenticate(ctx context.Context, header func(string) string, _ url.Values) (auth.Session, error) {
	token, found := strings.CutPrefix(header("Authorization"), "Bearer ")
	if !found || strings.TrimSpace(token) == "" {
		return nil, auth.ErrUnauthenticated
	}
	verifier, err := a.discovery.tokenVerifier(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: token not checked: %v", auth.ErrUnauthenticated, err)
	}
	verified, err := verifier.Verify(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, fmt.Errorf("%w: token refused: %v", auth.ErrUnauthenticated, err)
	}
	var claims map[string]any
	if err := verified.Claims(&claims); err != nil {
		return nil, fmt.Errorf("%w: token claims unreadable: %v", auth.ErrUnauthenticated, err)
	}
	session, err := a.sessionFor(claims)
	if err != nil {
		return nil, fmt.Errorf("%w: token refused: %v", auth.ErrUnauthenticated, err)
	}
	return session, nil
}

func (a *Authn) sessionFor(claims map[string]any) (*Session, error) {
	groups, groupsCarried, err := namesIn(claims, a.claimNames.Groups)
	if err != nil {
		return nil, err
	}
	roles, rolesCarried, err := namesIn(claims, a.claimNames.Roles)
	if err != nil {
		return nil, err
	}
	if !groupsCarried {
		a.withoutGroups.Do(func() {
			slog.Warn("a valid token does not carry the groups claim: its caller is in no group", "claim", a.claimNames.Groups)
		})
	}
	if !rolesCarried {
		a.withoutRoles.Do(func() {
			slog.Warn("a valid token does not carry the roles claim: its caller holds no role", "claim", a.claimNames.Roles)
		})
	}
	return &Session{Groups: groups, Roles: roles, Publisher: slices.Contains(roles, PublisherRole)}, nil
}

// sessionOf is nil for a call that carries no session of this package.
func sessionOf(ctx context.Context) *Session {
	s, _ := auth.AuthSessionFrom(ctx)
	session, _ := s.(*Session)
	return session
}
