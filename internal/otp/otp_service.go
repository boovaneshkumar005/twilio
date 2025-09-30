package otp

import (
	"fmt"
	"math/rand"
	"time"
	"twilio-project/internal/twilio"
)

type OTPService struct {
	twilioClient *twilio.TwilioClient
	otpStore     map[string]string // simple in-memory store for demo
}

func NewOTPService(client *twilio.TwilioClient) *OTPService {
	return &OTPService{
		twilioClient: client,
		otpStore:     make(map[string]string),
	}
}

func (s *OTPService) GenerateOTP(phone string) string {
	rand.Seed(time.Now().UnixNano())
	otp := fmt.Sprintf("%06d", rand.Intn(1000000))
	s.otpStore[phone] = otp
	return otp
}

func (s *OTPService) SendOTP(phone string) error {
	otp := s.GenerateOTP(phone)
	return s.twilioClient.SendSMS(phone, fmt.Sprintf("Your OTP is: %s", otp))
}

func (s *OTPService) VerifyOTP(phone, otp string) bool {
	if val, ok := s.otpStore[phone]; ok && val == otp {
		delete(s.otpStore, phone)
		return true
	}
	return false
}
