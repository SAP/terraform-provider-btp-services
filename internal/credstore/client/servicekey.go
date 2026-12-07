package credstoreclient

import (
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/url"
	"strings"
)

// serviceKeyJSON is the structure of a SAP BTP Credential Store service key JSON file.
// In Terraform HCL, load it with the built-in file() function:
//
//	credstore_service_key = file("path/to/service-key.json")
type serviceKeyJSON struct {
	URL           string `json:"url"`
	Username      string `json:"username"`               // Basic auth username; also client_id for OAuth flows
	Password      string `json:"password,omitempty"`     // Basic auth only
	Certificate   string `json:"certificate,omitempty"`  // PEM chain — mtls, oauth:mtls
	Key           string `json:"key,omitempty"`           // PEM private key — mtls, oauth:mtls
	PrivateKey    string `json:"private_key,omitempty"`  // base64 DER PKCS8 — oauth:key (signing key)
	OAuthTokenURL string `json:"oauth_token_url,omitempty"`

	Parameters struct {
		Authentication struct {
			Type AuthType `json:"type"` // "basic" | "mtls" | "oauth:mtls" | "oauth:key"
		} `json:"authentication"`
		Encryption struct {
			Payload string `json:"payload"` // "enabled" | "disabled"
		} `json:"encryption"`
	} `json:"parameters"`

	// Present only when parameters.encryption.payload == "enabled"
	Encryption *struct {
		ServerPublicKey  string `json:"server_public_key"`  // base64 DER SPKI — encrypts request bodies
		ClientPrivateKey string `json:"client_private_key"` // base64 DER PKCS8 — decrypts JWE responses
	} `json:"encryption,omitempty"`
}

// ParseServiceKey parses a Credential Store service key JSON loaded via Terraform's file() function
// and returns a CredstoreClientConfig ready to pass to NewCredstoreClientFacade.
//
// Set cfg.Namespace after calling — the namespace is not part of the service key:
//
//	cfg, err := ParseServiceKey(serviceKeyJSON)
//	cfg.Namespace = "my-namespace"
//	client, err := NewCredstoreClientFacade(cfg)
func ParseServiceKey(jsonContent string) (CredstoreClientConfig, error) {
	var sk serviceKeyJSON
	if err := json.Unmarshal([]byte(jsonContent), &sk); err != nil {
		return CredstoreClientConfig{}, fmt.Errorf("parse service key: %w", err)
	}
	if sk.URL == "" {
		return CredstoreClientConfig{}, fmt.Errorf("service key: missing url")
	}

	authType := sk.Parameters.Authentication.Type
	payloadEnc := strings.EqualFold(sk.Parameters.Encryption.Payload, "enabled")

	cfg := CredstoreClientConfig{BaseURL: trimServiceKeyURL(sk.URL)}

	// Payload encryption on: set server public key so POST bodies get JWE-encrypted.
	if payloadEnc {
		if sk.Encryption == nil || sk.Encryption.ServerPublicKey == "" {
			return CredstoreClientConfig{}, fmt.Errorf("service key: payload encryption is enabled but encryption.server_public_key is missing")
		}
		cfg.ServerPublicKey = sk.Encryption.ServerPublicKey
	}

	// Decryption key for JWE responses.
	// SAP stores this as base64 DER; convert to PEM so the existing parsePrivateKey can handle it.
	var decryptionKeyPEM string
	if payloadEnc && sk.Encryption != nil && sk.Encryption.ClientPrivateKey != "" {
		var err error
		decryptionKeyPEM, err = derToPEM(sk.Encryption.ClientPrivateKey)
		if err != nil {
			return CredstoreClientConfig{}, fmt.Errorf("service key: parse encryption.client_private_key: %w", err)
		}
	}

	switch authType {
	case AuthTypeBasic:
		if sk.Username == "" || sk.Password == "" {
			return CredstoreClientConfig{}, fmt.Errorf("service key: basic auth requires username and password")
		}
		cfg.Auth = AuthConfig{
			Type:          AuthTypeBasic,
			Username:      sk.Username,
			Password:      sk.Password,
			DecryptionKey: decryptionKeyPEM,
		}

	case AuthTypeMTLS:
		if sk.Certificate == "" || sk.Key == "" {
			return CredstoreClientConfig{}, fmt.Errorf("service key: mtls requires certificate and key")
		}
		cfg.Auth = AuthConfig{
			Type:          AuthTypeMTLS,
			Certificate:   sk.Certificate,
			PrivateKey:    sk.Key,
			DecryptionKey: decryptionKeyPEM, // empty → buildAuthComponents falls back to PrivateKey
		}

	case AuthTypeOAuthMTLS:
		if sk.Certificate == "" || sk.Key == "" || sk.OAuthTokenURL == "" {
			return CredstoreClientConfig{}, fmt.Errorf("service key: oauth:mtls requires certificate, key, and oauth_token_url")
		}
		cfg.Auth = AuthConfig{
			Type:          AuthTypeOAuthMTLS,
			Certificate:   sk.Certificate,
			PrivateKey:    sk.Key,
			TokenURL:      sk.OAuthTokenURL,
			ClientID:      sk.Username, // username == client_id for OAuth
			DecryptionKey: decryptionKeyPEM,
		}

	case AuthTypeOAuthKey:
		if sk.PrivateKey == "" || sk.OAuthTokenURL == "" {
			return CredstoreClientConfig{}, fmt.Errorf("service key: oauth:key requires private_key and oauth_token_url")
		}
		// private_key is base64 DER PKCS8 (no PEM headers) — convert for parsePrivateKey
		signingKeyPEM, err := derToPEM(sk.PrivateKey)
		if err != nil {
			return CredstoreClientConfig{}, fmt.Errorf("service key: parse private_key: %w", err)
		}
		cfg.Auth = AuthConfig{
			Type:          AuthTypeOAuthKey,
			PrivateKey:    signingKeyPEM,
			TokenURL:      sk.OAuthTokenURL,
			ClientID:      sk.Username,
			DecryptionKey: decryptionKeyPEM, // empty → buildAuthComponents falls back to PrivateKey
		}

	default:
		return CredstoreClientConfig{}, fmt.Errorf("service key: unsupported auth type %q; must be one of basic, mtls, oauth:mtls, oauth:key", authType)
	}

	return cfg, nil
}

// NewCredstoreClientFacadeFromServiceKey parses the service key JSON and builds a ready-to-use
// CredstoreClientFacade in one call. This is the entry point called by the provider's Configure():
//
//	client, err := credstoreclient.NewCredstoreClientFacadeFromServiceKey(
//	    data.ServiceKey.ValueString(),   // file("path/to/service-key.json")
//	    data.Namespace.ValueString(),
//	)
func NewCredstoreClientFacadeFromServiceKey(jsonContent, namespace string) (*CredstoreClientFacade, error) {
	cfg, err := ParseServiceKey(jsonContent)
	if err != nil {
		return nil, err
	}
	cfg.Namespace = namespace
	return NewCredstoreClientFacade(cfg)
}

// derToPEM wraps a base64-encoded DER PKCS8 private key in a PEM block.
// SAP BTP service keys store private_key and encryption.client_private_key in this
// format (raw DER, no headers) rather than PEM.
func derToPEM(b64DER string) (string, error) {
	der, err := base64.StdEncoding.DecodeString(b64DER)
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), nil
}

// trimServiceKeyURL strips the path component from the service key url field.
// SAP BTP service keys include /api/v1/credentials in the url, but the HTTP
// client appends full paths like /api/v1/credentials/password itself.
func trimServiceKeyURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	u.Path = ""
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}
