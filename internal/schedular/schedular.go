package scheduler

import (
	"log"
	"twilio-project/internal/promotion"

	"github.com/robfig/cron/v3"
)

func StartPromotionScheduler(promoService *promotion.PromotionService, customers []string, discountCode string, schedule string) {
	c := cron.New()

	// Schedule format example: "0 9 * * *" => Every day at 9 AM
	_, err := c.AddFunc(schedule, func() {
		log.Println("Running promotion scheduler...")
		for _, customer := range customers {
			err := promoService.SendPromotion(customer, discountCode)
			if err != nil {
				log.Printf("Failed to send promotion to %s: %v\n", customer, err)
			} else {
				log.Printf("Promotion sent to %s successfully\n", customer)
			}
		}
	})

	if err != nil {
		log.Fatalf("Failed to schedule promotion: %v", err)
	}

	c.Start()
	log.Println("Promotion scheduler started")
}
