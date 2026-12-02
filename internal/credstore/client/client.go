package credstoreclient

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
)

// requestAuthorizer adds authentication to an outgoing HTTP request.
type requestAuthorizer interface {
	addAuth(ctx context.Context, req *http.Request) error
}

// credstoreHTTPClient is the low-level HTTP transport.
// It is unexported — callers always go through CredstoreClientFacade.
type credstoreHTTPClient struct {
	httpClient *http.Client
	baseURL    string
	namespace  string
	userAgent  string
	auth       requestAuthorizer
}

// newCredstoreHTTPClient builds the HTTP client and authorizer for the configured auth type.
func newCredstoreHTTPClient(cfg CredstoreClientConfig) (*credstoreHTTPClient, error) {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	transport, auth, err := buildAuthComponents(cfg.Auth, timeout)
	if err != nil {
		return nil, err
	}

	return &credstoreHTTPClient{
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &retryTransport{
				wrapped:    transport,
				maxRetries: 3,
				retryDelay: 2 * time.Second,
			},
		},
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		namespace: cfg.Namespace,
		userAgent: cfg.UserAgent,
		auth:      auth,
	}, nil
}

// newCredstoreHTTPClientWithHTTP creates a client with an injected *http.Client.
// Used exclusively by VCR acceptance tests (bypasses mTLS transport).
func newCredstoreHTTPClientWithHTTP(cfg CredstoreClientConfig, httpClient *http.Client) *credstoreHTTPClient {
	return &credstoreHTTPClient{
		httpClient: httpClient,
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		namespace:  cfg.Namespace,
		userAgent:  cfg.UserAgent,
		auth:       &noopAuthorizer{},
	}
}

// buildAuthComponents returns the http.RoundTripper and requestAuthorizer for the given auth config.
func buildAuthComponents(auth AuthConfig, timeout time.Duration) (http.RoundTripper, requestAuthorizer, error) {
	switch auth.Type {
	case AuthTypeBasic:
		return http.DefaultTransport, &basicAuthorizer{
			username: auth.Username,
			password: auth.Password,
		}, nil

	case AuthTypeMTLS:
		transport, err := mtlsTransport(auth.Certificate, auth.PrivateKey)
		if err != nil {
			return nil, nil, err
		}
		// Auth is handled at the TLS layer — no per-request header needed.
		return transport, &noopAuthorizer{}, nil

	case AuthTypeOAuthMTLS:
		// API calls use a plain transport; the token endpoint uses mTLS.
		tokenTransport, err := mtlsTransport(auth.Certificate, auth.PrivateKey)
		if err != nil {
			return nil, nil, err
		}
		tokenClient := &http.Client{Timeout: timeout, Transport: tokenTransport}
		return http.DefaultTransport, &oauthAuthorizer{
			tokenURL:    auth.TokenURL,
			clientID:    auth.ClientID,
			tokenClient: tokenClient,
			fetchToken:  fetchClientCredentialsToken,
		}, nil

	case AuthTypeOAuthKey:
		privateKey, err := parsePrivateKey(auth.PrivateKey)
		if err != nil {
			return nil, nil, fmt.Errorf("parse oauth:key private key: %w", err)
		}
		tokenClient := &http.Client{Timeout: timeout, Transport: http.DefaultTransport}
		return http.DefaultTransport, &oauthAuthorizer{
			tokenURL:    auth.TokenURL,
			clientID:    auth.ClientID,
			tokenClient: tokenClient,
			fetchToken: func(ctx context.Context, tokenURL, clientID string, client *http.Client) (string, time.Time, error) {
				return fetchJWTBearerToken(ctx, tokenURL, clientID, privateKey, client)
			},
		}, nil

	default:
		return nil, nil, fmt.Errorf("unsupported auth type %q: must be one of basic, mtls, oauth:mtls, oauth:key", auth.Type)
	}
}

// --------------------------------------------------------------------------
// Authorizer implementations
// --------------------------------------------------------------------------

type noopAuthorizer struct{}

func (a *noopAuthorizer) addAuth(_ context.Context, _ *http.Request) error { return nil }

type basicAuthorizer struct {
	username string
	password string
}

func (a *basicAuthorizer) addAuth(_ context.Context, req *http.Request) error {
	req.SetBasicAuth(a.username, a.password)
	return nil
}

type oauthAuthorizer struct {
	mu          sync.Mutex
	tokenURL    string
	clientID    string
	tokenClient *http.Client
	fetchToken  func(ctx context.Context, tokenURL, clientID string, client *http.Client) (string, time.Time, error)
	cached      string
	expiry      time.Time
}

func (a *oauthAuthorizer) addAuth(ctx context.Context, req *http.Request) error {
	token, err := a.bearerToken(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return nil
}

func (a *oauthAuthorizer) bearerToken(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.cached != "" && time.Now().Add(30*time.Second).Before(a.expiry) {
		return a.cached, nil
	}

	token, expiry, err := a.fetchToken(ctx, a.tokenURL, a.clientID, a.tokenClient)
	if err != nil {
		return "", err
	}
	a.cached = token
	a.expiry = expiry
	return token, nil
}

// --------------------------------------------------------------------------
// Token fetching helpers
// --------------------------------------------------------------------------

// fetchClientCredentialsToken fetches an OAuth2 token using the client_credentials grant.
// Used for oauth:mtls where the tokenClient already has the mTLS transport attached.
func fetchClientCredentialsToken(ctx context.Context, tokenURL, clientID string, client *http.Client) (string, time.Time, error) {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", clientID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("fetch token: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	return parseTokenResponse(resp)
}

// fetchJWTBearerToken fetches an OAuth2 token using a signed JWT assertion (RFC 7523).
func fetchJWTBearerToken(ctx context.Context, tokenURL, clientID string, signingKey crypto.Signer, client *http.Client) (string, time.Time, error) {
	assertion, err := buildJWTAssertion(clientID, tokenURL, signingKey)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("build JWT assertion: %w", err)
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", clientID)
	data.Set("client_assertion_type", "urn:ietf:params:oauth:client-assertion-type:jwt-bearer")
	data.Set("client_assertion", assertion)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("build JWT bearer token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("fetch JWT bearer token: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	return parseTokenResponse(resp)
}

func parseTokenResponse(resp *http.Response) (string, time.Time, error) {
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", time.Time{}, fmt.Errorf("token endpoint returned %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", time.Time{}, fmt.Errorf("decode token response: %w", err)
	}

	expiry := time.Now().Add(time.Duration(result.ExpiresIn) * time.Second)
	return result.AccessToken, expiry, nil
}

// --------------------------------------------------------------------------
// JWT assertion builder (RFC 7523)
// --------------------------------------------------------------------------

func buildJWTAssertion(clientID, audience string, key crypto.Signer) (string, error) {
	alg, err := jwtAlg(key)
	if err != nil {
		return "", err
	}

	headerJSON, err := json.Marshal(map[string]string{"alg": alg, "typ": "JWT"})
	if err != nil {
		return "", err
	}

	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", fmt.Errorf("generate jti: %w", err)
	}

	now := time.Now()
	claimsJSON, err := json.Marshal(map[string]any{
		"iss": clientID,
		"sub": clientID,
		"aud": audience,
		"exp": now.Add(5 * time.Minute).Unix(),
		"iat": now.Unix(),
		"jti": fmt.Sprintf("%x", jti),
	})
	if err != nil {
		return "", err
	}

	unsigned := b64url(headerJSON) + "." + b64url(claimsJSON)

	h := sha256.Sum256([]byte(unsigned))
	sig, err := key.Sign(rand.Reader, h[:], crypto.SHA256)
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}

	return unsigned + "." + b64url(sig), nil
}

func jwtAlg(key crypto.Signer) (string, error) {
	switch key.(type) {
	case *rsa.PrivateKey:
		return "RS256", nil
	case *ecdsa.PrivateKey:
		return "ES256", nil
	default:
		return "", fmt.Errorf("unsupported key type %T for oauth:key", key)
	}
}

func b64url(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// --------------------------------------------------------------------------
// TLS helpers
// --------------------------------------------------------------------------

func mtlsTransport(certPEM, keyPEM string) (*http.Transport, error) {
	cert, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
	if err != nil {
		return nil, fmt.Errorf("parse mTLS certificate: %w", err)
	}
	return &http.Transport{
		TLSClientConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		},
	}, nil
}

// parsePrivateKey decodes a PEM-encoded private key (PKCS8, RSA, or EC).
func parsePrivateKey(keyPEM string) (crypto.Signer, error) {
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil {
		return nil, fmt.Errorf("no PEM block found in private key")
	}

	// Try PKCS8 first (BEGIN PRIVATE KEY).
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if signer, ok := key.(crypto.Signer); ok {
			return signer, nil
		}
	}

	// Try RSA (BEGIN RSA PRIVATE KEY).
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	// Try EC (BEGIN EC PRIVATE KEY).
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	return nil, fmt.Errorf("unable to parse private key: unsupported format")
}

// --------------------------------------------------------------------------
// HTTP methods
// --------------------------------------------------------------------------

func (c *credstoreHTTPClient) doGet(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	c.setCommonHeaders(req)
	if err := c.auth.addAuth(ctx, req); err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if err := credstoremodels.CheckAPIResponse(resp, nameFromPath(path)); err != nil {
		return err
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// doCreate sends POST with If-None-Match: * (create semantics, expects 201).
func (c *credstoreHTTPClient) doCreate(ctx context.Context, path string, body any, out any) error {
	return c.doPost(ctx, path, body, "If-None-Match", "*", out)
}

// doUpdate sends POST with If-Match: * (update semantics, expects 200).
func (c *credstoreHTTPClient) doUpdate(ctx context.Context, path string, body any, out any) error {
	return c.doPost(ctx, path, body, "If-Match", "*", out)
}

func (c *credstoreHTTPClient) doPost(ctx context.Context, path string, body any, etagHeader, etagValue string, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	c.setCommonHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	if etagHeader != "" {
		req.Header.Set(etagHeader, etagValue)
	}
	if err := c.auth.addAuth(ctx, req); err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if err := credstoremodels.CheckAPIResponse(resp, nameFromPath(path)); err != nil {
		return err
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (c *credstoreHTTPClient) doDelete(ctx context.Context, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	c.setCommonHeaders(req)
	if err := c.auth.addAuth(ctx, req); err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	return credstoremodels.CheckAPIResponse(resp, nameFromPath(path))
}

func (c *credstoreHTTPClient) setCommonHeaders(req *http.Request) {
	req.Header.Set("sapcp-credstore-namespace", c.namespace)
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
}

func nameFromPath(path string) string {
	if _, after, ok := strings.Cut(path, "?name="); ok {
		return after
	}
	return path
}

// --------------------------------------------------------------------------
// Retry transport
// --------------------------------------------------------------------------

type retryTransport struct {
	wrapped    http.RoundTripper
	maxRetries int
	retryDelay time.Duration
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var (
		resp *http.Response
		err  error
	)
	for attempt := 0; attempt <= t.maxRetries; attempt++ {
		resp, err = t.wrapped.RoundTrip(req)
		if err != nil || !isRetryable(resp) {
			return resp, err
		}
		time.Sleep(t.retryDelay * time.Duration(attempt+1))
	}
	return resp, err
}

func isRetryable(resp *http.Response) bool {
	if resp == nil {
		return true
	}
	return resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode >= http.StatusInternalServerError
}
