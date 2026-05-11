package config

import "os"

type Config struct {
	DatabaseURL string
	JWTSecret   string
	HTTPAddr    string
	LogLevel    string
	CBREndpoint string
	SMTPHost    string
	SMTPPort    string
	SMTPUser    string
	SMTPPass    string
	MailFrom    string
	PGPKey      string
	HMACSecret  string
}

func Load() Config {
	return Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		HTTPAddr:    os.Getenv("HTTP_ADDR"),
		LogLevel:    envOr("LOG_LEVEL", "info"),
		CBREndpoint: envOr("CBR_ENDPOINT", "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx"),
		SMTPHost:    os.Getenv("SMTP_HOST"),
		SMTPPort:    envOr("SMTP_PORT", "587"),
		SMTPUser:    os.Getenv("SMTP_USER"),
		SMTPPass:    os.Getenv("SMTP_PASS"),
		MailFrom:    os.Getenv("MAIL_FROM"),
		PGPKey:      os.Getenv("PGP_KEY"),
		HMACSecret:  os.Getenv("HMAC_SECRET"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
