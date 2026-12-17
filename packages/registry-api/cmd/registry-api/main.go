// The agent registry of the platform: agentregistry, started with the extensions it needs and nothing else.
// Its configuration (database, address…) is read by agentregistry itself from its environment variables.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
	"github.com/agentregistry-dev/agentregistry/pkg/registry"
	"github.com/agentregistry-dev/agentregistry/pkg/registry/auth"
	"github.com/agentregistry-dev/agentregistry/pkg/registry/database"
	"github.com/agentregistry-dev/agentregistry/pkg/types"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/access"
	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/agentauth"
	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/companytool"
	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/external"
	"github.com/la-fabrique/agent-registry/packages/registry-api/internal/opening"
)

func main() {
	// The runtime image has no shell nor curl: the container healthcheck calls the binary itself.
	if len(os.Args) > 2 && os.Args[1] == "healthcheck" {
		if _, err := net.DialTimeout("tcp", os.Args[2], 2*time.Second); err != nil {
			slog.Error("healthcheck failed", "error", err)
			os.Exit(1)
		}
		return
	}
	if err := run(context.Background()); err != nil {
		slog.Error("failed to start the agent registry", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	issuer := os.Getenv("AGENT_REGISTRY_OIDC_ISSUER")
	if issuer == "" {
		return errors.New("AGENT_REGISTRY_OIDC_ISSUER is required: every call to the registry carries a token of this OpenID Connect identity provider")
	}
	audience := os.Getenv("AGENT_REGISTRY_OIDC_AUDIENCE")
	if audience == "" {
		audience = "agent-registry"
	}
	claimNames, err := access.ClaimNamesOf(os.Getenv("AGENT_REGISTRY_OIDC_GROUPS_CLAIM"), os.Getenv("AGENT_REGISTRY_OIDC_ROLES_CLAIM"))
	if err != nil {
		return fmt.Errorf("AGENT_REGISTRY_OIDC_GROUPS_CLAIM or AGENT_REGISTRY_OIDC_ROLES_CLAIM: %w", err)
	}
	// Wrong claim names refuse no token: they only leave every caller without group or role.
	slog.Info("tokens are read for the caller's groups and roles",
		"issuer", issuer, "audience", audience, "groupsClaim", claimNames.Groups, "rolesClaim", claimNames.Roles)
	// The same database as agentregistry's: the access rules read who each agent is meant for.
	db, err := pgxpool.New(ctx, os.Getenv("AGENT_REGISTRY_DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("open the registry database: %w", err)
	}
	defer db.Close()
	rules := access.NewRules(db)
	authorizers := rules.Authorizers()
	// The registry is a catalog: the agents run outside it, through the agent deployer.
	externalRuntime := external.New()
	return registry.App(ctx, types.AppOptions{
		DeploymentAdapters: map[string]types.DeploymentAdapter{externalRuntime.Type(): externalRuntime},
		Prepares:           map[string]types.Prepare{v1alpha1.KindAgent: allOf(agentauth.Check, opening.Check, access.CheckGroups)},
		AuthnProvider:      access.NewAuthn(ctx, issuer, audience, claimNames),
		Authorizers:        authorizers,
		ListFilters:        rules.ListFilters(),
		// agentregistry migrates its own tables first; the kinds this package adds get theirs next.
		DatabaseFactory: func(ctx context.Context, databaseURL string, base database.Store, _ auth.Authorizer) (database.Store, error) {
			return base, companytool.Migrate(ctx, databaseURL)
		},
		V1Alpha1StoreTables: map[string]string{companytool.Kind: companytool.Table},
		ExtraResourceRoutes: companytool.Routes(authorizers[companytool.Kind]),
	})
}

// allOf runs the checks of an agent in order: the first refusal wins.
func allOf(checks ...types.Prepare) types.Prepare {
	return func(ctx context.Context, obj v1alpha1.Object) error {
		for _, check := range checks {
			if err := check(ctx, obj); err != nil {
				return err
			}
		}
		return nil
	}
}
