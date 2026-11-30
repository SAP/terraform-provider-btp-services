package credstoreclient

import (
	"context"
	"fmt"

	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
)

type keysFacade struct {
	hc *credstoreHTTPClient
}

func newKeysFacade(hc *credstoreHTTPClient) keysFacade {
	return keysFacade{hc: hc}
}

// Create sends POST /api/v1/credentials/key with If-None-Match: *.
func (f *keysFacade) Create(ctx context.Context, req credstoremodels.CreateKeyRequest) (*credstoremodels.KeyCredential, error) {
	var result credstoremodels.KeyCredential
	if err := f.hc.doCreate(ctx, "/api/v1/credentials/key", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update sends POST /api/v1/credentials/key with If-Match: *.
func (f *keysFacade) Update(ctx context.Context, req credstoremodels.CreateKeyRequest) (*credstoremodels.KeyCredential, error) {
	var result credstoremodels.KeyCredential
	if err := f.hc.doUpdate(ctx, "/api/v1/credentials/key", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get sends GET /api/v1/credentials/key?name=<name>.
func (f *keysFacade) Get(ctx context.Context, name string) (*credstoremodels.KeyCredential, error) {
	var result credstoremodels.KeyCredential
	if err := f.hc.doGet(ctx, fmt.Sprintf("/api/v1/credentials/key?name=%s", name), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List sends GET /api/v1/credentials/keys.
func (f *keysFacade) List(ctx context.Context) ([]credstoremodels.CredentialListItem, error) {
	var result credstoremodels.CredentialListResponse
	if err := f.hc.doGet(ctx, "/api/v1/credentials/keys", &result); err != nil {
		return nil, err
	}
	return result.Content, nil
}

// Delete sends DELETE /api/v1/credentials/key?name=<name>.
func (f *keysFacade) Delete(ctx context.Context, name string) error {
	return f.hc.doDelete(ctx, fmt.Sprintf("/api/v1/credentials/key?name=%s", name))
}
