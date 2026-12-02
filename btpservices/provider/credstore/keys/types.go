package keys

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
)

type keyResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Value      types.String `tfsdk:"value"`
	Status     types.String `tfsdk:"status"`
	ModifiedAt types.String `tfsdk:"modified_at"`
}

func keyResourceValueFrom(v credstoremodels.KeyCredential) keyResourceModel {
	return keyResourceModel{
		ID:         types.StringValue(v.Name),
		Name:       types.StringValue(v.Name),
		Value:      types.StringValue(v.Value),
		Status:     types.StringValue(v.Status),
		ModifiedAt: types.StringValue(v.ModifiedAt),
	}
}

func (m keyResourceModel) toCreateRequest() credstoremodels.CreateKeyRequest {
	return credstoremodels.CreateKeyRequest{
		Name:   m.Name.ValueString(),
		Value:  m.Value.ValueString(),
		Status: m.Status.ValueString(),
	}
}

// keyDSModel is used by the single-credential data source.
type keyDSModel struct {
	Name       types.String `tfsdk:"name"`
	Value      types.String `tfsdk:"value"`
	Status     types.String `tfsdk:"status"`
	ModifiedAt types.String `tfsdk:"modified_at"`
}

func keyDSValueFrom(v credstoremodels.KeyCredential) keyDSModel {
	return keyDSModel{
		Name:       types.StringValue(v.Name),
		Value:      types.StringValue(v.Value),
		Status:     types.StringValue(v.Status),
		ModifiedAt: types.StringValue(v.ModifiedAt),
	}
}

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
