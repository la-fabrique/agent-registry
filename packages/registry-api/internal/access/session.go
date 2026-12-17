// Package access lets each caller of the registry see only the agents meant for their groups and their roles, and
// lets only a publisher change the registry, apart from the company tools a resource admin prepares. The caller is the
// person a Keycloak token designates: the chat asks on their behalf.
package access

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
	"github.com/coreos/go-oidc/v3/oidc"
)

// PublisherRole is the Keycloak realm role of the services that declare, change and remove agents, and see all of
// them.
const PublisherRole = "agent-publisher"

// ResourceAdminRole is the Keycloak realm role of the people who prepare the company tools.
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

// Authn checks the token presented on every call: signature against Keycloak's keys, issuer, audience and expiry.
type Authn struct {
	verifier *oidc.IDTokenVerifier
}

// NewAuthn reads Keycloak's keys when the first token arrives, so that the registry starts without waiting for it.
func NewAuthn(ctx context.Context, issuer, audience string) *Authn {
	keys := oidc.NewRemoteKeySet(ctx, strings.TrimSuffix(issuer, "/")+"/protocol/openid-connect/certs")
	return &Authn{verifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: audience})}
}

type claims struct {
	Groups      []string `json:"groups"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
}

func (a *Authn) Authenticate(ctx context.Context, header func(string) string, _ url.Values) (auth.Session, error) {
	token, found := strings.CutPrefix(header("Authorization"), "Bearer ")
	if !found || strings.TrimSpace(token) == "" {
		return nil, auth.ErrUnauthenticated
	}
	verified, err := a.verifier.Verify(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, fmt.Errorf("%w: token refused: %v", auth.ErrUnauthenticated, err)
	}
	var c claims
	if err := verified.Claims(&c); err != nil {
		return nil, fmt.Errorf("token claims unreadable: %w", err)
	}
	// A person in no group, or with no role, gets no claim at all.
	groups := c.Groups
	if groups == nil {
		groups = []string{}
	}
	roles := c.RealmAccess.Roles
	if roles == nil {
		roles = []string{}
	}
	return &Session{Groups: groups, Roles: roles, Publisher: slices.Contains(roles, PublisherRole)}, nil
}

// sessionOf is nil for a call that carries no session of this package.
func sessionOf(ctx context.Context) *Session {
	s, _ := auth.AuthSessionFrom(ctx)
	session, _ := s.(*Session)
	return session
}
