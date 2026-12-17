package companytool

import (
	"testing"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
)

func tool(spec Spec) *CompanyTool {
	return &CompanyTool{Metadata: v1alpha1.ObjectMeta{Namespace: v1alpha1.DefaultNamespace, Name: "leave-balances"}, Spec: spec}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name  string
		spec  Spec
		valid bool
	}{
		{"a prepared tool is valid", Spec{Title: "Leave balances", Description: "Reads the leave balances", Toolset: map[string]any{"type": "api"}}, true},
		{"a requested tool has no toolset", Spec{Title: "Payroll data", Description: "Reads the payroll"}, true},
		{"a prepared tool without a title is refused", Spec{Description: "Reads the leave balances", Toolset: map[string]any{"type": "api"}}, false},
		{"a request without a title is valid", Spec{Description: "Reads the payroll"}, true},
		{"a tool without a description is refused", Spec{Title: "Leave balances"}, false},
		{"a toolset without a type is refused", Spec{Title: "Leave balances", Description: "Reads", Toolset: map[string]any{"url": "x"}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := tool(c.spec).Validate()
			if (err == nil) != c.valid {
				t.Fatalf("valid = %v, error = %v", c.valid, err)
			}
		})
	}
}

func TestTheKindIsRegistered(t *testing.T) {
	if _, ok := v1alpha1.DefaultKindRegistry.Lookup(Kind); !ok {
		t.Fatal("CompanyTool is not a kind of the registry")
	}
}
