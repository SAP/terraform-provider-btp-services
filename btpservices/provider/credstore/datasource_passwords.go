package credstoreprovider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
)

var _ datasource.DataSource = &passwordsDataSource{}
var _ datasource.DataSourceWithConfigure = &passwordsDataSource{}

func NewPasswordsDataSource() datasource.DataSource {
	return &passwordsDataSource{}
}

type passwordsDataSource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (d *passwordsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_passwords", req.ProviderTypeName)
}

func (d *passwordsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all password credentials in the SAP BTP Credential Store namespace.",
		Attributes: map[string]schema.Attribute{
			"values": schema.ListNestedAttribute{
				MarkdownDescription: "The list of password credential names in the namespace.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: "The credential name.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *passwordsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *passwordsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.cli.Passwords.List(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error Listing Password Credentials", err.Error())
		return
	}

	values, diags := credstoreListItemsFrom(ctx, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, credstoreListDSModel{Values: values})...)
}
