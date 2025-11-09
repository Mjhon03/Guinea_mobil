package domain

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fakeCredentialRepo struct {
	cred *UserCredentials
	err  error
}

func (f *fakeCredentialRepo) FindByEmail(ctx context.Context, tenant string, email Email) (*UserCredentials, error) {
	return f.cred, f.err
}

type fakeComparator struct {
	err error
}

func (f *fakeComparator) Compare(hash string, raw string) error {
	return f.err
}

func TestAuthenticatorSuccess(t *testing.T) {
	repo := &fakeCredentialRepo{
		cred: &UserCredentials{
			UserID:    "user-1",
			TenantID:  "tenant-a",
			Email:     "john@example.com",
			Hash:      "hash",
			Roles:     []string{"user"},
			CreatedAt: time.Now(),
		},
	}
	comparator := &fakeComparator{}
	auth := NewAuthenticator(repo, comparator)

	result, err := auth.Authenticate(context.Background(), "tenant-a", "john@example.com", "secret")
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestAuthenticatorInvalidEmail(t *testing.T) {
	auth := NewAuthenticator(&fakeCredentialRepo{}, &fakeComparator{})
	_, err := auth.Authenticate(context.Background(), "tenant", "invalid-email", "secret")
	require.ErrorIs(t, err, ErrValidation)
}

func TestAuthenticatorInvalidPassword(t *testing.T) {
	auth := NewAuthenticator(&fakeCredentialRepo{}, &fakeComparator{})
	_, err := auth.Authenticate(context.Background(), "tenant", "user@example.com", "")
	require.ErrorIs(t, err, ErrValidation)
}

func TestAuthenticatorInvalidCredentials(t *testing.T) {
	repo := &fakeCredentialRepo{cred: nil}
	auth := NewAuthenticator(repo, &fakeComparator{})
	_, err := auth.Authenticate(context.Background(), "tenant", "user@example.com", "secret")
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestAuthenticatorCompareError(t *testing.T) {
	repo := &fakeCredentialRepo{
		cred: &UserCredentials{Hash: "hash"},
	}
	auth := NewAuthenticator(repo, &fakeComparator{err: errors.New("mismatch")})
	_, err := auth.Authenticate(context.Background(), "tenant", "user@example.com", "secret")
	require.ErrorIs(t, err, ErrInvalidCredentials)
}
