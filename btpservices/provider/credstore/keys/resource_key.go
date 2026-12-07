package keys

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"

	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
)

var _ resource.Resource = &keyResource{}
var _ resource.ResourceWithConfigure = &keyResource{}
var _ resource.ResourceWithImportState = &keyResource{}

func NewKeyResource() resource.Resource {
	return &keyResource{}
}

type keyResource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (r *keyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_key", req.ProviderTypeName)
}

func (r *keyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a key credential in the SAP BTP Credential Store. The value must be base64 encoded.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier assigned by the API.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Credential name. Changing this value forces a new resource.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "The key value as a base64 encoded string. Stored in Terraform state as a sensitive value.",
				Required:            true,
				Sensitive:           true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Credential status: `\"enabled\"` or `\"disabled\"`. Defaults to `\"enabled\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("enabled"),
			},
			"modified_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp of the last modification (set by the API).",
				Computed:            true,
			},
		},
	}
}

func (r *keyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	clients, ok := req.ProviderData.(*shared.ProviderClients)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Provider Data Type",
			fmt.Sprintf("Expected *shared.ProviderClients, got: %T", req.ProviderData),
		)
		return
	}
	if clients.Credstore == nil {
		resp.Diagnostics.AddError(
			"Missing Credential Store Configuration",
			"A credstore{} block must be configured in the provider to use Credential Store resources.",
		)
		return
	}
	r.cli = clients.Credstore
}

func (r *keyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan keyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Keys.Create(ctx, plan.toCreateRequest())
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Key Credential", err.Error())
		return
	}

	state := keyResourceValueFrom(*result)
	if state.Value.ValueString() == "" {
		state.Value = plan.Value
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *keyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state keyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Keys.Get(ctx, state.Name.ValueString())
	if err != nil {
		if credstoremodels.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Key Credential", err.Error())
		return
	}

	updated := keyResourceValueFrom(*result)
	if updated.Value.ValueString() == "" {
		updated.Value = state.Value
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, updated)...)
}

func (r *keyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan keyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Keys.Update(ctx, plan.toCreateRequest())
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Key Credential", err.Error())
		return
	}

	updated := keyResourceValueFrom(*result)
	if updated.Value.ValueString() == "" {
		updated.Value = plan.Value
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, updated)...)
}

func (r *keyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state keyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.cli.Keys.Delete(ctx, state.Name.ValueString()); err != nil {
		if !credstoremodels.IsNotFound(err) {
			resp.Diagnostics.AddError("Error Deleting Key Credential", err.Error())
		}
	}
}

func (r *keyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	result, err := r.cli.Keys.Get(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Importing Key Credential", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, keyResourceValueFrom(*result))...)
}
