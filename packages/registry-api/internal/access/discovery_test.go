package access

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
)

func TestAuthnAsksTheIdentityProviderAgainAfterAFailedDiscovery(t *testing.T) {
	provider := newIdentityProvider(t)
	provider.down.Store(true)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)
	authn.discovery.pause = 0
	if provider.discoveries.Load() != 0 {
		t.Fatal("the registry must start without calling the identity provider")
	}

	if _, err := authenticate(authn, provider.token(t, nil)); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("identity provider down: got %v, want unauthenticated", err)
	}
	provider.down.Store(false)
	if _, err := authenticate(authn, provider.token(t, nil)); err != nil {
		t.Fatalf("identity provider back: %v", err)
	}
	if _, err := authenticate(authn, provider.token(t, nil)); err != nil {
		t.Fatal(err)
	}
	if got := provider.discoveries.Load(); got != 2 {
		t.Errorf("discovery asked %d times, want 2: once failed, once kept", got)
	}
}

func TestAuthnDoesNotAskTheIdentityProviderAgainRightAfterAFailedDiscovery(t *testing.T) {
	provider := newIdentityProvider(t)
	provider.down.Store(true)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)

	for range 3 {
		if _, err := authenticate(authn, "not-a-token"); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatalf("got %v, want unauthenticated", err)
		}
	}
	if got := provider.discoveries.Load(); got != 1 {
		t.Errorf("discovery asked %d times, want 1: the calls that follow a failure are refused without asking", got)
	}
}

func TestAuthnAsksAHangingIdentityProviderOnceForAllTheWaitingCalls(t *testing.T) {
	provider := newIdentityProvider(t)
	provider.hanging.Store(true)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)
	authn.discovery.timeout = 200 * time.Millisecond

	started := time.Now()
	var calls sync.WaitGroup
	for range 30 {
		calls.Go(func() {
			if _, err := authenticate(authn, "not-a-token"); !errors.Is(err, auth.ErrUnauthenticated) {
				t.Errorf("got %v, want unauthenticated", err)
			}
		})
	}
	calls.Wait()

	if waited := time.Since(started); waited > 2*time.Second {
		t.Errorf("30 calls waited %v: they must wait together, not one after the other", waited)
	}
	if got := provider.discoveries.Load(); got != 1 {
		t.Errorf("discovery asked %d times, want 1", got)
	}
}

func TestAuthnLetsGoOfACallerThatGaveUpDuringTheDiscovery(t *testing.T) {
	provider := newIdentityProvider(t)
	provider.hanging.Store(true)
	authn := NewAuthn(context.Background(), provider.URL, "agent-registry", DefaultClaimNames)
	authn.discovery.timeout = 500 * time.Millisecond
	caller, giveUp := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer giveUp()

	started := time.Now()
	_, err := authenticateWithin(caller, authn, "not-a-token")

	if !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("got %v, want unauthenticated", err)
	}
	if waited := time.Since(started); waited > 300*time.Millisecond {
		t.Errorf("the caller was held %v after giving up", waited)
	}
}

func TestAuthnSaysWhenTheIssuerIsNotWrittenAsTheIdentityProviderNamesItself(t *testing.T) {
	provider := newIdentityProvider(t)
	authn := NewAuthn(context.Background(), provider.URL+"/", "agent-registry", DefaultClaimNames)

	_, err := authenticate(authn, provider.token(t, nil))

	if !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("got %v, want unauthenticated", err)
	}
	for _, named := range []string{`"` + provider.URL + `"`, `"` + provider.URL + `/"`} {
		if !strings.Contains(err.Error(), named) {
			t.Errorf("%v: want both names of the issuer, %s is missing", err, named)
		}
	}
}
