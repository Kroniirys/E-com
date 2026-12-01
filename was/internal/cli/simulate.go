package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"ecommerce.local/base/internal/database"
	"ecommerce.local/base/internal/simulator"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

func simulatorCommand(get func(string) string) *cobra.Command {
	root := &cobra.Command{Use: "simulate", Short: "Exercise real workflows on isolated test-owned data"}
	value := func(cmd *cobra.Command, flag, env, fallback string) string {
		if cmd.Flags().Changed(flag) {
			v, _ := cmd.Flags().GetString(flag)
			return v
		}
		if v := get(env); v != "" {
			return v
		}
		return fallback
	}
	prepare := &cobra.Command{Use: "prepare", Short: "Create a private test fixture without overwriting existing data", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if get("APP_ENV") != "test" {
			return errors.New("simulate requires APP_ENV=test or --env test")
		}
		name, _ := cmd.Flags().GetString("database")
		dsn := get("TEST_DATABASE_URL")
		if e := simulator.Guard(get("APP_ENV"), dsn, name); e != nil {
			return e
		}
		base := value(cmd, "base-url", "SIMULATOR_BASE_URL", "http://127.0.0.1:8080")
		origin := value(cmd, "origin", "SIMULATOR_ORIGIN", "http://localhost:8081")
		if e := simulator.Target(base); e != nil {
			return e
		}
		if e := simulator.Origin(origin); e != nil {
			return e
		}
		count, e := strconv.Atoi(value(cmd, "users", "SIMULATOR_USERS", "2"))
		if e != nil || count < 1 || count > 4 {
			return errors.New("users must be 1..4")
		}
		path := value(cmd, "fixture", "SIMULATOR_FIXTURE", filepath.Join(os.TempDir(), "ecom-simulator.fixture.json"))
		file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return errors.New("cannot reserve private fixture file; use a new writable path")
		}
		complete := false
		defer func() {
			file.Close()
			if !complete {
				os.Remove(path)
			}
		}()
		parent, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		ctx, cancel := context.WithTimeout(parent, time.Minute)
		defer cancel()
		db, e := database.Open(ctx, dsn)
		if e != nil {
			return errors.New("simulator test database connection failed")
		}
		pool, _ := db.DB()
		defer pool.Close()
		fixture, e := simulator.Prepare(ctx, db, name, base, origin, count)
		if e != nil {
			return errors.New("simulator fixture preparation failed; inspect test schema/store readiness")
		}
		if e = json.NewEncoder(file).Encode(fixture); e != nil {
			return errors.New("cannot write fixture; test-owned records remain for inspection")
		}
		if e = file.Sync(); e != nil {
			return errors.New("cannot persist private fixture")
		}
		complete = true
		fmt.Fprintf(cmd.OutOrStdout(), "Prepared simulator fixture: %s (%d buyers); credentials are private, existing data retained\n", path, count)
		return nil
	}}
	for _, flag := range []string{"fixture", "base-url", "origin", "users"} {
		prepare.Flags().String(flag, "", "simulator "+flag)
	}
	prepare.Flags().String("database", "", "exact loopback *_test database name")
	run := &cobra.Command{Use: "run", Short: "Run smoke checks or continuous traffic until duration/Ctrl+C", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if get("APP_ENV") != "test" {
			return errors.New("simulate requires APP_ENV=test or --env test")
		}
		path := value(cmd, "fixture", "SIMULATOR_FIXTURE", filepath.Join(os.TempDir(), "ecom-simulator.fixture.json"))
		f, e := simulator.ReadFixture(path)
		if e != nil {
			return e
		}
		lock, e := os.OpenFile(path+".lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return errors.New("fixture is already in use; verify the old process before removing a stale .lock file")
		}
		fmt.Fprintf(lock, "%d\n", os.Getpid())
		lock.Close()
		defer os.Remove(path + ".lock")
		duration, e := time.ParseDuration(value(cmd, "duration", "SIMULATOR_DURATION", "10m"))
		if e != nil {
			return errors.New("invalid simulator duration")
		}
		pace, e := time.ParseDuration(value(cmd, "pace", "SIMULATOR_PACE", "500ms"))
		if e != nil {
			return errors.New("invalid simulator pace")
		}
		cap, e := strconv.Atoi(value(cmd, "max-orders", "SIMULATOR_MAX_ORDERS", "200"))
		if e != nil {
			return errors.New("invalid simulator max-orders")
		}
		options := simulator.Options{Mode: value(cmd, "mode", "SIMULATOR_MODE", "smoke"), Scenario: value(cmd, "scenario", "SIMULATOR_SCENARIO", "mixed"), Duration: duration, Pace: pace, MaxOrders: cap}
		runner, e := simulator.New(f, options)
		if e != nil {
			return e
		}
		report := value(cmd, "report", "SIMULATOR_REPORT", filepath.Join(os.TempDir(), "ecom-simulator-"+uuid.NewString()+".report.json"))
		reserved, e := os.OpenFile(report, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return errors.New("report path must be new and writable")
		}
		reserved.Close()
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		fmt.Fprintf(cmd.OutOrStdout(), "Simulator %s/%s; report: %s; no credentials are logged\n", options.Mode, options.Scenario, report)
		_, e = runner.Run(ctx, func(s simulator.Summary) error {
			if e := simulator.SaveReport(report, s); e != nil {
				return e
			}
			fmt.Fprintf(cmd.OutOrStdout(), "requests=%d orders_reserved=%d unexpected=%d state=%s\n", s.Requests, s.Orders, s.Unexpected, s.StopReason)
			return nil
		})
		return e
	}}
	for _, flag := range []string{"fixture", "mode", "scenario", "duration", "pace", "max-orders", "report"} {
		run.Flags().String(flag, "", "simulator "+flag)
	}
	root.AddCommand(prepare, run)
	return root
}
