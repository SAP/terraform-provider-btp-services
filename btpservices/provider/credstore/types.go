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
// Keyring
// ---------------------------------------------------------------------------

type keyringResourceModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Status          types.String `tfsdk:"status"`
	Length          types.Int64  `tfsdk:"length"`
	RotationPeriod  types.Int64  `tfsdk:"rotation_period"`
	Exportable      types.Bool   `tfsdk:"exportable"`
	ActiveVersionID types.Int64  `tfsdk:"active_version_id"`
	ModifiedAt      types.String `tfsdk:"modified_at"`
}

func keyringResourceValueFrom(v credstoremodels.KeyringCredential) keyringResourceModel {
	return keyringResourceModel{
		ID:              types.StringValue(v.Name),
		Name:            types.StringValue(v.Name),
		Status:          types.StringValue(v.Status),
		Length:          types.Int64Value(int64(v.Length)),
		RotationPeriod:  types.Int64Value(int64(v.Rotation.Period)),
		Exportable:      types.BoolValue(v.Exportable),
		ActiveVersionID: types.Int64Value(int64(v.ActiveVersionID)),
		ModifiedAt:      types.StringValue(v.ModifiedAt),
	}
}

func (m keyringResourceModel) toCreateRequest() credstoremodels.CreateKeyringRequest {
	req := credstoremodels.CreateKeyringRequest{
		Name:       m.Name.ValueString(),
		Status:     m.Status.ValueString(),
		Length:     int(m.Length.ValueInt64()),
		Exportable: m.Exportable.ValueBool(),
	}
	if !m.RotationPeriod.IsNull() && !m.RotationPeriod.IsUnknown() {
		req.Rotation = &credstoremodels.KeyringRotationRequest{
			Period: int(m.RotationPeriod.ValueInt64()),
		}
	}
	return req
}

// keyringDSModel is used by the single-credential data source.
type keyringDSModel struct {
	Name            types.String `tfsdk:"name"`
	Status          types.String `tfsdk:"status"`
	Length          types.Int64  `tfsdk:"length"`
	RotationPeriod  types.Int64  `tfsdk:"rotation_period"`
	Exportable      types.Bool   `tfsdk:"exportable"`
	ActiveVersionID types.Int64  `tfsdk:"active_version_id"`
	ModifiedAt      types.String `tfsdk:"modified_at"`
}

func keyringDSValueFrom(v credstoremodels.KeyringCredential) keyringDSModel {
	return keyringDSModel{
		Name:            types.StringValue(v.Name),
		Status:          types.StringValue(v.Status),
		Length:          types.Int64Value(int64(v.Length)),
		RotationPeriod:  types.Int64Value(int64(v.Rotation.Period)),
		Exportable:      types.BoolValue(v.Exportable),
		ActiveVersionID: types.Int64Value(int64(v.ActiveVersionID)),
		ModifiedAt:      types.StringValue(v.ModifiedAt),
	}
}

// ---------------------------------------------------------------------------
// List data source (shared by passwords, keys, keyrings)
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
