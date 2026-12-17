package access

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
	"github.com/agentregistry-dev/agentregistry/pkg/types"
	"github.com/danielgtaylor/huma/v2"

	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/companytool"
)

// The rules below decide without reading the database: no pool is needed.
var rules = NewRules(nil)

func as(session *Session) context.Context {
	if session == nil {
		return context.Background()
	}
	return auth.AuthSessionTo(context.Background(), session)
}

func statusOf(err error) int {
	var status huma.StatusError
	if errors.As(err, &status) {
		return status.GetStatus()
	}
	return 0
}

func TestAuthorizers(t *testing.T) {
	person := &Session{Groups: []string{"finance"}}
	publisher := &Session{Publisher: true}
	resourceAdmin := &Session{Groups: []string{"it"}, Roles: []string{ResourceAdminRole}}
	cases := []struct {
		name    string
		session *Session
		kind    string
		verb    string
		status  int
	}{
		{"a person lists agents", person, v1alpha1.KindAgent, "list", 0},
		{"a person reads a runtime", person, v1alpha1.KindRuntime, "get", 0},
		{"a person cannot declare an agent", person, v1alpha1.KindAgent, "apply", http.StatusForbidden},
		{"a person cannot remove a deployment", person, v1alpha1.KindDeployment, "delete", http.StatusForbidden},
		{"a person cannot declare a runtime", person, v1alpha1.KindRuntime, "apply", http.StatusForbidden},
		{"a publisher declares an agent", publisher, v1alpha1.KindAgent, "apply", 0},
		{"a publisher reads any agent", publisher, v1alpha1.KindAgent, "get", 0},
		{"a call without a session is refused", nil, v1alpha1.KindAgent, "list", http.StatusUnauthorized},
		{"a person cannot read a secret", person, v1alpha1.KindSecret, "get", http.StatusForbidden},
		{"a person cannot list the secrets", person, v1alpha1.KindSecret, "list", http.StatusForbidden},
		{"a publisher reads a secret", publisher, v1alpha1.KindSecret, "get", 0},
		{"a person cannot prepare a company tool", person, companytool.Kind, "apply", http.StatusForbidden},
		{"a resource admin prepares a company tool", resourceAdmin, companytool.Kind, "apply", 0},
		{"a resource admin withdraws a company tool", resourceAdmin, companytool.Kind, "delete", 0},
		{"a resource admin cannot declare an agent", resourceAdmin, v1alpha1.KindAgent, "apply", http.StatusForbidden},
		{"a resource admin cannot remove a deployment", resourceAdmin, v1alpha1.KindDeployment, "delete", http.StatusForbidden},
		{"a resource admin cannot declare an MCP server", resourceAdmin, v1alpha1.KindMCPServer, "apply", http.StatusForbidden},
		{"a resource admin cannot read a secret", resourceAdmin, v1alpha1.KindSecret, "get", http.StatusForbidden},
	}
	authorizers := rules.Authorizers()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := authorizers[c.kind](as(c.session), types.AuthorizeInput{Verb: c.verb, Kind: c.kind, Name: "payroll"})
			if statusOf(err) != c.status || (c.status == 0 && err != nil) {
				t.Errorf("got %v, want status %d", err, c.status)
			}
		})
	}
}

func TestSecretsListFilter(t *testing.T) {
	filter := rules.ListFilters()[v1alpha1.KindSecret]
	if _, _, err := filter(as(&Session{Groups: []string{"hr"}}), types.AuthorizeInput{Verb: "list"}); !errors.Is(err, auth.ErrForbidden) {
		t.Errorf("a person lists the secrets: %v", err)
	}
	if where, _, err := filter(as(&Session{Publisher: true}), types.AuthorizeInput{Verb: "list"}); where != "" || err != nil {
		t.Errorf("a publisher's list is filtered: %q %v", where, err)
	}
}

func TestListFilters(t *testing.T) {
	filters := rules.ListFilters()
	for _, kind := range []string{v1alpha1.KindAgent, v1alpha1.KindDeployment} {
		t.Run(kind+": a publisher sees every row", func(t *testing.T) {
			where, args, err := filters[kind](as(&Session{Publisher: true}), types.AuthorizeInput{Verb: "list", Kind: kind})
			if where != "" || args != nil || err != nil {
				t.Errorf("filtered: %q %v %v", where, args, err)
			}
		})
		t.Run(kind+": a person's groups and roles are the filter's arguments", func(t *testing.T) {
			session := &Session{Groups: []string{"hr"}, Roles: []string{"agent-editor"}}
			where, args, err := filters[kind](as(session), types.AuthorizeInput{Verb: "list", Kind: kind})
			if where == "" || len(args) != 2 || err != nil {
				t.Fatalf("not filtered: %q %v %v", where, args, err)
			}
			if !strings.Contains(where, "$1") || !strings.Contains(where, "$2") || strings.Contains(where, "$3") {
				t.Errorf("the filter does not read exactly its two arguments: %q", where)
			}
			if got, ok := args[0].([]string); !ok || len(got) != 1 || got[0] != "hr" {
				t.Errorf("groups %v", args[0])
			}
			if got, ok := args[1].([]string); !ok || len(got) != 1 || got[0] != "agent-editor" {
				t.Errorf("roles %v", args[1])
			}
		})
	}
}
