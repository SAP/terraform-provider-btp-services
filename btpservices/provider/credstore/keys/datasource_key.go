package keys

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
)

var _ datasource.DataSource = &keyDataSource{}
var _ datasource.DataSourceWithConfigure = &keyDataSource{}

func NewKeyDataSource() datasource.DataSource {
	return &keyDataSource{}
}

type keyDataSource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (d *keyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_key", req.ProviderTypeName)
}

func (d *keyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads a key credential from the SAP BTP Credential Store by name. The value is returned as a base64 encoded string.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the key credential to read.",
				Required:            true,
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "The key value as a base64 encoded string.",
				Computed:            true,
				Sensitive:           true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Credential status: `\"enabled\"` or `\"disabled\"`.",
				Computed:            true,
			},
			"modified_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp of the last modification.",
				Computed:            true,
			},
		},
	}
}

func (d *keyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	clients, ok := req.ProviderData.(*shared.ProviderClients)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Provider Data Type", fmt.Sprintf("Expected *shared.ProviderClients, got: %T", req.ProviderData))
		return
	}
	if clients.Credstore == nil {
		resp.Diagnostics.AddError("Missing Credential Store Configuration", "A credstore{} block must be configured in the provider to use Credential Store data sources.")
		return
	}
	d.cli = clients.Credstore
}

func (d *keyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config keyDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := d.cli.Keys.Get(ctx, config.Name.ValueString())
	if err != nil {
		if credstoremodels.IsNotFound(err) {
			resp.Diagnostics.AddError("Key Credential Not Found", fmt.Sprintf("No key credential found with name %q.", config.Name.ValueString()))
			return
		}
		resp.Diagnostics.AddError("Error Reading Key Credential", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, keyDSValueFrom(*result))...)
}
