package credstoreprovider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"

	credstoreclient "github.com/SAP/terraform-provider-btp-services/internal/credstore/client"
	credstoremodels "github.com/SAP/terraform-provider-btp-services/internal/credstore/models"
	"github.com/SAP/terraform-provider-btp-services/internal/shared"
)

var _ resource.Resource = &keyringResource{}
var _ resource.ResourceWithConfigure = &keyringResource{}
var _ resource.ResourceWithImportState = &keyringResource{}

func NewKeyringResource() resource.Resource {
	return &keyringResource{}
}

type keyringResource struct {
	cli *credstoreclient.CredstoreClientFacade
}

func (r *keyringResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_credstore_keyring", req.ProviderTypeName)
}

func (r *keyringResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a keyring credential in the SAP BTP Credential Store. " +
			"A keyring auto-generates and rotates its own key material — no value is stored in Terraform state. " +
			"**Note:** A keyring must be disabled for at least 7 days before it can be deleted.",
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
			"status": schema.StringAttribute{
				MarkdownDescription: "Keyring status: `\"enabled\"` or `\"disabled\"`. " +
					"Set to `\"disabled\"` to begin the 7-day countdown before the keyring can be deleted. " +
					"Defaults to `\"enabled\"`.",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("enabled"),
			},
			"length": schema.Int64Attribute{
				MarkdownDescription: "Key length in bytes. Defaults to 32 when not set.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"rotation_period": schema.Int64Attribute{
				MarkdownDescription: "Auto-rotation interval in days. Defaults to 180 when not set.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"exportable": schema.BoolAttribute{
				MarkdownDescription: "Whether the keyring key material can be exported. Defaults to false.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"active_version_id": schema.Int64Attribute{
				MarkdownDescription: "The currently active key version ID (set by the API).",
				Computed:            true,
			},
			"modified_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp of the last modification (set by the API).",
				Computed:            true,
			},
		},
	}
}

func (r *keyringResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *keyringResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan keyringResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Keyrings.Create(ctx, plan.toCreateRequest())
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Keyring Credential", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, keyringResourceValueFrom(*result))...)
}

func (r *keyringResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state keyringResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Keyrings.Get(ctx, state.Name.ValueString())
	if err != nil {
		if credstoremodels.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Keyring Credential", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, keyringResourceValueFrom(*result))...)
}

func (r *keyringResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan keyringResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.cli.Keyrings.Update(ctx, plan.toCreateRequest())
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Keyring Credential", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, keyringResourceValueFrom(*result))...)
}

func (r *keyringResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state keyringResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.cli.Keyrings.Delete(ctx, state.Name.ValueString()); err != nil {
		if credstoremodels.IsKeyringIneligible(err) {
			resp.Diagnostics.AddError(
				"Keyring Cannot Be Deleted Yet",
				fmt.Sprintf(
					"The SAP BTP Credential Store service enforces a mandatory 7-day waiting period before a keyring "+
						"can be permanently deleted. Keyring %q was either never disabled or was disabled less than 7 days ago.\n\n"+
						"To delete this keyring, follow these steps:\n"+
						"  1. Set `status = \"disabled\"` on this resource and run `terraform apply` to disable it.\n"+
						"  2. Wait at least 7 days.\n"+
						"  3. Remove this resource block from your configuration and run `terraform apply` (or run `terraform destroy`).\n\n"+
						"If you want to stop managing this keyring in Terraform without deleting it, run:\n"+
						"  terraform state rm %s",
					state.Name.ValueString(),
					fmt.Sprintf("btpservice_credstore_keyring.%s", state.Name.ValueString()),
				),
			)
			if result, getErr := r.cli.Keyrings.Get(ctx, state.Name.ValueString()); getErr == nil {
				resp.Diagnostics.Append(resp.State.Set(ctx, keyringResourceValueFrom(*result))...)
			}
			return
		}
		if !credstoremodels.IsNotFound(err) {
			resp.Diagnostics.AddError("Error Deleting Keyring Credential", err.Error())
		}
	}
}

func (r *keyringResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	result, err := r.cli.Keyrings.Get(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Importing Keyring Credential", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, keyringResourceValueFrom(*result))...)
}
