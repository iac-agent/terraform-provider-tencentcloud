package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbListenersDataSource{}

// NewAlbListenersDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbListenersDataSource() datasource.DataSource {
	return &AlbListenersDataSource{}
}

// AlbListenersDataSource implements datasource.DataSource for
// the tencentcloud_alb_listeners data source.
type AlbListenersDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbListenersDataSourceModel maps the schema attributes.
type AlbListenersDataSourceModel struct {
	Id             types.String `tfsdk:"id"`
	LoadBalancerId types.String `tfsdk:"load_balancer_id"`
	Filters        types.List   `tfsdk:"filters"`
	ListenerIds    types.List   `tfsdk:"listener_ids"`
	Listeners      types.List   `tfsdk:"listeners"`
}

// AlbListenersFilterModel is the element type of filters.
type AlbListenersFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// AlbListenersFilterAttrTypes is the object type of the filters elements.
var AlbListenersFilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// AlbListenersItemModel is the element type of listeners.
type AlbListenersItemModel struct {
	CaEnable            types.Bool   `tfsdk:"ca_enable"`
	CreateTime          types.String `tfsdk:"create_time"`
	GzipEnabled         types.Bool   `tfsdk:"gzip_enabled"`
	Http2Enable         types.Bool   `tfsdk:"http2_enable"`
	IdleTimeout         types.Int64  `tfsdk:"idle_timeout"`
	ListenerId          types.String `tfsdk:"listener_id"`
	ListenerName        types.String `tfsdk:"listener_name"`
	ListenerPort        types.Int64  `tfsdk:"listener_port"`
	ListenerProtocol    types.String `tfsdk:"listener_protocol"`
	ListenerStatus      types.String `tfsdk:"listener_status"`
	ModifyTime          types.String `tfsdk:"modify_time"`
	RequestTimeout      types.Int64  `tfsdk:"request_timeout"`
	Tags                types.Set    `tfsdk:"tags"`
	TlsSecurityPolicyId types.String `tfsdk:"tls_security_policy_id"`
	XForwardedForConfig types.Object `tfsdk:"x_forwarded_for_config"`
}

// AlbListenersTagModel is the element type of listeners[].tags.
type AlbListenersTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbListenersTagAttrTypes is the object type of the tags elements.
var AlbListenersTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// AlbListenersXForwardedForConfigAttrTypes is the object type of
// listeners[].x_forwarded_for_config.
var AlbListenersXForwardedForConfigAttrTypes = map[string]attr.Type{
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

// AlbListenersItemAttrTypes is the object type of the listeners elements.
var AlbListenersItemAttrTypes = map[string]attr.Type{
	"ca_enable":              types.BoolType,
	"create_time":            types.StringType,
	"gzip_enabled":           types.BoolType,
	"http2_enable":           types.BoolType,
	"idle_timeout":           types.Int64Type,
	"listener_id":            types.StringType,
	"listener_name":          types.StringType,
	"listener_port":          types.Int64Type,
	"listener_protocol":      types.StringType,
	"listener_status":        types.StringType,
	"modify_time":            types.StringType,
	"request_timeout":        types.Int64Type,
	"tags":                   types.SetType{ElemType: types.ObjectType{AttrTypes: AlbListenersTagAttrTypes}},
	"tls_security_policy_id": types.StringType,
	"x_forwarded_for_config": types.ObjectType{AttrTypes: AlbListenersXForwardedForConfigAttrTypes},
}

func (d *AlbListenersDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_listeners"
}

func (d *AlbListenersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of ALB listeners.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the load balancer instance, in the format of alb- followed by 8 alphanumeric characters.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "List of filter conditions. Up to 20 filters are supported. The following fields are supported: Protocol (protocol type), Tags (tags).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Array of filter values.",
						},
					},
				},
			},
			"listener_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of listener IDs. The ID is in the format of lst- followed by 8 alphanumeric characters.",
			},
			// ---- Query outputs ----
			"listeners": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Listener information.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ca_enable": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether mutual authentication is enabled.",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time of the listener instance. Format: ISO 8601 (for example, 2025-01-01T08:30:00+08:00).",
						},
						"gzip_enabled": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether Gzip compression is enabled.",
						},
						"http2_enable": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether HTTP/2 is enabled.",
						},
						"idle_timeout": schema.Int64Attribute{
							Computed:    true,
							Description: "Idle timeout.",
						},
						"listener_id": schema.StringAttribute{
							Computed:    true,
							Description: "Listener ID, in the format of lst- followed by 8 alphanumeric characters.",
						},
						"listener_name": schema.StringAttribute{
							Computed:    true,
							Description: "Listener name.",
						},
						"listener_port": schema.Int64Attribute{
							Computed:    true,
							Description: "Listener port.",
						},
						"listener_protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Listener protocol.",
						},
						"listener_status": schema.StringAttribute{
							Computed:    true,
							Description: "Listener status. Valid values: Active (running), Provisioning (creating), Configuring (modifying), ProvisionFailed (creation failed).",
						},
						"modify_time": schema.StringAttribute{
							Computed:    true,
							Description: "Last modification time of the listener instance. Format: ISO 8601 (for example, 2025-01-01T08:30:00+08:00).",
						},
						"request_timeout": schema.Int64Attribute{
							Computed:    true,
							Description: "Connection request timeout.",
						},
						"tags": schema.SetNestedAttribute{
							Computed:    true,
							Description: "Tags.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag_key": schema.StringAttribute{
										Computed:    true,
										Description: "Key of the tag.",
									},
									"tag_value": schema.StringAttribute{
										Computed:    true,
										Description: "Value of the tag.",
									},
								},
							},
						},
						"tls_security_policy_id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the security policy.",
						},
						"x_forwarded_for_config": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "XForwardedFor configuration.",
							Attributes: map[string]schema.Attribute{
								"x_forwarded_for_alb_id_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to obtain the load balancer instance ID through the ALB-ID header field. true: yes. false: no.",
								},
								"x_forwarded_for_client_src_port_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to obtain the port of the client accessing the load balancer instance through the X-Forwarded-Client-srcport header field. true: yes. false: no.",
								},
								"x_forwarded_for_host_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to obtain the domain name of the client accessing the load balancer instance through the X-Forwarded-Host header field. true: yes. false: no.",
								},
								"x_forwarded_for_mode": schema.StringAttribute{
									Computed:    true,
									Description: "Specifies how to process the X-Forwarded-For (XFF) HTTP header field. append: append mode (default), appends the real IP address of the client to the end of the X-Forwarded-For header, keeping the existing XFF chain information. remove: remove mode, removes the X-Forwarded-For header field and does not pass it to the backend server. passthrough: passthrough mode, keeps the X-Forwarded-For header unchanged and passes it directly to the backend server without any modification.",
								},
								"x_forwarded_for_port_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to obtain the listening port of the load balancer instance through the X-Forwarded-Port header field. true: yes. false: no.",
								},
								"x_forwarded_for_proto_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to obtain the listening protocol of the load balancer instance through the X-Forwarded-Proto header field. true: yes. false: no.",
								},
								"x_tencent_client_idn_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to access the issuer of the client certificate $ssl_client_i_dn through the X-Tencent-Client-IDN header. true: yes. false: no.",
								},
								"x_tencent_client_sdn_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to access the subject of the client certificate $ssl_client_s_dn through the X-Tencent-Client-SDN header. true: yes. false: no.",
								},
								"x_tencent_client_serial_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to access the serial number of the client certificate $ssl_client_serial through the X-Tencent-Client-Serial header. true: yes. false: no.",
								},
								"x_tencent_client_verify_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to access the verification result of the client certificate $ssl_client_verify through the X-Tencent-Client-Verify header. true: yes. false: no.",
								},
							},
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbListenersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbListenersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeListenersRequest := albv20251030.NewDescribeListenersRequest()
	describeListenersRequest.LoadBalancerId = fwHelper.StringPointerFromValue(config.LoadBalancerId)

	if !config.ListenerIds.IsNull() && !config.ListenerIds.IsUnknown() {
		describeListenersRequest.ListenerIds = fwHelper.PointersFromList[string](ctx, config.ListenerIds, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []AlbListenersFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*albv20251030.Filter, 0, len(filterModels))
		for _, filterModel := range filterModels {
			filters = append(filters, &albv20251030.Filter{
				Name:   fwHelper.StringPointerFromValue(filterModel.Name),
				Values: fwHelper.PointersFromList[string](ctx, filterModel.Values, &resp.Diagnostics),
			})
		}
		if resp.Diagnostics.HasError() {
			return
		}

		describeListenersRequest.Filters = filters
	}

	service := NewAlbService(d.Client())

	// The service method pages internally (MaxResults/NextToken) and returns
	// the full list — this file never loops by itself and never surfaces the
	// total count.
	listeners, err := service.DescribeListeners(ctx, describeListenersRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB listeners",
			fmt.Sprintf("DescribeListeners failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbListenersItemModel, 0, len(listeners))
	for _, listener := range listeners {
		if listener == nil {
			continue
		}

		tags := make([]AlbListenersTagModel, 0, len(listener.Tags))
		for _, tag := range listener.Tags {
			if tag == nil {
				continue
			}

			tags = append(tags, AlbListenersTagModel{
				TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
				TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
			})
		}

		tagSet, diags := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: AlbListenersTagAttrTypes}, tags)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		xForwardedForConfig, diags := flattenAlbListenersXForwardedForConfig(listener.XForwardedForConfig)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, AlbListenersItemModel{
			CaEnable:            fwHelper.BoolValueOrNull(listener.CaEnable),
			CreateTime:          fwHelper.StringPointerValueOrNull(listener.CreateTime),
			GzipEnabled:         fwHelper.BoolValueOrNull(listener.GzipEnabled),
			Http2Enable:         fwHelper.BoolValueOrNull(listener.Http2Enable),
			IdleTimeout:         fwHelper.Int64ValueFromUint(listener.IdleTimeout),
			ListenerId:          fwHelper.StringPointerValueOrNull(listener.ListenerId),
			ListenerName:        fwHelper.StringPointerValueOrNull(listener.ListenerName),
			ListenerPort:        fwHelper.Int64ValueFromUint(listener.ListenerPort),
			ListenerProtocol:    fwHelper.StringPointerValueOrNull(listener.ListenerProtocol),
			ListenerStatus:      fwHelper.StringPointerValueOrNull(listener.ListenerStatus),
			ModifyTime:          fwHelper.StringPointerValueOrNull(listener.ModifyTime),
			RequestTimeout:      fwHelper.Int64ValueFromUint(listener.RequestTimeout),
			Tags:                tagSet,
			TlsSecurityPolicyId: fwHelper.StringPointerValueOrNull(listener.TlsSecurityPolicyId),
			XForwardedForConfig: xForwardedForConfig,
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbListenersItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Listeners = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenAlbListenersXForwardedForConfig converts the SDK XForwardedFor
// configuration into its schema object; an absent configuration is a null
// object.
func flattenAlbListenersXForwardedForConfig(config *albv20251030.XForwardedForConfig) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbListenersXForwardedForConfigAttrTypes), nil
	}

	return types.ObjectValue(AlbListenersXForwardedForConfigAttrTypes, map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          fwHelper.BoolValueOrNull(config.XForwardedForAlbIdEnabled),
		"x_forwarded_for_client_src_port_enabled": fwHelper.BoolValueOrNull(config.XForwardedForClientSrcPortEnabled),
		"x_forwarded_for_host_enabled":            fwHelper.BoolValueOrNull(config.XForwardedForHostEnabled),
		"x_forwarded_for_mode":                    fwHelper.StringPointerValueOrNull(config.XForwardedForMode),
		"x_forwarded_for_port_enabled":            fwHelper.BoolValueOrNull(config.XForwardedForPortEnabled),
		"x_forwarded_for_proto_enabled":           fwHelper.BoolValueOrNull(config.XForwardedForProtoEnabled),
		"x_tencent_client_idn_enabled":            fwHelper.BoolValueOrNull(config.XTencentClientIDNEnabled),
		"x_tencent_client_sdn_enabled":            fwHelper.BoolValueOrNull(config.XTencentClientSDNEnabled),
		"x_tencent_client_serial_enabled":         fwHelper.BoolValueOrNull(config.XTencentClientSerialEnabled),
		"x_tencent_client_verify_enabled":         fwHelper.BoolValueOrNull(config.XTencentClientVerifyEnabled),
	})
}
