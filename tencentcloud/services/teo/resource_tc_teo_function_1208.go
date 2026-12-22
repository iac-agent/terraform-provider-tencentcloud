package teo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions.
var (
	_ resource.ResourceWithConfigure   = &TeoFunction1208Resource{}
	_ resource.ResourceWithImportState = &TeoFunction1208Resource{}
)

// NewTeoFunction1208Resource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTeoFunction1208Resource() resource.Resource {
	return &TeoFunction1208Resource{}
}

// TeoFunction1208Resource implements resource.Resource for
// tencentcloud_teo_function_1208.
type TeoFunction1208Resource struct {
	fw.ResourceWithConfigure
}

// TeoFunction1208ResourceModel maps the schema attributes.
type TeoFunction1208ResourceModel struct {
	Id       types.String           `tfsdk:"id"`
	Timeouts resourcetimeouts.Value `tfsdk:"timeouts"`
	ZoneId   types.String           `tfsdk:"zone_id"`
	Name     types.String           `tfsdk:"name"`
	Content  types.String           `tfsdk:"content"`
	Remark   types.String           `tfsdk:"remark"`
}

func (r *TeoFunction1208Resource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_function_1208"
}

func (r *TeoFunction1208Resource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TEO edge function.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `zone_id#function_id`.",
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
				Description: "Function name. It can only contain lowercase letters, numbers and hyphens, must start and end with a letter or a number, and supports a maximum of 30 characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"content": schema.StringAttribute{
				Required:    true,
				Description: "Function content. Currently only JavaScript code is supported, with a maximum size of 5MB.",
			},
			"remark": schema.StringAttribute{
				Optional:    true,
				Description: "Function description, supporting a maximum of 60 characters. If not specified, the original configuration is kept.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": teoFunction1208TimeoutsBlock(ctx),
		},
	}
}

// defaultTeoFunction1208AsyncTimeout is the built-in maximum duration to wait
// for the asynchronous function deployment when the user does not override it
// through the `timeouts` block, e.g. `timeouts { create = "20m" }`.
const defaultTeoFunction1208AsyncTimeout = 10 * time.Minute

// teoFunction1208TimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. That module leaves the block
// itself undescribed (only the attributes carry descriptions), so the block
// description is restored here to keep the schema self-explanatory.
func teoFunction1208TimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time.ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous creation task. Default is `10m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time.ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous update task. Default is `10m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update operations."
		return nested
	}

	return block
}

// Create handles `terraform apply` for new resources.
func (r *TeoFunction1208Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeoFunction1208ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createFunctionRequest := teov20220901.NewCreateFunctionRequest()
	createFunctionRequest.ZoneId = plan.ZoneId.ValueStringPointer()
	createFunctionRequest.Name = plan.Name.ValueStringPointer()
	createFunctionRequest.Content = plan.Content.ValueStringPointer()
	if !plan.Remark.IsNull() && !plan.Remark.IsUnknown() {
		createFunctionRequest.Remark = plan.Remark.ValueStringPointer()
	}

	service := NewTeoService(r.Client())

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTeoFunction1208AsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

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

	// The describe, modify and delete APIs all address the function by the
	// zone/function pair, and the function id is only unique within a zone.
	plan.Id = types.StringValue(fwHelper.IdFormat(plan.ZoneId.ValueString(), functionId))

	// Persist the identity before waiting and reading back so a partial
	// failure still leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The function is deployed asynchronously: wait for the deployment to
	// finish before reading the resource back.
	if err := service.WaitTeoFunctionReady(ctx, plan.ZoneId.ValueString(), functionId, nil, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TEO function deployment",
			fmt.Sprintf("function %s deployment wait failed: %v", functionId, err),
		)

		return
	}

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = plan.ZoneId.ValueStringPointer()
	describeFunctionsRequest.FunctionIds = []*string{fwHelper.String(functionId)}

	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO function after create", err.Error())
		return
	}

	item := findTeoFunction1208(functions, functionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"TEO function not readable after create",
			fmt.Sprintf("function %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	resp.Diagnostics.Append(refreshTeoFunction1208Model(&plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TeoFunction1208Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeoFunction1208ResourceModel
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

	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO function", err.Error())
		return
	}

	item := findTeoFunction1208(functions, functionId)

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

	resp.Diagnostics.Append(refreshTeoFunction1208Model(&state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *TeoFunction1208Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeoFunction1208ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TeoFunction1208ResourceModel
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

	// ModifyFunction only covers content and remark; any other difference
	// (including a change of the `timeouts` block alone) must not send a
	// no-change write request. The read-back below runs either way.
	if !plan.Content.Equal(state.Content) || !plan.Remark.Equal(state.Remark) {
		// ModifyFunction documents an omitted value as "keep the original
		// configuration", so a removed remark cannot be cleared through the
		// API. Reject it loudly instead of silently keeping a stale value
		// (which would produce a permanent diff).
		if plan.Remark.IsNull() && !state.Remark.IsNull() {
			resp.Diagnostics.AddError(
				"Clear semantics of remark is not confirmed",
				"ModifyFunction treats an omitted `remark` as \"keep the original configuration\", so "+
					"removing `remark` from the configuration cannot clear it on the cloud side. "+
					"Keep the attribute in the configuration instead.",
			)

			return
		}

		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultTeoFunction1208AsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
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
				"Error updating TEO function",
				fmt.Sprintf("ModifyFunction failed: %v", err),
			)

			return
		}

		if err := service.WaitTeoFunctionReady(ctx, zoneId, functionId, plan.Content.ValueStringPointer(), timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for TEO function deployment",
				fmt.Sprintf("function %s deployment wait failed: %v", functionId, err),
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

	item := findTeoFunction1208(functions, functionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"TEO function not readable after update",
			fmt.Sprintf("function %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(refreshTeoFunction1208Model(&plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *TeoFunction1208Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeoFunction1208ResourceModel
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
			"Error deleting TEO function",
			fmt.Sprintf("DeleteFunction failed: %v", err),
		)

		return
	}
}

// ImportState splits the composite `zone_id#function_id` id reported by the
// user and records the addressing segments. The function id carries no schema
// attribute of its own: it is part of the `id` value.
func (r *TeoFunction1208Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone_id"), parts[0])...)
}

// refreshTeoFunction1208Model copies cloud-owned fields into the model.
//
// User-configurable attributes keep their previous value when the cloud omits
// them (fwHelper.*ValueOrPrev), otherwise Terraform fails the post-apply
// consistency check with "was <value>, but now null".
func refreshTeoFunction1208Model(m *TeoFunction1208ResourceModel, item *teov20220901.Function) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.ZoneId = fwHelper.StringValueOrPrev(item.ZoneId, m.ZoneId)

	// The cloud returns the function name suffixed with "-<zone_id>", while
	// the API takes the plain name on creation (same normalization as the
	// existing tencentcloud_teo_function resource).
	if item.Name != nil {
		m.Name = types.StringValue(teoFunction1208OriginalName(*item.Name, m.ZoneId.ValueString()))
	} else if m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}

	m.Content = fwHelper.StringValueOrPrev(item.Content, m.Content)
	m.Remark = fwHelper.StringValueOrPrev(item.Remark, m.Remark)

	return diags
}

// teoFunction1208OriginalName strips the "-<zone_id>" suffix the cloud appends
// to the function name.
func teoFunction1208OriginalName(name, zoneId string) string {
	return strings.TrimSuffix(name, "-"+zoneId)
}

// findTeoFunction1208 picks this resource's own item from a describe list.
func findTeoFunction1208(functions []*teov20220901.Function, functionId string) *teov20220901.Function {
	for _, f := range functions {
		if f.FunctionId != nil && *f.FunctionId == functionId {
			return f
		}
	}

	return nil
}
