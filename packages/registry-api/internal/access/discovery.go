package access

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// discoveryTimeout bounds how long a call waits while the identity provider does not answer.
const discoveryTimeout = 5 * time.Second

// discoveryPause is how long the calls are refused without asking again after a failed discovery: an identity provider
// that is down, or misnamed, would otherwise receive one request per call to the registry.
const discoveryPause = 5 * time.Second

// signingAlgorithms are all asymmetric. The discovery document only lists the algorithms of ID tokens, while the
// registry checks access tokens, which an identity provider may sign with another one. A symmetric algorithm is never
// accepted: the registry would have to hold the secret that signs.
var signingAlgorithms = []string{
	oidc.RS256, oidc.RS384, oidc.RS512,
	oidc.ES256, oidc.ES384, oidc.ES512,
	oidc.PS256, oidc.PS384, oidc.PS512,
	oidc.EdDSA,
}

// discovery reads where the identity provider publishes its keys (OpenID Connect discovery), once for all the calls
// that wait for it.
type discovery struct {
	ctx      context.Context
	issuer   string
	audience string
	timeout  time.Duration
	pause    time.Duration

	state    sync.Mutex
	verifier *oidc.IDTokenVerifier
	running  chan struct{}
	failure  error
	failedAt time.Time
}

// tokenVerifier waits for the discovery only as long as the caller does: a caller that gave up holds nobody back.
func (d *discovery) tokenVerifier(ctx context.Context) (*oidc.IDTokenVerifier, error) {
	d.state.Lock()
	if d.verifier != nil || d.pausing() {
		defer d.state.Unlock()
		return d.verifier, d.failure
	}
	if d.running == nil {
		d.running = make(chan struct{})
		go d.run(d.running)
	}
	running := d.running
	d.state.Unlock()

	select {
	case <-running:
	case <-ctx.Done():
		return nil, fmt.Errorf("discover the identity provider %s: %w", d.issuer, ctx.Err())
	}
	d.state.Lock()
	defer d.state.Unlock()
	return d.verifier, d.failure
}

func (d *discovery) pausing() bool {
	return d.failure != nil && time.Since(d.failedAt) < d.pause
}

// run is bound to the life of the registry, not to the call that started it: the other calls wait for the same answer.
func (d *discovery) run(done chan struct{}) {
	ctx, cancel := context.WithTimeout(d.ctx, d.timeout)
	defer cancel()
	provider, err := oidc.NewProvider(ctx, d.issuer)

	d.state.Lock()
	defer d.state.Unlock()
	defer close(done)
	d.running = nil
	if err != nil {
		failure := d.explained(err)
		// Logged when the reason changes only: a misnamed issuer fails the same way at every try.
		if d.failure == nil || d.failure.Error() != failure.Error() {
			slog.Error("identity provider not discovered: every token is refused", "error", failure)
		}
		d.failure = failure
		d.failedAt = time.Now()
		return
	}
	d.failure = nil
	d.verifier = provider.VerifierContext(d.ctx, &oidc.Config{
		ClientID:             d.audience,
		SupportedSigningAlgs: signingAlgorithms,
	})
}

func (d *discovery) explained(err error) error {
	var mismatch *oidc.IssuerMismatchError
	if errors.As(err, &mismatch) {
		return fmt.Errorf("the identity provider names itself %q, the registry was given the issuer %q: "+
			"the issuer must be written exactly as the identity provider names itself", mismatch.Discovered, mismatch.Provided)
	}
	return fmt.Errorf("discover the identity provider %s: %w", d.issuer, err)
}
