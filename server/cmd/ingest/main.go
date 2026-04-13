package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"sonaka/event-tracker/server/internal/config"
	"sonaka/event-tracker/server/internal/ingest"
	migrpkg "sonaka/event-tracker/server/internal/migrate"
	"sonaka/event-tracker/server/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		return err
	}
	defer db.Close()

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancelPing()
	if err := waitMySQL(pingCtx, db, 2*time.Second); err != nil {
		return err
	}

	if err := migrpkg.UpFromConfig(cfg); err != nil {
		return err
	}

	conn, err := ingest.ListenUDP(cfg.UDPListenAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	srv := &ingest.Server{
		Conn: conn,
		Store:      store.New(db),
		MaxPayload: cfg.MaxPayloadBytes,
		ReadTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	slog.Info("ingest_udp_listening", "addr", cfg.UDPListenAddr, "max_payload_bytes", cfg.MaxPayloadBytes)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run(ctx)
	}()

	select {
	case <-ctx.Done():
		_ = conn.Close()
		<-errCh
		return nil
	case err := <-errCh:
		if err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	return nil
}

func waitMySQL(ctx context.Context, db *sql.DB, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if err := db.PingContext(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}
