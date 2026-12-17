package access

import (
	"context"
	"testing"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
)

func TestCheckGroups(t *testing.T) {
	cases := []struct {
		name        string
		annotations map[string]string
		accepted    bool
		stored      string
	}{
		{"no groups: the agent is meant for everyone", nil, true, ""},
		{"one group", map[string]string{GroupsAnnotation: "hr"}, true, "hr"},
		{"groups are stored without blanks", map[string]string{GroupsAnnotation: " hr , payroll,"}, true, "hr,payroll"},
		{"an annotation naming no group is refused", map[string]string{GroupsAnnotation: " , "}, false, ""},
		{"an annotation naming no role is refused", map[string]string{RolesAnnotation: ""}, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent := &v1alpha1.Agent{Metadata: v1alpha1.ObjectMeta{Name: "payroll", Annotations: c.annotations}}
			err := CheckGroups(context.Background(), agent)
			if c.accepted != (err == nil) {
				t.Fatalf("accepted: %v, error: %v", c.accepted, err)
			}
			if c.accepted && agent.Metadata.Annotations[GroupsAnnotation] != c.stored {
				t.Errorf("stored %q, want %q", agent.Metadata.Annotations[GroupsAnnotation], c.stored)
			}
		})
	}
}

func TestCheckGroupsStoresRolesWithoutBlanks(t *testing.T) {
	agent := &v1alpha1.Agent{Metadata: v1alpha1.ObjectMeta{Name: "assistant", Annotations: map[string]string{RolesAnnotation: " beta-tester-example-visibility , "}}}
	if err := CheckGroups(context.Background(), agent); err != nil {
		t.Fatal(err)
	}
	if got := agent.Metadata.Annotations[RolesAnnotation]; got != "beta-tester-example-visibility" {
		t.Errorf("stored %q", got)
	}
}
