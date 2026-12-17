package access

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
	"github.com/go-jose/go-jose/v4"
)

// identityProvider follows OpenID Connect and nothing more: its keys are at an address only its discovery document
// gives.
type identityProvider struct {
	*httptest.Server
	signer      jose.Signer
	down        atomic.Bool
	discoveries atomic.Int32
}

func newIdentityProvider(t *testing.T) *identityProvider {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: key},
		(&jose.SignerOptions{}).WithHeader("kid", "key-1"),
	)
	if err != nil {
		t.Fatal(err)
	}
	server := &identityProvider{signer: signer}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		server.discoveries.Add(1)
		if server.down.Load() {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                server.URL,
			"jwks_uri":                              server.URL + "/keys",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
			{Key: key.Public(), KeyID: "key-1", Algorithm: "RS256", Use: "sig"},
		}})
	})
	server.Server = httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// token is signed by the server for the audience "agent-registry", with the given claims added.
func (s *identityProvider) token(t *testing.T, claims map[string]any) string {
	t.Helper()
	all := map[string]any{"iss": s.URL, "aud": "agent-registry", "sub": "jean", "exp": time.Now().Add(time.Hour).Unix()}
	maps.Copy(all, claims)
	payload, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := s.signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	compact, err := signed.CompactSerialize()
	if err != nil {
		t.Fatal(err)
	}
	return compact
}

func authenticate(a *Authn, token string) (*Session, error) {
	session, err := a.Authenticate(context.Background(), func(string) string { return "Bearer " + token }, url.Values{})
	if err != nil {
		return nil, err
	}
	return session.(*Session), nil
}

func TestAuthnAcceptsTheTokensOfAnyOpenIDConnectServer(t *testing.T) {
	server := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), server.URL, "agent-registry", ClaimNames{
		Groups: "teams", Roles: "https://login.example.com/roles",
	})

	session, err := authenticate(authn, server.token(t, map[string]any{
		"teams":                           []string{"it"},
		"https://login.example.com/roles": []string{ResourceAdminRole, PublisherRole},
	}))
	if err != nil {
		t.Fatalf("token refused: %v", err)
	}
	if !slices.Equal(session.Groups, []string{"it"}) {
		t.Errorf("groups: got %v, want [it]", session.Groups)
	}
	if !slices.Equal(session.Roles, []string{ResourceAdminRole, PublisherRole}) || !session.Publisher {
		t.Errorf("roles: got %v (publisher: %v)", session.Roles, session.Publisher)
	}
}

func TestAuthnReadsAClaimNestedInAnother(t *testing.T) {
	server := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), server.URL, "agent-registry", ClaimNames{Groups: "groups", Roles: "access.roles"})

	session, err := authenticate(authn, server.token(t, map[string]any{
		"groups": []string{"human-resources"},
		"access": map[string]any{"roles": []string{PublisherRole}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(session.Groups, []string{"human-resources"}) || !session.Publisher {
		t.Errorf("groups %v, roles %v", session.Groups, session.Roles)
	}
}

func TestAuthnGivesNoGroupNorRoleToATokenWithoutTheClaims(t *testing.T) {
	server := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), server.URL, "agent-registry", ClaimNames{Groups: "groups", Roles: "access.roles"})

	// access is not an object here: the path stops, the token stays valid.
	session, err := authenticate(authn, server.token(t, map[string]any{"access": "none"}))
	if err != nil {
		t.Fatal(err)
	}
	if session.Groups == nil || len(session.Groups) != 0 || session.Roles == nil || len(session.Roles) != 0 || session.Publisher {
		t.Errorf("groups %#v, roles %#v, publisher %v", session.Groups, session.Roles, session.Publisher)
	}
}

func TestAuthnRefusesATokenTheServerDidNotIssueForTheRegistry(t *testing.T) {
	server := newIdentityProvider(t)
	other := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), server.URL, "agent-registry", DefaultClaimNames)

	for name, token := range map[string]string{
		"another audience": server.token(t, map[string]any{"aud": "another"}),
		"expired":          server.token(t, map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}),
		"another issuer":   other.token(t, nil),
		"another key":      other.token(t, map[string]any{"iss": server.URL}),
	} {
		if _, err := authenticate(authn, token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Errorf("%s: got %v, want unauthenticated", name, err)
		}
	}
}

func TestAuthnAsksTheServerAgainAfterAFailedDiscovery(t *testing.T) {
	server := newIdentityProvider(t)
	server.down.Store(true)
	authn := NewAuthn(context.Background(), server.URL, "agent-registry", DefaultClaimNames)
	if server.discoveries.Load() != 0 {
		t.Fatal("the registry must start without calling the identity provider")
	}

	if _, err := authenticate(authn, server.token(t, nil)); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("server down: got %v, want unauthenticated", err)
	}
	server.down.Store(false)
	if _, err := authenticate(authn, server.token(t, nil)); err != nil {
		t.Fatalf("server back: %v", err)
	}
	if _, err := authenticate(authn, server.token(t, nil)); err != nil {
		t.Fatal(err)
	}
	if got := server.discoveries.Load(); got != 2 {
		t.Errorf("discovery asked %d times, want 2: once failed, once kept", got)
	}
}
