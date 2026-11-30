package credstoreclient

import (
	"context"
	"fmt"

	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
)

type keyringsFacade struct {
	hc *credstoreHTTPClient
}

func newKeyringsFacade(hc *credstoreHTTPClient) keyringsFacade {
	return keyringsFacade{hc: hc}
}

// Create sends POST /api/v1/credentials/keyring with If-None-Match: *.
func (f *keyringsFacade) Create(ctx context.Context, req credstoremodels.CreateKeyringRequest) (*credstoremodels.KeyringCredential, error) {
	var result credstoremodels.KeyringCredential
	if err := f.hc.doCreate(ctx, "/api/v1/credentials/keyring", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update sends POST /api/v1/credentials/keyring with If-Match: *.
func (f *keyringsFacade) Update(ctx context.Context, req credstoremodels.CreateKeyringRequest) (*credstoremodels.KeyringCredential, error) {
	var result credstoremodels.KeyringCredential
	if err := f.hc.doUpdate(ctx, "/api/v1/credentials/keyring", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get sends GET /api/v1/credentials/keyring?name=<name>.
func (f *keyringsFacade) Get(ctx context.Context, name string) (*credstoremodels.KeyringCredential, error) {
	var result credstoremodels.KeyringCredential
	if err := f.hc.doGet(ctx, fmt.Sprintf("/api/v1/credentials/keyring?name=%s", name), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List sends GET /api/v1/credentials/keyrings.
func (f *keyringsFacade) List(ctx context.Context) ([]credstoremodels.CredentialListItem, error) {
	var result credstoremodels.CredentialListResponse
	if err := f.hc.doGet(ctx, "/api/v1/credentials/keyrings", &result); err != nil {
		return nil, err
	}
	return result.Content, nil
}

// Delete sends DELETE /api/v1/credentials/keyring?name=<name>.
// Returns a KeyringIneligibleError if the keyring is enabled or disabled for less than 7 days.
func (f *keyringsFacade) Delete(ctx context.Context, name string) error {
	return f.hc.doDelete(ctx, fmt.Sprintf("/api/v1/credentials/keyring?name=%s", name))
}
