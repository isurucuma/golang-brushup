package mocks

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ---- Mock implementations using testify/mock ----

// MockUserRepository mocks UserRepository.
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int) (*User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*User), args.Error(1)
}

func (m *MockUserRepository) Save(ctx context.Context, user *User) error {
	return m.Called(ctx, user).Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id int) error {
	return m.Called(ctx, id).Error(0)
}

// MockEmailSender mocks EmailSender.
type MockEmailSender struct {
	mock.Mock
}

func (m *MockEmailSender) Send(to, subject, body string) error {
	return m.Called(to, subject, body).Error(0)
}

// MockPaymentProcessor mocks PaymentProcessor.
type MockPaymentProcessor struct {
	mock.Mock
}

func (m *MockPaymentProcessor) Charge(userID int, amount float64) (string, error) {
	args := m.Called(userID, amount)
	return args.String(0), args.Error(1)
}

// ---- Tests ----

func TestPlaceOrder_success(t *testing.T) {
	ctx := context.Background()
	user := &User{ID: 1, Name: "Alice", Email: "alice@example.com"}

	userRepo := new(MockUserRepository)
	emailer := new(MockEmailSender)
	payments := new(MockPaymentProcessor)

	// Set expectations on each mock.
	userRepo.On("GetByID", ctx, 1).Return(user, nil)
	payments.On("Charge", 1, 99.99).Return("tx-abc123", nil)
	// mock.Anything matches any value — useful when you don't care about exact args.
	emailer.On("Send", user.Email, mock.Anything, mock.Anything).Return(nil)

	svc := NewOrderService(userRepo, emailer, payments)
	order, err := svc.PlaceOrder(ctx, 1, 99.99)

	require.NoError(t, err)
	require.NotNil(t, order)
	assert.Equal(t, 1, order.UserID)
	assert.Equal(t, 99.99, order.Amount)

	// AssertExpectations verifies all .On() calls were actually made.
	userRepo.AssertExpectations(t)
	payments.AssertExpectations(t)
	emailer.AssertExpectations(t)
}

func TestPlaceOrder_userNotFound(t *testing.T) {
	ctx := context.Background()

	userRepo := new(MockUserRepository)
	emailer := new(MockEmailSender)
	payments := new(MockPaymentProcessor)

	userRepo.On("GetByID", ctx, 99).Return(nil, ErrUserNotFound)
	// payments and emailer should NEVER be called when user lookup fails.

	svc := NewOrderService(userRepo, emailer, payments)
	order, err := svc.PlaceOrder(ctx, 99, 50.0)

	assert.Nil(t, order)
	assert.ErrorIs(t, err, ErrUserNotFound)

	// Verify no unexpected calls happened.
	payments.AssertNotCalled(t, "Charge", mock.Anything, mock.Anything)
	emailer.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything)
}

func TestPlaceOrder_paymentFails(t *testing.T) {
	ctx := context.Background()
	user := &User{ID: 2, Name: "Bob", Email: "bob@example.com"}
	paymentErr := errors.New("card declined")

	userRepo := new(MockUserRepository)
	emailer := new(MockEmailSender)
	payments := new(MockPaymentProcessor)

	userRepo.On("GetByID", ctx, 2).Return(user, nil)
	payments.On("Charge", 2, 100.0).Return("", paymentErr)

	svc := NewOrderService(userRepo, emailer, payments)
	_, err := svc.PlaceOrder(ctx, 2, 100.0)

	require.Error(t, err)
	assert.ErrorIs(t, err, paymentErr)
	emailer.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything)
}

func TestDeleteUser_success(t *testing.T) {
	ctx := context.Background()
	user := &User{ID: 5, Name: "Carol"}

	userRepo := new(MockUserRepository)
	svc := NewOrderService(userRepo, new(MockEmailSender), new(MockPaymentProcessor))

	userRepo.On("GetByID", ctx, 5).Return(user, nil)
	userRepo.On("Delete", ctx, 5).Return(nil)

	err := svc.DeleteUser(ctx, 5)
	assert.NoError(t, err)
	userRepo.AssertExpectations(t)
}

func TestDeleteUser_notFound(t *testing.T) {
	ctx := context.Background()

	userRepo := new(MockUserRepository)
	svc := NewOrderService(userRepo, new(MockEmailSender), new(MockPaymentProcessor))

	userRepo.On("GetByID", ctx, 99).Return(nil, ErrUserNotFound)

	err := svc.DeleteUser(ctx, 99)
	assert.ErrorIs(t, err, ErrUserNotFound)
	userRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}
