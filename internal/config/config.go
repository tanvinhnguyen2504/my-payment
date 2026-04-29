package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL          string
	StripeSecretKey      string
	StripeWebhookSecret  string
	StripePublishableKey string
	VNPayTmnCode         string
	VNPayHashSecret      string
	VNPayPaymentURL      string
	VNPayReturnURL       string
	VNPayIPNURL          string
	ServerAddr           string
}

func Load() (*Config, error) {
	c := &Config{
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		StripeSecretKey:      os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret:  os.Getenv("STRIPE_WEBHOOK_SECRET"),
		StripePublishableKey: os.Getenv("STRIPE_PUBLISHABLE_KEY"),
		VNPayTmnCode:         os.Getenv("VNPAY_TMN_CODE"),
		VNPayHashSecret:      os.Getenv("VNPAY_HASH_SECRET"),
		VNPayPaymentURL:      os.Getenv("VNPAY_PAYMENT_URL"),
		VNPayReturnURL:       os.Getenv("VNPAY_RETURN_URL"),
		VNPayIPNURL:          os.Getenv("VNPAY_IPN_URL"),
		ServerAddr:           os.Getenv("SERVER_ADDR"),
	}

	if c.ServerAddr == "" {
		c.ServerAddr = ":8888"
	}
	if c.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}
