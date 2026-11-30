package credstoreprovider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
)

var _ datasource.DataSource = &keyringDataSource{}
var _ datasource.DataSourceWithConfigure = &keyringDataSource{}

func NewKeyringDataSource() datasource.DataSource {
	return &keyringDataSource{}
}

type keyringDataSource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (d *keyringDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_keyring", req.ProviderTypeName)
}

func (d *keyringDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads a keyring credential from the SAP BTP Credential Store by name.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the keyring credential to read.",
				Required:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Keyring status: `\"enabled\"` or `\"disabled\"`.",
				Computed:            true,
			},
			"length": schema.Int64Attribute{
				MarkdownDescription: "Key length in bytes.",
				Computed:            true,
			},
			"rotation_period": schema.Int64Attribute{
				MarkdownDescription: "Auto-rotation interval in days.",
				Computed:            true,
			},
			"exportable": schema.BoolAttribute{
				MarkdownDescription: "Whether the keyring key material can be exported.",
				Computed:            true,
			},
			"active_version_id": schema.Int64Attribute{
				MarkdownDescription: "The currently active key version ID.",
				Computed:            true,
			},
			"modified_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp of the last modification.",
				Computed:            true,
			},
		},
	}
}

func (d *keyringDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *keyringDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config keyringDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := d.cli.Keyrings.Get(ctx, config.Name.ValueString())
	if err != nil {
		if credstoremodels.IsNotFound(err) {
			resp.Diagnostics.AddError("Keyring Credential Not Found", fmt.Sprintf("No keyring credential found with name %q.", config.Name.ValueString()))
			return
		}
		resp.Diagnostics.AddError("Error Reading Keyring Credential", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, keyringDSValueFrom(*result))...)
}
