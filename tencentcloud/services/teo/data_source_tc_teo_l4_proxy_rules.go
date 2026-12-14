package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TeoL4ProxyRulesDataSource{}

// NewTeoL4ProxyRulesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoL4ProxyRulesDataSource() datasource.DataSource {
	return &TeoL4ProxyRulesDataSource{}
}

// TeoL4ProxyRulesDataSource implements datasource.DataSource for
// tencentcloud_teo_l4_proxy_rules.
type TeoL4ProxyRulesDataSource struct {
	fw.DataSourceWithConfigure
}

// TeoL4ProxyRulesDataSourceModel maps the schema attributes.
type TeoL4ProxyRulesDataSourceModel struct {
	Id           types.String `tfsdk:"id"`
	ZoneId       types.String `tfsdk:"zone_id"`
	ProxyId      types.String `tfsdk:"proxy_id"`
	Filters      types.List   `tfsdk:"filters"`
	L4ProxyRules types.List   `tfsdk:"l4_proxy_rules"`
}

// TeoL4ProxyRulesFilterModel is the element type of filters.
type TeoL4ProxyRulesFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// TeoL4ProxyRulesFilterAttrTypes is the object type of the filters elements.
var TeoL4ProxyRulesFilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// TeoL4ProxyRulesRemoteAuthModel is the shape of
// l4_proxy_rules[].remote_auth.
type TeoL4ProxyRulesRemoteAuthModel struct {
	Switch               types.String `tfsdk:"switch"`
	Address              types.String `tfsdk:"address"`
	ServerFaultyBehavior types.String `tfsdk:"server_faulty_behavior"`
}

// TeoL4ProxyRulesRemoteAuthAttrTypes is the object type of remote_auth.
var TeoL4ProxyRulesRemoteAuthAttrTypes = map[string]attr.Type{
	"switch":                 types.StringType,
	"address":                types.StringType,
	"server_faulty_behavior": types.StringType,
}

// TeoL4ProxyRulesRuleModel is the element type of l4_proxy_rules.
type TeoL4ProxyRulesRuleModel struct {
	RuleId                  types.String `tfsdk:"rule_id"`
	Protocol                types.String `tfsdk:"protocol"`
	PortRange               types.List   `tfsdk:"port_range"`
	OriginType              types.String `tfsdk:"origin_type"`
	OriginValue             types.List   `tfsdk:"origin_value"`
	OriginPortRange         types.String `tfsdk:"origin_port_range"`
	ClientIPPassThroughMode types.String `tfsdk:"client_ip_pass_through_mode"`
	SessionPersist          types.String `tfsdk:"session_persist"`
	SessionPersistTime      types.Int64  `tfsdk:"session_persist_time"`
	RuleTag                 types.String `tfsdk:"rule_tag"`
	Status                  types.String `tfsdk:"status"`
	BuId                    types.String `tfsdk:"bu_id"`
	RemoteAuth              types.Object `tfsdk:"remote_auth"`
}

// TeoL4ProxyRulesRuleAttrTypes is the object type of the l4_proxy_rules
// elements.
var TeoL4ProxyRulesRuleAttrTypes = map[string]attr.Type{
	"rule_id":                     types.StringType,
	"protocol":                    types.StringType,
	"port_range":                  types.ListType{ElemType: types.StringType},
	"origin_type":                 types.StringType,
	"origin_value":                types.ListType{ElemType: types.StringType},
	"origin_port_range":           types.StringType,
	"client_ip_pass_through_mode": types.StringType,
	"session_persist":             types.StringType,
	"session_persist_time":        types.Int64Type,
	"rule_tag":                    types.StringType,
	"status":                      types.StringType,
	"bu_id":                       types.StringType,
	"remote_auth":                 types.ObjectType{AttrTypes: TeoL4ProxyRulesRemoteAuthAttrTypes},
}

func (d *TeoL4ProxyRulesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_l4_proxy_rules"
}

func (d *TeoL4ProxyRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TEO L4 proxy rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Zone ID.",
			},
			"proxy_id": schema.StringAttribute{
				Required:    true,
				Description: "Layer 4 Proxy Instance ID.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter criteria. The upper limit of Filters.Values is 20. If it is not filled in, all rule information under the current layer-4 instance will be returned. The detailed filter criteria are as follows: rule-id: filter as per the rules under the layer-4 proxy instance by Rule ID. Rule ID is in the form: rule-31vv7qig0vjy; rule-tag: filter as per the rules under the layer-4 proxy instance by Rule Tag.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Fields to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter value of the field.",
						},
					},
				},
			},
			"l4_proxy_rules": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Forwarding rule list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Forwarding rule ID. Note: Do not fill in L4ProxyRule as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, this parameter is required.",
						},
						"protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Forwarding protocol. Valid values: TCP: TCP protocol; UDP: UDP protocol. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"port_range": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Forwarding port. You can fill it in based on the following format: A single port, such as 80; A port range, such as 81-85, indicating five ports 81, 82, 83, 84, and 85. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"origin_type": schema.StringAttribute{
							Computed:    true,
							Description: "Origin server type. Valid values: IP_DOMAIN: IP/domain origin server; ORIGIN_GROUP: origin server group; LB: load balancing. Currently only available to the allowlist. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"origin_value": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Origin server address: When OriginType is IP_DOMAIN, enter an IP address or domain name, for example, 8.8.8.8 or test.com; When OriginType is ORIGIN_GROUP, fill in the origin server group ID, such as og-537y24vf5b41; if referencing an origin server group from another site, the format is {origin server group ID}@{ZoneID}. For example: og-testorigin@zone-38moq1z10wwwy; When OriginType is LB, fill in the Cloud Load Balancer instance ID, for example, lb-2qwk30xf7s9g. If a load balancer from another site is referenced, the format is {Cloud Load Balancer ID}@{ZoneID}. For example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"origin_port_range": schema.StringAttribute{
							Computed:    true,
							Description: "Origin server port, which can be set as follows: A single port, such as 80; A port range, such as 81-85, indicating five ports 81, 82, 83, 84, and 85. When entering a port range, ensure the length corresponds with the forwarding port range. For example, if the forwarding port is 80-90, the forwarding port should be 90-100. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"client_ip_pass_through_mode": schema.StringAttribute{
							Computed:    true,
							Description: "Transmission of the client IP address. Valid values: TOA: TOA (selectable only when Protocol = TCP); PPV1: passing via Proxy Protocol V1, available only when Protocol = TCP; PPV2: passing via Proxy Protocol V2; SPP: transmission via Simple Proxy Protocol (selectable only when Protocol = UDP); `OFF`: Do not pass the client IP. Note: L4ProxyRule is optional as an input parameter in CreateL4ProxyRules. If not specified, it defaults to OFF. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"session_persist": schema.StringAttribute{
							Computed:    true,
							Description: "Whether to enable session persistence. Valid values: `on`: Enable; off: Disable. Note: When L4ProxyRule is used as an input parameter in CreateL4ProxyRules, this parameter is optional and defaults to off if left empty. When used as an input parameter in ModifyL4ProxyRules, this parameter is optional and retains its existing value if not specified.",
						},
						"session_persist_time": schema.Int64Attribute{
							Computed:    true,
							Description: "Session persistence duration, in seconds. Value range: 30-3600. Note: L4ProxyRule is optional as an input parameter in CreateL4ProxyRules. It is valid only when SessionPersist = on. If not specified when SessionPersist = on, it defaults to 3600. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"rule_tag": schema.StringAttribute{
							Computed:    true,
							Description: "Rule tag. Enter 1-50 characters. Note: L4ProxyRule is optional as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Rule status. Valid values: online: enabled; offline: disabled; progress: deploying; stopping: disabling; fail: deployment or disabling failed. Note: Do not fill in this parameter when L4ProxyRule is used as an input parameter in CreateL4ProxyRules or ModifyL4ProxyRules.",
						},
						"bu_id": schema.StringAttribute{
							Computed:    true,
							Description: "BuID.",
						},
						"remote_auth": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Remote authentication information. Note: RemoteAuth cannot be used as an input parameter in CreateL4ProxyRules or ModifyL4ProxyRules. If this parameter is input, it will be ignored. If the returned data of DescribeL4ProxyRules is empty, it indicates that remote authentication is disabled.",
							Attributes: map[string]schema.Attribute{
								"switch": schema.StringAttribute{
									Computed:    true,
									Description: "L4 remote authentication switch. Valid values: on: Enable; off: Disable.",
								},
								"address": schema.StringAttribute{
									Computed:    true,
									Description: "Remote authentication service address, in the format of domain/ip:port, such as example.auth.com:8888.",
								},
								"server_faulty_behavior": schema.StringAttribute{
									Computed:    true,
									Description: "Default origin-pull behavior based on L4 forwarding rules after remote authentication service inaccessibility. Valid values: reject: Block and deny access; allow: Allow access.",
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
func (d *TeoL4ProxyRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoL4ProxyRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeL4ProxyRulesRequest := teov20220901.NewDescribeL4ProxyRulesRequest()
	describeL4ProxyRulesRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)
	describeL4ProxyRulesRequest.ProxyId = fwHelper.StringPointerFromValue(config.ProxyId)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoL4ProxyRulesFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		sdkFilters := make([]*teov20220901.Filter, 0, len(filters))
		for i := range filters {
			sdkFilter := &teov20220901.Filter{}
			if !filters[i].Name.IsNull() && !filters[i].Name.IsUnknown() {
				sdkFilter.Name = filters[i].Name.ValueStringPointer()
			}

			sdkFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			sdkFilters = append(sdkFilters, sdkFilter)
		}

		describeL4ProxyRulesRequest.Filters = sdkFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// rule list; the total count stays an internal paging detail.
	rules, err := service.DescribeTeoL4ProxyRules(ctx, describeL4ProxyRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO L4 proxy rules",
			fmt.Sprintf("DescribeL4ProxyRules failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoL4ProxyRulesRuleModel, 0, len(rules))
	for _, item := range rules {
		if item == nil {
			continue
		}

		rule, ruleDiags := flattenTeoL4ProxyRulesRule(ctx, item)
		resp.Diagnostics.Append(ruleDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, rule)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoL4ProxyRulesRuleAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.L4ProxyRules = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoL4ProxyRulesRule maps one SDK L4 proxy rule into its model.
func flattenTeoL4ProxyRulesRule(ctx context.Context, rule *teov20220901.L4ProxyRule) (model TeoL4ProxyRulesRuleModel, diags diag.Diagnostics) {
	model = TeoL4ProxyRulesRuleModel{
		RuleId:                  fwHelper.StringPointerValueOrNull(rule.RuleId),
		Protocol:                fwHelper.StringPointerValueOrNull(rule.Protocol),
		PortRange:               fwHelper.ListFromPointers(ctx, types.StringType, rule.PortRange, &diags),
		OriginType:              fwHelper.StringPointerValueOrNull(rule.OriginType),
		OriginValue:             fwHelper.ListFromPointers(ctx, types.StringType, rule.OriginValue, &diags),
		OriginPortRange:         fwHelper.StringPointerValueOrNull(rule.OriginPortRange),
		ClientIPPassThroughMode: fwHelper.StringPointerValueOrNull(rule.ClientIPPassThroughMode),
		SessionPersist:          fwHelper.StringPointerValueOrNull(rule.SessionPersist),
		SessionPersistTime:      fwHelper.Int64ValueFromUint(rule.SessionPersistTime),
		RuleTag:                 fwHelper.StringPointerValueOrNull(rule.RuleTag),
		Status:                  fwHelper.StringPointerValueOrNull(rule.Status),
		BuId:                    fwHelper.StringPointerValueOrNull(rule.BuId),
	}
	if diags.HasError() {
		return
	}

	model.RemoteAuth, diags = flattenTeoL4ProxyRulesRemoteAuth(ctx, rule.RemoteAuth, diags)

	return
}

// flattenTeoL4ProxyRulesRemoteAuth maps the optional remote auth block; a nil
// cloud value maps to a null object.
func flattenTeoL4ProxyRulesRemoteAuth(ctx context.Context, remoteAuth *teov20220901.L4ProxyRemoteAuth, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if remoteAuth == nil {
		return types.ObjectNull(TeoL4ProxyRulesRemoteAuthAttrTypes), diags
	}

	model := TeoL4ProxyRulesRemoteAuthModel{
		Switch:               fwHelper.StringPointerValueOrNull(remoteAuth.Switch),
		Address:              fwHelper.StringPointerValueOrNull(remoteAuth.Address),
		ServerFaultyBehavior: fwHelper.StringPointerValueOrNull(remoteAuth.ServerFaultyBehavior),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoL4ProxyRulesRemoteAuthAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}
