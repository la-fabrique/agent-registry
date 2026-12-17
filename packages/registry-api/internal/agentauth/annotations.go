// Package agentauth checks the annotations through which an agent declares how the chat authenticates to it,
// so that a mistake is refused when the agent is declared rather than discovered when someone chats with it.
package agentauth

import (
	"context"
	"fmt"
	"strings"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
)

const (
	// Prefix of every annotation the chat reads on an agent.
	Prefix             = "la-fabrique.github.io/"
	AuthAnnotation     = Prefix + "auth"
	AudienceAnnotation = Prefix + "audience"
	// The former prefix is refused rather than ignored: an agent declared with it would be called without a token.
	formerPrefix = "ai-build.dev/"
)

// Check is a Prepare hook for agents: it runs after the registry's own validation, before the agent is stored.
func Check(_ context.Context, obj v1alpha1.Object) error {
	annotations := obj.GetMetadata().Annotations
	for key := range annotations {
		if strings.HasPrefix(key, formerPrefix) {
			return fmt.Errorf("%s is no longer read: use %s%s", key, Prefix, strings.TrimPrefix(key, formerPrefix))
		}
	}
	mode, declared := annotations[AuthAnnotation]
	audience := strings.TrimSpace(annotations[AudienceAnnotation])
	switch {
	case !declared:
		if audience != "" {
			return fmt.Errorf("%s is only allowed with %s: oidc", AudienceAnnotation, AuthAnnotation)
		}
		return nil
	case mode == "oidc":
		if audience == "" {
			return fmt.Errorf("%s: oidc requires %s", AuthAnnotation, AudienceAnnotation)
		}
		return nil
	case mode == "static":
		if audience != "" {
			return fmt.Errorf("%s is only allowed with %s: oidc", AudienceAnnotation, AuthAnnotation)
		}
		return nil
	default:
		return fmt.Errorf("%s must be oidc or static, got %q", AuthAnnotation, mode)
	}
}
