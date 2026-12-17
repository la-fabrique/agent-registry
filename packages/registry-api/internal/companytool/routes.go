package companytool

import (
	"context"
	"log/slog"

	"github.com/agentregistry-dev/agentregistry/pkg/registry/resource"
	"github.com/agentregistry-dev/agentregistry/pkg/registry/v1alpha1store"
	"github.com/agentregistry-dev/agentregistry/pkg/types"
	"github.com/danielgtaylor/huma/v2"
)

// Routes serves the company tools as the registry serves its own kinds (list, read, delete): agentregistry only wires
// those routes for its built-in kinds, while /v0/apply already takes an added one.
func Routes(authorize types.Authorizer) func(api huma.API, prefix string, routes types.ResourceRouteContext) {
	return func(api huma.API, prefix string, routes types.ResourceRouteContext) {
		store, ok := routes.Stores[Kind].(*v1alpha1store.Store)
		if !ok {
			slog.Error("no store for the company tools: their routes are not served", "kind", Kind)
			return
		}
		resource.Register(api, resource.Config{
			Kind:              Kind,
			BasePrefix:        prefix,
			Store:             store,
			Resolver:          routes.Resolver,
			RegistryValidator: routes.RegistryValidator,
			Authorize: func(ctx context.Context, in resource.AuthorizeInput) error {
				return authorize(ctx, types.AuthorizeInput(in))
			},
		}, func() *CompanyTool { return &CompanyTool{} })
	}
}
