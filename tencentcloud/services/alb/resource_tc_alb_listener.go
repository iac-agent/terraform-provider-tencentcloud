package alb

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only the extension interfaces are
// asserted; the base resource.Resource interface is checked implicitly by the
// factory return value.
var (
	_ resource.ResourceWithConfigure   = &AlbListenerResource{}
	_ resource.ResourceWithImportState = &AlbListenerResource{}
)

// NewAlbListenerResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbListenerResource() resource.Resource {
	return &AlbListenerResource{}
}

// AlbListenerResource implements resource.Resource for
// tencentcloud_alb_listener.
type AlbListenerResource struct {
	fw.ResourceWithConfigure
}

// AlbListenerResourceModel maps the schema attributes; each attribute appears
// exactly once.
type AlbListenerResourceModel struct {
	Id                  types.String `tfsdk:"id"`
	ListenerName        types.String `tfsdk:"listener_name"`
	ListenerPort        types.Int64  `tfsdk:"listener_port"`
	ListenerProtocol    types.String `tfsdk:"listener_protocol"`
	LoadBalancerId      types.String `tfsdk:"load_balancer_id"`
	DefaultActions      types.List   `tfsdk:"default_actions"`
	CaEnabled           types.Bool   `tfsdk:"ca_enabled"`
	CaCertificateIds    types.List   `tfsdk:"ca_certificate_ids"`
	CertificateIds      types.List   `tfsdk:"certificate_ids"`
	SecurityPolicyId    types.String `tfsdk:"security_policy_id"`
	Http2Enabled        types.Bool   `tfsdk:"http2_enabled"`
	GzipEnabled         types.Bool   `tfsdk:"gzip_enabled"`
	IdleTimeout         types.Int64  `tfsdk:"idle_timeout"`
	RequestTimeout      types.Int64  `tfsdk:"request_timeout"`
	XForwardedForConfig types.Object `tfsdk:"x_forwarded_for_config"`
	ClientToken         types.String `tfsdk:"client_token"`
	Tags                types.Set    `tfsdk:"tags"`
}

// AlbListenerDefaultActionModel is the element type of default_actions.
type AlbListenerDefaultActionModel struct {
	TargetGroupConfig types.Object `tfsdk:"target_group_config"`
	Type              types.String `tfsdk:"type"`
}

// AlbListenerTargetGroupConfigModel is the object type of
// default_actions[*].target_group_config.
type AlbListenerTargetGroupConfigModel struct {
	TargetGroups             types.List   `tfsdk:"target_groups"`
	TargetGroupStickySession types.Object `tfsdk:"target_group_sticky_session"`
}

// AlbListenerTargetGroupTupleModel is the element type of
// default_actions[*].target_group_config.target_groups.
type AlbListenerTargetGroupTupleModel struct {
	TargetGroupId types.String `tfsdk:"target_group_id"`
	Weight        types.Int64  `tfsdk:"weight"`
}

// AlbListenerTargetGroupStickySessionModel is the object type of
// default_actions[*].target_group_config.target_group_sticky_session.
type AlbListenerTargetGroupStickySessionModel struct {
	Enabled types.Bool  `tfsdk:"enabled"`
	Timeout types.Int64 `tfsdk:"timeout"`
}

// AlbListenerXForwardedForConfigModel is the object type of
// x_forwarded_for_config.
type AlbListenerXForwardedForConfigModel struct {
	XForwardedForAlbIdEnabled         types.Bool   `tfsdk:"x_forwarded_for_alb_id_enabled"`
	XForwardedForClientSrcPortEnabled types.Bool   `tfsdk:"x_forwarded_for_client_src_port_enabled"`
	XForwardedForHostEnabled          types.Bool   `tfsdk:"x_forwarded_for_host_enabled"`
	XForwardedForMode                 types.String `tfsdk:"x_forwarded_for_mode"`
	XForwardedForPortEnabled          types.Bool   `tfsdk:"x_forwarded_for_port_enabled"`
	XForwardedForProtoEnabled         types.Bool   `tfsdk:"x_forwarded_for_proto_enabled"`
	XTencentClientIdnEnabled          types.Bool   `tfsdk:"x_tencent_client_idn_enabled"`
	XTencentClientSdnEnabled          types.Bool   `tfsdk:"x_tencent_client_sdn_enabled"`
	XTencentClientSerialEnabled       types.Bool   `tfsdk:"x_tencent_client_serial_enabled"`
	XTencentClientVerifyEnabled       types.Bool   `tfsdk:"x_tencent_client_verify_enabled"`
}

// AlbListenerTagModel is the element type of tags.
type AlbListenerTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// Object types of the nested attributes above.
var (
	// AlbListenerTargetGroupTupleAttrTypes is the object type of the
	// target_groups elements.
	AlbListenerTargetGroupTupleAttrTypes = map[string]attr.Type{
		"target_group_id": types.StringType,
		"weight":          types.Int64Type,
	}

	// AlbListenerTargetGroupStickySessionAttrTypes is the object type of
	// target_group_sticky_session.
	AlbListenerTargetGroupStickySessionAttrTypes = map[string]attr.Type{
		"enabled": types.BoolType,
		"timeout": types.Int64Type,
	}

	// AlbListenerTargetGroupConfigAttrTypes is the object type of
	// target_group_config.
	AlbListenerTargetGroupConfigAttrTypes = map[string]attr.Type{
		"target_groups": types.ListType{
			ElemType: types.ObjectType{AttrTypes: AlbListenerTargetGroupTupleAttrTypes},
		},
		"target_group_sticky_session": types.ObjectType{AttrTypes: AlbListenerTargetGroupStickySessionAttrTypes},
	}

	// AlbListenerDefaultActionAttrTypes is the object type of the
	// default_actions elements.
	AlbListenerDefaultActionAttrTypes = map[string]attr.Type{
		"target_group_config": types.ObjectType{AttrTypes: AlbListenerTargetGroupConfigAttrTypes},
		"type":                types.StringType,
	}

	// AlbListenerXForwardedForConfigAttrTypes is the object type of
	// x_forwarded_for_config.
	AlbListenerXForwardedForConfigAttrTypes = map[string]attr.Type{
		"x_forwarded_for_alb_id_enabled":          types.BoolType,
		"x_forwarded_for_client_src_port_enabled": types.BoolType,
		"x_forwarded_for_host_enabled":            types.BoolType,
		"x_forwarded_for_mode":                    types.StringType,
		"x_forwarded_for_port_enabled":            types.BoolType,
		"x_forwarded_for_proto_enabled":           types.BoolType,
		"x_tencent_client_idn_enabled":            types.BoolType,
		"x_tencent_client_sdn_enabled":            types.BoolType,
		"x_tencent_client_serial_enabled":         types.BoolType,
		"x_tencent_client_verify_enabled":         types.BoolType,
	}

	// AlbListenerTagAttrTypes is the object type of the tags elements.
	AlbListenerTagAttrTypes = map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
)

func (r *AlbListenerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_listener"
}

func (r *AlbListenerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an ALB listener.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the listener, in the format of lst- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"listener_name": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Custom listener name. It must be 1 to 255 characters long and consist of characters from " +
					"the Chinese and harmless character sets; it can contain Chinese characters, letters, digits, " +
					"hyphens (-), forward slashes (/), half-width periods (.) and underscores (_).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"listener_port": schema.Int64Attribute{
				Required:    true,
				Description: "Port used by the frontend of the load balancer instance. Value range: 1 to 65535.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"listener_protocol": schema.StringAttribute{
				Required:    true,
				Description: "Listener protocol. Valid values: `HTTP`, `HTTPS`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the load balancer instance, in the format of alb- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"default_actions": schema.ListNestedAttribute{
				Required:    true,
				Description: "List of default forwarding rule actions. Currently only one default forwarding rule action can be added to a listener.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"target_group_config": schema.SingleNestedAttribute{
							Required:    true,
							Description: "Forwarding target group configuration. When creating a listener, the target group configuration in the forwarding action supports only a single target group.",
							Attributes: map[string]schema.Attribute{
								"target_groups": schema.ListNestedAttribute{
									Required:    true,
									Description: "List of target groups.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"target_group_id": schema.StringAttribute{
												Required:    true,
												Description: "Target group ID, in the format of lbtg- followed by 8 alphanumeric characters.",
											},
											"weight": schema.Int64Attribute{
												Optional:    true,
												Description: "Weight. Value range: [0, 100]. Default value: 10.",
											},
										},
									},
								},
								"target_group_sticky_session": schema.SingleNestedAttribute{
									Optional:    true,
									Description: "Session persistence between target groups.",
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Required:    true,
											Description: "Whether to enable session persistence. Disabled by default.",
										},
										"timeout": schema.Int64Attribute{
											Optional:    true,
											Description: "Timeout in seconds. Value range: 1 to 86400. Default value: 1000.",
										},
									},
								},
							},
						},
						"type": schema.StringAttribute{
							Required:    true,
							Description: "Forwarding action type. When creating a listener, the default forwarding action type supports only forwarding to a target group.",
						},
					},
				},
			},
			"ca_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable mutual authentication. Valid values: `true` (enabled), `false` (default value, disabled).",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"ca_certificate_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "List of CA certificate IDs configured for the listener. Currently only one CA certificate can be added to a listener. This parameter is required when `ca_enabled` is `true`.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"certificate_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "List of server certificate IDs.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"security_policy_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Security policy ID, in the format of tls- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"http2_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable HTTP/2. The default value is `false` for the HTTP protocol and `true` for the HTTPS protocol. Only the HTTPS protocol supports this parameter.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"gzip_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable Gzip compression. Valid values: `true` (default value, enabled), `false` (disabled).",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"idle_timeout": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Description: "Connection idle timeout in seconds. Value range: 1 to 600. Default value: 15. If no request " +
					"arrives within the timeout, the load balancer disconnects the current connection and creates a new one " +
					"for the next request.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					albListenerIdleTimeoutRangeValidator{},
				},
			},
			"request_timeout": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Description: "Connection request timeout in seconds. Value range: 1 to 600. Default value: 60. If the " +
					"backend server does not respond within the timeout, the load balancer gives up waiting and returns " +
					"HTTP 504 to the client.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"x_forwarded_for_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "X-Forwarded-For configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"x_forwarded_for_alb_id_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to obtain the load balancer instance ID through the ALB-ID header field. `true`: yes. `false`: no.",
					},
					"x_forwarded_for_client_src_port_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to obtain the port of the client accessing the load balancer through the X-Forwarded-Client-srcport header field. `true`: yes. `false`: no.",
					},
					"x_forwarded_for_host_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable obtaining the domain name of the client accessing the load balancer through the X-Forwarded-Host header field. `true`: yes. `false`: no.",
					},
					"x_forwarded_for_mode": schema.StringAttribute{
						Optional: true,
						Description: "Specifies how to process the X-Forwarded-For (XFF) HTTP header field. `append`: append " +
							"mode (default), appends the real client IP address to the end of the X-Forwarded-For header while " +
							"keeping the original XFF chain information. `remove`: remove mode, removes the X-Forwarded-For " +
							"header field and does not pass it to the backend server. `passthrough`: passthrough mode, keeps " +
							"the X-Forwarded-For header unchanged and passes it to the backend server without any modification.",
					},
					"x_forwarded_for_port_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to obtain the listening port of the load balancer through the X-Forwarded-Port header field. `true`: yes. `false`: no.",
					},
					"x_forwarded_for_proto_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to obtain the listener protocol of the load balancer through the X-Forwarded-Proto header field. `true`: yes. `false`: no.",
					},
					"x_tencent_client_idn_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to access the issuer of the client certificate `$ssl_client_i_dn` through the X-Tencent-Client-IDN header. `true`: yes. `false`: no.",
					},
					"x_tencent_client_sdn_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to access the subject of the client certificate `$ssl_client_s_dn` through the X-Tencent-Client-SDN header. `true`: yes. `false`: no.",
					},
					"x_tencent_client_serial_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to access the serial number of the client certificate `$ssl_client_serial` through the X-Tencent-Client-Serial header. `true`: yes. `false`: no.",
					},
					"x_tencent_client_verify_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to access the verification result of the client certificate `$ssl_client_verify` through the X-Tencent-Client-Verify header. `true`: yes. `false`: no.",
					},
				},
			},
			"client_token": schema.StringAttribute{
				Optional: true,
				Description: "Client token used to ensure request idempotency. Generate a value on your client and make " +
					"sure it is unique among different requests. `client_token` supports only ASCII characters.",
			},
			// The tags are only accepted by the create API: ModifyListenerAttributes
			// does not carry them, so a change forces a recreation instead of being
			// silently dropped.
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tag list. A maximum of 20 tags are supported.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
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
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *AlbListenerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbListenerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createListenerRequest := albv20251030.NewCreateListenerRequest()
	createListenerRequest.LoadBalancerId = plan.LoadBalancerId.ValueStringPointer()
	createListenerRequest.ListenerPort = fwHelper.Uint64PointerFromValue(plan.ListenerPort)
	createListenerRequest.ListenerProtocol = plan.ListenerProtocol.ValueStringPointer()
	createListenerRequest.DefaultActions = expandAlbListenerDefaultActions(ctx, plan.DefaultActions, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !plan.ListenerName.IsNull() && !plan.ListenerName.IsUnknown() {
		createListenerRequest.ListenerName = plan.ListenerName.ValueStringPointer()
	}
	if !plan.CaEnabled.IsNull() && !plan.CaEnabled.IsUnknown() {
		createListenerRequest.CaEnabled = plan.CaEnabled.ValueBoolPointer()
	}
	if !plan.CaCertificateIds.IsNull() && !plan.CaCertificateIds.IsUnknown() {
		createListenerRequest.CaCertificateIds = fwHelper.PointersFromList[string](ctx, plan.CaCertificateIds, &resp.Diagnostics)
	}
	if !plan.CertificateIds.IsNull() && !plan.CertificateIds.IsUnknown() {
		createListenerRequest.CertificateIds = fwHelper.PointersFromList[string](ctx, plan.CertificateIds, &resp.Diagnostics)
	}
	if !plan.SecurityPolicyId.IsNull() && !plan.SecurityPolicyId.IsUnknown() {
		createListenerRequest.SecurityPolicyId = plan.SecurityPolicyId.ValueStringPointer()
	}
	if !plan.Http2Enabled.IsNull() && !plan.Http2Enabled.IsUnknown() {
		createListenerRequest.Http2Enabled = plan.Http2Enabled.ValueBoolPointer()
	}
	if !plan.GzipEnabled.IsNull() && !plan.GzipEnabled.IsUnknown() {
		createListenerRequest.GzipEnabled = plan.GzipEnabled.ValueBoolPointer()
	}
	if !plan.IdleTimeout.IsNull() && !plan.IdleTimeout.IsUnknown() {
		createListenerRequest.IdleTimeout = fwHelper.Uint64PointerFromValue(plan.IdleTimeout)
	}
	if !plan.RequestTimeout.IsNull() && !plan.RequestTimeout.IsUnknown() {
		createListenerRequest.RequestTimeout = fwHelper.Uint64PointerFromValue(plan.RequestTimeout)
	}
	if !plan.XForwardedForConfig.IsNull() && !plan.XForwardedForConfig.IsUnknown() {
		createListenerRequest.XForwardedForConfig = expandAlbListenerXForwardedForConfig(ctx, plan.XForwardedForConfig, &resp.Diagnostics)
	}
	if !plan.ClientToken.IsNull() && !plan.ClientToken.IsUnknown() {
		createListenerRequest.ClientToken = plan.ClientToken.ValueStringPointer()
	}
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		createListenerRequest.Tags = expandAlbListenerTags(ctx, plan.Tags, &resp.Diagnostics)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	listenerId, err := service.CreateListener(ctx, createListenerRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB listener",
			fmt.Sprintf("CreateListener failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if listenerId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB listener",
			"CreateListener returned an empty listener id.",
		)

		return
	}

	plan.Id = types.StringValue(listenerId)

	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values, so they are normalized to null before the defensive
	// persist below. The read-back afterwards fills them with cloud values.
	normalizeAlbListenerComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeListenerDetailRequest := albv20251030.NewDescribeListenerDetailRequest()
	describeListenerDetailRequest.ListenerId = fwHelper.String(listenerId)
	describeListenerDetailRequest.LoadBalancerId = plan.LoadBalancerId.ValueStringPointer()

	item, err := service.DescribeListenerDetail(ctx, describeListenerDetailRequest)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddError(
				"ALB listener not readable after create",
				fmt.Sprintf("listener %s was created but cannot be read back", listenerId),
			)

			return
		}

		resp.Diagnostics.AddError("Error reading ALB listener after create", err.Error())
		return
	}

	// The plan values are known at this point: the Optional+Computed attributes
	// the practitioner omitted were normalized to null above and the ones that
	// were indeed omitted (null, not set by the user) adopt the cloud value,
	// while every configured value stays verbatim so the post-apply state
	// matches the plan.
	resp.Diagnostics.Append(refreshAlbListenerModelForCreate(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbListenerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbListenerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listenerId := state.Id.ValueString()

	describeListenerDetailRequest := albv20251030.NewDescribeListenerDetailRequest()
	describeListenerDetailRequest.ListenerId = fwHelper.String(listenerId)
	describeListenerDetailRequest.LoadBalancerId = state.LoadBalancerId.ValueStringPointer()

	service := NewAlbService(r.Client())

	item, err := service.DescribeListenerDetail(ctx, describeListenerDetailRequest)
	if err != nil {
		// DescribeListenerDetail is an exact lookup, so the service reports a
		// response without a listener id through the shared not-found sentinel.
		// The not-found judgement stays inline here (a later unconditional
		// State.Set in a shared helper would overwrite the removal).
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB listener %s not found, removing from state.", listenerId),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading ALB listener", err.Error())
		return
	}

	resp.Diagnostics.Append(refreshAlbListenerModelForRead(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *AlbListenerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbListenerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbListenerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listenerId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	// ModifyListenerAttributes only covers the attributes grouped below; every
	// other attribute is RequiresReplace in the schema. The guard keeps a plan
	// that changes none of them from sending a pointless no-change request.
	if !plan.ListenerName.Equal(state.ListenerName) ||
		!plan.DefaultActions.Equal(state.DefaultActions) ||
		!plan.CaEnabled.Equal(state.CaEnabled) ||
		!plan.CaCertificateIds.Equal(state.CaCertificateIds) ||
		!plan.CertificateIds.Equal(state.CertificateIds) ||
		!plan.SecurityPolicyId.Equal(state.SecurityPolicyId) ||
		!plan.Http2Enabled.Equal(state.Http2Enabled) ||
		!plan.GzipEnabled.Equal(state.GzipEnabled) ||
		!plan.IdleTimeout.Equal(state.IdleTimeout) ||
		!plan.RequestTimeout.Equal(state.RequestTimeout) ||
		!plan.XForwardedForConfig.Equal(state.XForwardedForConfig) ||
		!plan.ClientToken.Equal(state.ClientToken) {
		modifyListenerAttributesRequest := albv20251030.NewModifyListenerAttributesRequest()
		modifyListenerAttributesRequest.ListenerId = fwHelper.String(listenerId)
		modifyListenerAttributesRequest.LoadBalancerId = state.LoadBalancerId.ValueStringPointer()

		if !plan.ListenerName.IsNull() && !plan.ListenerName.IsUnknown() {
			modifyListenerAttributesRequest.ListenerName = plan.ListenerName.ValueStringPointer()
		}
		if !plan.DefaultActions.IsNull() && !plan.DefaultActions.IsUnknown() {
			modifyListenerAttributesRequest.DefaultActions = expandAlbListenerDefaultActions(ctx, plan.DefaultActions, &resp.Diagnostics)
		}
		if !plan.CaEnabled.IsNull() && !plan.CaEnabled.IsUnknown() {
			modifyListenerAttributesRequest.CaEnabled = plan.CaEnabled.ValueBoolPointer()
		}
		if !plan.CaCertificateIds.IsNull() && !plan.CaCertificateIds.IsUnknown() {
			modifyListenerAttributesRequest.CaCertificateIds = fwHelper.PointersFromList[string](ctx, plan.CaCertificateIds, &resp.Diagnostics)
		}
		if !plan.CertificateIds.IsNull() && !plan.CertificateIds.IsUnknown() {
			modifyListenerAttributesRequest.CertificateIds = fwHelper.PointersFromList[string](ctx, plan.CertificateIds, &resp.Diagnostics)
		}
		if !plan.SecurityPolicyId.IsNull() && !plan.SecurityPolicyId.IsUnknown() {
			modifyListenerAttributesRequest.SecurityPolicyId = plan.SecurityPolicyId.ValueStringPointer()
		}
		if !plan.Http2Enabled.IsNull() && !plan.Http2Enabled.IsUnknown() {
			modifyListenerAttributesRequest.Http2Enabled = plan.Http2Enabled.ValueBoolPointer()
		}
		if !plan.GzipEnabled.IsNull() && !plan.GzipEnabled.IsUnknown() {
			modifyListenerAttributesRequest.GzipEnabled = plan.GzipEnabled.ValueBoolPointer()
		}
		if !plan.IdleTimeout.IsNull() && !plan.IdleTimeout.IsUnknown() {
			modifyListenerAttributesRequest.IdleTimeout = fwHelper.Uint64PointerFromValue(plan.IdleTimeout)
		}
		if !plan.RequestTimeout.IsNull() && !plan.RequestTimeout.IsUnknown() {
			modifyListenerAttributesRequest.RequestTimeout = fwHelper.Uint64PointerFromValue(plan.RequestTimeout)
		}
		if !plan.XForwardedForConfig.IsNull() && !plan.XForwardedForConfig.IsUnknown() {
			modifyListenerAttributesRequest.XForwardedForConfig = expandAlbListenerXForwardedForConfig(ctx, plan.XForwardedForConfig, &resp.Diagnostics)
		}
		if !plan.ClientToken.IsNull() && !plan.ClientToken.IsUnknown() {
			modifyListenerAttributesRequest.ClientToken = plan.ClientToken.ValueStringPointer()
		}
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyListenerAttributes(ctx, modifyListenerAttributesRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB listener",
				fmt.Sprintf("ModifyListenerAttributes failed: %v", err),
			)

			return
		}
	}

	describeListenerDetailRequest := albv20251030.NewDescribeListenerDetailRequest()
	describeListenerDetailRequest.ListenerId = fwHelper.String(listenerId)
	describeListenerDetailRequest.LoadBalancerId = state.LoadBalancerId.ValueStringPointer()

	item, err := service.DescribeListenerDetail(ctx, describeListenerDetailRequest)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddError(
				"ALB listener not readable after update",
				fmt.Sprintf("listener %s was updated but cannot be read back", listenerId),
			)

			return
		}

		resp.Diagnostics.AddError("Error reading ALB listener after update", err.Error())
		return
	}

	plan.Id = state.Id
	// Optional+Computed attributes the practitioner omitted plan as the previous
	// state value (UseStateForUnknown); writing the cloud value back for them is
	// safe because it equals the state, and configured values stay verbatim.
	resp.Diagnostics.Append(refreshAlbListenerModelForCreate(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbListenerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbListenerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteListenerRequest := albv20251030.NewDeleteListenerRequest()
	deleteListenerRequest.ListenerIds = []*string{fwHelper.String(state.Id.ValueString())}
	deleteListenerRequest.LoadBalancerId = state.LoadBalancerId.ValueStringPointer()

	service := NewAlbService(r.Client())

	if err := service.DeleteListener(ctx, deleteListenerRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB listener",
			fmt.Sprintf("DeleteListener failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// load_balancer_id#listener_id: DescribeListenerDetail addresses a listener by
// the load balancer and listener id pair, so the load balancer id has to be
// provided on import. The state id itself stays the listener id.
func (r *AlbListenerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[0])...)
}

// refreshAlbListenerModelForCreate copies cloud values into the model after a
// create or update.
//
// The post-apply state must match the plan for every attribute whose planned
// value was known, so configured values are kept verbatim. Only attributes the
// practitioner omitted are null in the plan by this point: they adopt the cloud
// value so the state records the real cloud configuration. Drift of configured
// values is reported by the Read refresh instead.
func refreshAlbListenerModelForCreate(ctx context.Context, m *AlbListenerResourceModel, item *albv20251030.DescribeListenerDetailResponseParams) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	if m.ListenerName.IsNull() {
		m.ListenerName = fwHelper.StringPointerValueOrNull(item.ListenerName)
	}
	if m.CaEnabled.IsNull() {
		m.CaEnabled = fwHelper.BoolValueOrNull(item.CaEnabled)
	}
	if m.CaCertificateIds.IsNull() {
		m.CaCertificateIds = fwHelper.ListFromPointers(ctx, types.StringType, item.CaCertificateIds, &diags)
	}
	if m.CertificateIds.IsNull() {
		m.CertificateIds = fwHelper.ListFromPointers(ctx, types.StringType, item.CertificateIds, &diags)
	}
	if m.SecurityPolicyId.IsNull() {
		m.SecurityPolicyId = fwHelper.StringPointerValueOrNull(item.SecurityPolicyId)
	}
	if m.Http2Enabled.IsNull() {
		m.Http2Enabled = fwHelper.BoolValueOrNull(item.Http2Enabled)
	}
	if m.GzipEnabled.IsNull() {
		m.GzipEnabled = fwHelper.BoolValueOrNull(item.GzipEnabled)
	}
	if m.IdleTimeout.IsNull() {
		m.IdleTimeout = fwHelper.Int64ValueFromUint(item.IdleTimeout)
	}
	if m.RequestTimeout.IsNull() {
		m.RequestTimeout = fwHelper.Int64ValueFromUint(item.RequestTimeout)
	}

	return diags
}

// refreshAlbListenerModelForRead copies the cloud-owned values into the model
// during a refresh.
//
// Every attribute here is user-configurable, so a value the cloud omitted keeps
// the previous one (the `OrPrev` family), otherwise Terraform fails the
// post-apply consistency check with "was <value>, but now null".
func refreshAlbListenerModelForRead(ctx context.Context, m *AlbListenerResourceModel, item *albv20251030.DescribeListenerDetailResponseParams) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.ListenerName = fwHelper.StringValueOrPrev(item.ListenerName, m.ListenerName)
	m.CaEnabled = fwHelper.BoolValueOrPrev(item.CaEnabled, m.CaEnabled)
	m.CaCertificateIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.CaCertificateIds, m.CaCertificateIds, &diags)
	m.CertificateIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.CertificateIds, m.CertificateIds, &diags)
	m.SecurityPolicyId = fwHelper.StringValueOrPrev(item.SecurityPolicyId, m.SecurityPolicyId)
	m.Http2Enabled = fwHelper.BoolValueOrPrev(item.Http2Enabled, m.Http2Enabled)
	m.GzipEnabled = fwHelper.BoolValueOrPrev(item.GzipEnabled, m.GzipEnabled)
	m.IdleTimeout = fwHelper.Int64ValueFromUintOrPrev(item.IdleTimeout, m.IdleTimeout)
	m.RequestTimeout = fwHelper.Int64ValueFromUintOrPrev(item.RequestTimeout, m.RequestTimeout)
	m.XForwardedForConfig = flattenAlbListenerXForwardedForConfig(ctx, item.XForwardedForConfig, m.XForwardedForConfig, &diags)

	return diags
}

// flattenAlbListenerXForwardedForConfig refreshes the X-Forwarded-For
// configuration, keeping only the sub-fields the practitioner actually
// configured: a sub-field that is null in the previous value stays null instead
// of adopting a cloud default, so an omitted sub-field never turns into a
// permanent diff against the configuration. When the whole block was not
// configured, the previous value is kept as is.
func flattenAlbListenerXForwardedForConfig(ctx context.Context, cloud *albv20251030.XForwardedForConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil || prev.IsNull() || prev.IsUnknown() {
		return prev
	}

	var config AlbListenerXForwardedForConfigModel
	diags.Append(prev.As(ctx, &config, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return prev
	}

	value, d := types.ObjectValue(AlbListenerXForwardedForConfigAttrTypes, map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled": albListenerBoolIfConfigured(
			cloud.XForwardedForAlbIdEnabled, config.XForwardedForAlbIdEnabled),
		"x_forwarded_for_client_src_port_enabled": albListenerBoolIfConfigured(
			cloud.XForwardedForClientSrcPortEnabled, config.XForwardedForClientSrcPortEnabled),
		"x_forwarded_for_host_enabled": albListenerBoolIfConfigured(
			cloud.XForwardedForHostEnabled, config.XForwardedForHostEnabled),
		"x_forwarded_for_mode": albListenerStringIfConfigured(
			cloud.XForwardedForMode, config.XForwardedForMode),
		"x_forwarded_for_port_enabled": albListenerBoolIfConfigured(
			cloud.XForwardedForPortEnabled, config.XForwardedForPortEnabled),
		"x_forwarded_for_proto_enabled": albListenerBoolIfConfigured(
			cloud.XForwardedForProtoEnabled, config.XForwardedForProtoEnabled),
		"x_tencent_client_idn_enabled": albListenerBoolIfConfigured(
			cloud.XTencentClientIDNEnabled, config.XTencentClientIdnEnabled),
		"x_tencent_client_sdn_enabled": albListenerBoolIfConfigured(
			cloud.XTencentClientSDNEnabled, config.XTencentClientSdnEnabled),
		"x_tencent_client_serial_enabled": albListenerBoolIfConfigured(
			cloud.XTencentClientSerialEnabled, config.XTencentClientSerialEnabled),
		"x_tencent_client_verify_enabled": albListenerBoolIfConfigured(
			cloud.XTencentClientVerifyEnabled, config.XTencentClientVerifyEnabled),
	})
	diags.Append(d...)
	if diags.HasError() {
		return prev
	}

	return value
}

// albListenerBoolIfConfigured refreshes a bool sub-field only when the
// practitioner configured it, so an omitted sub-field keeps its null value.
func albListenerBoolIfConfigured(cloud *bool, prev types.Bool) types.Bool {
	if prev.IsNull() || prev.IsUnknown() {
		return types.BoolNull()
	}

	return fwHelper.BoolValueOrPrev(cloud, prev)
}

// albListenerStringIfConfigured is albListenerBoolIfConfigured for string
// sub-fields.
func albListenerStringIfConfigured(cloud *string, prev types.String) types.String {
	if prev.IsNull() || prev.IsUnknown() {
		return types.StringNull()
	}

	return fwHelper.StringValueOrPrev(cloud, prev)
}

// normalizeAlbListenerComputedUnknowns rewrites unknown computed attributes to
// null so the model can be persisted into state before the read-back fills them
// with the cloud-side values.
func normalizeAlbListenerComputedUnknowns(m *AlbListenerResourceModel) {
	if m.ListenerName.IsUnknown() {
		m.ListenerName = types.StringNull()
	}
	if m.CaEnabled.IsUnknown() {
		m.CaEnabled = types.BoolNull()
	}
	if m.CaCertificateIds.IsUnknown() {
		m.CaCertificateIds = types.ListNull(types.StringType)
	}
	if m.CertificateIds.IsUnknown() {
		m.CertificateIds = types.ListNull(types.StringType)
	}
	if m.SecurityPolicyId.IsUnknown() {
		m.SecurityPolicyId = types.StringNull()
	}
	if m.Http2Enabled.IsUnknown() {
		m.Http2Enabled = types.BoolNull()
	}
	if m.GzipEnabled.IsUnknown() {
		m.GzipEnabled = types.BoolNull()
	}
	if m.IdleTimeout.IsUnknown() {
		m.IdleTimeout = types.Int64Null()
	}
	if m.RequestTimeout.IsUnknown() {
		m.RequestTimeout = types.Int64Null()
	}
	if m.XForwardedForConfig.IsUnknown() {
		m.XForwardedForConfig = types.ObjectNull(AlbListenerXForwardedForConfigAttrTypes)
	}
}

// expandAlbListenerDefaultActions converts default_actions into the SDK
// representation.
func expandAlbListenerDefaultActions(ctx context.Context, list types.List, diags *diag.Diagnostics) []*albv20251030.DefaultAction {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}

	var items []AlbListenerDefaultActionModel
	diags.Append(list.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	out := make([]*albv20251030.DefaultAction, 0, len(items))
	for i := range items {
		action := &albv20251030.DefaultAction{}
		if !items[i].Type.IsNull() && !items[i].Type.IsUnknown() {
			action.Type = items[i].Type.ValueStringPointer()
		}

		if !items[i].TargetGroupConfig.IsNull() && !items[i].TargetGroupConfig.IsUnknown() {
			var config AlbListenerTargetGroupConfigModel
			diags.Append(items[i].TargetGroupConfig.As(ctx, &config, basetypes.ObjectAsOptions{})...)
			if diags.HasError() {
				return nil
			}

			targetGroupConfig := &albv20251030.TargetGroupConfig{}

			if !config.TargetGroups.IsNull() && !config.TargetGroups.IsUnknown() {
				var tuples []AlbListenerTargetGroupTupleModel
				diags.Append(config.TargetGroups.ElementsAs(ctx, &tuples, false)...)
				if diags.HasError() {
					return nil
				}

				targetGroups := make([]*albv20251030.TargetGroupTuple, 0, len(tuples))
				for j := range tuples {
					tuple := &albv20251030.TargetGroupTuple{}
					if !tuples[j].TargetGroupId.IsNull() && !tuples[j].TargetGroupId.IsUnknown() {
						tuple.TargetGroupId = tuples[j].TargetGroupId.ValueStringPointer()
					}
					if !tuples[j].Weight.IsNull() && !tuples[j].Weight.IsUnknown() {
						tuple.Weight = tuples[j].Weight.ValueInt64Pointer()
					}

					targetGroups = append(targetGroups, tuple)
				}

				targetGroupConfig.TargetGroups = targetGroups
			}

			if !config.TargetGroupStickySession.IsNull() && !config.TargetGroupStickySession.IsUnknown() {
				var sticky AlbListenerTargetGroupStickySessionModel
				diags.Append(config.TargetGroupStickySession.As(ctx, &sticky, basetypes.ObjectAsOptions{})...)
				if diags.HasError() {
					return nil
				}

				stickySession := &albv20251030.TargetGroupStickySession{}
				if !sticky.Enabled.IsNull() && !sticky.Enabled.IsUnknown() {
					stickySession.Enabled = sticky.Enabled.ValueBoolPointer()
				}
				if !sticky.Timeout.IsNull() && !sticky.Timeout.IsUnknown() {
					stickySession.Timeout = sticky.Timeout.ValueInt64Pointer()
				}

				targetGroupConfig.TargetGroupStickySession = stickySession
			}

			action.TargetGroupConfig = targetGroupConfig
		}

		out = append(out, action)
	}

	return out
}

// expandAlbListenerXForwardedForConfig converts x_forwarded_for_config into the
// SDK representation.
func expandAlbListenerXForwardedForConfig(ctx context.Context, obj types.Object, diags *diag.Diagnostics) *albv20251030.XForwardedForConfig {
	if obj.IsNull() || obj.IsUnknown() {
		return nil
	}

	var config AlbListenerXForwardedForConfigModel
	diags.Append(obj.As(ctx, &config, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	out := &albv20251030.XForwardedForConfig{}
	if !config.XForwardedForAlbIdEnabled.IsNull() && !config.XForwardedForAlbIdEnabled.IsUnknown() {
		out.XForwardedForAlbIdEnabled = config.XForwardedForAlbIdEnabled.ValueBoolPointer()
	}
	if !config.XForwardedForClientSrcPortEnabled.IsNull() && !config.XForwardedForClientSrcPortEnabled.IsUnknown() {
		out.XForwardedForClientSrcPortEnabled = config.XForwardedForClientSrcPortEnabled.ValueBoolPointer()
	}
	if !config.XForwardedForHostEnabled.IsNull() && !config.XForwardedForHostEnabled.IsUnknown() {
		out.XForwardedForHostEnabled = config.XForwardedForHostEnabled.ValueBoolPointer()
	}
	if !config.XForwardedForMode.IsNull() && !config.XForwardedForMode.IsUnknown() {
		out.XForwardedForMode = config.XForwardedForMode.ValueStringPointer()
	}
	if !config.XForwardedForPortEnabled.IsNull() && !config.XForwardedForPortEnabled.IsUnknown() {
		out.XForwardedForPortEnabled = config.XForwardedForPortEnabled.ValueBoolPointer()
	}
	if !config.XForwardedForProtoEnabled.IsNull() && !config.XForwardedForProtoEnabled.IsUnknown() {
		out.XForwardedForProtoEnabled = config.XForwardedForProtoEnabled.ValueBoolPointer()
	}
	if !config.XTencentClientIdnEnabled.IsNull() && !config.XTencentClientIdnEnabled.IsUnknown() {
		out.XTencentClientIDNEnabled = config.XTencentClientIdnEnabled.ValueBoolPointer()
	}
	if !config.XTencentClientSdnEnabled.IsNull() && !config.XTencentClientSdnEnabled.IsUnknown() {
		out.XTencentClientSDNEnabled = config.XTencentClientSdnEnabled.ValueBoolPointer()
	}
	if !config.XTencentClientSerialEnabled.IsNull() && !config.XTencentClientSerialEnabled.IsUnknown() {
		out.XTencentClientSerialEnabled = config.XTencentClientSerialEnabled.ValueBoolPointer()
	}
	if !config.XTencentClientVerifyEnabled.IsNull() && !config.XTencentClientVerifyEnabled.IsUnknown() {
		out.XTencentClientVerifyEnabled = config.XTencentClientVerifyEnabled.ValueBoolPointer()
	}

	return out
}

// expandAlbListenerTags converts tags into the SDK representation.
func expandAlbListenerTags(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var items []AlbListenerTagModel
	diags.Append(set.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	out := make([]*albv20251030.TagInfo, 0, len(items))
	for i := range items {
		tag := &albv20251030.TagInfo{}
		if !items[i].TagKey.IsNull() && !items[i].TagKey.IsUnknown() {
			tag.TagKey = items[i].TagKey.ValueStringPointer()
		}
		if !items[i].TagValue.IsNull() && !items[i].TagValue.IsUnknown() {
			tag.TagValue = items[i].TagValue.ValueStringPointer()
		}

		out = append(out, tag)
	}

	return out
}

// albListenerIdleTimeoutMin and albListenerIdleTimeoutMax are the value range
// documented by CreateListener / ModifyListenerAttributes for IdleTimeout.
const (
	albListenerIdleTimeoutMin = 1
	albListenerIdleTimeoutMax = 600
)

// albListenerIdleTimeoutRangeValidator validates that idle_timeout stays inside
// the range accepted by the cloud API, so an out-of-range value fails during
// plan/validate instead of at apply time. A null value is valid (the cloud
// applies its default); an unknown value (not known until apply) is skipped.
type albListenerIdleTimeoutRangeValidator struct{}

func (v albListenerIdleTimeoutRangeValidator) Description(_ context.Context) string {
	return "value must be between 1 and 600"
}

func (v albListenerIdleTimeoutRangeValidator) MarkdownDescription(_ context.Context) string {
	return "value must be between `1` and `600`"
}

func (v albListenerIdleTimeoutRangeValidator) ValidateInt64(_ context.Context, req validator.Int64Request, resp *validator.Int64Response) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueInt64()
	if value < albListenerIdleTimeoutMin || value > albListenerIdleTimeoutMax {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid idle_timeout value",
			fmt.Sprintf(
				"idle_timeout must be between %d and %d, got %d.",
				albListenerIdleTimeoutMin, albListenerIdleTimeoutMax, value,
			),
		)
	}
}
