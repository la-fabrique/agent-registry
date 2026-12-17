// Package opening checks the annotation through which an agent declares the message the chat sends it to open a
// conversation, so that an empty one is refused when the agent is declared rather than sent to the agent.
package opening

import (
	"context"
	"fmt"
	"strings"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"

	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/agentauth"
)

const MessageAnnotation = agentauth.Prefix + "opening-message"

// Check is a Prepare hook for agents: it runs after the registry's own validation, before the agent is stored.
func Check(_ context.Context, obj v1alpha1.Object) error {
	message, declared := obj.GetMetadata().Annotations[MessageAnnotation]
	if declared && strings.TrimSpace(message) == "" {
		return fmt.Errorf("%s must not be empty", MessageAnnotation)
	}
	return nil
}
