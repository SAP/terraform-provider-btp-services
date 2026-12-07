// btpservices/provider/provider.go

package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp-services/btpservices/provider/cicd"
	"github.com/SAP/terraform-provider-btp-services/btpservices/provider/ctms"
	credstore "github.com/SAP/terraform-provider-btp-services/btpservices/provider/credstore"
	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
	"github.com/SAP/terraform-provider-btp-services/internal/version"
)

var _ provider.Provider = &btpServicesProvider{}
var _ provider.ProviderWithListResources = &btpServicesProvider{}
var _ provider.ProviderWithActions = &btpServicesProvider{}

func New() func() provider.Provider {
	return func() provider.Provider {
		return &btpServicesProvider{}
	}
}

func NewWithClients(clients *shared.ProviderClients) provider.Provider {
	return &btpServicesProvider{prebuiltClients: clients}
}

type btpServicesProvider struct {
	prebuiltClients *shared.ProviderClients
}

type providerModel struct {
	Cicd      *cicdProviderModel      `tfsdk:"cicd"`
	Ctms      *ctmsProviderModel      `tfsdk:"ctms"`
	Credstore *credstoreProviderModel `tfsdk:"credstore"`
}

type credstoreProviderModel struct {
	ServiceKey      types.String                 `tfsdk:"service_key"`
	BaseURL         types.String                 `tfsdk:"base_url"`
	Namespace       types.String                 `tfsdk:"namespace"`
	Timeout         types.Int64                  `tfsdk:"timeout"`
	ServerPublicKey types.String                 `tfsdk:"server_public_key"`
	BasicAuth       *credstoreBasicAuthModel     `tfsdk:"basic_auth"`
	MtlsAuth        *credstoreMtlsAuthModel      `tfsdk:"mtls_auth"`
	OAuthMtls       *credstoreOAuthMtlsAuthModel `tfsdk:"oauth_mtls_auth"`
	OAuthKey        *credstoreOAuthKeyAuthModel  `tfsdk:"oauth_key_auth"`
}

type credstoreBasicAuthModel struct {
	Username      types.String `tfsdk:"username"`
	Password      types.String `tfsdk:"password"`
	DecryptionKey types.String `tfsdk:"decryption_key"`
}

type credstoreMtlsAuthModel struct {
	Certificate   types.String `tfsdk:"certificate"`
	PrivateKey    types.String `tfsdk:"private_key"`
	DecryptionKey types.String `tfsdk:"decryption_key"`
}

type credstoreOAuthMtlsAuthModel struct {
	TokenURL      types.String `tfsdk:"token_url"`
	ClientID      types.String `tfsdk:"client_id"`
	Certificate   types.String `tfsdk:"certificate"`
	PrivateKey    types.String `tfsdk:"private_key"`
	DecryptionKey types.String `tfsdk:"decryption_key"`
}

type credstoreOAuthKeyAuthModel struct {
	TokenURL      types.String `tfsdk:"token_url"`
	ClientID      types.String `tfsdk:"client_id"`
	PrivateKey    types.String `tfsdk:"private_key"`
	DecryptionKey types.String `tfsdk:"decryption_key"`
}

func (p *btpServicesProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "btpservice"
}

func (p *btpServicesProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages resources across SAP Business Technology Platform services.",
		Blocks: map[string]schema.Block{
			"ctms":      ctmsProviderBlock(),
			"cicd":      cicdProviderBlock(),
			"credstore": schema.SingleNestedBlock{
				MarkdownDescription: "Configuration for the SAP BTP Credential Store service.\n\n" +
					"The simplest way to configure is to pass the raw service key JSON using the\n" +
					"built-in `file()` function:\n\n" +
					"```hcl\ncredstore {\n  service_key = file(\"path/to/service-key.json\")\n  namespace   = \"my-namespace\"\n}\n```\n\n" +
					"Alternatively, configure individual auth sub-blocks: `basic_auth`, `mtls_auth`, `oauth_mtls_auth`, or `oauth_key_auth`.\n\n" +
					"Env vars: `BTP_CREDSTORE_URL`, `BTP_CREDSTORE_NAMESPACE`.",
				Attributes: map[string]schema.Attribute{
					"service_key": schema.StringAttribute{
						MarkdownDescription: "The full contents of a Credential Store service key JSON file. Load it with Terraform's `file()` function. When set, all individual auth sub-blocks and `base_url`/`server_public_key` are ignored — everything is read from the JSON. Env: `BTP_CREDSTORE_SERVICE_KEY`.",
						Optional:            true,
						Sensitive:           true,
					},
					"base_url": schema.StringAttribute{
						MarkdownDescription: "The Credential Store base URL. Maps to the `url` field in the service key JSON. Env: `BTP_CREDSTORE_URL`.",
						Optional:            true,
					},
					"namespace": schema.StringAttribute{
						MarkdownDescription: "The namespace to use for all credential operations. Env: `BTP_CREDSTORE_NAMESPACE`.",
						Optional:            true,
					},
					"timeout": schema.Int64Attribute{
						MarkdownDescription: "HTTP request timeout in seconds. Defaults to 60.",
						Optional:            true,
					},
					"server_public_key": schema.StringAttribute{
						MarkdownDescription: "Base64-encoded DER RSA public key for encrypting request payloads. Maps to `encryption.server_public_key` in the service key JSON. Required when payload encryption is enabled on the service key.",
						Optional:            true,
					},
				},
				Blocks: map[string]schema.Block{
					"basic_auth": schema.SingleNestedBlock{
						MarkdownDescription: "Basic authentication (username + password).",
						Attributes: map[string]schema.Attribute{
							"username": schema.StringAttribute{
								MarkdownDescription: "Basic auth username. Env: `BTP_CREDSTORE_USERNAME`.",
								Optional:            true,
							},
							"password": schema.StringAttribute{
								MarkdownDescription: "Basic auth password. Env: `BTP_CREDSTORE_PASSWORD`.",
								Optional:            true,
								Sensitive:           true,
							},
							"decryption_key": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded RSA private key for decrypting JWE-encrypted responses when payload encryption is enabled on the service key. Maps to `encryption.client_private_key` in the service key JSON.",
								Optional:            true,
								Sensitive:           true,
							},
						},
					},
					"mtls_auth": schema.SingleNestedBlock{
						MarkdownDescription: "Mutual TLS authentication using a client certificate and private key.",
						Attributes: map[string]schema.Attribute{
							"certificate": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded client certificate. Maps to the `certificate` field in the service key JSON. Env: `BTP_CREDSTORE_CERTIFICATE`.",
								Optional:            true,
							},
							"private_key": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded private key. Maps to the `key` field in the service key JSON. Env: `BTP_CREDSTORE_PRIVATE_KEY`.",
								Optional:            true,
								Sensitive:           true,
							},
							"decryption_key": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded RSA private key for decrypting JWE-encrypted responses when payload encryption is enabled. Maps to `encryption.client_private_key` in the service key JSON.",
								Optional:            true,
								Sensitive:           true,
							},
						},
					},
					"oauth_mtls_auth": schema.SingleNestedBlock{
						MarkdownDescription: "OAuth2 client credentials flow authenticated via mTLS.",
						Attributes: map[string]schema.Attribute{
							"token_url": schema.StringAttribute{
								MarkdownDescription: "OAuth2 token endpoint URL. Env: `BTP_CREDSTORE_TOKEN_URL`.",
								Optional:            true,
							},
							"client_id": schema.StringAttribute{
								MarkdownDescription: "OAuth2 client ID. Env: `BTP_CREDSTORE_CLIENT_ID`.",
								Optional:            true,
							},
							"certificate": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded client certificate for mTLS token exchange. Env: `BTP_CREDSTORE_CERTIFICATE`.",
								Optional:            true,
							},
							"private_key": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded private key for mTLS token exchange. Env: `BTP_CREDSTORE_PRIVATE_KEY`.",
								Optional:            true,
								Sensitive:           true,
							},
							"decryption_key": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded RSA private key for decrypting JWE-encrypted responses when payload encryption is enabled. Maps to `encryption.client_private_key` in the service key JSON.",
								Optional:            true,
								Sensitive:           true,
							},
						},
					},
					"oauth_key_auth": schema.SingleNestedBlock{
						MarkdownDescription: "OAuth2 client credentials flow using a signed JWT assertion (RFC 7523).",
						Attributes: map[string]schema.Attribute{
							"token_url": schema.StringAttribute{
								MarkdownDescription: "OAuth2 token endpoint URL. Env: `BTP_CREDSTORE_TOKEN_URL`.",
								Optional:            true,
							},
							"client_id": schema.StringAttribute{
								MarkdownDescription: "OAuth2 client ID. Env: `BTP_CREDSTORE_CLIENT_ID`.",
								Optional:            true,
							},
							"private_key": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded private key used to sign the JWT assertion. Env: `BTP_CREDSTORE_PRIVATE_KEY`.",
								Optional:            true,
								Sensitive:           true,
							},
							"decryption_key": schema.StringAttribute{
								MarkdownDescription: "PEM-encoded RSA private key for decrypting JWE-encrypted responses when payload encryption is enabled. Maps to `encryption.client_private_key` in the service key JSON.",
								Optional:            true,
								Sensitive:           true,
							},
						},
					},
				},
			},
		},
	}
}

func (p *btpServicesProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	if p.prebuiltClients != nil {
		resp.ResourceData = p.prebuiltClients
		resp.DataSourceData = p.prebuiltClients
		resp.ListResourceData = p.prebuiltClients
		resp.ActionData = p.prebuiltClients
		return
	}

	var data providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	clients := &shared.ProviderClients{}

	if data.Cicd != nil {
		configureCICD(ctx, data.Cicd, req.TerraformVersion, clients, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if data.Ctms != nil {
		configureCTMS(ctx, data.Ctms, req.TerraformVersion, clients, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if data.Credstore != nil {
		// Fast path: service_key JSON provided — parse auth type, URL, and
		// encryption settings automatically from the service key file.
		if serviceKey := resolveString(data.Credstore.ServiceKey, "BTP_CREDSTORE_SERVICE_KEY"); serviceKey != "" {
			namespace := resolveString(data.Credstore.Namespace, "BTP_CREDSTORE_NAMESPACE")
			credstoreClient, err := credstoreclient.NewCredstoreClientFacadeFromServiceKey(serviceKey, namespace)
			if err != nil {
				resp.Diagnostics.AddError("Failed to Initialize Credential Store Client", fmt.Sprintf("Could not build the Credential Store HTTP client from service key: %s", err))
				return
			}
			clients.Credstore = credstoreClient
		} else {
			// Manual path: individual auth sub-blocks.
			authCfg := credstoreclient.AuthConfig{}
			switch {
			case data.Credstore.BasicAuth != nil:
				authCfg.Type = credstoreclient.AuthTypeBasic
				authCfg.Username = resolveString(data.Credstore.BasicAuth.Username, "BTP_CREDSTORE_USERNAME")
				authCfg.Password = resolveString(data.Credstore.BasicAuth.Password, "BTP_CREDSTORE_PASSWORD")
				authCfg.DecryptionKey = resolveString(data.Credstore.BasicAuth.DecryptionKey, "")
			case data.Credstore.MtlsAuth != nil:
				authCfg.Type = credstoreclient.AuthTypeMTLS
				authCfg.Certificate = resolveString(data.Credstore.MtlsAuth.Certificate, "BTP_CREDSTORE_CERTIFICATE")
				authCfg.PrivateKey = resolveString(data.Credstore.MtlsAuth.PrivateKey, "BTP_CREDSTORE_PRIVATE_KEY")
				authCfg.DecryptionKey = resolveString(data.Credstore.MtlsAuth.DecryptionKey, "")
			case data.Credstore.OAuthMtls != nil:
				authCfg.Type = credstoreclient.AuthTypeOAuthMTLS
				authCfg.TokenURL = resolveString(data.Credstore.OAuthMtls.TokenURL, "BTP_CREDSTORE_TOKEN_URL")
				authCfg.ClientID = resolveString(data.Credstore.OAuthMtls.ClientID, "BTP_CREDSTORE_CLIENT_ID")
				authCfg.Certificate = resolveString(data.Credstore.OAuthMtls.Certificate, "BTP_CREDSTORE_CERTIFICATE")
				authCfg.PrivateKey = resolveString(data.Credstore.OAuthMtls.PrivateKey, "BTP_CREDSTORE_PRIVATE_KEY")
				authCfg.DecryptionKey = resolveString(data.Credstore.OAuthMtls.DecryptionKey, "")
			case data.Credstore.OAuthKey != nil:
				authCfg.Type = credstoreclient.AuthTypeOAuthKey
				authCfg.TokenURL = resolveString(data.Credstore.OAuthKey.TokenURL, "BTP_CREDSTORE_TOKEN_URL")
				authCfg.ClientID = resolveString(data.Credstore.OAuthKey.ClientID, "BTP_CREDSTORE_CLIENT_ID")
				authCfg.PrivateKey = resolveString(data.Credstore.OAuthKey.PrivateKey, "BTP_CREDSTORE_PRIVATE_KEY")
				authCfg.DecryptionKey = resolveString(data.Credstore.OAuthKey.DecryptionKey, "")
			}

			credstoreCfg := credstoreclient.CredstoreClientConfig{
				BaseURL:         resolveString(data.Credstore.BaseURL, "BTP_CREDSTORE_URL"),
				Namespace:       resolveString(data.Credstore.Namespace, "BTP_CREDSTORE_NAMESPACE"),
				UserAgent:       buildUserAgent(req.TerraformVersion),
				Auth:            authCfg,
				ServerPublicKey: resolveString(data.Credstore.ServerPublicKey, ""),
			}
			if !data.Credstore.Timeout.IsNull() && !data.Credstore.Timeout.IsUnknown() {
				credstoreCfg.Timeout = time.Duration(data.Credstore.Timeout.ValueInt64()) * time.Second
			}

			credstoreClient, err := credstoreclient.NewCredstoreClientFacade(credstoreCfg)
			if err != nil {
				resp.Diagnostics.AddError("Failed to Initialize Credential Store Client", fmt.Sprintf("Could not build the Credential Store HTTP client: %s", err))
				return
			}
			clients.Credstore = credstoreClient
		}
	}

	resp.ResourceData = clients
	resp.DataSourceData = clients
	resp.ListResourceData = clients
	resp.ActionData = clients
}

// servicePackages is the single service registry.
// To add a service: implement the pattern and append here.
func servicePackages() []interface {
	Resources(context.Context) []func() resource.Resource
	DataSources(context.Context) []func() datasource.DataSource
	ListResources(context.Context) []func() list.ListResource
	Actions(context.Context) []func() action.Action
} {
	return []interface {
		Resources(context.Context) []func() resource.Resource
		DataSources(context.Context) []func() datasource.DataSource
		ListResources(context.Context) []func() list.ListResource
		Actions(context.Context) []func() action.Action
	}{
		cicd.ServicePackage{},
		ctms.ServicePackage{},
		credstore.ServicePackage{},
	}
}

func (p *btpServicesProvider) Resources(ctx context.Context) []func() resource.Resource {
	var all []func() resource.Resource
	for _, pkg := range servicePackages() {
		all = append(all, pkg.Resources(ctx)...)
	}
	return all
}

func (p *btpServicesProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	var all []func() datasource.DataSource
	for _, pkg := range servicePackages() {
		all = append(all, pkg.DataSources(ctx)...)
	}
	return all
}

func (p *btpServicesProvider) ListResources(ctx context.Context) []func() list.ListResource {
	var all []func() list.ListResource
	for _, pkg := range servicePackages() {
		all = append(all, pkg.ListResources(ctx)...)
	}
	return all
}

func (p *btpServicesProvider) Actions(ctx context.Context) []func() action.Action {
	var all []func() action.Action
	for _, pkg := range servicePackages() {
		all = append(all, pkg.Actions(ctx)...)
	}
	return all
}

// buildUserAgent constructs the User-Agent header value:
//
//	Terraform/<tfVersion> terraform-provider-btp-services/<providerVersion> [<custom>]
//
// The optional custom suffix is read from BTP_SERVICE_USER_AGENT_SUFFIX.
func buildUserAgent(tfVersion string) string {
	base := fmt.Sprintf("Terraform/%s terraform-provider-btp-services/%s", tfVersion, version.ProviderVersion)
	if custom := strings.TrimSpace(os.Getenv("BTP_SERVICE_USER_AGENT_SUFFIX")); custom != "" {
		return base + " " + custom
	}
	return base
}
