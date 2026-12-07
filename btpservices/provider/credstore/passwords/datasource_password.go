package passwords

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
)

var _ datasource.DataSource = &passwordDataSource{}
var _ datasource.DataSourceWithConfigure = &passwordDataSource{}

func NewPasswordDataSource() datasource.DataSource {
	return &passwordDataSource{}
}

type passwordDataSource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (d *passwordDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_password", req.ProviderTypeName)
}

func (d *passwordDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads a password credential from the SAP BTP Credential Store by name.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the password credential to read.",
				Required:            true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Username associated with the password credential.",
				Computed:            true,
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "The password value.",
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

func (d *passwordDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *passwordDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config passwordDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := d.cli.Passwords.Get(ctx, config.Name.ValueString())
	if err != nil {
		if credstoremodels.IsNotFound(err) {
			resp.Diagnostics.AddError("Password Credential Not Found", fmt.Sprintf("No password credential found with name %q.", config.Name.ValueString()))
			return
		}
		resp.Diagnostics.AddError("Error Reading Password Credential", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, passwordDSValueFrom(*result))...)
}
