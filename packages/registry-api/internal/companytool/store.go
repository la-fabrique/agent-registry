package companytool

import (
	"context"
	"embed"
	"fmt"

	"github.com/agentregistry-dev/agentregistry/pkg/registry/database"
	"github.com/agentregistry-dev/agentregistry/pkg/registry/database/orchestrator"
)

//go:embed migrations/*.sql
var migrations embed.FS

// schema keeps our tables apart from agentregistry's, whose migrations own their schema.
var schema = database.MustNewSchema("fabrique")

// Table is the store the registry binds the kind to.
var Table = schema.Name() + ".company_tools"

// Migrate creates the company tools table. It runs after agentregistry's own migrations: the table reuses their
// updated-at trigger function.
func Migrate(ctx context.Context, databaseURL string) error {
	source := orchestrator.Source{
		Name:              "fabrique",
		Schema:            schema,
		AdditionalSchemas: []database.Schema{database.MustNewSchema(database.OSSSchema)},
		Files:             migrations,
		Dir:               "migrations",
	}
	if err := orchestrator.RunUp(ctx, databaseURL, []orchestrator.Source{source}); err != nil {
		return fmt.Errorf("migrate the company tools table: %w", err)
	}
	return nil
}
