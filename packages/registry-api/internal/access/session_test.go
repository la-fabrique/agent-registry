package access

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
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
	// advertised are the signing algorithms of the discovery document.
	advertised []string
	// hanging, when set, makes the discovery wait until the registry gives up.
	hanging atomic.Bool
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
	provider := &identityProvider{signer: signer, advertised: []string{"RS256"}}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		provider.discoveries.Add(1)
		if provider.hanging.Load() {
			<-r.Context().Done()
			return
		}
		if provider.down.Load() {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                provider.URL,
			"jwks_uri":                              provider.URL + "/keys",
			"id_token_signing_alg_values_supported": provider.advertised,
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
			{Key: key.Public(), KeyID: "key-1", Algorithm: "RS256", Use: "sig"},
		}})
	})
	provider.Server = httptest.NewServer(mux)
	t.Cleanup(provider.Close)
	return provider
}

// token is signed by the identity provider for the audience "agent-registry", with the given claims added.
func (p *identityProvider) token(t *testing.T, claims map[string]any) string {
	t.Helper()
	all := map[string]any{"iss": p.URL, "aud": "agent-registry", "sub": "jean", "exp": time.Now().Add(time.Hour).Unix()}
	maps.Copy(all, claims)
	payload, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := p.signer.Sign(payload)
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
	return authenticateWithin(context.Background(), a, token)
}

func authenticateWithin(ctx context.Context, a *Authn, token string) (*Session, error) {
	session, err := a.Authenticate(ctx, func(string) string { return "Bearer " + token }, url.Values{})
	if err != nil {
		return nil, err
	}
	return session.(*Session), nil
}

func TestAuthnAcceptsTheTokensOfAnyOpenIDConnectIdentityProvider(t *testing.T) {
	provider := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", ClaimNames{
		Groups: "teams", Roles: "https://login.example.com/roles",
	})

	session, err := authenticate(authn, provider.token(t, map[string]any{
		"teams":                           []string{"it"},
		"https://login.example.com/roles": []string{AdminRole, EditorRole},
	}))
	if err != nil {
		t.Fatalf("token refused: %v", err)
	}
	if !slices.Equal(session.Groups, []string{"it"}) {
		t.Errorf("groups: got %v, want [it]", session.Groups)
	}
	if !slices.Equal(session.Roles, []string{AdminRole, EditorRole}) || !session.Editor {
		t.Errorf("roles: got %v (editor: %v)", session.Roles, session.Editor)
	}
}

func TestAuthnReadsAClaimNestedInAnother(t *testing.T) {
	provider := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", ClaimNames{Groups: "groups", Roles: "access.roles"})

	session, err := authenticate(authn, provider.token(t, map[string]any{
		"groups": []string{"human-resources"},
		"access": map[string]any{"roles": []string{EditorRole}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(session.Groups, []string{"human-resources"}) || !session.Editor {
		t.Errorf("groups %v, roles %v", session.Groups, session.Roles)
	}
}

func TestAuthnGivesNoGroupNorRoleToATokenWithoutTheClaims(t *testing.T) {
	provider := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", ClaimNames{Groups: "groups", Roles: "access.roles"})

	// access is not an object here: the path stops, the token stays valid.
	session, err := authenticate(authn, provider.token(t, map[string]any{"access": "none"}))
	if err != nil {
		t.Fatal(err)
	}
	if session.Groups == nil || len(session.Groups) != 0 || session.Roles == nil || len(session.Roles) != 0 || session.Editor {
		t.Errorf("groups %#v, roles %#v, editor %v", session.Groups, session.Roles, session.Editor)
	}
}

func TestAuthnRefusesATokenTheIdentityProviderDidNotIssueForTheRegistry(t *testing.T) {
	provider := newIdentityProvider(t)
	other := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)

	for name, token := range map[string]string{
		"another audience": provider.token(t, map[string]any{"aud": "another"}),
		"expired":          provider.token(t, map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}),
		"another issuer":   other.token(t, nil),
		"another key":      other.token(t, map[string]any{"iss": provider.URL}),
	} {
		if _, err := authenticate(authn, token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Errorf("%s: got %v, want unauthenticated", name, err)
		}
	}
}

func TestAuthnAcceptsATokenSignedWithAnAlgorithmTheDiscoveryDoesNotList(t *testing.T) {
	provider := newIdentityProvider(t)
	// The discovery lists the algorithms of ID tokens only; this provider signs its access tokens with RS256.
	provider.advertised = []string{"ES256"}
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)

	if _, err := authenticate(authn, provider.token(t, nil)); err != nil {
		t.Fatalf("token refused: %v", err)
	}
}

func TestAuthnRefusesATokenSignedWithASharedSecret(t *testing.T) {
	provider := newIdentityProvider(t)
	provider.advertised = []string{"HS256"}
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.HS256, Key: []byte("a secret of thirty-two bytes long")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	provider.signer = signer

	if _, err := authenticate(authn, provider.token(t, nil)); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("got %v, want unauthenticated", err)
	}
}

func TestAuthnReadsASingleNameWrittenAsAString(t *testing.T) {
	provider := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)

	session, err := authenticate(authn, provider.token(t, map[string]any{"groups": "Human Resources", "roles": EditorRole}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(session.Groups, []string{"Human Resources"}) || !session.Editor {
		t.Errorf("groups %v, roles %v", session.Groups, session.Roles)
	}
}

func TestAuthnRefusesATokenWhoseRolesAreNotAListOfNames(t *testing.T) {
	provider := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)

	_, err := authenticate(authn, provider.token(t, map[string]any{"roles": []any{map[string]any{"name": EditorRole}}}))
	if !errors.Is(err, auth.ErrUnauthenticated) || !strings.Contains(err.Error(), "claim roles lists an object") {
		t.Errorf("got %v, want unauthenticated, naming the claim and its shape", err)
	}
}

func TestAuthnWarnsOnceAboutATokenWithoutTheRolesClaim(t *testing.T) {
	var logged bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	provider := newIdentityProvider(t)
	// The roles are where another identity provider writes them: the default name finds none.
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)
	token := provider.token(t, map[string]any{
		"groups":       []string{"human-resources"},
		"realm_access": map[string]any{"roles": []string{EditorRole}},
	})

	for range 2 {
		if session, err := authenticate(authn, token); err != nil || session.Editor {
			t.Fatalf("got editor %v, error %v: want a token accepted without role", session != nil && session.Editor, err)
		}
	}

	if warnings := strings.Count(logged.String(), "does not carry the roles claim"); warnings != 1 {
		t.Errorf("%d warnings about the roles claim, want 1:\n%s", warnings, logged.String())
	}
	if !strings.Contains(logged.String(), "claim=roles") || strings.Contains(logged.String(), "groups claim") {
		t.Errorf("want the roles claim named and no warning about the groups:\n%s", logged.String())
	}
}

func TestAResourceAdminIsAlsoAResourceEditor(t *testing.T) {
	authn := &Authn{claimNames: DefaultClaimNames}
	cases := []struct {
		role          string
		editor, admin bool
	}{
		{EditorRole, true, false},
		{AdminRole, true, true},
		{"beta-tester-example-visibility", false, false},
	}
	for _, c := range cases {
		t.Run(c.role, func(t *testing.T) {
			session, err := authn.sessionFor(map[string]any{"roles": []any{c.role}})
			if err != nil {
				t.Fatal(err)
			}
			if session.Editor != c.editor || session.Admin != c.admin {
				t.Errorf("editor %v, admin %v; want %v, %v", session.Editor, session.Admin, c.editor, c.admin)
			}
		})
	}
}
