package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions.
var (
	_ resource.ResourceWithConfigure   = &AlbHealthCheckTemplateResource{}
	_ resource.ResourceWithImportState = &AlbHealthCheckTemplateResource{}
)

// NewAlbHealthCheckTemplateResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbHealthCheckTemplateResource() resource.Resource {
	return &AlbHealthCheckTemplateResource{}
}

// AlbHealthCheckTemplateResource implements resource.Resource for
// tencentcloud_alb_health_check_template.
type AlbHealthCheckTemplateResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// AlbHealthCheckTemplateResourceModel maps the schema attributes.
type AlbHealthCheckTemplateResourceModel struct {
	Id                            types.String `tfsdk:"id"`
	HealthCheckTemplateName       types.String `tfsdk:"health_check_template_name"`
	HealthCheckProtocol           types.String `tfsdk:"health_check_protocol"`
	HealthCheckHttpVersion        types.String `tfsdk:"health_check_http_version"`
	HealthCheckMethod             types.String `tfsdk:"health_check_method"`
	HealthCheckPath               types.String `tfsdk:"health_check_path"`
	HealthCheckHost               types.String `tfsdk:"health_check_host"`
	HealthCheckPort               types.Int64  `tfsdk:"health_check_port"`
	HealthCheckCodes              types.Set    `tfsdk:"health_check_codes"`
	HealthCheckInterval           types.Int64  `tfsdk:"health_check_interval"`
	HealthCheckTimeout            types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckHealthyThreshold   types.Int64  `tfsdk:"health_check_healthy_threshold"`
	HealthCheckUnhealthyThreshold types.Int64  `tfsdk:"health_check_unhealthy_threshold"`
	Tags                          types.Set    `tfsdk:"tags"`
}

// AlbHealthCheckTemplateTagModel is the element type of tags.
type AlbHealthCheckTemplateTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// albHealthCheckTemplateTagAttrTypes is the object type of the tags elements.
var albHealthCheckTemplateTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

func (r *AlbHealthCheckTemplateResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_health_check_template"
}

func (r *AlbHealthCheckTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an ALB health check template.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, the health check template ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_template_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check template name. Length: 1-255 characters. It can contain digits, uppercase and lowercase letters, Chinese characters, half-width periods (.), underscores (_) and hyphens (-).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check protocol. Valid values: `HTTP` (default): checks whether the server application is healthy by sending HEAD or GET requests to simulate browser access; `HTTPS`: same as `HTTP` but the data is encrypted, which is more secure; `TCP`: checks whether the server port is alive by sending a SYN handshake packet; `GRPC`: checks whether the server application is healthy by sending POST or GET requests; `GRPCS`: checks whether the server application is healthy by sending POST or GET requests.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_http_version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check HTTP protocol version. Valid values: `HTTP1.1` (default), `HTTP1.0`. This parameter takes effect only when `health_check_protocol` is set to `HTTP` or `HTTPS`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check method. Valid values: `GET`, `HEAD` (default). This parameter takes effect only when `health_check_protocol` is set to `HTTP` or `HTTPS`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_path": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Forwarding rule path of the health check. Length: 1-80 characters. Only letters, digits, the characters `-/.%?#&=` and the extended characters `_;~!()*[]@$^:',+` are allowed. The URL must start with a forward slash (/). This parameter takes effect only when `health_check_protocol` is `HTTP`, `HTTPS`, `GRPC` or `GRPCS`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_host": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check domain name. Length: 1-255 characters. It can contain lowercase letters, digits, hyphens (-) and half-width periods (.). This parameter takes effect only when `health_check_protocol` is set to `HTTP`, `HTTPS`, `GRPC` or `GRPCS`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_port": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Port used by the health check to access the backend server. Value range: 0-65535. Default value: 0, which means the port of the backend server.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_codes": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Health check status codes. Valid values: when the health check protocol is `HTTP` or `HTTPS`, `http_1xx`, `http_2xx` (default), `http_3xx`, `http_4xx`, `http_5xx`; when the health check protocol is `GRPC` or `GRPCS`, the default value is `12` and the value range is 0-99, and the input can be a number, several numbers, a range or a combination of them, for example `20` or `0-99`.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_interval": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check interval. Unit: second. Value range: 2-300. Default value: 5.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Response timeout of the health check. Unit: second. Value range: 2-60. Default value: 2.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_healthy_threshold": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Threshold for judging the backend server as healthy, that is, the number of consecutive successful health checks after which the backend server status changes from unhealthy to healthy. Value range: 2-10. Default value: 2.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_unhealthy_threshold": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Threshold for judging the backend server as unhealthy, that is, the number of consecutive failed health checks after which the backend server status changes from healthy to unhealthy. Value range: 2-10. Default value: 2.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			// The modify API does not accept tags, so a tags change has no
			// in-place update path and must recreate the template.
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tag list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Key of the tag.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Value of the tag.",
						},
					},
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create handles `terraform apply` for new health check templates.
func (r *AlbHealthCheckTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createHealthCheckTemplateRequest := albv20251030.NewCreateHealthCheckTemplateRequest()
	createHealthCheckTemplateRequest.HealthCheckTemplateName = fwHelper.StringPointerFromValue(plan.HealthCheckTemplateName)
	createHealthCheckTemplateRequest.HealthCheckProtocol = fwHelper.StringPointerFromValue(plan.HealthCheckProtocol)
	createHealthCheckTemplateRequest.HealthCheckHttpVersion = fwHelper.StringPointerFromValue(plan.HealthCheckHttpVersion)
	createHealthCheckTemplateRequest.HealthCheckMethod = fwHelper.StringPointerFromValue(plan.HealthCheckMethod)
	createHealthCheckTemplateRequest.HealthCheckPath = fwHelper.StringPointerFromValue(plan.HealthCheckPath)
	createHealthCheckTemplateRequest.HealthCheckHost = fwHelper.StringPointerFromValue(plan.HealthCheckHost)
	createHealthCheckTemplateRequest.HealthCheckPort = fwHelper.Uint64PointerFromValue(plan.HealthCheckPort)
	createHealthCheckTemplateRequest.HealthCheckInterval = fwHelper.Uint64PointerFromValue(plan.HealthCheckInterval)
	createHealthCheckTemplateRequest.HealthCheckTimeout = fwHelper.Uint64PointerFromValue(plan.HealthCheckTimeout)
	createHealthCheckTemplateRequest.HealthCheckHealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckHealthyThreshold)
	createHealthCheckTemplateRequest.HealthCheckUnhealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckUnhealthyThreshold)
	createHealthCheckTemplateRequest.HealthCheckCodes = fwHelper.PointersFromSet[string](ctx, plan.HealthCheckCodes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	tags, tagDiags := expandAlbHealthCheckTemplateTags(ctx, plan.Tags)
	resp.Diagnostics.Append(tagDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createHealthCheckTemplateRequest.Tags = tags

	service := NewAlbService(r.Client())

	healthCheckTemplateId, err := service.CreateHealthCheckTemplate(ctx, createHealthCheckTemplateRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB health check template",
			fmt.Sprintf("CreateHealthCheckTemplate failed: %v", err),
		)

		return
	}

	if healthCheckTemplateId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB health check template",
			"CreateHealthCheckTemplate returned an empty health check template id.",
		)

		return
	}

	plan.Id = types.StringValue(healthCheckTemplateId)

	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values, so they are normalized to null before the defensive
	// persist below.
	normalizeAlbHealthCheckTemplateComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	healthCheckTemplates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template after create", err.Error())
		return
	}

	item := findAlbHealthCheckTemplate(healthCheckTemplates, healthCheckTemplateId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB health check template not readable after create",
			fmt.Sprintf("health check template %s was created but cannot be read back", healthCheckTemplateId),
		)

		return
	}

	resp.Diagnostics.Append(refreshAlbHealthCheckTemplateModel(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbHealthCheckTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	healthCheckTemplateId := state.Id.ValueString()

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	service := NewAlbService(r.Client())

	healthCheckTemplates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template", err.Error())
		return
	}

	item := findAlbHealthCheckTemplate(healthCheckTemplates, healthCheckTemplateId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB health check template %s not found, removing from state.", healthCheckTemplateId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAlbHealthCheckTemplateModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *AlbHealthCheckTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	healthCheckTemplateId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	// Send the modify request only when a field it covers actually changed.
	// `tags` is handled by RequiresReplace and never reaches Update.
	if albHealthCheckTemplateNeedsModify(plan, state) {
		modifyHealthCheckTemplateRequest := albv20251030.NewModifyHealthCheckTemplateRequest()
		modifyHealthCheckTemplateRequest.HealthCheckTemplateId = fwHelper.String(healthCheckTemplateId)
		modifyHealthCheckTemplateRequest.HealthCheckTemplateName = fwHelper.StringPointerFromValue(plan.HealthCheckTemplateName)
		modifyHealthCheckTemplateRequest.HealthCheckProtocol = fwHelper.StringPointerFromValue(plan.HealthCheckProtocol)
		modifyHealthCheckTemplateRequest.HealthCheckHttpVersion = fwHelper.StringPointerFromValue(plan.HealthCheckHttpVersion)
		modifyHealthCheckTemplateRequest.HealthCheckMethod = fwHelper.StringPointerFromValue(plan.HealthCheckMethod)
		modifyHealthCheckTemplateRequest.HealthCheckPath = fwHelper.StringPointerFromValue(plan.HealthCheckPath)
		modifyHealthCheckTemplateRequest.HealthCheckHost = fwHelper.StringPointerFromValue(plan.HealthCheckHost)
		modifyHealthCheckTemplateRequest.HealthCheckPort = fwHelper.Uint64PointerFromValue(plan.HealthCheckPort)
		modifyHealthCheckTemplateRequest.HealthCheckInterval = fwHelper.Uint64PointerFromValue(plan.HealthCheckInterval)
		modifyHealthCheckTemplateRequest.HealthCheckTimeout = fwHelper.Uint64PointerFromValue(plan.HealthCheckTimeout)
		modifyHealthCheckTemplateRequest.HealthCheckHealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckHealthyThreshold)
		modifyHealthCheckTemplateRequest.HealthCheckUnhealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckUnhealthyThreshold)
		modifyHealthCheckTemplateRequest.HealthCheckCodes = fwHelper.PointersFromSet[string](ctx, plan.HealthCheckCodes, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyHealthCheckTemplate(ctx, modifyHealthCheckTemplateRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB health check template",
				fmt.Sprintf("ModifyHealthCheckTemplate failed: %v", err),
			)

			return
		}
	}

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	healthCheckTemplates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template after update", err.Error())
		return
	}

	item := findAlbHealthCheckTemplate(healthCheckTemplates, healthCheckTemplateId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB health check template not readable after update",
			fmt.Sprintf("health check template %s was updated but cannot be read back", healthCheckTemplateId),
		)

		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(refreshAlbHealthCheckTemplateModel(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbHealthCheckTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	healthCheckTemplateId := state.Id.ValueString()

	deleteHealthCheckTemplatesRequest := albv20251030.NewDeleteHealthCheckTemplatesRequest()
	deleteHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	service := NewAlbService(r.Client())

	if err := service.DeleteHealthCheckTemplates(ctx, deleteHealthCheckTemplatesRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB health check template",
			fmt.Sprintf("DeleteHealthCheckTemplates failed: %v", err),
		)

		return
	}
}

// refreshAlbHealthCheckTemplateModel copies cloud-owned fields into the model.
// Every configurable attribute is Optional+Computed, so the *OrPrev family is
// used: a field the API omits keeps its previous value instead of being
// cleared.
func refreshAlbHealthCheckTemplateModel(ctx context.Context, m *AlbHealthCheckTemplateResourceModel, item *albv20251030.HealthCheckTemplate) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.HealthCheckTemplateName = fwHelper.StringValueOrPrev(item.HealthCheckTemplateName, m.HealthCheckTemplateName)
	m.HealthCheckProtocol = fwHelper.StringValueOrPrev(item.HealthCheckProtocol, m.HealthCheckProtocol)
	m.HealthCheckHttpVersion = fwHelper.StringValueOrPrev(item.HealthCheckHttpVersion, m.HealthCheckHttpVersion)
	m.HealthCheckMethod = fwHelper.StringValueOrPrev(item.HealthCheckMethod, m.HealthCheckMethod)
	m.HealthCheckPath = fwHelper.StringValueOrPrev(item.HealthCheckPath, m.HealthCheckPath)
	m.HealthCheckHost = fwHelper.StringValueOrPrev(item.HealthCheckHost, m.HealthCheckHost)
	m.HealthCheckPort = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckPort, m.HealthCheckPort)
	m.HealthCheckInterval = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckInterval, m.HealthCheckInterval)
	m.HealthCheckTimeout = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckTimeout, m.HealthCheckTimeout)
	m.HealthCheckHealthyThreshold = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckHealthyThreshold, m.HealthCheckHealthyThreshold)
	m.HealthCheckUnhealthyThreshold = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckUnhealthyThreshold, m.HealthCheckUnhealthyThreshold)
	m.HealthCheckCodes = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.HealthCheckCodes, m.HealthCheckCodes, &diags)

	tags, tagDiags := flattenAlbHealthCheckTemplateTags(ctx, item.Tags, m.Tags)
	diags.Append(tagDiags...)
	m.Tags = tags

	return diags
}

// normalizeAlbHealthCheckTemplateComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeAlbHealthCheckTemplateComputedUnknowns(m *AlbHealthCheckTemplateResourceModel) {
	if m.HealthCheckTemplateName.IsUnknown() {
		m.HealthCheckTemplateName = types.StringNull()
	}

	if m.HealthCheckProtocol.IsUnknown() {
		m.HealthCheckProtocol = types.StringNull()
	}

	if m.HealthCheckHttpVersion.IsUnknown() {
		m.HealthCheckHttpVersion = types.StringNull()
	}

	if m.HealthCheckMethod.IsUnknown() {
		m.HealthCheckMethod = types.StringNull()
	}

	if m.HealthCheckPath.IsUnknown() {
		m.HealthCheckPath = types.StringNull()
	}

	if m.HealthCheckHost.IsUnknown() {
		m.HealthCheckHost = types.StringNull()
	}

	if m.HealthCheckPort.IsUnknown() {
		m.HealthCheckPort = types.Int64Null()
	}

	if m.HealthCheckInterval.IsUnknown() {
		m.HealthCheckInterval = types.Int64Null()
	}

	if m.HealthCheckTimeout.IsUnknown() {
		m.HealthCheckTimeout = types.Int64Null()
	}

	if m.HealthCheckHealthyThreshold.IsUnknown() {
		m.HealthCheckHealthyThreshold = types.Int64Null()
	}

	if m.HealthCheckUnhealthyThreshold.IsUnknown() {
		m.HealthCheckUnhealthyThreshold = types.Int64Null()
	}

	if m.HealthCheckCodes.IsUnknown() {
		m.HealthCheckCodes = types.SetNull(types.StringType)
	}
}

// albHealthCheckTemplateNeedsModify reports whether any attribute covered by
// the modify API differs between the plan and the state.
func albHealthCheckTemplateNeedsModify(plan, state AlbHealthCheckTemplateResourceModel) bool {
	return !plan.HealthCheckTemplateName.Equal(state.HealthCheckTemplateName) ||
		!plan.HealthCheckProtocol.Equal(state.HealthCheckProtocol) ||
		!plan.HealthCheckHttpVersion.Equal(state.HealthCheckHttpVersion) ||
		!plan.HealthCheckMethod.Equal(state.HealthCheckMethod) ||
		!plan.HealthCheckPath.Equal(state.HealthCheckPath) ||
		!plan.HealthCheckHost.Equal(state.HealthCheckHost) ||
		!plan.HealthCheckPort.Equal(state.HealthCheckPort) ||
		!plan.HealthCheckInterval.Equal(state.HealthCheckInterval) ||
		!plan.HealthCheckTimeout.Equal(state.HealthCheckTimeout) ||
		!plan.HealthCheckHealthyThreshold.Equal(state.HealthCheckHealthyThreshold) ||
		!plan.HealthCheckUnhealthyThreshold.Equal(state.HealthCheckUnhealthyThreshold) ||
		!plan.HealthCheckCodes.Equal(state.HealthCheckCodes)
}

// expandAlbHealthCheckTemplateTags converts the planned tags set into the SDK
// tag slice.
func expandAlbHealthCheckTemplateTags(ctx context.Context, set types.Set) ([]*albv20251030.TagInfo, diag.Diagnostics) {
	var diags diag.Diagnostics
	if set.IsNull() || set.IsUnknown() {
		return nil, diags
	}

	var tags []AlbHealthCheckTemplateTagModel
	diags.Append(set.ElementsAs(ctx, &tags, false)...)
	if diags.HasError() {
		return nil, diags
	}

	out := make([]*albv20251030.TagInfo, 0, len(tags))
	for _, tag := range tags {
		out = append(out, &albv20251030.TagInfo{
			TagKey:   fwHelper.StringPointerFromValue(tag.TagKey),
			TagValue: fwHelper.StringPointerFromValue(tag.TagValue),
		})
	}

	return out, diags
}

// flattenAlbHealthCheckTemplateTags builds the tags set from the describe
// response, keeping the previous value where the API omits the field.
func flattenAlbHealthCheckTemplateTags(ctx context.Context, tags []*albv20251030.TagInfo, prev types.Set) (types.Set, diag.Diagnostics) {
	var diags diag.Diagnostics
	elemType := types.ObjectType{AttrTypes: albHealthCheckTemplateTagAttrTypes}
	prevUnset := prev.IsNull() || prev.IsUnknown()

	if tags == nil {
		if prevUnset {
			return types.SetNull(elemType), diags
		}

		return prev, diags
	}

	out := make([]AlbHealthCheckTemplateTagModel, 0, len(tags))
	for _, tag := range tags {
		// Both children are required, so an incomplete cloud entry is skipped
		// rather than written into state as null.
		if tag == nil || tag.TagKey == nil || tag.TagValue == nil {
			continue
		}

		out = append(out, AlbHealthCheckTemplateTagModel{
			TagKey:   types.StringValue(*tag.TagKey),
			TagValue: types.StringValue(*tag.TagValue),
		})
	}

	if len(out) == 0 && prevUnset {
		return types.SetNull(elemType), diags
	}

	set, setDiags := types.SetValueFrom(ctx, elemType, out)
	diags.Append(setDiags...)

	return set, diags
}

// findAlbHealthCheckTemplate picks this resource's own item from the describe
// result.
func findAlbHealthCheckTemplate(templates []*albv20251030.HealthCheckTemplate, healthCheckTemplateId string) *albv20251030.HealthCheckTemplate {
	for _, template := range templates {
		if template != nil && template.HealthCheckTemplateId != nil && *template.HealthCheckTemplateId == healthCheckTemplateId {
			return template
		}
	}

	return nil
}
