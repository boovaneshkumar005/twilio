package config

import (
	"log"
	"os"
)

type Config struct {
	TwilioAccountSID   string
	TwilioAuthToken    string
	TwilioSMSFrom      string
	TwilioWhatsAppFrom string
	DBURL              string
	PromotionSchedule  string
}

func LoadConfig() *Config {
	cfg := &Config{
		TwilioAccountSID:   os.Getenv("TWILIO_ACCOUNT_SID"),
		TwilioAuthToken:    os.Getenv("TWILIO_AUTH_TOKEN"),
		TwilioSMSFrom:      os.Getenv("TWILIO_SMS_FROM"),
		TwilioWhatsAppFrom: os.Getenv("TWILIO_WHATSAPP_FROM"),
		DBURL:              os.Getenv("DATABASE_URL"),
		PromotionSchedule:  os.Getenv("PROMOTION_SCHEDULE"), // e.g., "0 9 * * *"
	}

	if cfg.TwilioAccountSID == "" || cfg.TwilioAuthToken == "" {
		log.Fatal("Twilio credentials are required")
	}
	return cfg
}
