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
	_ resource.ResourceWithConfigure   = &TeoFunction121701Resource{}
	_ resource.ResourceWithImportState = &TeoFunction121701Resource{}
)

// NewTeoFunction121701Resource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTeoFunction121701Resource() resource.Resource {
	return &TeoFunction121701Resource{}
}

// TeoFunction121701Resource implements resource.Resource for
// tencentcloud_teo_function_1217_01.
type TeoFunction121701Resource struct {
	fw.ResourceWithConfigure
}

// TeoFunction121701ResourceModel maps the schema attributes.
type TeoFunction121701ResourceModel struct {
	Id         types.String `tfsdk:"id"`
	ZoneId     types.String `tfsdk:"zone_id"`
	FunctionId types.String `tfsdk:"function_id"`
	Name       types.String `tfsdk:"name"`
	Content    types.String `tfsdk:"content"`
	Remark     types.String `tfsdk:"remark"`
}

func (r *TeoFunction121701Resource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_function_1217_01"
}

func (r *TeoFunction121701Resource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an EdgeOne function.",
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
			"function_id": schema.StringAttribute{
				Computed:    true,
				Description: "Function ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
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
func (r *TeoFunction121701Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeoFunction121701ResourceModel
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

	functionId, err := service.CreateFunction(ctx, createFunctionRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating EdgeOne function",
			fmt.Sprintf("CreateFunction failed: %v", err),
		)

		return
	}

	// A nil id is an API failure, not an empty result. Never write an empty
	// id into state.
	if functionId == "" {
		resp.Diagnostics.AddError(
			"Error creating EdgeOne function",
			"CreateFunction returned an empty function id.",
		)

		return
	}

	// The resource identity is the composite `zone_id#function_id`: the
	// describe, modify and delete APIs all address the function by this pair,
	// and the function id alone is only unique within a zone.
	plan.Id = types.StringValue(fwHelper.IdFormat(plan.ZoneId.ValueString(), functionId))
	plan.FunctionId = types.StringValue(functionId)

	planned := plan
	normalizeTeoFunction121701ComputedUnknowns(&plan)

	// Persist the identity before reading back so that a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.String(plan.ZoneId.ValueString())
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}

	functions, err := service.DescribeFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading EdgeOne function after create", err.Error())
		return
	}

	item := findTeoFunction121701(functions, functionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"EdgeOne function not readable after create",
			fmt.Sprintf("function %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	applyTeoFunction121701ReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TeoFunction121701Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeoFunction121701ResourceModel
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

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.String(zoneId)
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}

	service := NewTeoService(r.Client())

	functions, err := service.DescribeFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading EdgeOne function", err.Error())
		return
	}

	item := findTeoFunction121701(functions, functionId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("EdgeOne function %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTeoFunction121701Model(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *TeoFunction121701Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeoFunction121701ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TeoFunction121701ResourceModel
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

	// ModifyFunction only accepts Content and Remark; Name is marked
	// RequiresReplace in the schema. A planned UNKNOWN value (the config-omitted
	// Optional+Computed remark) is NOT a change.
	if !plan.Content.Equal(state.Content) || (!plan.Remark.IsUnknown() && !plan.Remark.Equal(state.Remark)) {
		modifyFunctionRequest := teov20220901.NewModifyFunctionRequest()
		modifyFunctionRequest.ZoneId = fwHelper.String(zoneId)
		modifyFunctionRequest.FunctionId = fwHelper.String(functionId)
		modifyFunctionRequest.Content = fwHelper.StringPointerFromValue(plan.Content)
		modifyFunctionRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)

		if err := service.ModifyFunction(ctx, modifyFunctionRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating EdgeOne function",
				fmt.Sprintf("ModifyFunction failed: %v", err),
			)

			return
		}
	}

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.String(zoneId)
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}

	functions, err := service.DescribeFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading EdgeOne function after update", err.Error())
		return
	}

	item := findTeoFunction121701(functions, functionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"EdgeOne function not readable after update",
			fmt.Sprintf("function %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	plan.FunctionId = state.FunctionId
	applyTeoFunction121701ReadBack(ctx, &plan, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *TeoFunction121701Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeoFunction121701ResourceModel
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

	if err := service.DeleteFunction(ctx, deleteFunctionRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting EdgeOne function",
			fmt.Sprintf("DeleteFunction failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `zone_id#function_id`.
func (r *TeoFunction121701Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("function_id"), parts[1])...)
}

// refreshTeoFunction121701Model copies cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes visible.
// It is NEVER called from the apply path — Create/Update use
// applyTeoFunction121701ReadBack (plan-equality merge).
func refreshTeoFunction121701Model(ctx context.Context, m *TeoFunction121701ResourceModel, item *teov20220901.Function) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.Content = fwHelper.StringValueOrPrev(item.Content, m.Content)
	m.Remark = fwHelper.StringValueOrPrev(item.Remark, m.Remark)
	m.FunctionId = fwHelper.StringPointerValueOrNull(item.FunctionId)

	return diags
}

// applyTeoFunction121701ReadBack merges the post-write read-back into the
// PLANNED model for Create and Update. A KNOWN planned value (user-set) stays
// VERBATIM — adopting a diverging cloud value would fail the apply with
// "inconsistent result after apply"; cloud drift surfaces through Read
// (refreshTeoFunction121701Model) in the next plan. An UNKNOWN planned value
// (the config-omitted Optional+Computed remark) adopts the cloud value and is
// always resolved to a known value or null.
func applyTeoFunction121701ReadBack(ctx context.Context, m *TeoFunction121701ResourceModel, item *teov20220901.Function, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Remark.IsUnknown() {
		m.Remark = fwHelper.StringPointerValueOrNull(item.Remark)
	}
}

// normalizeTeoFunction121701ComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeTeoFunction121701ComputedUnknowns(m *TeoFunction121701ResourceModel) {
	if m.Remark.IsUnknown() {
		m.Remark = types.StringNull()
	}
}

// findTeoFunction121701 picks this resource's own item from a describe list.
func findTeoFunction121701(functions []*teov20220901.Function, functionId string) *teov20220901.Function {
	for _, f := range functions {
		if f.FunctionId != nil && *f.FunctionId == functionId {
			return f
		}
	}

	return nil
}
