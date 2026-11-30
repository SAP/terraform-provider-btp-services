package credstoreclient

import (
	"context"
	"fmt"

	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
)

type passwordsFacade struct {
	hc *credstoreHTTPClient
}

func newPasswordsFacade(hc *credstoreHTTPClient) passwordsFacade {
	return passwordsFacade{hc: hc}
}

// Create sends POST /api/v1/credentials/password with If-None-Match: *.
func (f *passwordsFacade) Create(ctx context.Context, req credstoremodels.CreatePasswordRequest) (*credstoremodels.PasswordCredential, error) {
	var result credstoremodels.PasswordCredential
	if err := f.hc.doCreate(ctx, "/api/v1/credentials/password", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update sends POST /api/v1/credentials/password with If-Match: *.
func (f *passwordsFacade) Update(ctx context.Context, req credstoremodels.CreatePasswordRequest) (*credstoremodels.PasswordCredential, error) {
	var result credstoremodels.PasswordCredential
	if err := f.hc.doUpdate(ctx, "/api/v1/credentials/password", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get sends GET /api/v1/credentials/password?name=<name>.
func (f *passwordsFacade) Get(ctx context.Context, name string) (*credstoremodels.PasswordCredential, error) {
	var result credstoremodels.PasswordCredential
	path := fmt.Sprintf("/api/v1/credentials/password?name=%s", name)
	if err := f.hc.doGet(ctx, path, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List sends GET /api/v1/credentials/passwords.
func (f *passwordsFacade) List(ctx context.Context) ([]credstoremodels.CredentialListItem, error) {
	var result credstoremodels.CredentialListResponse
	if err := f.hc.doGet(ctx, "/api/v1/credentials/passwords", &result); err != nil {
		return nil, err
	}
	return result.Content, nil
}

// Delete sends DELETE /api/v1/credentials/password?name=<name>.
func (f *passwordsFacade) Delete(ctx context.Context, name string) error {
	return f.hc.doDelete(ctx, fmt.Sprintf("/api/v1/credentials/password?name=%s", name))
}
