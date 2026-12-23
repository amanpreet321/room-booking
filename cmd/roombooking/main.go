// Command roombooking is the API and the worker of the room booking platform.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"slices"
	"syscall"

	"github.com/amanpreet321/room-booking/internal/platform/config"
	"github.com/amanpreet321/room-booking/internal/platform/database"
	"github.com/amanpreet321/room-booking/internal/platform/httpserver"
	"github.com/amanpreet321/room-booking/internal/platform/logging"
)

const usage = `Usage: roombooking <command>

Commands:
  serve       start the API
  migrate     apply the database migrations
  demo-data   add dummy towers, floors and rooms to an empty database
`

var errUsage = errors.New("unknown command")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout)
	stop()
	if errors.Is(err, errUsage) {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "roombooking:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, out io.Writer) error {
	if len(args) != 1 || !slices.Contains([]string{"serve", "migrate", "demo-data"}, args[0]) {
		return errUsage
	}
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	log := logging.New(out, cfg.LogLevel)
	db, err := database.Open(ctx, cfg.DatabaseURL, cfg.MaxDBConns)
	if err != nil {
		return err
	}
	defer db.Close()
	switch args[0] {
	case "migrate":
		return database.Migrate(ctx, log, db)
	case "demo-data":
		return database.AddDemoData(ctx, log, db)
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.Address)
	if err != nil {
		return err
	}
	return httpserver.Run(ctx, log, listener, httpserver.NewHandler(log, db, cfg.RequestTimeout), cfg.ShutdownTimeout)
}
