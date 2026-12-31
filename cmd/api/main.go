package main

import (
	"cmp"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mcp-server-one/internal/api/assistant"
	"mcp-server-one/internal/api/httpapi"
	"mcp-server-one/internal/api/mcpclient"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Variables that are already set take priority over the file.
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Leave out the cause, as it can quote the file and so the key.
		return errors.New("could not read .env: each line should be NAME=value")
	}

	// Only listen on this machine: usernames are not verified yet.
	addr := cmp.Or(os.Getenv("API_ADDR"), "127.0.0.1:8080")
	serverPath := cmp.Or(os.Getenv("MCP_SERVER_PATH"), "./bin/mcp-service")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mcp, err := mcpclient.Connect(ctx, serverPath)
	if err != nil {
		return err
	}
	defer mcp.Close()

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.New(mcp, assistant.New(mcp)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	failed := make(chan error, 2)
	go func() { failed <- srv.ListenAndServe() }()
	go func() {
		err := mcp.Wait()
		failed <- errors.Join(errors.New("the MCP server stopped"), err)
	}()
	log.Printf("API listening on http://%s", addr)

	select {
	case <-ctx.Done():
	case err := <-failed:
		if ctx.Err() == nil { // Ctrl+C also stops the MCP server
			return err
		}
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
