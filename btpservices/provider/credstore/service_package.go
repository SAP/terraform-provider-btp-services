package credstoreprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/SAP/terraform-provider-btp-services/btpservices/provider/credstore/keys"
	"github.com/SAP/terraform-provider-btp-services/btpservices/provider/credstore/keyrings"
	"github.com/SAP/terraform-provider-btp-services/btpservices/provider/credstore/passwords"
)

// ServicePackage wires all Credential Store resources and data sources into the provider.
type ServicePackage struct{}

func (s ServicePackage) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		passwords.NewPasswordResource,
		keys.NewKeyResource,
		keyrings.NewKeyringResource,
	}
}

func (s ServicePackage) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		passwords.NewPasswordDataSource,
		keys.NewKeyDataSource,
		keyrings.NewKeyringDataSource,
		passwords.NewPasswordsDataSource,
		keys.NewKeysDataSource,
		keyrings.NewKeyringsDataSource,
	}
}

func (s ServicePackage) ListResources(_ context.Context) []func() list.ListResource {
	return []func() list.ListResource{}
}

func (s ServicePackage) Actions(_ context.Context) []func() action.Action {
	return []func() action.Action{}
}
