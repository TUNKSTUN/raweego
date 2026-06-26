package email

import (
	"log"
	"os"

	"github.com/resend/resend-go/v3"
)

type EmailService interface {
	SendWelcomeEmail(toEmail string) error
}

type ResendService struct {
	client *resend.Client
}

func NewResendService() *ResendService {
	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		log.Println("WARNING: RESEND_API_KEY is not set. Email sending will fail.")
	}
	return &ResendService{
		client: resend.NewClient(apiKey),
	}
}

// SendWelcomeEmail sends a welcome email using the Resend API
func (s *ResendService) SendWelcomeEmail(toEmail string) error {
	params := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{toEmail},
		Subject: "Welcome to RaweeGo!",
		Html:    "<p>Congrats on creating your <strong>RaweeGo account</strong>! We are excited to have you.</p>",
	}

	sent, err := s.client.Emails.Send(params)
	if err != nil {
		log.Printf("Failed to send email to %s: %v", toEmail, err)
		return err
	}

	log.Printf("Welcome email successfully sent to %s. Resend ID: %s", toEmail, sent.Id)
	return nil
}
