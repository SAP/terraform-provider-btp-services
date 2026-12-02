package passwords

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

var _ resource.Resource = &passwordResource{}
var _ resource.ResourceWithConfigure = &passwordResource{}
var _ resource.ResourceWithImportState = &passwordResource{}

func NewPasswordResource() resource.Resource {
	return &passwordResource{}
}

type passwordResource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (r *passwordResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_password", req.ProviderTypeName)
}

func (r *passwordResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a password credential in the SAP BTP Credential Store.",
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
			"username": schema.StringAttribute{
				MarkdownDescription: "Username associated with the password credential.",
				Required:            true,
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "The password value. Stored in Terraform state as a sensitive value.",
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

func (r *passwordResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *passwordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan passwordResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Passwords.Create(ctx, plan.toCreateRequest())
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Password Credential", err.Error())
		return
	}

	// API returns the value on create — preserve from plan if API response is empty.
	state := passwordResourceValueFrom(*result)
	if state.Value.ValueString() == "" {
		state.Value = plan.Value
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *passwordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state passwordResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Passwords.Get(ctx, state.Name.ValueString())
	if err != nil {
		if credstoremodels.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Password Credential", err.Error())
		return
	}

	updated := passwordResourceValueFrom(*result)
	// Preserve prior state value if API returns empty (e.g. value was not changed).
	if updated.Value.ValueString() == "" {
		updated.Value = state.Value
	}
	// Preserve username from prior state if API returns it empty (e.g. when credential is disabled).
	if updated.Username.ValueString() == "" {
		updated.Username = state.Username
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, updated)...)
}

func (r *passwordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan passwordResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Passwords.Update(ctx, plan.toCreateRequest())
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Password Credential", err.Error())
		return
	}

	updated := passwordResourceValueFrom(*result)
	if updated.Value.ValueString() == "" {
		updated.Value = plan.Value
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, updated)...)
}

func (r *passwordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state passwordResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.cli.Passwords.Delete(ctx, state.Name.ValueString()); err != nil {
		if !credstoremodels.IsNotFound(err) {
			resp.Diagnostics.AddError("Error Deleting Password Credential", err.Error())
		}
	}
}

func (r *passwordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	result, err := r.cli.Passwords.Get(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Importing Password Credential", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, passwordResourceValueFrom(*result))...)
}
