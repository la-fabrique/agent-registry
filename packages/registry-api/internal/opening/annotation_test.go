package opening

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
		{"no opening message: the agent waits for the person", nil, true},
		{"an opening message", map[string]string{MessageAnnotation: "Greet the user."}, true},
		{"an empty opening message", map[string]string{MessageAnnotation: ""}, false},
		{"a blank opening message", map[string]string{MessageAnnotation: "  \n"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent := &v1alpha1.Agent{Metadata: v1alpha1.ObjectMeta{Name: "leave", Annotations: c.annotations}}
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
