package promotion

import (
	"fmt"
)

// Promotion represents a promotional message template
type Promotion struct {
	DiscountCode string
	Message      string
}

// NewPromotion creates a new promotion message for a customer
func NewPromotion(discountCode string) *Promotion {
	message := fmt.Sprintf(
		"Hello! 🎉 Enjoy a special discount using code *%s*. Visit our store now and grab your offer!",
		discountCode,
	)
	return &Promotion{
		DiscountCode: discountCode,
		Message:      message,
	}
}

// GetMessage returns the promotion message content
func (p *Promotion) GetMessage() string {
	return p.Message
}
