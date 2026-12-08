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
	// A health check template is addressed by a single id (hct-xxx), so the
	// shared import helper passes the import id straight into state "id".
	fw.WithImportByID
}

// AlbHealthCheckTemplateResourceModel maps the schema attributes.
type AlbHealthCheckTemplateResourceModel struct {
	Id                            types.String `tfsdk:"id"`
	HealthCheckCodes              types.Set    `tfsdk:"health_check_codes"`
	HealthCheckHealthyThreshold   types.Int64  `tfsdk:"health_check_healthy_threshold"`
	HealthCheckHost               types.String `tfsdk:"health_check_host"`
	HealthCheckHttpVersion        types.String `tfsdk:"health_check_http_version"`
	HealthCheckInterval           types.Int64  `tfsdk:"health_check_interval"`
	HealthCheckMethod             types.String `tfsdk:"health_check_method"`
	HealthCheckPath               types.String `tfsdk:"health_check_path"`
	HealthCheckPort               types.Int64  `tfsdk:"health_check_port"`
	HealthCheckProtocol           types.String `tfsdk:"health_check_protocol"`
	HealthCheckTemplateName       types.String `tfsdk:"health_check_template_name"`
	HealthCheckTimeout            types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckUnhealthyThreshold types.Int64  `tfsdk:"health_check_unhealthy_threshold"`
	Tags                          types.Set    `tfsdk:"tags"`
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
				Description: "ID of the health check template.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_codes": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Health check status codes. Values: when the health check protocol is HTTP/HTTPS: http_1xx, http_2xx (default), http_3xx, http_4xx, http_5xx; when the health check protocol is GRPC/GRPCS: the default is 12, the value range is 0-99, and the value can be a single number, multiple numbers, a range or a combination of them, e.g. \"20\", \"0-99\".",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_healthy_threshold": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Threshold of judging the backend service healthy: how many consecutive successful health checks are required before the backend service status changes from unhealthy to healthy. Value range: 2-10. Default: 2.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_host": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check domain name. Length limit: 1-255 characters. It can contain lowercase letters, digits, hyphens (-) and half-width dots (.). Note: this parameter takes effect only when health_check_protocol is set to HTTP/HTTPS/GRPC/GRPCS.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_http_version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check HTTP protocol version. Values: HTTP1.1 (default), HTTP1.0. Note: this parameter takes effect only when health_check_protocol is set to HTTP or HTTPS.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_interval": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check interval in seconds. Value range: 2-300. Default: 5.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check method. Values: GET, HEAD (default). Note: this parameter takes effect only when health_check_protocol is set to HTTP or HTTPS.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_path": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Forwarding rule path of the health check. Length: 1-80 characters, and it can only contain letters, digits, the characters `-/.%?#&=` and the extended characters `_;~!()*[]@$^:',+`. The URL must start with a forward slash (/). Note: this parameter takes effect only when health_check_protocol is HTTP/HTTPS/GRPC/GRPCS.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_port": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Port used by the health check to access the backend server. Value range: 0-65535. Default: 0, which means the port of the backend server.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check protocol. Values: HTTP (default): sends HEAD or GET requests to simulate browser access and check whether the server application is healthy. HTTPS: same as HTTP, with data encryption and therefore more secure. TCP: sends SYN handshake packets to check whether the server port is alive. GRPC: sends POST or GET requests to check whether the server application is healthy. GRPCS: sends POST or GET requests to check whether the server application is healthy.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_template_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check template name. Length: 1-255 characters; it can contain digits, upper and lower case letters, Chinese characters, half-width dots (.), underscores (_) and hyphens (-).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Response timeout of the health check in seconds. Value range: 2-60. Default: 2.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"health_check_unhealthy_threshold": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Threshold of judging the backend service unhealthy: how many consecutive failed health checks are required before the backend service status changes from healthy to unhealthy. Value range: 2-10. Default: 2.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			// The modify interface carries no tags, so a tags change has no
			// in-place coverage and must replace the template; the cloud echoes
			// the tags back, hence Optional+Computed.
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tags of the health check template.",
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
					setplanmodifier.UseStateForUnknown(),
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
	createHealthCheckTemplateRequest.HealthCheckCodes = fwHelper.PointersFromSet[string](ctx, plan.HealthCheckCodes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	createHealthCheckTemplateRequest.HealthCheckHealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckHealthyThreshold)
	createHealthCheckTemplateRequest.HealthCheckHost = fwHelper.StringPointerFromValue(plan.HealthCheckHost)
	createHealthCheckTemplateRequest.HealthCheckHttpVersion = fwHelper.StringPointerFromValue(plan.HealthCheckHttpVersion)
	createHealthCheckTemplateRequest.HealthCheckInterval = fwHelper.Uint64PointerFromValue(plan.HealthCheckInterval)
	createHealthCheckTemplateRequest.HealthCheckMethod = fwHelper.StringPointerFromValue(plan.HealthCheckMethod)
	createHealthCheckTemplateRequest.HealthCheckPath = fwHelper.StringPointerFromValue(plan.HealthCheckPath)
	createHealthCheckTemplateRequest.HealthCheckPort = fwHelper.Uint64PointerFromValue(plan.HealthCheckPort)
	createHealthCheckTemplateRequest.HealthCheckProtocol = fwHelper.StringPointerFromValue(plan.HealthCheckProtocol)
	createHealthCheckTemplateRequest.HealthCheckTemplateName = fwHelper.StringPointerFromValue(plan.HealthCheckTemplateName)
	createHealthCheckTemplateRequest.HealthCheckTimeout = fwHelper.Uint64PointerFromValue(plan.HealthCheckTimeout)
	createHealthCheckTemplateRequest.HealthCheckUnhealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckUnhealthyThreshold)
	createHealthCheckTemplateRequest.Tags = expandHealthCheckTemplateTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	templateId, err := service.CreateHealthCheckTemplate(ctx, createHealthCheckTemplateRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB health check template",
			fmt.Sprintf("CreateHealthCheckTemplate failed: %v", err),
		)

		return
	}

	if templateId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB health check template",
			"CreateHealthCheckTemplate returned an empty health check template id.",
		)

		return
	}

	plan.Id = types.StringValue(templateId)

	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values: persist a normalized COPY (unknown -> null) while the
	// original `planned` model keeps its unknowns for the read-back merge.
	planned := plan
	normalizeHealthCheckTemplateComputedUnknowns(&plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(templateId)}
	templates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template after create", err.Error())
		return
	}

	item := findHealthCheckTemplate(templates, templateId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB health check template not readable after create",
			fmt.Sprintf("health check template %s was created but cannot be read back", templateId),
		)

		return
	}

	applyHealthCheckTemplateReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and the post-apply state refresh.
func (r *AlbHealthCheckTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	templateId := state.Id.ValueString()

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(templateId)}

	service := NewAlbService(r.Client())

	templates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template", err.Error())
		return
	}

	item := findHealthCheckTemplate(templates, templateId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays inline here: moving it
	// into a shared refresh helper would be overwritten by the State.Set below.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB health check template %s not found, removing from state.", templateId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshHealthCheckTemplateModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications of an existing health check template.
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

	templateId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	// Only call the modify interface when an attribute it covers changed.
	// Tags force a replacement instead (no modify coverage).
	if healthCheckTemplateModifyNeeded(&plan, &state) {
		modifyHealthCheckTemplateRequest := albv20251030.NewModifyHealthCheckTemplateRequest()
		modifyHealthCheckTemplateRequest.HealthCheckTemplateId = fwHelper.String(templateId)
		modifyHealthCheckTemplateRequest.HealthCheckCodes = fwHelper.PointersFromSet[string](ctx, plan.HealthCheckCodes, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		modifyHealthCheckTemplateRequest.HealthCheckHealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckHealthyThreshold)
		modifyHealthCheckTemplateRequest.HealthCheckHost = fwHelper.StringPointerFromValue(plan.HealthCheckHost)
		modifyHealthCheckTemplateRequest.HealthCheckHttpVersion = fwHelper.StringPointerFromValue(plan.HealthCheckHttpVersion)
		modifyHealthCheckTemplateRequest.HealthCheckInterval = fwHelper.Uint64PointerFromValue(plan.HealthCheckInterval)
		modifyHealthCheckTemplateRequest.HealthCheckMethod = fwHelper.StringPointerFromValue(plan.HealthCheckMethod)
		modifyHealthCheckTemplateRequest.HealthCheckPath = fwHelper.StringPointerFromValue(plan.HealthCheckPath)
		modifyHealthCheckTemplateRequest.HealthCheckPort = fwHelper.Uint64PointerFromValue(plan.HealthCheckPort)
		modifyHealthCheckTemplateRequest.HealthCheckProtocol = fwHelper.StringPointerFromValue(plan.HealthCheckProtocol)
		modifyHealthCheckTemplateRequest.HealthCheckTemplateName = fwHelper.StringPointerFromValue(plan.HealthCheckTemplateName)
		modifyHealthCheckTemplateRequest.HealthCheckTimeout = fwHelper.Uint64PointerFromValue(plan.HealthCheckTimeout)
		modifyHealthCheckTemplateRequest.HealthCheckUnhealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckUnhealthyThreshold)

		if err := service.ModifyHealthCheckTemplate(ctx, modifyHealthCheckTemplateRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB health check template",
				fmt.Sprintf("ModifyHealthCheckTemplate failed: %v", err),
			)

			return
		}
	}

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(templateId)}
	templates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template after update", err.Error())
		return
	}

	item := findHealthCheckTemplate(templates, templateId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB health check template not readable after update",
			fmt.Sprintf("health check template %s was updated but cannot be read back", templateId),
		)

		return
	}

	plan.Id = state.Id
	applyHealthCheckTemplateReadBack(ctx, &plan, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles health check template deletion.
func (r *AlbHealthCheckTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	templateId := state.Id.ValueString()

	deleteHealthCheckTemplatesRequest := albv20251030.NewDeleteHealthCheckTemplatesRequest()
	deleteHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(templateId)}

	service := NewAlbService(r.Client())

	if err := service.DeleteHealthCheckTemplates(ctx, deleteHealthCheckTemplatesRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB health check template",
			fmt.Sprintf("DeleteHealthCheckTemplates failed: %v", err),
		)

		return
	}
}

// healthCheckTemplateModifyNeeded reports whether any attribute covered by the
// modify interface differs between the plan and the state. Tags are not part of
// that interface (they force a replacement instead).
func healthCheckTemplateModifyNeeded(plan, state *AlbHealthCheckTemplateResourceModel) bool {
	return !plan.HealthCheckCodes.Equal(state.HealthCheckCodes) ||
		!plan.HealthCheckHealthyThreshold.Equal(state.HealthCheckHealthyThreshold) ||
		!plan.HealthCheckHost.Equal(state.HealthCheckHost) ||
		!plan.HealthCheckHttpVersion.Equal(state.HealthCheckHttpVersion) ||
		!plan.HealthCheckInterval.Equal(state.HealthCheckInterval) ||
		!plan.HealthCheckMethod.Equal(state.HealthCheckMethod) ||
		!plan.HealthCheckPath.Equal(state.HealthCheckPath) ||
		!plan.HealthCheckPort.Equal(state.HealthCheckPort) ||
		!plan.HealthCheckProtocol.Equal(state.HealthCheckProtocol) ||
		!plan.HealthCheckTemplateName.Equal(state.HealthCheckTemplateName) ||
		!plan.HealthCheckTimeout.Equal(state.HealthCheckTimeout) ||
		!plan.HealthCheckUnhealthyThreshold.Equal(state.HealthCheckUnhealthyThreshold)
}

// refreshHealthCheckTemplateModel copies the cloud values into the model for
// READ (refresh / import): the cloud truth is recorded so drift becomes
// visible. It is never called from the apply path (Create/Update use
// applyHealthCheckTemplateReadBack).
func refreshHealthCheckTemplateModel(ctx context.Context, m *AlbHealthCheckTemplateResourceModel, item *albv20251030.HealthCheckTemplate) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.HealthCheckCodes = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.HealthCheckCodes, m.HealthCheckCodes, &diags)
	// The remaining attributes are Optional+Computed scalars, so the *OrPrev
	// family keeps a cloud-omitted value and surfaces real drift otherwise.
	m.HealthCheckHealthyThreshold = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckHealthyThreshold, m.HealthCheckHealthyThreshold)
	m.HealthCheckHost = fwHelper.StringValueOrPrev(item.HealthCheckHost, m.HealthCheckHost)
	m.HealthCheckHttpVersion = fwHelper.StringValueOrPrev(item.HealthCheckHttpVersion, m.HealthCheckHttpVersion)
	m.HealthCheckInterval = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckInterval, m.HealthCheckInterval)
	m.HealthCheckMethod = fwHelper.StringValueOrPrev(item.HealthCheckMethod, m.HealthCheckMethod)
	m.HealthCheckPath = fwHelper.StringValueOrPrev(item.HealthCheckPath, m.HealthCheckPath)
	m.HealthCheckPort = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckPort, m.HealthCheckPort)
	m.HealthCheckProtocol = fwHelper.StringValueOrPrev(item.HealthCheckProtocol, m.HealthCheckProtocol)
	m.HealthCheckTemplateName = fwHelper.StringValueOrPrev(item.HealthCheckTemplateName, m.HealthCheckTemplateName)
	m.HealthCheckTimeout = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckTimeout, m.HealthCheckTimeout)
	m.HealthCheckUnhealthyThreshold = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckUnhealthyThreshold, m.HealthCheckUnhealthyThreshold)
	m.Tags = flattenHealthCheckTemplateTagsOrPrev(item.Tags, m.Tags, &diags)

	return diags
}

// applyHealthCheckTemplateReadBack merges the post-write read-back into the
// PLANNED model for Create and Update. Terraform core requires the final state
// to equal the plan wherever the plan was known: a known planned value stays
// verbatim (cloud drift surfaces through Read in the next plan) and only an
// unknown planned value adopts the cloud value — always resolved to a known
// value or null, never persisted as unknown.
func applyHealthCheckTemplateReadBack(ctx context.Context, m *AlbHealthCheckTemplateResourceModel, item *albv20251030.HealthCheckTemplate, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.HealthCheckCodes.IsUnknown() {
		m.HealthCheckCodes = fwHelper.SetFromPointers(ctx, types.StringType, item.HealthCheckCodes, diags)
	}

	if m.HealthCheckHealthyThreshold.IsUnknown() {
		m.HealthCheckHealthyThreshold = fwHelper.Int64ValueFromUint(item.HealthCheckHealthyThreshold)
	}

	if m.HealthCheckHost.IsUnknown() {
		m.HealthCheckHost = fwHelper.StringPointerValueOrNull(item.HealthCheckHost)
	}

	if m.HealthCheckHttpVersion.IsUnknown() {
		m.HealthCheckHttpVersion = fwHelper.StringPointerValueOrNull(item.HealthCheckHttpVersion)
	}

	if m.HealthCheckInterval.IsUnknown() {
		m.HealthCheckInterval = fwHelper.Int64ValueFromUint(item.HealthCheckInterval)
	}

	if m.HealthCheckMethod.IsUnknown() {
		m.HealthCheckMethod = fwHelper.StringPointerValueOrNull(item.HealthCheckMethod)
	}

	if m.HealthCheckPath.IsUnknown() {
		m.HealthCheckPath = fwHelper.StringPointerValueOrNull(item.HealthCheckPath)
	}

	if m.HealthCheckPort.IsUnknown() {
		m.HealthCheckPort = fwHelper.Int64ValueFromUint(item.HealthCheckPort)
	}

	if m.HealthCheckProtocol.IsUnknown() {
		m.HealthCheckProtocol = fwHelper.StringPointerValueOrNull(item.HealthCheckProtocol)
	}

	if m.HealthCheckTemplateName.IsUnknown() {
		m.HealthCheckTemplateName = fwHelper.StringPointerValueOrNull(item.HealthCheckTemplateName)
	}

	if m.HealthCheckTimeout.IsUnknown() {
		m.HealthCheckTimeout = fwHelper.Int64ValueFromUint(item.HealthCheckTimeout)
	}

	if m.HealthCheckUnhealthyThreshold.IsUnknown() {
		m.HealthCheckUnhealthyThreshold = fwHelper.Int64ValueFromUint(item.HealthCheckUnhealthyThreshold)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenHealthCheckTemplateTags(item.Tags, diags)
	}
}

// normalizeHealthCheckTemplateComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeHealthCheckTemplateComputedUnknowns(m *AlbHealthCheckTemplateResourceModel) {
	if m.HealthCheckCodes.IsUnknown() {
		m.HealthCheckCodes = types.SetNull(types.StringType)
	}

	if m.HealthCheckHealthyThreshold.IsUnknown() {
		m.HealthCheckHealthyThreshold = types.Int64Null()
	}

	if m.HealthCheckHost.IsUnknown() {
		m.HealthCheckHost = types.StringNull()
	}

	if m.HealthCheckHttpVersion.IsUnknown() {
		m.HealthCheckHttpVersion = types.StringNull()
	}

	if m.HealthCheckInterval.IsUnknown() {
		m.HealthCheckInterval = types.Int64Null()
	}

	if m.HealthCheckMethod.IsUnknown() {
		m.HealthCheckMethod = types.StringNull()
	}

	if m.HealthCheckPath.IsUnknown() {
		m.HealthCheckPath = types.StringNull()
	}

	if m.HealthCheckPort.IsUnknown() {
		m.HealthCheckPort = types.Int64Null()
	}

	if m.HealthCheckProtocol.IsUnknown() {
		m.HealthCheckProtocol = types.StringNull()
	}

	if m.HealthCheckTemplateName.IsUnknown() {
		m.HealthCheckTemplateName = types.StringNull()
	}

	if m.HealthCheckTimeout.IsUnknown() {
		m.HealthCheckTimeout = types.Int64Null()
	}

	if m.HealthCheckUnhealthyThreshold.IsUnknown() {
		m.HealthCheckUnhealthyThreshold = types.Int64Null()
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(healthCheckTemplateTagObjectType())
	}
}

// healthCheckTemplateTagAttrTypes mirrors the attribute types of a tag object.
func healthCheckTemplateTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// healthCheckTemplateTagObjectType is the element type of the tags set.
func healthCheckTemplateTagObjectType() attr.Type {
	return types.ObjectType{AttrTypes: healthCheckTemplateTagAttrTypes()}
}

// AlbHealthCheckTemplateTagModel maps one element of the tags set.
type AlbHealthCheckTemplateTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// expandHealthCheckTemplateTags converts the planned tags into SDK tag
// structures. null/unknown yields nil ("do not send this field").
func expandHealthCheckTemplateTags(ctx context.Context, tags types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if tags.IsNull() || tags.IsUnknown() {
		return nil
	}

	var tagModels []AlbHealthCheckTemplateTagModel
	diags.Append(tags.ElementsAs(ctx, &tagModels, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*albv20251030.TagInfo, 0, len(tagModels))
	for _, tag := range tagModels {
		result = append(result, &albv20251030.TagInfo{
			TagKey:   fwHelper.StringPointerFromValue(tag.TagKey),
			TagValue: fwHelper.StringPointerFromValue(tag.TagValue),
		})
	}

	return result
}

// flattenHealthCheckTemplateTags converts the cloud tags into a set. nil means
// "not returned" and yields null.
func flattenHealthCheckTemplateTags(tags []*albv20251030.TagInfo, diags *diag.Diagnostics) types.Set {
	if tags == nil {
		return types.SetNull(healthCheckTemplateTagObjectType())
	}

	return buildHealthCheckTemplateTagSet(tags, diags)
}

// flattenHealthCheckTemplateTagsOrPrev is the Read-refresh variant for a
// user-configurable collection: a cloud-omitted value keeps the previous one,
// and an empty cloud value while the practitioner never set it yields null
// (avoiding "was null, but now []").
func flattenHealthCheckTemplateTagsOrPrev(tags []*albv20251030.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	if tags == nil {
		return prev
	}

	if len(tags) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.SetNull(healthCheckTemplateTagObjectType())
	}

	return buildHealthCheckTemplateTagSet(tags, diags)
}

func buildHealthCheckTemplateTagSet(tags []*albv20251030.TagInfo, diags *diag.Diagnostics) types.Set {
	values := make([]attr.Value, 0, len(tags))
	for _, tag := range tags {
		objectValue, objectDiags := types.ObjectValue(
			healthCheckTemplateTagAttrTypes(),
			map[string]attr.Value{
				"tag_key":   fwHelper.StringPointerValueOrNull(tag.TagKey),
				"tag_value": fwHelper.StringPointerValueOrNull(tag.TagValue),
			},
		)
		diags.Append(objectDiags...)
		if diags.HasError() {
			return types.SetUnknown(healthCheckTemplateTagObjectType())
		}

		values = append(values, objectValue)
	}

	setValue, setDiags := types.SetValue(healthCheckTemplateTagObjectType(), values)
	diags.Append(setDiags...)
	if diags.HasError() {
		return types.SetUnknown(healthCheckTemplateTagObjectType())
	}

	return setValue
}

// findHealthCheckTemplate picks this resource's own item out of a describe
// list; "no match" is not-found.
func findHealthCheckTemplate(templates []*albv20251030.HealthCheckTemplate, templateId string) *albv20251030.HealthCheckTemplate {
	for _, template := range templates {
		if template.HealthCheckTemplateId != nil && *template.HealthCheckTemplateId == templateId {
			return template
		}
	}

	return nil
}
