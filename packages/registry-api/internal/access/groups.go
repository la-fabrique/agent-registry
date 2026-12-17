package access

import (
	"context"
	"fmt"
	"strings"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"

	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/agentauth"
)

// GroupsAnnotation names the Keycloak groups an agent is meant for, separated by commas; without it, the agent is
// meant for everyone.
const GroupsAnnotation = agentauth.Prefix + "groups"

// RolesAnnotation names the Keycloak realm roles an agent is reserved for, separated by commas: only a holder of one
// of them sees the agent, whatever its groups. Without it, the groups alone decide.
const RolesAnnotation = agentauth.Prefix + "roles"

// CheckGroups is a Prepare hook for agents. It stores the groups and the roles without blanks, so that the visibility
// filters compare them as they are; an annotation naming none is refused rather than read as "everyone" or "no one".
func CheckGroups(_ context.Context, obj v1alpha1.Object) error {
	metadata := obj.GetMetadata()
	for annotation, what := range map[string]string{GroupsAnnotation: "group", RolesAnnotation: "role"} {
		declared, found := metadata.Annotations[annotation]
		if !found {
			continue
		}
		names := namesOf(declared)
		if len(names) == 0 {
			return fmt.Errorf("%s must name at least one %s", annotation, what)
		}
		metadata.Annotations[annotation] = strings.Join(names, ",")
	}
	return nil
}

func namesOf(declared string) []string {
	var names []string
	for _, name := range strings.Split(declared, ",") {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			names = append(names, trimmed)
		}
	}
	return names
}
