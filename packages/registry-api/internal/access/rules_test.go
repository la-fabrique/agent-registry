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
	editor := &Session{Roles: []string{EditorRole}, Editor: true}
	admin := &Session{Groups: []string{"it"}, Roles: []string{AdminRole}, Editor: true, Admin: true}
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
		{"a person cannot prepare a company tool", person, companytool.Kind, "apply", http.StatusForbidden},
		{"a person cannot read a secret", person, v1alpha1.KindSecret, "get", http.StatusForbidden},
		{"a person cannot list the secrets", person, v1alpha1.KindSecret, "list", http.StatusForbidden},
		{"a call without a session is refused", nil, v1alpha1.KindAgent, "list", http.StatusUnauthorized},
		{"an editor declares an agent", editor, v1alpha1.KindAgent, "apply", 0},
		{"an editor reads any agent", editor, v1alpha1.KindAgent, "get", 0},
		{"an editor removes a deployment", editor, v1alpha1.KindDeployment, "delete", 0},
		{"an editor declares an MCP server", editor, v1alpha1.KindMCPServer, "apply", 0},
		{"an editor prepares a company tool", editor, companytool.Kind, "apply", 0},
		{"an editor withdraws a company tool", editor, companytool.Kind, "delete", 0},
		{"an editor cannot read a secret", editor, v1alpha1.KindSecret, "get", http.StatusForbidden},
		{"an admin declares an agent", admin, v1alpha1.KindAgent, "apply", 0},
		{"an admin reads a secret", admin, v1alpha1.KindSecret, "get", 0},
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
	if _, _, err := filter(as(&Session{Editor: true}), types.AuthorizeInput{Verb: "list"}); !errors.Is(err, auth.ErrForbidden) {
		t.Errorf("an editor lists the secrets: %v", err)
	}
	if where, _, err := filter(as(&Session{Editor: true, Admin: true}), types.AuthorizeInput{Verb: "list"}); where != "" || err != nil {
		t.Errorf("an admin's list is filtered: %q %v", where, err)
	}
}

func TestListFilters(t *testing.T) {
	filters := rules.ListFilters()
	for _, kind := range []string{v1alpha1.KindAgent, v1alpha1.KindDeployment} {
		t.Run(kind+": an editor sees every row", func(t *testing.T) {
			where, args, err := filters[kind](as(&Session{Editor: true}), types.AuthorizeInput{Verb: "list", Kind: kind})
			if where != "" || args != nil || err != nil {
				t.Errorf("filtered: %q %v %v", where, args, err)
			}
		})
		t.Run(kind+": a person's groups and roles are the filter's arguments", func(t *testing.T) {
			session := &Session{Groups: []string{"hr"}, Roles: []string{"beta-tester-example-visibility"}}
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
			if got, ok := args[1].([]string); !ok || len(got) != 1 || got[0] != "beta-tester-example-visibility" {
				t.Errorf("roles %v", args[1])
			}
		})
	}
}
