package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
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

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &TeoFunction121702Resource{}
	_ resource.ResourceWithImportState = &TeoFunction121702Resource{}
)

// NewTeoFunction121702Resource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTeoFunction121702Resource() resource.Resource {
	return &TeoFunction121702Resource{}
}

// TeoFunction121702Resource implements resource.Resource for
// tencentcloud_teo_function_1217_02.
//
// The create API returns the function id, while the describe, modify and
// delete APIs all address a function by the pair (zone id, function id), so
// the Terraform state id is the composite id `zone_id#function_id`.
type TeoFunction121702Resource struct {
	fw.ResourceWithConfigure
}

// TeoFunction121702ResourceModel maps the schema attributes; each attribute
// appears exactly once.
type TeoFunction121702ResourceModel struct {
	Id      types.String `tfsdk:"id"`
	ZoneId  types.String `tfsdk:"zone_id"`
	Name    types.String `tfsdk:"name"`
	Content types.String `tfsdk:"content"`
	Remark  types.String `tfsdk:"remark"`
}

func (r *TeoFunction121702Resource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_function_1217_02"
}

func (r *TeoFunction121702Resource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TEO function.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format `zone_id#function_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Zone ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Function name, which can contain up to 30 characters, including lowercase letters, digits, and hyphens. It should start and end with a digit or a letter.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"content": schema.StringAttribute{
				Required:    true,
				Description: "Function content, which currently only supports JavaScript code. Its maximum size is 5 MB.",
			},
			"remark": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Function description, which can contain up to 60 characters.",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *TeoFunction121702Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeoFunction121702ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createFunctionRequest := teov20220901.NewCreateFunctionRequest()
	createFunctionRequest.ZoneId = fwHelper.StringPointerFromValue(plan.ZoneId)
	createFunctionRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createFunctionRequest.Content = fwHelper.StringPointerFromValue(plan.Content)
	createFunctionRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)

	service := NewTeoService(r.Client())

	functionId, err := service.CreateTeoFunction(ctx, createFunctionRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TEO function",
			fmt.Sprintf("CreateFunction failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if functionId == "" {
		resp.Diagnostics.AddError(
			"Error creating TEO function",
			"CreateFunction returned an empty function id.",
		)

		return
	}

	zoneId := plan.ZoneId.ValueString()
	plan.Id = types.StringValue(fwHelper.IdFormat(zoneId, functionId))

	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values. Two copies: `plan` is normalized (unknown -> null) and
	// persisted below ONLY to leave a destroyable resource in state on a
	// partial failure; the final state is written from `planned` after
	// applyTeoFunction121702ReadBack fills the unknowns from the read-back.
	planned := plan
	normalizeTeoFunction121702ComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.String(zoneId)
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}
	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO function after create", err.Error())
		return
	}

	item := findTeoFunction121702(functions, functionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"TEO function not readable after create",
			fmt.Sprintf("function %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	// The apply path merges the read-back into the PLANNED model: known
	// planned values stay verbatim, only unknown ones adopt the cloud value.
	applyTeoFunction121702ReadBack(ctx, &planned, item, zoneId, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TeoFunction121702Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeoFunction121702ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("TEO function id must be in the format `zone_id#function_id`: %v", err),
		)

		return
	}
	zoneId := parts[0]
	functionId := parts[1]

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.String(zoneId)
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}

	service := NewTeoService(r.Client())

	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO function", err.Error())
		return
	}

	item := findTeoFunction121702(functions, functionId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TEO function %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTeoFunction121702Model(ctx, &state, item, zoneId)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Only content and remark are covered
// by ModifyFunction; every other configurable attribute carries a replace
// modifier in the schema.
func (r *TeoFunction121702Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeoFunction121702ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TeoFunction121702ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("TEO function id must be in the format `zone_id#function_id`: %v", err),
		)

		return
	}
	zoneId := parts[0]
	functionId := parts[1]

	service := NewTeoService(r.Client())

	// Call the write API ONLY when an attribute it covers changed. A planned
	// UNKNOWN value is NOT a change: the framework marks a config-omitted
	// Optional+Computed attribute unknown whenever the plan changes, and
	// unknown never Equal()s the known prior state.
	if !plan.Content.Equal(state.Content) || (!plan.Remark.IsUnknown() && !plan.Remark.Equal(state.Remark)) {
		modifyFunctionRequest := teov20220901.NewModifyFunctionRequest()
		modifyFunctionRequest.ZoneId = fwHelper.String(zoneId)
		modifyFunctionRequest.FunctionId = fwHelper.String(functionId)
		modifyFunctionRequest.Content = fwHelper.StringPointerFromValue(plan.Content)
		modifyFunctionRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)

		if err := service.ModifyTeoFunction(ctx, modifyFunctionRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TEO function",
				fmt.Sprintf("ModifyFunction failed: %v", err),
			)

			return
		}
	}

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.String(zoneId)
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}
	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO function after update", err.Error())
		return
	}

	item := findTeoFunction121702(functions, functionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"TEO function not readable after update",
			fmt.Sprintf("function %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	plan.ZoneId = state.ZoneId
	plan.Name = state.Name
	// The apply-path merge, NOT the Read-time refresh: known planned values
	// stay verbatim, only unknown ones adopt the cloud value.
	applyTeoFunction121702ReadBack(ctx, &plan, item, zoneId, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *TeoFunction121702Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeoFunction121702ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("TEO function id must be in the format `zone_id#function_id`: %v", err),
		)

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
			"Error deleting TEO function",
			fmt.Sprintf("DeleteFunction failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `zone_id#function_id`.
func (r *TeoFunction121702Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("TEO function id must be in the format `zone_id#function_id`: %v", err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone_id"), parts[0])...)
}

// refreshTeoFunction121702Model copies cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes visible.
// It is NEVER called from the apply path — Create/Update use
// applyTeoFunction121702ReadBack (plan-equality merge).
func refreshTeoFunction121702Model(ctx context.Context, m *TeoFunction121702ResourceModel, item *teov20220901.Function, zoneId string) diag.Diagnostics {
	if item == nil {
		return nil
	}

	m.ZoneId = fwHelper.StringValueOrPrev(item.ZoneId, m.ZoneId)
	m.Name = fwHelper.StringValueOrPrev(teoFunction121702Name(item.Name, zoneId), m.Name)
	m.Content = fwHelper.StringValueOrPrev(item.Content, m.Content)
	m.Remark = fwHelper.StringValueOrPrev(item.Remark, m.Remark)

	return nil
}

// applyTeoFunction121702ReadBack merges the post-write read-back into the
// PLANNED model for Create and Update. A KNOWN planned value stays VERBATIM;
// an UNKNOWN planned value adopts the cloud value.
func applyTeoFunction121702ReadBack(ctx context.Context, m *TeoFunction121702ResourceModel, item *teov20220901.Function, zoneId string, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Remark.IsUnknown() {
		m.Remark = fwHelper.StringPointerValueOrNull(item.Remark)
	}
}

// normalizeTeoFunction121702ComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeTeoFunction121702ComputedUnknowns(m *TeoFunction121702ResourceModel) {
	if m.Remark.IsUnknown() {
		m.Remark = types.StringNull()
	}
}

// teoFunction121702Name strips the `-<zone_id>` suffix the cloud appends to
// the stored function name, so the refreshed value stays comparable with the
// configured name. It mirrors the behaviour of tencentcloud_teo_function.
func teoFunction121702Name(name *string, zoneId string) *string {
	if name == nil {
		return nil
	}

	original := ParseTeoFunctionOriginalName(*name, zoneId)

	return &original
}

// findTeoFunction121702 picks this resource's own item from a describe list.
func findTeoFunction121702(functions []*teov20220901.Function, functionId string) *teov20220901.Function {
	for _, f := range functions {
		if f.FunctionId != nil && *f.FunctionId == functionId {
			return f
		}
	}

	return nil
}
