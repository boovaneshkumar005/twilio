package main

import (
	"log"
	"net/http"
	"twilio-project/config"
	"twilio-project/internal/api"
	"twilio-project/internal/otp"
	"twilio-project/internal/promotion"
	scheduler "twilio-project/internal/schedular"
	"twilio-project/internal/twilio"

	"github.com/gorilla/mux"
)

func main() {
	cfg := config.LoadConfig() // load env variables

	client := twilio.NewTwilioClient(
		cfg.TwilioAccountSID,
		cfg.TwilioAuthToken,
		cfg.TwilioSMSFrom,
		cfg.TwilioWhatsAppFrom,
	)

	// OTP Service & API
	otpService := otp.NewOTPService(client)
	otpHandler := api.NewOTPHandler(otpService)

	// Promotion Service
	promoService := promotion.NewPromotionService(client)

	// Example customers (in production, fetch from DB)
	customers := []string{"+911234567890", "+919876543210"}
	scheduler.StartPromotionScheduler(promoService, customers, "DISCOUNT50", cfg.PromotionSchedule)

	// Setup REST API
	r := mux.NewRouter()
	r.HandleFunc("/api/send-otp", otpHandler.SendOTPHandler).Methods("POST")
	r.HandleFunc("/api/verify-otp", otpHandler.VerifyOTPHandler).Methods("POST")

	log.Println("Server started on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
