package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions.
var (
	_ resource.ResourceWithConfigure   = &TeoFunctionResource{}
	_ resource.ResourceWithImportState = &TeoFunctionResource{}
)

// NewTeoFunctionResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTeoFunctionResource() resource.Resource {
	return &TeoFunctionResource{}
}

// TeoFunctionResource implements resource.Resource for
// tencentcloud_teo_function_1203.
type TeoFunctionResource struct {
	fw.ResourceWithConfigure
}

// TeoFunctionResourceModel maps the schema attributes.
type TeoFunctionResourceModel struct {
	Id         types.String `tfsdk:"id"`
	ZoneId     types.String `tfsdk:"zone_id"`
	Name       types.String `tfsdk:"name"`
	Content    types.String `tfsdk:"content"`
	Remark     types.String `tfsdk:"remark"`
	FunctionId types.String `tfsdk:"function_id"`
}

func (r *TeoFunctionResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_function_1203"
}

func (r *TeoFunctionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an EdgeOne edge function.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the form `zone_id#function_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"function_id": schema.StringAttribute{
				Computed:    true,
				Description: "Function ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Function name. It can only contain lowercase letters, digits and hyphens, must start and end with a digit or a letter, and supports a maximum of 30 characters. It cannot be modified after creation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"content": schema.StringAttribute{
				Required:    true,
				Description: "Function content. Currently only JavaScript code is supported, with a maximum size of 5 MB.",
			},
			"remark": schema.StringAttribute{
				Optional:    true,
				Description: "Function description, with a maximum of 60 characters.",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *TeoFunctionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeoFunctionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	zoneId := plan.ZoneId.ValueString()

	createFunctionRequest := teov20220901.NewCreateFunctionRequest()
	createFunctionRequest.ZoneId = plan.ZoneId.ValueStringPointer()
	createFunctionRequest.Name = plan.Name.ValueStringPointer()
	createFunctionRequest.Content = plan.Content.ValueStringPointer()
	if !plan.Remark.IsNull() && !plan.Remark.IsUnknown() {
		createFunctionRequest.Remark = plan.Remark.ValueStringPointer()
	}

	service := NewTeoService(r.Client())

	functionId, err := service.CreateTeoFunction(ctx, createFunctionRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating EdgeOne function",
			fmt.Sprintf("CreateFunction failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if functionId == "" {
		resp.Diagnostics.AddError(
			"Error creating EdgeOne function",
			"CreateFunction returned an empty function id.",
		)

		return
	}

	// The zone id is required by every subsequent API call, so the resource
	// identity is the composite `zone_id#function_id`.
	plan.Id = types.StringValue(fwHelper.IdFormat(zoneId, functionId))
	plan.FunctionId = types.StringValue(functionId)

	normalizeTeoFunctionComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := r.read(ctx, zoneId, functionId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading EdgeOne function after create", err.Error())
		return
	}
	if item == nil {
		resp.Diagnostics.AddError(
			"EdgeOne function not readable after create",
			fmt.Sprintf("function %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	r.refreshModel(&plan, item, zoneId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TeoFunctionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeoFunctionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}
	zoneId := parts[0]
	functionId := parts[1]

	item, err := r.read(ctx, zoneId, functionId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading EdgeOne function", err.Error())
		return
	}

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays inline here: a shared
	// refresh helper would be followed by an unconditional State.Set that
	// overwrites the removal.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("EdgeOne function %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.ZoneId = types.StringValue(zoneId)
	state.FunctionId = fwHelper.StringValueOrPrev(item.FunctionId, state.FunctionId)
	r.refreshModel(&state, item, zoneId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *TeoFunctionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeoFunctionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TeoFunctionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}
	zoneId := parts[0]
	functionId := parts[1]

	service := NewTeoService(r.Client())

	// ModifyFunction is the only write API and it covers `content` and
	// `remark`; every other attribute is RequiresReplace. Skip the call when
	// none of those two changed (a plan that only differs in the composite id
	// bookkeeping must not produce a no-change request), the read-back below
	// runs either way.
	if !plan.Content.Equal(state.Content) || !plan.Remark.Equal(state.Remark) {
		// ModifyFunction documents that an omitted value keeps the previous
		// configuration, so removing `remark` from the configuration cannot be
		// expressed through this API. Reject it loudly instead of silently
		// keeping a stale value (which would also fail the post-apply
		// consistency check).
		if plan.Remark.IsNull() && !state.Remark.IsNull() {
			resp.Diagnostics.AddError(
				"Clear semantics of remark is not supported",
				"ModifyFunction keeps the previous value when `remark` is omitted, so removing `remark` "+
					"from the configuration cannot be applied. Keep the attribute in the configuration or "+
					"set it to an empty string instead.",
			)

			return
		}

		modifyFunctionRequest := teov20220901.NewModifyFunctionRequest()
		modifyFunctionRequest.ZoneId = fwHelper.String(zoneId)
		modifyFunctionRequest.FunctionId = fwHelper.String(functionId)
		if !plan.Content.IsNull() && !plan.Content.IsUnknown() {
			modifyFunctionRequest.Content = plan.Content.ValueStringPointer()
		}
		if !plan.Remark.IsNull() && !plan.Remark.IsUnknown() {
			modifyFunctionRequest.Remark = plan.Remark.ValueStringPointer()
		}

		if err := service.ModifyTeoFunction(ctx, modifyFunctionRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating EdgeOne function",
				fmt.Sprintf("ModifyFunction failed: %v", err),
			)

			return
		}
	}

	item, err := r.read(ctx, zoneId, functionId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading EdgeOne function after update", err.Error())
		return
	}
	if item == nil {
		resp.Diagnostics.AddError(
			"EdgeOne function not readable after update",
			fmt.Sprintf("function %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	plan.ZoneId = types.StringValue(zoneId)
	plan.FunctionId = fwHelper.StringValueOrPrev(item.FunctionId, state.FunctionId)
	r.refreshModel(&plan, item, zoneId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *TeoFunctionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeoFunctionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}
	zoneId := parts[0]
	functionId := parts[1]

	deleteFunctionRequest := teov20220901.NewDeleteFunctionRequest()
	deleteFunctionRequest.ZoneId = fwHelper.String(zoneId)
	deleteFunctionRequest.FunctionId = fwHelper.String(functionId)

	service := NewTeoService(r.Client())
	if err := service.DeleteTeoFunction(ctx, deleteFunctionRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting EdgeOne function",
			fmt.Sprintf("DeleteFunction failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `zone_id#function_id`.
func (r *TeoFunctionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("function_id"), parts[1])...)
}

// read queries the single function identified by zoneId/functionId. A nil
// result means the function does not exist any more.
func (r *TeoFunctionResource) read(ctx context.Context, zoneId, functionId string) (*teov20220901.Function, error) {
	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.String(zoneId)
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}

	service := NewTeoService(r.Client())

	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		return nil, err
	}

	return teoFunctionFindById(functions, functionId), nil
}

// refreshModel copies cloud-owned fields into the model.
//
// `name` is Required and immutable, so the cloud-reported value is only
// accepted after stripping the `-<zone_id>` suffix the API appends to the
// stored function name (same normalisation the SDKv2 reference of this
// product applies); without it every plan would show a spurious rename.
func (r *TeoFunctionResource) refreshModel(m *TeoFunctionResourceModel, item *teov20220901.Function, zoneId string) {
	if item == nil {
		return
	}

	m.Name = fwHelper.StringValueOrPrev(teoFunctionOriginalName(item.Name, zoneId), m.Name)
	m.Content = fwHelper.StringValueOrPrev(item.Content, m.Content)
	m.Remark = fwHelper.StringValueOrPrev(item.Remark, m.Remark)
}

// normalizeTeoFunctionComputedUnknowns rewrites unknown computed attributes to
// null so the model can be persisted into state before the read-back fills them
// with the cloud-side values.
func normalizeTeoFunctionComputedUnknowns(m *TeoFunctionResourceModel) {
	if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if m.FunctionId.IsUnknown() {
		m.FunctionId = types.StringNull()
	}
}

// teoFunctionFindById picks this resource's own item out of a describe list.
func teoFunctionFindById(functions []*teov20220901.Function, functionId string) *teov20220901.Function {
	for _, item := range functions {
		if item != nil && item.FunctionId != nil && *item.FunctionId == functionId {
			return item
		}
	}

	return nil
}

// teoFunctionOriginalName strips the `-<zoneId>` suffix the cloud appends to
// the stored function name, restoring the value the practitioner configured.
func teoFunctionOriginalName(cloudName *string, zoneId string) *string {
	if cloudName == nil {
		return nil
	}

	suffix := "-" + zoneId
	name := *cloudName
	if idx := len(name) - len(suffix); idx >= 0 && name[idx:] == suffix {
		name = name[:idx]
	}

	return fwHelper.String(name)
}
