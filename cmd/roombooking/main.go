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
	"syscall"

	"github.com/amanpreet321/room-booking/internal/platform/config"
	"github.com/amanpreet321/room-booking/internal/platform/database"
	"github.com/amanpreet321/room-booking/internal/platform/httpserver"
	"github.com/amanpreet321/room-booking/internal/platform/logging"
)

const usage = `Usage: roombooking <command>

Commands:
  serve   start the API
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
	if len(args) != 1 || args[0] != "serve" {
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
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.Address)
	if err != nil {
		return err
	}
	return httpserver.Run(ctx, log, listener, httpserver.NewHandler(log, db, cfg.RequestTimeout), cfg.ShutdownTimeout)
}
