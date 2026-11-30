package credstoreclient

import "net/http"

// CredstoreClientFacade is the entry point for all Credential Store API operations.
// Resources store a *CredstoreClientFacade directly.
type CredstoreClientFacade struct {
	httpClient *credstoreHTTPClient
	Passwords  passwordsFacade
	Keys       keysFacade
	Keyrings   keyringsFacade
}

// NewCredstoreClientFacade constructs a facade for the configured authentication type.
// Returns an error if the auth credentials cannot be parsed (e.g. invalid PEM).
func NewCredstoreClientFacade(cfg CredstoreClientConfig) (*CredstoreClientFacade, error) {
	hc, err := newCredstoreHTTPClient(cfg)
	if err != nil {
		return nil, err
	}
	return &CredstoreClientFacade{
		httpClient: hc,
		Passwords:  newPasswordsFacade(hc),
		Keys:       newKeysFacade(hc),
		Keyrings:   newKeyringsFacade(hc),
	}, nil
}

// NewCredstoreClientFacadeWithHTTP injects a custom *http.Client — used by VCR acceptance tests.
func NewCredstoreClientFacadeWithHTTP(cfg CredstoreClientConfig, httpClient *http.Client) *CredstoreClientFacade {
	hc := newCredstoreHTTPClientWithHTTP(cfg, httpClient)
	return &CredstoreClientFacade{
		httpClient: hc,
		Passwords:  newPasswordsFacade(hc),
		Keys:       newKeysFacade(hc),
		Keyrings:   newKeyringsFacade(hc),
	}
}
