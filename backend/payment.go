package main

import (
	"context"
	"errors"
)

// ---- Payment: an interface, with a simulated implementation for the demo ----

// paymentProvider is everything checkout needs from a payment service.
// Checkout depends only on this interface, so replacing the simulated provider
// with a real one changes the line in main.go that creates it, not checkout.
type paymentProvider interface {
	Charge(ctx context.Context, p payment) error
}

type payment struct {
	// A real provider is sent the order id as its own idempotency key, so a
	// retried charge for the same order is never taken twice.
	OrderID     int64
	AmountCents int
	Method      string // one of paymentMethods
}

// errPaymentDeclined is the provider saying no: no money was taken.
var errPaymentDeclined = errors.New("payment declined")

// paymentMethods are the methods the payment page offers. Both are test cards:
// this shop takes no real payments, and never asks for card details.
var paymentMethods = map[string]bool{
	"test_card":     true, // always approved
	"test_declined": true, // always declined, to show what a failed payment does
}

// simulatedPayments is the demo's provider. An empty struct holds no data;
// it exists only to carry the Charge method.
type simulatedPayments struct{}

func (simulatedPayments) Charge(ctx context.Context, p payment) error {
	if p.Method == "test_declined" {
		return errPaymentDeclined
	}
	return nil
}
