// Package cli provides the shared Cobra command tree for the WAS executables.
package cli

import (
	"errors"
	"fmt"
	"os"

	"ecommerce.local/base/internal/config"
	"github.com/spf13/cobra"
)

const Version = "phase06"

type exitError struct{}

func (exitError) Error() string { return "command failed" }
func status(code int) error {
	if code != 0 {
		return exitError{}
	}
	return nil
}
func Main(compatibilityCommand string) {
	args := os.Args[1:]
	if compatibilityCommand != "" {
		args = append([]string{compatibilityCommand}, args...)
	}
	os.Exit(Execute(args))
}
func Execute(args []string) int {
	root := NewRoot()
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		var alreadyReported exitError
		if !errors.As(err, &alreadyReported) {
			fmt.Fprintln(os.Stderr, err)
		}
		return 1
	}
	return 0
}
func NewRoot() *cobra.Command {
	var path string
	var source *config.Source
	get := func(key string) string { return source.Get(key) }
	root := &cobra.Command{Use: "ecom", Short: "E-commerce WAS services and tools", Version: Version, SilenceUsage: true, SilenceErrors: true}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().StringVar(&path, "config", "", "TOML configuration file (or ECOM_CONFIG)")
	flags := root.PersistentFlags()
	flags.String("env", "", "application environment")
	flags.String("http-addr", "", "API host:port")
	flags.String("worker-http-addr", "", "worker health/metrics host:port")
	flags.String("request-timeout", "", "HTTP request timeout")
	flags.String("shutdown-timeout", "", "graceful shutdown timeout")
	flags.String("db-timeout", "", "database timeout")
	flags.Bool("pprof-enabled", false, "enable the separate local pprof listener")
	flags.Bool("cache-enabled", true, "enable catalog cache")
	flags.Bool("mock-payments-enabled", false, "enable local mock payments")
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		var err error
		source, err = config.NewSource(path)
		if err != nil {
			return err
		}
		for key, flag := range map[string]string{"profiling.enabled": "pprof-enabled", "app.environment": "env", "http.address": "http-addr", "worker.http_address": "worker-http-addr", "http.request_timeout": "request-timeout", "http.shutdown_timeout": "shutdown-timeout", "database.timeout": "db-timeout", "cache.enabled": "cache-enabled", "payments.mock_enabled": "mock-payments-enabled"} {
			if err := source.BindFlag(key, flags.Lookup(flag)); err != nil {
				return err
			}
		}
		return source.Validate()
	}
	root.AddCommand(&cobra.Command{Use: "api", Short: "Run the HTTP API", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return status(runAPI(get)) }})
	root.AddCommand(&cobra.Command{Use: "worker", Short: "Run event relay and consumers", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return status(runWorker(get)) }})
	root.AddCommand(&cobra.Command{Use: "seed", Short: "Seed store and optional demo data without overwriting", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return status(runSeed(get)) }})
	root.AddCommand(&cobra.Command{Use: "healthcheck", Short: "Probe the configured readiness URL", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return status(runHealthcheck(get)) }})
	migrate := &cobra.Command{Use: "migrate", Short: "Manage database migrations", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return status(runMigrate(get, "up")) }}
	for _, action := range []string{"up", "version", "down-one"} {
		migrate.AddCommand(&cobra.Command{Use: action, Short: "Migration " + action, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return status(runMigrate(get, action)) }})
	}
	root.AddCommand(migrate)
	events := &cobra.Command{Use: "events", Short: "Inspect or replay a single dead-letter event"}
	for _, action := range []string{"inspect", "replay"} {
		events.AddCommand(&cobra.Command{Use: action + " notifications|catalog", Short: action + " one DLQ event", Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 || (args[0] != "notifications" && args[0] != "catalog") {
				return errors.New("choose notifications or catalog")
			}
			return nil
		}, RunE: func(cmd *cobra.Command, args []string) error {
			if err := runEvents(get, append([]string{action}, args...)); err != nil {
				return errors.New("event operation failed; queue data was retained")
			}
			return nil
		}})
	}
	events.AddCommand(&cobra.Command{Use: "cleanup-test", Hidden: true, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if err := runEvents(get, []string{"cleanup-test"}); err != nil {
			return errors.New("test broker cleanup failed; verify test environment and namespace")
		}
		return nil
	}})
	root.AddCommand(events)
	var options importOptions
	importer := &cobra.Command{Use: "importcatalog", Short: "Preview or create catalog data in an explicit test database", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return status(runImport(get, options)) }}
	importer.Flags().StringVar(&options.file, "file", "../data/catalog/normalized/products.json", "catalog manifest")
	importer.Flags().StringVar(&options.name, "database", "", "exact *_test database name")
	importer.Flags().StringVar(&options.email, "admin-email", "", "existing active admin email")
	importer.Flags().StringVar(&options.base, "image-base-url", "http://127.0.0.1:5173/catalog-demo", "public media base URL")
	importer.Flags().BoolVar(&options.apply, "apply", false, "apply create-only import; default is read-only")
	importer.Flags().BoolVar(&options.offline, "validate-only", false, "validate manifest/media without a database")
	importer.MarkFlagsMutuallyExclusive("apply", "validate-only")
	root.AddCommand(importer)
	root.AddCommand(simulatorCommand(get))
	configuration := &cobra.Command{Use: "config", Short: "Validate effective configuration without printing secrets"}
	var profile string
	check := &cobra.Command{Use: "check", Short: "Validate configuration without connecting to dependencies", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(get)
		if err != nil {
			return err
		}
		switch profile {
		case "api":
			_, err = config.LoadSecurity(get, cfg.Environment)
		case "worker":
			_, err = config.LoadWorker(get, cfg.Environment)
			if err == nil && get("REDIS_URL") == "" {
				err = errors.New("REDIS_URL is required for worker")
			}
		default:
			return errors.New("profile must be api or worker")
		}
		if err != nil {
			return err
		}
		if _, err = config.LoadProfiling(get, profile, cfg.Environment); err != nil {
			return err
		}
		if _, err = config.LoadMonitoring(get); err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Configuration valid (profile=%s); secrets are not displayed\n", profile)
		return err
	}}
	check.Flags().StringVar(&profile, "profile", "api", "api or worker")
	configuration.AddCommand(check)
	root.AddCommand(configuration)
	return root
}
