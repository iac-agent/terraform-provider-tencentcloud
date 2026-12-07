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

var _ datasource.DataSourceWithConfigure = &AlbTargetGroupsDataSource{}

// NewAlbTargetGroupsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbTargetGroupsDataSource() datasource.DataSource {
	return &AlbTargetGroupsDataSource{}
}

// AlbTargetGroupsDataSource implements datasource.DataSource for the
// tencentcloud_alb_target_groups data source.
type AlbTargetGroupsDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbTargetGroupsDataSourceModel maps the schema attributes.
type AlbTargetGroupsDataSourceModel struct {
	Id             types.String `tfsdk:"id"`
	Filters        types.List   `tfsdk:"filters"`
	TargetGroupIds types.List   `tfsdk:"target_group_ids"`
	TargetGroups   types.List   `tfsdk:"target_groups"`
}

// AlbTargetGroupFilterItemModel is the element type of filters.
type AlbTargetGroupFilterItemModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// AlbTargetGroupItemModel is the element type of target_groups.
type AlbTargetGroupItemModel struct {
	CreateTime                types.String `tfsdk:"create_time"`
	HealthCheckConfig         types.Object `tfsdk:"health_check_config"`
	KeepaliveEnabled          types.Bool   `tfsdk:"keepalive_enabled"`
	Protocol                  types.String `tfsdk:"protocol"`
	RelatedLoadBalancersCount types.Int64  `tfsdk:"related_load_balancers_count"`
	SchedulerAlgorithm        types.String `tfsdk:"scheduler_algorithm"`
	StickySessionConfig       types.Object `tfsdk:"sticky_session_config"`
	Tags                      types.List   `tfsdk:"tags"`
	TargetGroupId             types.String `tfsdk:"target_group_id"`
	TargetGroupName           types.String `tfsdk:"target_group_name"`
	TargetGroupStatus         types.String `tfsdk:"target_group_status"`
	TargetType                types.String `tfsdk:"target_type"`
	VpcId                     types.String `tfsdk:"vpc_id"`
}

// AlbTargetGroupHealthCheckConfigModel maps the target_groups.health_check_config
// attributes.
type AlbTargetGroupHealthCheckConfigModel struct {
	HealthCheckEnabled            types.Bool   `tfsdk:"health_check_enabled"`
	HealthCheckCodes              types.List   `tfsdk:"health_check_codes"`
	HealthCheckHealthyThreshold   types.Int64  `tfsdk:"health_check_healthy_threshold"`
	HealthCheckHost               types.String `tfsdk:"health_check_host"`
	HealthCheckHttpVersion        types.String `tfsdk:"health_check_http_version"`
	HealthCheckInterval           types.Int64  `tfsdk:"health_check_interval"`
	HealthCheckMethod             types.String `tfsdk:"health_check_method"`
	HealthCheckPath               types.String `tfsdk:"health_check_path"`
	HealthCheckPort               types.Int64  `tfsdk:"health_check_port"`
	HealthCheckProtocol           types.String `tfsdk:"health_check_protocol"`
	HealthCheckTimeout            types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckUnhealthyThreshold types.Int64  `tfsdk:"health_check_unhealthy_threshold"`
}

// AlbTargetGroupStickySessionConfigModel maps the
// target_groups.sticky_session_config attributes.
type AlbTargetGroupStickySessionConfigModel struct {
	StickySessionEnabled types.Bool   `tfsdk:"sticky_session_enabled"`
	Cookie               types.String `tfsdk:"cookie"`
	CookieTimeout        types.Int64  `tfsdk:"cookie_timeout"`
	StickySessionType    types.String `tfsdk:"sticky_session_type"`
}

// AlbTargetGroupTagItemModel is the element type of target_groups.tags.
type AlbTargetGroupTagItemModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// albTargetGroupHealthCheckConfigAttrTypes is the object type of the
// health_check_config attribute.
var albTargetGroupHealthCheckConfigAttrTypes = map[string]attr.Type{
	"health_check_enabled":             types.BoolType,
	"health_check_codes":               types.ListType{ElemType: types.StringType},
	"health_check_healthy_threshold":   types.Int64Type,
	"health_check_host":                types.StringType,
	"health_check_http_version":        types.StringType,
	"health_check_interval":            types.Int64Type,
	"health_check_method":              types.StringType,
	"health_check_path":                types.StringType,
	"health_check_port":                types.Int64Type,
	"health_check_protocol":            types.StringType,
	"health_check_timeout":             types.Int64Type,
	"health_check_unhealthy_threshold": types.Int64Type,
}

// albTargetGroupStickySessionConfigAttrTypes is the object type of the
// sticky_session_config attribute.
var albTargetGroupStickySessionConfigAttrTypes = map[string]attr.Type{
	"sticky_session_enabled": types.BoolType,
	"cookie":                 types.StringType,
	"cookie_timeout":         types.Int64Type,
	"sticky_session_type":    types.StringType,
}

// albTargetGroupTagAttrTypes is the object type of the target_groups.tags
// elements.
var albTargetGroupTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// albTargetGroupItemAttrTypes is the object type of the target_groups
// elements.
var albTargetGroupItemAttrTypes = map[string]attr.Type{
	"create_time":                  types.StringType,
	"health_check_config":          types.ObjectType{AttrTypes: albTargetGroupHealthCheckConfigAttrTypes},
	"keepalive_enabled":            types.BoolType,
	"protocol":                     types.StringType,
	"related_load_balancers_count": types.Int64Type,
	"scheduler_algorithm":          types.StringType,
	"sticky_session_config":        types.ObjectType{AttrTypes: albTargetGroupStickySessionConfigAttrTypes},
	"tags":                         types.ListType{ElemType: types.ObjectType{AttrTypes: albTargetGroupTagAttrTypes}},
	"target_group_id":              types.StringType,
	"target_group_name":            types.StringType,
	"target_group_status":          types.StringType,
	"target_type":                  types.StringType,
	"vpc_id":                       types.StringType,
}

func (d *AlbTargetGroupsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_target_groups"
}

func (d *AlbTargetGroupsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of target groups.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter. Use the specified filter conditions to query backend services. Supported filters: - Name is **VpcId**: filter target groups by VPC instance, **Values** is the list of VPC unique IDs. - Name is **TargetType**: filter target groups by backend service type, **Values** can be **Instance**. - Name is **TargetGroupName**: filter target groups by target group name, **Values** is the list of target group names. - Name is **Protocol**: filter target groups by target group backend service protocol, **Values** is the list of target group backend service protocols. - Filter by tag.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Value array of the filter.",
						},
					},
				},
			},
			"target_group_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of target group IDs. The ID format is lbtg- followed by 8 alphanumeric characters.",
			},
			// ---- Query outputs ----
			"target_groups": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Target group information.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"health_check_config": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Health check configuration.",
							Attributes: map[string]schema.Attribute{
								"health_check_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to enable health check. - **true**: enabled. - **false**: disabled.",
								},
								"health_check_codes": schema.ListAttribute{
									Computed:    true,
									ElementType: types.StringType,
									Description: "Health check status codes. Valid values: - When the health check protocol is **HTTP/HTTPS**: **http_1xx**, **http_2xx** (default), **http_3xx**, **http_4xx**, **http_5xx**. - When the health check protocol is **gRPC**: the default value is 12 and the range is 0-99; the input can be a single number, multiple numbers, a range, or a combination of them, such as **\"20\"** and **\"0-99\"**. This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC** or **GRPCS**.",
								},
								"health_check_healthy_threshold": schema.Int64Attribute{
									Computed:    true,
									Description: "Threshold for determining that a backend service is healthy: the number of consecutive successful health checks after which the backend service status changes from unhealthy to healthy. Value range: **2**-**10**. Default value: **2**.",
								},
								"health_check_host": schema.StringAttribute{
									Computed:    true,
									Description: "Health check domain name. If this parameter is not set, the private IP of the backend service is used as the health check address by default. Domain name limits: - The length is **1-255** characters. - Lowercase letters, digits, hyphens (-) and periods (.) are allowed. - It must contain at least one period (.), which cannot appear at the beginning or the end. - The rightmost domain label can contain only letters, not digits or hyphens (-). - A hyphen (-) cannot appear at the beginning or the end. This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC** or **GRPCS**.",
								},
								"health_check_http_version": schema.StringAttribute{
									Computed:    true,
									Description: "Health check HTTP protocol version. Valid values: - **HTTP1.1** (default) - **HTTP1.0**. This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.",
								},
								"health_check_interval": schema.Int64Attribute{
									Computed:    true,
									Description: "Health check interval. Unit: second. Value range: **2**-**300**. Default value: **5**.",
								},
								"health_check_method": schema.StringAttribute{
									Computed:    true,
									Description: "Health check method. Valid values: - **GET** - **HEAD** (default). This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.",
								},
								"health_check_path": schema.StringAttribute{
									Computed:    true,
									Description: "Forwarding rule path of the health check. The length is 1-80 characters and only letters, digits, the characters `-/.%?#&=`, and the extended characters `_;~!()*[]@$^:',+` are allowed. The URL must start with a forward slash (/). This parameter takes effect only when **HealthCheckProtocol** is **HTTP**, **HTTPS**, **GRPC** or **GRPCS**.",
								},
								"health_check_port": schema.Int64Attribute{
									Computed:    true,
									Description: "Port of the backend server accessed by the health check. Value range: **0-65535**. Default value: **0**, which indicates the port of the backend server.",
								},
								"health_check_protocol": schema.StringAttribute{
									Computed:    true,
									Description: "Health check protocol. Valid values: - **HTTP** (default): sends HEAD or GET requests to simulate browser access behavior to check whether the server application is healthy. - **HTTPS**: sends HEAD or GET requests to simulate browser access behavior to check whether the server application is healthy (data is encrypted, which is more secure than HTTP). - **TCP**: detects whether the server port is alive by sending SYN handshake packets. - **GRPC**: sends POST requests to check whether the server application is healthy. - **GRPCS**: sends POST requests to check whether the server application is healthy.",
								},
								"health_check_timeout": schema.Int64Attribute{
									Computed:    true,
									Description: "Response timeout of the health check. Unit: second. Value range: **2**-**60**. Default value: **2**.",
								},
								"health_check_unhealthy_threshold": schema.Int64Attribute{
									Computed:    true,
									Description: "Threshold for determining that a backend service is unhealthy: the number of consecutive failed health checks after which the backend service status changes from healthy to unhealthy. Value range: **2**-**10**. Default value: **2**.",
								},
							},
						},
						"keepalive_enabled": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether to enable persistent connections.",
						},
						"protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service protocol type. Valid values: - **HTTP** (default): supports binding HTTP and HTTPS listeners. - **HTTPS**: supports binding HTTPS listeners. - **GRPC**: supports binding HTTPS listeners. - **GRPCS**: supports binding HTTPS listeners.",
						},
						"related_load_balancers_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of load balancers associated with the target group.",
						},
						"scheduler_algorithm": schema.StringAttribute{
							Computed:    true,
							Description: "Scheduling algorithm.",
						},
						"sticky_session_config": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Sticky session configuration.",
							Attributes: map[string]schema.Attribute{
								"sticky_session_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to enable sticky sessions. - **true**: enabled. - **false**: disabled. Note: this field may return null, indicating that no valid value can be obtained.",
								},
								"cookie": schema.StringAttribute{
									Computed:    true,
									Description: "Custom cookie name. The length is 1-255 characters, only English letters and digits are allowed, and it cannot be `tgw_l7_tg_route`, which is a reserved field for the cookie of sticky sessions among target groups. This parameter takes effect only when **StickySessionEnabled** is **true**.",
								},
								"cookie_timeout": schema.Int64Attribute{
									Computed:    true,
									Description: "Sticky session duration. Value range: **1-86400**, unit: **second**. Default value: **1000**. This parameter takes effect only when **StickySessionEnabled** is **true**. Note: this field may return null, indicating that no valid value can be obtained.",
								},
								"sticky_session_type": schema.StringAttribute{
									Computed:    true,
									Description: "Sticky session type (the way cookies are handled). - **Insert** (default): inserts a cookie. The application load balancer inserts a cookie in the returned request when the client accesses the backend service for the first time. The client carries this cookie in subsequent requests, and the load balancer forwards the requests to the same backend service as the previous request. - **Rewrite**: rewrites the cookie. The load balancer rewrites the user-defined cookie, the client carries this cookie in subsequent requests, and the load balancer forwards the requests to the same backend service as the previous request. This parameter takes effect only when **StickySessionEnabled** is **true**. Note: this field may return null, indicating that no valid value can be obtained.",
								},
							},
						},
						"tags": schema.ListNestedAttribute{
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
						"target_group_id": schema.StringAttribute{
							Computed:    true,
							Description: "Target group ID. The format is lbtg- followed by 8 alphanumeric characters.",
						},
						"target_group_name": schema.StringAttribute{
							Computed:    true,
							Description: "Target group name. The default value is the target group ID. The length is **1-255** characters and may contain digits, uppercase and lowercase letters, Chinese characters, periods (.), underscores (_) and hyphens (-).",
						},
						"target_group_status": schema.StringAttribute{
							Computed:    true,
							Description: "Target group status. Valid values: - **Provisioning**: creating. - **ProvisionFailed**: creation failed. - **Active**: running. - **Configuring**: configuration being changed.",
						},
						"target_type": schema.StringAttribute{
							Computed:    true,
							Description: "Target group type. Valid values: - **Instance**: CVM server type or ENI elastic network interface type.",
						},
						"vpc_id": schema.StringAttribute{
							Computed:    true,
							Description: "Private network ID.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbTargetGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbTargetGroupsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeTargetGroupsRequest := albv20251030.NewDescribeTargetGroupsRequest()

	// An optional filter list: null/unknown -> nil, i.e. no filtering.
	describeTargetGroupsRequest.Filters = albExpandTargetGroupFilters(ctx, config.Filters, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	describeTargetGroupsRequest.TargetGroupIds = fwHelper.PointersFromList[string](ctx, config.TargetGroupIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(d.Client())

	// The service method internally pages through NextToken and returns the
	// complete list — this file never loops by itself and never surfaces the
	// paging token or the total count.
	targetGroups, err := service.DescribeTargetGroups(ctx, describeTargetGroupsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB target groups",
			fmt.Sprintf("DescribeTargetGroups failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbTargetGroupItemModel, 0, len(targetGroups))
	for _, targetGroup := range targetGroups {
		if targetGroup == nil {
			continue
		}

		items = append(items, AlbTargetGroupItemModel{
			CreateTime:                fwHelper.StringPointerValueOrNull(targetGroup.CreateTime),
			HealthCheckConfig:         albFlattenTargetGroupHealthCheckConfig(ctx, targetGroup.HealthCheckConfig, &resp.Diagnostics),
			KeepaliveEnabled:          fwHelper.BoolValueOrNull(targetGroup.KeepaliveEnabled),
			Protocol:                  fwHelper.StringPointerValueOrNull(targetGroup.Protocol),
			RelatedLoadBalancersCount: fwHelper.Int64ValueOrNull(targetGroup.RelatedLoadBalancersCount),
			SchedulerAlgorithm:        fwHelper.StringPointerValueOrNull(targetGroup.SchedulerAlgorithm),
			StickySessionConfig:       albFlattenTargetGroupStickySessionConfig(ctx, targetGroup.StickySessionConfig, &resp.Diagnostics),
			Tags:                      albFlattenTargetGroupTags(ctx, targetGroup.Tags, &resp.Diagnostics),
			TargetGroupId:             fwHelper.StringPointerValueOrNull(targetGroup.TargetGroupId),
			TargetGroupName:           fwHelper.StringPointerValueOrNull(targetGroup.TargetGroupName),
			TargetGroupStatus:         fwHelper.StringPointerValueOrNull(targetGroup.TargetGroupStatus),
			TargetType:                fwHelper.StringPointerValueOrNull(targetGroup.TargetType),
			VpcId:                     fwHelper.StringPointerValueOrNull(targetGroup.VpcId),
		})
	}

	if resp.Diagnostics.HasError() {
		return
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: albTargetGroupItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.TargetGroups = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// albExpandTargetGroupFilters converts the filters attribute into the SDK
// filter list; null/unknown yields nil, i.e. no filtering.
func albExpandTargetGroupFilters(ctx context.Context, filters types.List, diags *diag.Diagnostics) []*albv20251030.Filter {
	if filters.IsNull() || filters.IsUnknown() {
		return nil
	}

	var items []AlbTargetGroupFilterItemModel
	diags.Append(filters.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*albv20251030.Filter, 0, len(items))
	for i := range items {
		result = append(result, &albv20251030.Filter{
			Name:   fwHelper.StringPointerFromValue(items[i].Name),
			Values: fwHelper.PointersFromList[string](ctx, items[i].Values, diags),
		})
	}

	return result
}

// albFlattenTargetGroupHealthCheckConfig converts the health check
// configuration; a nil SDK value yields a null object.
func albFlattenTargetGroupHealthCheckConfig(ctx context.Context, healthCheckConfig *albv20251030.HealthCheckConfig, diags *diag.Diagnostics) types.Object {
	if healthCheckConfig == nil {
		return types.ObjectNull(albTargetGroupHealthCheckConfigAttrTypes)
	}

	model := AlbTargetGroupHealthCheckConfigModel{
		HealthCheckEnabled:            fwHelper.BoolValueOrNull(healthCheckConfig.HealthCheckEnabled),
		HealthCheckCodes:              fwHelper.ListFromPointers[string](ctx, types.StringType, healthCheckConfig.HealthCheckCodes, diags),
		HealthCheckHealthyThreshold:   fwHelper.Int64ValueFromUint(healthCheckConfig.HealthCheckHealthyThreshold),
		HealthCheckHost:               fwHelper.StringPointerValueOrNull(healthCheckConfig.HealthCheckHost),
		HealthCheckHttpVersion:        fwHelper.StringPointerValueOrNull(healthCheckConfig.HealthCheckHttpVersion),
		HealthCheckInterval:           fwHelper.Int64ValueFromUint(healthCheckConfig.HealthCheckInterval),
		HealthCheckMethod:             fwHelper.StringPointerValueOrNull(healthCheckConfig.HealthCheckMethod),
		HealthCheckPath:               fwHelper.StringPointerValueOrNull(healthCheckConfig.HealthCheckPath),
		HealthCheckPort:               fwHelper.Int64ValueFromUint(healthCheckConfig.HealthCheckPort),
		HealthCheckProtocol:           fwHelper.StringPointerValueOrNull(healthCheckConfig.HealthCheckProtocol),
		HealthCheckTimeout:            fwHelper.Int64ValueFromUint(healthCheckConfig.HealthCheckTimeout),
		HealthCheckUnhealthyThreshold: fwHelper.Int64ValueFromUint(healthCheckConfig.HealthCheckUnhealthyThreshold),
	}

	if diags.HasError() {
		return types.ObjectNull(albTargetGroupHealthCheckConfigAttrTypes)
	}

	value, valueDiags := types.ObjectValueFrom(ctx, albTargetGroupHealthCheckConfigAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(albTargetGroupHealthCheckConfigAttrTypes)
	}

	return value
}

// albFlattenTargetGroupStickySessionConfig converts the sticky session
// configuration; a nil SDK value yields a null object.
func albFlattenTargetGroupStickySessionConfig(ctx context.Context, stickySessionConfig *albv20251030.StickySessionConfig, diags *diag.Diagnostics) types.Object {
	if stickySessionConfig == nil {
		return types.ObjectNull(albTargetGroupStickySessionConfigAttrTypes)
	}

	model := AlbTargetGroupStickySessionConfigModel{
		StickySessionEnabled: fwHelper.BoolValueOrNull(stickySessionConfig.StickySessionEnabled),
		Cookie:               fwHelper.StringPointerValueOrNull(stickySessionConfig.Cookie),
		CookieTimeout:        fwHelper.Int64ValueOrNull(stickySessionConfig.CookieTimeout),
		StickySessionType:    fwHelper.StringPointerValueOrNull(stickySessionConfig.StickySessionType),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, albTargetGroupStickySessionConfigAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(albTargetGroupStickySessionConfigAttrTypes)
	}

	return value
}

// albFlattenTargetGroupTags converts the tag list; nil yields null and an
// empty SDK list yields an empty list.
func albFlattenTargetGroupTags(ctx context.Context, tags []*albv20251030.TagInfo, diags *diag.Diagnostics) types.List {
	if tags == nil {
		return types.ListNull(types.ObjectType{AttrTypes: albTargetGroupTagAttrTypes})
	}

	items := make([]AlbTargetGroupTagItemModel, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		items = append(items, AlbTargetGroupTagItemModel{
			TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: albTargetGroupTagAttrTypes}, items)
	diags.Append(listDiags...)
	if diags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: albTargetGroupTagAttrTypes})
	}

	return list
}
