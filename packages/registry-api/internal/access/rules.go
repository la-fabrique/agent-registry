package access

import (
	"context"
	"fmt"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
	"github.com/agentregistry-dev/agentregistry/pkg/registry/database"
	"github.com/agentregistry-dev/agentregistry/pkg/types"
	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/companytool"
)

// visibleAgent is true for an agent row `a` meant for everyone or for one of the groups in $1 and, when it is reserved
// for roles, for one of the roles in $2.
const visibleAgent = `((a.annotations->>'` + GroupsAnnotation + `' IS NULL
	OR string_to_array(a.annotations->>'` + GroupsAnnotation + `', ',') && $1::text[])
	AND (a.annotations->>'` + RolesAnnotation + `' IS NULL
	OR string_to_array(a.annotations->>'` + RolesAnnotation + `', ',') && $2::text[]))`

// latestTag is the tag the registry stores an agent under when none is given, and the one an untagged reference
// resolves to: an older tag must not keep an agent visible once its latest version is meant for other groups.
const latestTag = `'latest'`

// targetAgent joins a deployment row `d` to the agent it deploys: the tag it names, or the latest one.
const targetAgent = `a.name = d.spec->'targetRef'->>'name'
	AND a.namespace = COALESCE(NULLIF(d.spec->'targetRef'->>'namespace', ''), d.namespace)
	AND a.tag = COALESCE(NULLIF(d.spec->'targetRef'->>'tag', ''), ` + latestTag + `)
	AND a.deletion_timestamp IS NULL`

var (
	agents      = database.MustNewSchema(database.OSSSchema).Qualify("agents")
	deployments = database.MustNewSchema(database.OSSSchema).Qualify("deployments")

	// The list query reads the deployments table without an alias: the filter names its row by the table name.
	deploymentListFilter = `(spec->'targetRef'->>'kind' IS DISTINCT FROM 'Agent' OR EXISTS (
		SELECT 1 FROM ` + agents + ` a, (SELECT deployments.namespace, deployments.spec) d
		WHERE ` + targetAgent + ` AND ` + visibleAgent + `))`
	agentListFilter = `EXISTS (SELECT 1 FROM (SELECT annotations) a WHERE ` + visibleAgent + `)`

	// NULL when the row does not exist: the registry then answers "not found" by itself.
	agentVisibility = `SELECT bool_or(` + visibleAgent + `) FROM ` + agents + ` a
		WHERE a.namespace = $3 AND a.name = $4 AND a.tag = COALESCE(NULLIF($5, ''), ` + latestTag + `)
		AND a.deletion_timestamp IS NULL`
	// A deployment whose agent is gone is meant for no one, as the list hides it.
	deploymentVisibility = `SELECT bool_or(d.spec->'targetRef'->>'kind' IS DISTINCT FROM 'Agent'
		OR (a.name IS NOT NULL AND ` + visibleAgent + `))
		FROM ` + deployments + ` d LEFT JOIN ` + agents + ` a ON ` + targetAgent + `
		WHERE d.namespace = $3 AND d.name = $4`
)

// Rules are the registry's per-kind hooks. A get hook receives only the name of the row, so the rules read the
// registry's own database to know which groups and roles the agent is meant for.
type Rules struct {
	db *pgxpool.Pool
}

func NewRules(db *pgxpool.Pool) *Rules { return &Rules{db: db} }

// Authorizers gate every kind: a publisher does anything; anyone else lists and reads, and reads an agent or its
// deployment only if it is meant for them. A resource admin also declares and removes the company tools, and nothing
// else. Secrets are for publishers only: the chat never needs them, and even without their values their names tell
// what the platform holds.
func (r *Rules) Authorizers() map[string]types.Authorizer {
	authorizers := map[string]types.Authorizer{}
	for _, kind := range []string{
		v1alpha1.KindMCPServer, v1alpha1.KindSkill, v1alpha1.KindPlugin, v1alpha1.KindPrompt,
		v1alpha1.KindRuntime, v1alpha1.KindModel,
	} {
		authorizers[kind] = r.authorizer("")
	}
	authorizers[companytool.Kind] = companyTools(r.authorizer(""))
	authorizers[v1alpha1.KindAgent] = r.authorizer(agentVisibility)
	authorizers[v1alpha1.KindDeployment] = r.authorizer(deploymentVisibility)
	authorizers[v1alpha1.KindSecret] = publishersOnly
	return authorizers
}

// ListFilters hide from a list what the caller may not read.
func (r *Rules) ListFilters() map[string]types.ListFilter {
	return map[string]types.ListFilter{
		v1alpha1.KindAgent:      listFilter(agentListFilter),
		v1alpha1.KindDeployment: listFilter(deploymentListFilter),
		v1alpha1.KindSecret:     publishersOnlyList,
	}
}

func publishersOnly(ctx context.Context, _ types.AuthorizeInput) error {
	session := sessionOf(ctx)
	switch {
	case session == nil:
		return huma.Error401Unauthorized("sign in to use the agent registry")
	case !session.Publisher:
		return huma.Error403Forbidden("only an agent publisher reads the agent registry's secrets")
	}
	return nil
}

func publishersOnlyList(ctx context.Context, _ types.AuthorizeInput) (string, []any, error) {
	session := sessionOf(ctx)
	switch {
	case session == nil:
		return "", nil, auth.ErrUnauthenticated
	case !session.Publisher:
		return "", nil, auth.ErrForbidden
	}
	return "", nil, nil
}

// companyTools lets a resource admin do anything on this one kind; anyone else follows the common rule.
func companyTools(common types.Authorizer) types.Authorizer {
	return func(ctx context.Context, in types.AuthorizeInput) error {
		if session := sessionOf(ctx); session != nil && session.preparesCompanyTools() {
			return nil
		}
		return common(ctx, in)
	}
}

func (r *Rules) authorizer(visibility string) types.Authorizer {
	return func(ctx context.Context, in types.AuthorizeInput) error {
		session := sessionOf(ctx)
		switch {
		case session == nil:
			return huma.Error401Unauthorized("sign in to use the agent registry")
		case session.Publisher || in.Verb == "list":
			return nil
		case in.Verb != "get":
			return huma.Error403Forbidden("only an agent publisher changes the agent registry")
		case visibility == "":
			return nil
		}
		visible, err := r.visible(ctx, visibility, session, in)
		if err != nil {
			return err
		}
		if !visible {
			return huma.Error404NotFound(fmt.Sprintf("%s %q not found", in.Kind, in.Name))
		}
		return nil
	}
}

func (r *Rules) visible(ctx context.Context, visibility string, session *Session, in types.AuthorizeInput) (bool, error) {
	namespace := in.Namespace
	if namespace == "" {
		namespace = v1alpha1.DefaultNamespace
	}
	args := []any{session.Groups, session.Roles, namespace, in.Name}
	if in.Kind == v1alpha1.KindAgent {
		args = append(args, in.Tag)
	}
	var visible *bool
	if err := r.db.QueryRow(ctx, visibility, args...).Scan(&visible); err != nil {
		return false, fmt.Errorf("read who %s %q is meant for: %w", in.Kind, in.Name, err)
	}
	return visible == nil || *visible, nil
}

func listFilter(filter string) types.ListFilter {
	return func(ctx context.Context, _ types.AuthorizeInput) (string, []any, error) {
		session := sessionOf(ctx)
		switch {
		case session == nil:
			return "", nil, huma.Error401Unauthorized("sign in to use the agent registry")
		case session.Publisher:
			return "", nil, nil
		}
		return filter, []any{session.Groups, session.Roles}, nil
	}
}
