package agentauth

import (
	"context"
	"testing"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name        string
		annotations map[string]string
		accepted    bool
	}{
		{"no annotation: called without a token", nil, true},
		{"fixed token", map[string]string{AuthAnnotation: "static"}, true},
		{"oidc with its audience", map[string]string{AuthAnnotation: "oidc", AudienceAnnotation: "payroll"}, true},
		{"oidc without audience", map[string]string{AuthAnnotation: "oidc"}, false},
		{"unknown mode", map[string]string{AuthAnnotation: "basic"}, false},
		{"empty mode", map[string]string{AuthAnnotation: ""}, false},
		{"audience with a fixed token", map[string]string{AuthAnnotation: "static", AudienceAnnotation: "payroll"}, false},
		{"audience alone", map[string]string{AudienceAnnotation: "payroll"}, false},
		{"former auth key", map[string]string{"ai-build.dev/auth": "static"}, false},
		{"former key next to the current ones", map[string]string{AuthAnnotation: "static", "ai-build.dev/auth": "static"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent := &v1alpha1.Agent{Metadata: v1alpha1.ObjectMeta{Name: "payroll", Annotations: c.annotations}}
			err := Check(context.Background(), agent)
			if c.accepted && err != nil {
				t.Errorf("refused: %v", err)
			}
			if !c.accepted && err == nil {
				t.Error("accepted")
			}
		})
	}
}
