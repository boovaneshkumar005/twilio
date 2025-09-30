package promotion

import (
	"fmt"
	"twilio-project/internal/twilio"
)

type PromotionService struct {
	twilioClient *twilio.TwilioClient
}

func NewPromotionService(client *twilio.TwilioClient) *PromotionService {
	return &PromotionService{twilioClient: client}
}

func (p *PromotionService) SendPromotion(to, discountCode string) error {
	message := fmt.Sprintf("Hello! Enjoy a special discount: %s. Visit our store now!", discountCode)
	return p.twilioClient.SendWhatsApp(to, message)
}
