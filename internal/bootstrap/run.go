package bootstrap

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Run adalah entry point aplikasi: membangun App, menjalankan HTTP server, dan
// menangani graceful shutdown saat menerima SIGINT/SIGTERM (aman untuk rolling
// deploy Docker/Nginx). Dipanggil dari cmd/api/main.go.
func Run() {
	app, err := New()
	if err != nil {
		slog.Error("gagal inisialisasi aplikasi", "error", err)
		os.Exit(1)
	}
	defer app.Close()

	go func() {
		addr := ":" + app.Cfg.App.Port
		slog.Info("server berjalan", "port", app.Cfg.App.Port, "env", app.Cfg.App.Env)
		if err := app.Fiber.Listen(addr); err != nil {
			slog.Error("gagal menjalankan server", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("menerima sinyal shutdown, menutup server dengan graceful...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Fiber.ShutdownWithContext(ctx); err != nil {
		slog.Error("shutdown tidak mulus", "error", err)
	}
	slog.Info("server berhenti dengan bersih")
}
