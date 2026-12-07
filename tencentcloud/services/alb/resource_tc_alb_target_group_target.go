package alb

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. The base resource.Resource interface is
// checked implicitly by the factory return value; an attachment is always
// imported by its composite id.
var (
	_ resource.ResourceWithConfigure   = &AlbTargetGroupTargetResource{}
	_ resource.ResourceWithImportState = &AlbTargetGroupTargetResource{}
)

// NewAlbTargetGroupTargetResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbTargetGroupTargetResource() resource.Resource {
	return &AlbTargetGroupTargetResource{}
}

// AlbTargetGroupTargetResource implements resource.Resource for
// tencentcloud_alb_target_group_target.
//
// A target is a relation between a target group and a backend service: it has
// no lifecycle of its own, it is created by AddTargetsToTargetGroup and
// destroyed by RemoveTargetsFromTargetGroup. Because the bind API addresses a
// backend service by TargetIp + Port while the unbind/describe APIs address it
// by TargetId, the Terraform id is the composite
// `target_group_id#target_id#port` and the target id is resolved from the
// post-bind read-back.
type AlbTargetGroupTargetResource struct {
	fw.ResourceWithConfigure
}

// AlbTargetGroupTargetResourceModel maps the schema attributes.
type AlbTargetGroupTargetResourceModel struct {
	Id            types.String `tfsdk:"id"`
	TargetGroupId types.String `tfsdk:"target_group_id"`
	Port          types.Int64  `tfsdk:"port"`
	TargetIp      types.String `tfsdk:"target_ip"`
	Weight        types.Int64  `tfsdk:"weight"`
}

func (r *AlbTargetGroupTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_target_group_target"
}

func (r *AlbTargetGroupTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to add a backend service to an ALB target group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the target group target, formatted as `target_group_id#target_id#port`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"target_group_id": schema.StringAttribute{
				Required:    true,
				Description: "Target group ID, in the format of `lbtg-` followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"port": schema.Int64Attribute{
				Required:    true,
				Description: "Port used by the backend server. Value range: 1 - 65535.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"target_ip": schema.StringAttribute{
				Required:    true,
				Description: "Backend service IP. This parameter is the primary or secondary private IP of the ENI when the target type of the target group is `Instance`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// The bind API defaults the weight to 10 and the describe API
			// reports the effective value, so the attribute is optional and
			// cloud-read; an omitted value is therefore adopted from the
			// read-back. There is no update API — a weight change re-creates
			// the target.
			"weight": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Weight of the backend service. Value range: 0 - 100. Default value: 10. If the weight is set to 0, requests are not forwarded to this backend service.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
					int64planmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Create binds the backend service to the target group (the api.create bind
// API) and resolves the composite id from the post-bind read-back.
func (r *AlbTargetGroupTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targetGroupId := plan.TargetGroupId.ValueString()
	targetIp := plan.TargetIp.ValueString()
	port := plan.Port.ValueInt64()

	addTargetsToTargetGroupRequest := albv20251030.NewAddTargetsToTargetGroupRequest()
	addTargetsToTargetGroupRequest.TargetGroupId = fwHelper.String(targetGroupId)

	targetToAdd := &albv20251030.TargetToAdd{
		TargetIp: fwHelper.String(targetIp),
		Port:     fwHelper.Uint64(uint64(port)),
	}
	if !plan.Weight.IsNull() && !plan.Weight.IsUnknown() {
		targetToAdd.Weight = fwHelper.Uint64(uint64(plan.Weight.ValueInt64()))
	}
	addTargetsToTargetGroupRequest.Targets = []*albv20251030.TargetToAdd{targetToAdd}

	service := NewAlbService(r.Client())

	if err := service.AddTargetsToTargetGroup(ctx, addTargetsToTargetGroupRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error adding ALB target group target",
			fmt.Sprintf("AddTargetsToTargetGroup failed: %v", err),
		)

		return
	}

	// The bind API answers with the request id only, so the cloud-side target
	// id (the second id segment) is resolved from the read-back: the target is
	// looked up by the address the bind request used.
	describeTargetGroupTargetsRequest := albv20251030.NewDescribeTargetGroupTargetsRequest()
	describeTargetGroupTargetsRequest.TargetGroupId = fwHelper.String(targetGroupId)

	targets, err := service.DescribeTargetGroupTargets(ctx, describeTargetGroupTargetsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group target after create", err.Error())

		return
	}

	item := findAlbTargetGroupTargetByAddress(targets, targetIp, port)
	if item == nil || item.TargetId == nil || *item.TargetId == "" {
		resp.Diagnostics.AddError(
			"ALB target group target not readable after create",
			fmt.Sprintf("target %s:%d was added to target group %s but cannot be read back", targetIp, port, targetGroupId),
		)

		return
	}

	plan.Id = types.StringValue(fwHelper.IdFormat(targetGroupId, *item.TargetId, strconv.FormatInt(port, 10)))

	// An omitted weight is unknown at create time, so it is adopted from the
	// read-back; an explicitly configured weight keeps the planned value
	// verbatim.
	if plan.Weight.IsUnknown() {
		plan.Weight = fwHelper.Int64ValueFromUint(item.Weight)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the target from the target group's describe API.
func (r *AlbTargetGroupTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	targetGroupId := parts[0]
	targetId := parts[1]
	port, portErr := strconv.ParseInt(parts[2], 10, 64)
	if portErr != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("id segment port %q is not an integer: %v", parts[2], portErr),
		)

		return
	}

	describeTargetGroupTargetsRequest := albv20251030.NewDescribeTargetGroupTargetsRequest()
	describeTargetGroupTargetsRequest.TargetGroupId = fwHelper.String(targetGroupId)

	service := NewAlbService(r.Client())

	targets, err := service.DescribeTargetGroupTargets(ctx, describeTargetGroupTargetsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group target", err.Error())
		return
	}

	item := findAlbTargetGroupTargetById(targets, targetId, port)

	// "Target absent from the target group" => not found => drop it from state
	// so Terraform plans a recreation. Never error in this case.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB target group target %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	refreshAlbTargetGroupTargetModel(&state, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every attribute is
// RequiresReplace, so Terraform destroys and recreates the target instead of
// calling this; it persists the plan unchanged.
func (r *AlbTargetGroupTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete removes the backend service from the target group (the api.delete
// unbind API).
func (r *AlbTargetGroupTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	port, portErr := strconv.ParseInt(parts[2], 10, 64)
	if portErr != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("id segment port %q is not an integer: %v", parts[2], portErr),
		)

		return
	}

	// The unbind API addresses the backend service by IP + port; the target id
	// it was read back with is not part of the request.
	if state.TargetIp.IsNull() || state.TargetIp.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Missing target IP",
			fmt.Sprintf("target_ip is required to remove target %s from target group %s", parts[1], parts[0]),
		)

		return
	}

	removeTargetsFromTargetGroupRequest := albv20251030.NewRemoveTargetsFromTargetGroupRequest()
	removeTargetsFromTargetGroupRequest.TargetGroupId = fwHelper.String(parts[0])
	removeTargetsFromTargetGroupRequest.Targets = []*albv20251030.TargetToRemove{{
		TargetIp: fwHelper.String(state.TargetIp.ValueString()),
		Port:     fwHelper.Uint64(uint64(port)),
	}}

	service := NewAlbService(r.Client())

	if err := service.RemoveTargetsFromTargetGroup(ctx, removeTargetsFromTargetGroupRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error removing ALB target group target",
			fmt.Sprintf("RemoveTargetsFromTargetGroup failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `target_group_id#target_id#port`, setting each addressable segment
// attribute. target_ip and weight are filled by the following read.
func (r *AlbTargetGroupTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	port, portErr := strconv.ParseInt(parts[2], 10, 64)
	if portErr != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("id segment port %q is not an integer: %v", parts[2], portErr),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target_group_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), port)...)
}

// refreshAlbTargetGroupTargetModel copies the cloud-side target into the
// model. Every user-configurable attribute keeps the previous value when the
// API omits it (fwHelper.*OrPrev) so an omission never manufactures a diff.
func refreshAlbTargetGroupTargetModel(m *AlbTargetGroupTargetResourceModel, item *albv20251030.TargetOutput) {
	if item == nil {
		return
	}

	m.TargetIp = fwHelper.StringValueOrPrev(item.TargetIp, m.TargetIp)
	m.Port = fwHelper.Int64ValueFromUintOrPrev(item.Port, m.Port)
	m.Weight = fwHelper.Int64ValueFromUintOrPrev(item.Weight, m.Weight)
}

// findAlbTargetGroupTargetById picks the target carrying the given cloud-side
// target id and port out of the target group's target list (the read path).
func findAlbTargetGroupTargetById(targets []*albv20251030.TargetOutput, targetId string, port int64) *albv20251030.TargetOutput {
	for _, t := range targets {
		if t == nil || t.TargetId == nil || *t.TargetId != targetId {
			continue
		}

		if t.Port != nil && int64(*t.Port) == port {
			return t
		}
	}

	return nil
}

// findAlbTargetGroupTargetByAddress picks the target carrying the given
// IP + port out of the target group's target list (the create read-back path,
// where the cloud-side target id is not known yet).
func findAlbTargetGroupTargetByAddress(targets []*albv20251030.TargetOutput, targetIp string, port int64) *albv20251030.TargetOutput {
	for _, t := range targets {
		if t == nil || t.TargetIp == nil || *t.TargetIp != targetIp {
			continue
		}

		if t.Port != nil && int64(*t.Port) == port {
			return t
		}
	}

	return nil
}
