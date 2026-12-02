package credstoreprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
)

// ---------------------------------------------------------------------------
// Password
// ---------------------------------------------------------------------------

type passwordResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Username   types.String `tfsdk:"username"`
	Value      types.String `tfsdk:"value"`
	ModifiedAt types.String `tfsdk:"modified_at"`
}

func passwordResourceValueFrom(v credstoremodels.PasswordCredential) passwordResourceModel {
	return passwordResourceModel{
		ID:         types.StringValue(v.Name),
		Name:       types.StringValue(v.Name),
		Username:   types.StringValue(v.Username),
		Value:      types.StringValue(v.Value),
		ModifiedAt: types.StringValue(v.ModifiedAt),
	}
}

func (m passwordResourceModel) toCreateRequest() credstoremodels.CreatePasswordRequest {
	return credstoremodels.CreatePasswordRequest{
		Name:     m.Name.ValueString(),
		Username: m.Username.ValueString(),
		Value:    m.Value.ValueString(),
	}
}

// passwordDSModel is used by the single-credential data source.
type passwordDSModel struct {
	Name       types.String `tfsdk:"name"`
	Username   types.String `tfsdk:"username"`
	Value      types.String `tfsdk:"value"`
	ModifiedAt types.String `tfsdk:"modified_at"`
}

func passwordDSValueFrom(v credstoremodels.PasswordCredential) passwordDSModel {
	return passwordDSModel{
		Name:       types.StringValue(v.Name),
		Username:   types.StringValue(v.Username),
		Value:      types.StringValue(v.Value),
		ModifiedAt: types.StringValue(v.ModifiedAt),
	}
}

// ---------------------------------------------------------------------------
// Key
// ---------------------------------------------------------------------------

type keyResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Value      types.String `tfsdk:"value"`
	ModifiedAt types.String `tfsdk:"modified_at"`
}

func keyResourceValueFrom(v credstoremodels.KeyCredential) keyResourceModel {
	return keyResourceModel{
		ID:         types.StringValue(v.Name),
		Name:       types.StringValue(v.Name),
		Value:      types.StringValue(v.Value),
		ModifiedAt: types.StringValue(v.ModifiedAt),
	}
}

func (m keyResourceModel) toCreateRequest() credstoremodels.CreateKeyRequest {
	return credstoremodels.CreateKeyRequest{
		Name:  m.Name.ValueString(),
		Value: m.Value.ValueString(),
	}
}

// keyDSModel is used by the single-credential data source.
type keyDSModel struct {
	Name       types.String `tfsdk:"name"`
	Value      types.String `tfsdk:"value"`
	ModifiedAt types.String `tfsdk:"modified_at"`
}

func keyDSValueFrom(v credstoremodels.KeyCredential) keyDSModel {
	return keyDSModel{
		Name:       types.StringValue(v.Name),
		Value:      types.StringValue(v.Value),
		ModifiedAt: types.StringValue(v.ModifiedAt),
	}
}

// ---------------------------------------------------------------------------
// List data source (shared by passwords and keys — keyrings now has its own)
// ---------------------------------------------------------------------------

type credstoreListDSModel struct {
	Values types.List `tfsdk:"values"`
}

var credstoreListItemType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"name": types.StringType,
	},
}

func credstoreListItemsFrom(ctx context.Context, items []credstoremodels.CredentialListItem) (types.List, diag.Diagnostics) {
	objs := make([]attr.Value, len(items))
	for i, item := range items {
		obj, diags := types.ObjectValue(
			credstoreListItemType.AttrTypes,
			map[string]attr.Value{
				"name": types.StringValue(item.Name),
			},
		)
		if diags.HasError() {
			return types.ListNull(credstoreListItemType), diags
		}
		objs[i] = obj
	}
	return types.ListValue(credstoreListItemType, objs)
}
