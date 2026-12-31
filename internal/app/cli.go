package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/moepig/dd-conf-gen/internal/logging"
	"github.com/moepig/dd-conf-gen/internal/output"
	"github.com/moepig/dd-conf-gen/internal/providers"
	"github.com/moepig/dd-conf-gen/internal/providers/aurora"
	"github.com/moepig/dd-conf-gen/internal/providers/elasticache"
)

// Runs the CLI with the supplied version, command-line args, and output streams.
//
// Returns the CLI exit code and releases signal handlers before returning.
func Run(version string, args []string, stdout, stderr io.Writer) int {
	registry := providers.NewRegistry(map[string]providers.Factory{
		"aurora_mysql":      func() providers.Provider { return aurora.NewProvider() },
		"elasticache_redis": func() providers.Provider { return elasticache.NewProvider() },
	})
	app := &application{registry: registry, writer: output.FileWriter{}, version: version}
	return app.runWithSignals(args, stdout, stderr)
}

// Runs the CLI with cancellation on interrupt or termination.
//
// Accepts command-line args and stdout/stderr destinations and returns the CLI exit code. Signal handlers are released on return.
func (app *application) runWithSignals(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return app.runCLI(ctx, args, stdout, stderr)
}

// Parses CLI options and runs configuration generation.
//
// Uses ctx for cancellation, args for options, stdout for version output, and stderr for usage and diagnostics. Returns 0 on success or help, 2 on option parsing errors, and 1 on invalid execution settings or generation failure.
func (app *application) runCLI(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("dd-conf-gen", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "Path to generation configuration file")
	var logLevel slog.Level
	flags.TextVar(&logLevel, "log-level", slog.LevelInfo, "Log level (debug, info, warn, error; case-insensitive, optional numeric offset)")
	showVersion := flags.Bool("version", false, "Print version and exit")
	timeout := flags.Duration("timeout", 5*time.Minute, "Execution timeout (positive duration, e.g. 30s or 5m)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, "Error: positional arguments are not supported")
		flags.Usage()
		return 2
	}
	if *showVersion {
		if _, err := fmt.Fprintln(stdout, app.version); err != nil {
			return 1
		}
		return 0
	}
	if *timeout <= 0 {
		_, _ = fmt.Fprintln(stderr, "Error: -timeout must be positive")
		return 1
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: logLevel}))
	ctx = logging.WithLogger(ctx, logger)
	if *configPath == "" {
		_, _ = fmt.Fprintln(stderr, "Error: -config option is required")
		flags.Usage()
		return 1
	}
	if err := app.run(ctx, *configPath); err != nil {
		logger.Error("Application failed", "error", err)
		return 1
	}
	return 0
}
