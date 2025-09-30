package twilio

import (
	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

type TwilioClient struct {
	client       *twilio.RestClient
	fromPhone    string
	whatsappFrom string
}

func NewTwilioClient(accountSID, authToken, fromPhone, whatsappFrom string) *TwilioClient {
	return &TwilioClient{
		client: twilio.NewRestClientWithParams(twilio.ClientParams{
			Username: accountSID,
			Password: authToken,
		}),
		fromPhone:    fromPhone,
		whatsappFrom: whatsappFrom,
	}
}

func (t *TwilioClient) SendSMS(to, body string) error {
	_, err := t.client.Api.CreateMessage(&openapi.CreateMessageParams{
		To:   &to,
		From: &t.fromPhone,
		Body: &body,
	})
	return err
}

func (t *TwilioClient) SendWhatsApp(to, body string) error {
	toWhatsApp := "whatsapp:" + to
	_, err := t.client.Api.CreateMessage(&openapi.CreateMessageParams{
		To:   &toWhatsApp,
		From: &t.whatsappFrom,
		Body: &body,
	})
	return err
}
