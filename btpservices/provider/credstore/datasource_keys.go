package credstoreprovider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
)

var _ datasource.DataSource = &keysDataSource{}
var _ datasource.DataSourceWithConfigure = &keysDataSource{}

func NewKeysDataSource() datasource.DataSource {
	return &keysDataSource{}
}

type keysDataSource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (d *keysDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_keys", req.ProviderTypeName)
}

func (d *keysDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all key credentials in the SAP BTP Credential Store namespace.",
		Attributes: map[string]schema.Attribute{
			"values": schema.ListNestedAttribute{
				MarkdownDescription: "The list of key credential names in the namespace.",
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

func (d *keysDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *keysDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.cli.Keys.List(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error Listing Key Credentials", err.Error())
		return
	}

	values, diags := credstoreListItemsFrom(ctx, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, credstoreListDSModel{Values: values})...)
}
