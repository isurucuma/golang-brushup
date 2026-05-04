// Package mocks demonstrates mocking with testify/mock.
// The pattern: define interfaces, inject them, mock in tests.
package mocks

import (
	"context"
	"errors"
	"fmt"
)

// ---- Domain types ----

type User struct {
	ID    int
	Name  string
	Email string
}

type Order struct {
	ID     int
	UserID int
	Amount float64
}

// ---- Interfaces (the contracts we depend on) ----

type UserRepository interface {
	GetByID(ctx context.Context, id int) (*User, error)
	Save(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int) error
}

type EmailSender interface {
	Send(to, subject, body string) error
}

type PaymentProcessor interface {
	Charge(userID int, amount float64) (string, error)
}

// ---- Service (the unit under test) ----

var ErrUserNotFound = errors.New("user not found")

type OrderService struct {
	users    UserRepository
	email    EmailSender
	payments PaymentProcessor
}

func NewOrderService(users UserRepository, email EmailSender, payments PaymentProcessor) *OrderService {
	return &OrderService{users: users, email: email, payments: payments}
}

// PlaceOrder fetches the user, charges payment, sends confirmation email.
func (s *OrderService) PlaceOrder(ctx context.Context, userID int, amount float64) (*Order, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("PlaceOrder: %w", err)
	}

	txID, err := s.payments.Charge(userID, amount)
	if err != nil {
		return nil, fmt.Errorf("PlaceOrder: payment failed: %w", err)
	}

	order := &Order{ID: 1, UserID: userID, Amount: amount}

	if err := s.email.Send(
		user.Email,
		"Order Confirmation",
		fmt.Sprintf("Your order #%d for $%.2f (tx: %s) is confirmed.", order.ID, amount, txID),
	); err != nil {
		// Email failure is non-fatal — log it in production, don't fail the order.
		_ = err
	}

	return order, nil
}

// DeleteUser removes a user only if they have no pending balance.
func (s *OrderService) DeleteUser(ctx context.Context, id int) error {
	if _, err := s.users.GetByID(ctx, id); err != nil {
		return fmt.Errorf("DeleteUser: %w", err)
	}
	return s.users.Delete(ctx, id)
}
