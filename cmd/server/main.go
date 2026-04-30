package main

import (
	"log/slog"
	"net/http"
	"os"
	"payment-lab/internal/config"
	"payment-lab/internal/httpapi"
	"payment-lab/internal/store"
	"payment-lab/internal/stripeprovider"
	"payment-lab/internal/vnpayprovider"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		slog.Error("db connect", "err", err)
		os.Exit(1)
	}

	st := store.New(db)
	stripeP := stripeprovider.New(cfg.StripeSecretKey, cfg.StripeWebhookSecret)
	vnpayP := vnpayprovider.New(cfg.VNPayTmnCode, cfg.VNPayHashSecret, cfg.VNPayPaymentURL, cfg.VNPayReturnURL)

	h := httpapi.New(st, stripeP, vnpayP)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	slog.Info("server starting", "addr", cfg.ServerAddr)
	if err := http.ListenAndServe(cfg.ServerAddr, mux); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
