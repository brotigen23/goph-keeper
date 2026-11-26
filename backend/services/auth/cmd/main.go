package main

import (
	"log/slog"
	"os"

	"github.com/brotigen23/goph-keeper/auth/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		slog.Error("auth service failed", "error", err)
		os.Exit(1)
	}
}
