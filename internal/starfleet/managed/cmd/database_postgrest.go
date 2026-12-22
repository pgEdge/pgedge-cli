package cmd

import (
	"fmt"
	"regexp"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/pgEdge/pgedge-cli/internal/cli"
	"github.com/pgEdge/pgedge-cli/internal/module"
	"github.com/pgEdge/pgedge-cli/internal/starfleet/managed/api"
	"github.com/spf13/cobra"
)

// PostgREST config bounds from the managed spec's
// PostgRESTServiceConfig and PostgRESTCorsConfig. Checking them here
// turns a 400 round trip into an immediate, specific error.
const (
	postgrestMinSchemas   = 1
	postgrestMaxSchemas   = 16
	postgrestMaxOrigins   = 32
	postgrestMaxOriginLen = 255
)

// postgrestSchemaName is served_schemas' item pattern in the spec.
var postgrestSchemaName = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// postgrestServiceOpts collects the deploy/update flag values so
// applyPostgRESTService can assemble the request without reaching for
// package-level state. There is no targetNodes field — see
// mcpServiceOpts.
type postgrestServiceOpts struct {
	servedSchemas      []string
	cors               bool
	corsAllowedOrigins []string
}

// NewDatabasePostgRESTCmd builds the `pgedge starfleet managed database
// postgrest` command group, which manages the PostgREST API deployed
// on a managed database.
func NewDatabasePostgRESTCmd(rt *module.Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "postgrest",
		Short: "Manage PostgREST on a database",
		Long: `postgrest manages the PostgREST API deployed alongside a
managed database: the REST interface generated from its schemas.

deploy creates the service; update reconfigures it. Each refuses to
run in the other's place: deploy fails if one is already deployed,
update fails if none is. key manages the API keys that requests
carry. 'database service remove <database_id> postgrest' removes the
service.

Example:
  pgedge starfleet managed database postgrest deploy <database_id> \
    --served-schemas public,api
  pgedge starfleet managed database postgrest update <database_id> \
    --cors --cors-allowed-origins https://app.example.com`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	cmd.AddCommand(
		newDatabasePostgRESTDeployCmd(rt),
		newDatabasePostgRESTUpdateCmd(rt),
		NewDatabasePostgRESTKeyCmd(rt),
	)
	return cmd
}

// --- deploy ---

func newDatabasePostgRESTDeployCmd(rt *module.Runtime) *cobra.Command {
	opts := &postgrestServiceOpts{}
	cmd := &cobra.Command{
		Use:   "deploy <database_id>",
		Short: "Deploy PostgREST on a database",
		Long: `deploy stands up a PostgREST API alongside a managed
database.

Use it to expose the database's schemas over REST. Every flag is
optional: --served-schemas defaults to public, and CORS is off by
default. The connection pool, row limits, timeouts and rate limits
follow from the database's size, and requests are authenticated with
the database's API keys. deploy creates the service: if one is
already deployed on this database, it fails and points you at update
instead of reconfiguring it.

The service answers at the ENDPOINT that 'database service get
<database_id> postgrest' shows. Each request
needs an API key: create one with 'postgrest key create'. The
service's allowlist starts closed; open it with 'database allowlist
add <database_id> --my-ip --service postgrest'.

Example:
  pgedge starfleet managed database postgrest deploy <database_id>
  pgedge starfleet managed database postgrest deploy <database_id> \
    --served-schemas api,public \
    --cors --cors-allowed-origins https://app.example.com`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return applyPostgRESTService(
				rt, cmd, args[0], opts, intentDeploy)
		},
	}
	bindPostgRESTFlags(cmd, opts)
	addWaitFlags(cmd)
	cli.MarkMutating(cmd)

	return cmd
}

// --- update ---

func newDatabasePostgRESTUpdateCmd(rt *module.Runtime) *cobra.Command {
	opts := &postgrestServiceOpts{}
	cmd := &cobra.Command{
		Use:   "update <database_id>",
		Short: "Update PostgREST on a database",
		Long: `update changes the PostgREST configuration on a managed
database.

update requires a deployed PostgREST service on this database; if
none is deployed, it fails and points you at deploy instead of
creating one.

Only the flags you pass are changed; every other setting is read
from the deployed service and preserved. --served-schemas and
--cors-allowed-origins each replace the whole list.

Example:
  pgedge starfleet managed database postgrest update <database_id> \
    --served-schemas public,api
  pgedge starfleet managed database postgrest update <database_id> \
    --cors=false`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return applyPostgRESTService(
				rt, cmd, args[0], opts, intentUpdate)
		},
	}
	bindPostgRESTFlags(cmd, opts)
	addWaitFlags(cmd)
	cli.MarkMutating(cmd)

	return cmd
}

// bindPostgRESTFlags registers the PostgREST service flags, shared by
// deploy and update.
func bindPostgRESTFlags(
	cmd *cobra.Command, opts *postgrestServiceOpts,
) {
	f := cmd.Flags()
	f.StringSliceVar(&opts.servedSchemas, "served-schemas", nil,
		fmt.Sprintf("Schemas to expose as REST, comma-separated "+
			"(%d-%d; the first is served when a request names none; "+
			"defaults to public)", postgrestMinSchemas,
			postgrestMaxSchemas))
	f.BoolVar(&opts.cors, "cors", false,
		"Let browser-hosted clients on other origins call the API; "+
			"--cors=false turns it off")
	f.StringSliceVar(&opts.corsAllowedOrigins, "cors-allowed-origins",
		nil, fmt.Sprintf("Exact origins allowed while CORS is on, "+
			"as scheme://host[:port] with no default port, "+
			"comma-separated (at most %d)",
			postgrestMaxOrigins))
}

// --- shared implementation ---

func applyPostgRESTService(
	rt *module.Runtime, cmd *cobra.Command, dbID string,
	opts *postgrestServiceOpts, intent serviceIntent,
) error {
	// Before the client, deliberately: clientFromCmd resolves
	// credentials, so a malformed ID checked after it reports exit 5
	// "no credentials found" for a mistake the caller can see.
	id, err := parseUUIDArg(dbID, "database ID")
	if err != nil {
		return err
	}
	if err := validatePostgRESTFlags(cmd, opts); err != nil {
		return err
	}

	client, err := clientFromCmd(rt, cmd)
	if err != nil {
		return err
	}

	db, err := fetchDatabaseWith(rt, client, id)
	if err != nil {
		return err
	}

	if err := guardServiceIntent(rt, db, api.Postgrest, intent,
		cmd.Parent().CommandPath()); err != nil {
		return err
	}

	// Start from the deployed configuration so an update touches only
	// the flags the caller passed.
	cfg := existingPostgRESTConfig(db)
	applyPostgRESTFlags(cmd, opts, &cfg)

	newSvc := api.ServiceConfig{
		ServiceType:     api.Postgrest,
		PostgrestConfig: &cfg,
	}

	if err := applyServices(rt, client, db,
		buildServiceList(db, newSvc), "PostgREST service applied",
		dbID); err != nil {
		return err
	}
	if !waitFlag && !followFlag {
		return nil
	}
	return postgrestRefusal(rt, client, id)
}

// postgrestRefusal reads the service once the wait ends. A config the
// database refuses still settles the task and the database, while the
// service keeps serving its previous config, so --wait alone would
// report success.
func postgrestRefusal(
	rt *module.Runtime, client *api.ClientWithResponses, id uuid.UUID,
) error {
	db, err := fetchDatabaseWith(rt, client, id)
	if err != nil {
		return err
	}
	svc := findService(db, api.Postgrest)
	if svc == nil || svc.State == nil || *svc.State != "refused" {
		return nil
	}
	reason := ""
	if svc.StateMessage != nil {
		reason = ": " + *svc.StateMessage
	}
	return newExitError("the database refused this PostgREST "+
		"configuration and is still serving the previous one"+reason,
		ExitGeneral)
}

// existingPostgRESTConfig returns a copy of the PostgREST
// configuration already deployed on the database, or a zero config
// when no PostgREST service is present.
func existingPostgRESTConfig(
	db *api.ManagedDatabase,
) api.PostgRESTServiceConfig {
	svc := findService(db, api.Postgrest)
	if svc == nil || svc.PostgrestConfig == nil {
		return api.PostgRESTServiceConfig{}
	}
	return *svc.PostgrestConfig
}

// validatePostgRESTFlags refuses every PostgREST flag value a caller
// can get wrong on their own, with ExitUsage. Call it before
// clientFromCmd, which resolves credentials; otherwise a bad schema
// name with none configured answers exit 5 "no credentials found".
func validatePostgRESTFlags(
	cmd *cobra.Command, opts *postgrestServiceOpts,
) error {
	f := cmd.Flags()

	if f.Changed("served-schemas") {
		n := len(opts.servedSchemas)
		if n < postgrestMinSchemas || n > postgrestMaxSchemas {
			return newExitError(fmt.Sprintf(
				"--served-schemas takes %d to %d schemas, got %d",
				postgrestMinSchemas, postgrestMaxSchemas, n), ExitUsage)
		}
		for _, s := range opts.servedSchemas {
			if !postgrestSchemaName.MatchString(s) {
				return newExitError(fmt.Sprintf(
					"--served-schemas: %q is not a schema name the API "+
						"accepts (lowercase letters, digits and "+
						"underscores, not starting with a digit, at "+
						"most 63 characters)", s), ExitUsage)
			}
		}
	}
	if f.Changed("cors-allowed-origins") {
		if n := len(opts.corsAllowedOrigins); n > postgrestMaxOrigins {
			return newExitError(fmt.Sprintf(
				"--cors-allowed-origins takes at most %d origins, got %d",
				postgrestMaxOrigins, n), ExitUsage)
		}
		for _, o := range opts.corsAllowedOrigins {
			if utf8.RuneCountInString(o) > postgrestMaxOriginLen {
				return newExitError(fmt.Sprintf(
					"--cors-allowed-origins: an origin is at most %d "+
						"characters, got %d", postgrestMaxOriginLen,
					utf8.RuneCountInString(o)), ExitUsage)
			}
		}
	}
	return nil
}

// applyPostgRESTFlags overlays the flags the caller actually set onto
// cfg. Their values are validated by validatePostgRESTFlags, before
// the client is built.
func applyPostgRESTFlags(
	cmd *cobra.Command, opts *postgrestServiceOpts,
	cfg *api.PostgRESTServiceConfig,
) {
	f := cmd.Flags()

	if f.Changed("served-schemas") {
		schemas := append([]string(nil), opts.servedSchemas...)
		cfg.ServedSchemas = &schemas
	}
	if !f.Changed("cors") && !f.Changed("cors-allowed-origins") {
		return
	}
	// A copy, so the overlay never writes through to the deployed
	// service's config that buildServiceList still holds.
	cors := api.PostgRESTCorsConfig{}
	if cfg.Cors != nil {
		cors = *cfg.Cors
	}
	if f.Changed("cors") {
		cors.Enabled = opts.cors
	}
	if f.Changed("cors-allowed-origins") {
		// Non-nil, so an empty flag sends [] and clears the list; a nil
		// slice would marshal as null, which the spec does not allow.
		origins := append([]string{}, opts.corsAllowedOrigins...)
		cors.AllowedOrigins = &origins
	}
	cfg.Cors = &cors
}
