package api

import (
	"encoding/json"
	"net/http"
	"twilio-project/internal/otp"
)

type OTPHandler struct {
	service *otp.OTPService
}

func NewOTPHandler(service *otp.OTPService) *OTPHandler {
	return &OTPHandler{service: service}
}

type OTPRequest struct {
	Phone string `json:"phone"`
}

type OTPVerifyRequest struct {
	Phone string `json:"phone"`
	OTP   string `json:"otp"`
}

func (h *OTPHandler) SendOTPHandler(w http.ResponseWriter, r *http.Request) {
	var req OTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := h.service.SendOTP(req.Phone); err != nil {
		http.Error(w, "Failed to send OTP", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OTP sent successfully"))
}

func (h *OTPHandler) VerifyOTPHandler(w http.ResponseWriter, r *http.Request) {
	var req OTPVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if h.service.VerifyOTP(req.Phone, req.OTP) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OTP verified successfully"))
	} else {
		http.Error(w, "Invalid OTP", http.StatusUnauthorized)
	}
}
