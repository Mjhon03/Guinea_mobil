package commands

import (
	"context"
	"errors"
	"testing"

	authdomain "github.com/GuineaMobile/backend-init/app/contexts/auth/domain"
	"github.com/stretchr/testify/require"
)

func TestLoginHandlerSuccess(t *testing.T) {
	authenticator := &fakeDomainAuthenticator{
		result: &authdomain.UserCredentials{
			UserID: "user-1",
			Roles:  []string{"user"},
		},
	}
	handler := NewLoginHandler(authenticator.AsDomainAuthenticator())

	result, err := handler.Handle(context.Background(), LoginCommand{
		TenantID: "tenant-a",
		Email:    "user@example.com",
		Password: "secret",
	})
	require.NoError(t, err)
	require.Equal(t, "user-1", result.UserID)
}

func TestLoginHandlerError(t *testing.T) {
	authenticator := &fakeDomainAuthenticator{
		err: errors.New("invalid"),
	}
	handler := NewLoginHandler(authenticator.AsDomainAuthenticator())

	_, err := handler.Handle(context.Background(), LoginCommand{
		TenantID: "tenant-a",
		Email:    "user@example.com",
		Password: "secret",
	})
	require.Error(t, err)
}

// fakeDomainAuthenticator envuelve authdomain.Authenticator con dependencias falsas.
type fakeDomainAuthenticator struct {
	result *authdomain.UserCredentials
	err    error
}

func (f *fakeDomainAuthenticator) AsDomainAuthenticator() *authdomain.Authenticator {
	repo := &fakeCredentialRepo{cred: f.result, err: f.err}
	comparator := &fakeComparator{err: f.err}
	return authdomain.NewAuthenticator(repo, comparator)
}

type fakeCredentialRepo struct {
	cred *authdomain.UserCredentials
	err  error
}

func (f *fakeCredentialRepo) FindByEmail(ctx context.Context, tenant string, email authdomain.Email) (*authdomain.UserCredentials, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.cred, nil
}

type fakeComparator struct {
	err error
}

func (f *fakeComparator) Compare(hash string, raw string) error {
	return f.err
}
