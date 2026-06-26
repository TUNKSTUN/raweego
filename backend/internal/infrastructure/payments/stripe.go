package payments

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/checkout/session"
	"github.com/stripe/stripe-go/v78/webhook"
)

type StripeService struct {
	db            *sql.DB
	webhookSecret string
	successURL    string
	cancelURL     string
}

func NewStripeService(db *sql.DB) *StripeService {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	return &StripeService{
		db:            db,
		webhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		successURL:    os.Getenv("STRIPE_SUCCESS_URL"), // e.g. https://raweego.com/billing?success=true
		cancelURL:     os.Getenv("STRIPE_CANCEL_URL"),
	}
}

func (s *StripeService) CreateCheckoutSession(ctx context.Context, userID uuid.UUID, priceID string) (string, error) {
	if stripe.Key == "" {
		return "", fmt.Errorf("STRIPE_SECRET_KEY is not set")
	}

	// Check if user has an existing stripe customer ID
	var customerID sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT stripe_customer_id FROM user_subscriptions WHERE user_id = $1", userID).Scan(&customerID)

	params := &stripe.CheckoutSessionParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		SuccessURL:        stripe.String(s.successURL),
		CancelURL:         stripe.String(s.cancelURL),
		ClientReferenceID: stripe.String(userID.String()),
	}

	if err == nil && customerID.Valid {
		params.Customer = stripe.String(customerID.String)
	} else {
		// Fetch user email to pre-fill
		var email string
		if err := s.db.QueryRowContext(ctx, "SELECT email FROM users WHERE id = $1", userID).Scan(&email); err == nil {
			params.CustomerEmail = stripe.String(email)
		}
	}

	sess, err := session.New(params)
	if err != nil {
		return "", err
	}

	return sess.URL, nil
}

func (s *StripeService) HandleWebhook(payload []byte, signature string) error {
	if s.webhookSecret == "" {
		return fmt.Errorf("STRIPE_WEBHOOK_SECRET is not set")
	}

	event, err := webhook.ConstructEvent(payload, signature, s.webhookSecret)
	if err != nil {
		return err
	}

	switch event.Type {
	case "checkout.session.completed":
		var session stripe.CheckoutSession
		err := json.Unmarshal(event.Data.Raw, &session)
		if err != nil {
			return err
		}
		return s.handleCheckoutSessionCompleted(session)

	case "invoice.paid":
		var invoice stripe.Invoice
		err := json.Unmarshal(event.Data.Raw, &invoice)
		if err != nil {
			return err
		}
		return s.handleInvoicePaid(invoice)

	case "customer.subscription.deleted":
		var subscription stripe.Subscription
		err := json.Unmarshal(event.Data.Raw, &subscription)
		if err != nil {
			return err
		}
		return s.handleSubscriptionCanceled(subscription)
	}

	return nil
}

func (s *StripeService) handleCheckoutSessionCompleted(sess stripe.CheckoutSession) error {
	if sess.ClientReferenceID == "" {
		return fmt.Errorf("missing client reference id")
	}

	userID, err := uuid.Parse(sess.ClientReferenceID)
	if err != nil {
		return err
	}

	customerID := sess.Customer.ID
	subscriptionID := sess.Subscription.ID

	// Upsert the user_subscriptions
	query := `
			INSERT INTO user_subscriptions (user_id, stripe_customer_id, stripe_subscription_id, status)
			VALUES ($1, $2, $3, 'active')
			ON CONFLICT (user_id) DO UPDATE 
			SET stripe_customer_id = EXCLUDED.stripe_customer_id,
			    stripe_subscription_id = EXCLUDED.stripe_subscription_id,
			    status = 'active',
			    updated_at = NOW()
		`
	_, err = s.db.Exec(query, userID, customerID, subscriptionID)
	return err
}

func (s *StripeService) handleInvoicePaid(invoice stripe.Invoice) error {
	if invoice.Subscription == nil {
		return nil // We only care about subscription renewals
	}

	customerID := invoice.Customer.ID
	amount := invoice.AmountPaid

	var userID uuid.UUID
	err := s.db.QueryRow("SELECT user_id FROM user_subscriptions WHERE stripe_customer_id = $1", customerID).Scan(&userID)
	if err != nil {
		log.Printf("Stripe Webhook: Could not find user for customer %s", customerID)
		return nil
	}

	// 1. Log Transaction
	txQuery := `INSERT INTO transactions (user_id, stripe_invoice_id, amount_cents, currency, status) VALUES ($1, $2, $3, $4, 'succeeded')`
	_, err = s.db.Exec(txQuery, userID, invoice.ID, amount, invoice.Currency)
	if err != nil {
		log.Printf("Failed to log transaction: %v", err)
	}

	// 2. Add tokens to wallet (Assuming Pro Plan gives 50000 standard, 10000 premium)
	// In a real app we fetch this from subscription_plans based on the invoice lines.
	walletQuery := `
			UPDATE user_wallets 
			SET standard_credits = standard_credits + 50000,
			    premium_credits = premium_credits + 10000,
			    updated_at = NOW()
			WHERE user_id = $1
		`
	_, err = s.db.Exec(walletQuery, userID)
	return err
}

func (s *StripeService) handleSubscriptionCanceled(sub stripe.Subscription) error {
	query := `UPDATE user_subscriptions SET status = 'canceled', updated_at = NOW() WHERE stripe_subscription_id = $1`
	_, err := s.db.Exec(query, sub.ID)
	return err
}
