package credstoreclient

import "time"

// AuthType identifies the authentication method for the Credential Store REST API.
type AuthType string

const (
	// AuthTypeBasic is HTTP Basic authentication (username + password).
	AuthTypeBasic AuthType = "basic"
	// AuthTypeMTLS is Mutual TLS authentication (client certificate + private key).
	AuthTypeMTLS AuthType = "mtls"
	// AuthTypeOAuthMTLS is OAuth2 client credentials flow authenticated via mTLS.
	AuthTypeOAuthMTLS AuthType = "oauth:mtls"
	// AuthTypeOAuthKey is OAuth2 client credentials flow using a signed JWT assertion (RFC 7523).
	AuthTypeOAuthKey AuthType = "oauth:key"
)

// AuthConfig holds the authentication credentials for one of the four supported auth types.
// Only the fields relevant to the chosen Type need to be populated.
type AuthConfig struct {
	// Type selects the authentication method. Required.
	Type AuthType

	// Username and Password are used when Type is AuthTypeBasic.
	Username string
	Password string

	// DecryptionKey is an optional PEM-encoded RSA private key used to decrypt
	// JWE-encrypted API responses when payload encryption is enabled on the
	// service key. Required for AuthTypeBasic; for the other auth types the
	// key used for auth (mTLS / JWT signing) doubles as the decryption key.
	DecryptionKey string

	// Certificate (PEM) and PrivateKey (PEM) are used when Type is
	// AuthTypeMTLS or AuthTypeOAuthMTLS.
	Certificate string
	PrivateKey  string

	// TokenURL and ClientID are used when Type is AuthTypeOAuthMTLS or AuthTypeOAuthKey.
	// TokenURL is the OAuth2 token endpoint, e.g. https://<tenant>.authentication.eu12.hana.ondemand.com/oauth/token
	// ClientID is the OAuth2 client identifier.
	TokenURL string
	ClientID string
}

// CredstoreClientConfig holds all configuration required to build a CredstoreClientFacade.
type CredstoreClientConfig struct {
	// BaseURL is the Credential Store service base URL, e.g.
	// https://credstore.mesh.cf.eu12.hana.ondemand.com
	BaseURL string

	// Namespace is sent as the sapcp-credstore-namespace header on every request.
	Namespace string

	// Timeout is the HTTP client timeout per request. Defaults to DefaultTimeout when zero.
	Timeout time.Duration

	// UserAgent is sent as the User-Agent header on every request.
	UserAgent string

	// Auth holds the credentials for the selected authentication type.
	Auth AuthConfig

	// ServerPublicKey is the base64-encoded DER RSA public key from
	// encryption.server_public_key in the service key JSON. When set, POST
	// request bodies are JWE-encrypted before sending (payload encryption).
	ServerPublicKey string
}

// DefaultTimeout is used when CredstoreClientConfig.Timeout is not set.
const DefaultTimeout = 60 * time.Second
