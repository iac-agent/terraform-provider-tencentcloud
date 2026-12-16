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

const teoL7AccRules121601MaxSubRuleDepth = 3

var _ datasource.DataSourceWithConfigure = &TeoL7AccRules121601DataSource{}

// NewTeoL7AccRules121601DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoL7AccRules121601DataSource() datasource.DataSource {
	return &TeoL7AccRules121601DataSource{}
}

// TeoL7AccRules121601DataSource implements datasource.DataSource for
// tencentcloud_teo_l7_acc_rules_1216_01.
type TeoL7AccRules121601DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoL7AccRules121601DataSourceModel maps the schema attributes.
type TeoL7AccRules121601DataSourceModel struct {
	Id      types.String `tfsdk:"id"`
	ZoneId  types.String `tfsdk:"zone_id"`
	Filters types.List   `tfsdk:"filters"`
	Rules   types.List   `tfsdk:"rules"`
}

// TeoL7AccRules121601FilterModel is the element type of filters.
type TeoL7AccRules121601FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// TeoL7AccRules121601RuleEngineItemModel is the element type of rules.
type TeoL7AccRules121601RuleEngineItemModel struct {
	Status                   types.String `tfsdk:"status"`
	RuleId                   types.String `tfsdk:"rule_id"`
	RuleName                 types.String `tfsdk:"rule_name"`
	Description              types.List   `tfsdk:"description"`
	CustomVariables          types.List   `tfsdk:"custom_variables"`
	CustomVariableOperations types.List   `tfsdk:"custom_variable_operations"`
	Branches                 types.List   `tfsdk:"branches"`
	RulePriority             types.Int64  `tfsdk:"rule_priority"`
}

// TeoL7AccRules121601RuleEngineItemAttrTypes is the object type of the rules elements.
var TeoL7AccRules121601RuleEngineItemAttrTypes = teoL7AccRules121601RuleEngineItemAttrTypes(0)

func (d *TeoL7AccRules121601DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_l7_acc_rules_1216_01"
}

func (d *TeoL7AccRules121601DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of L7 acceleration rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Zone ID.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter criteria. The maximum number of Filters.Values is 20. If this parameter is not specified, rules under the site are returned in sequence by default. Detailed filter criteria:; rule-id: Filter by rule ID.",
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
			"rules": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Rule list. Rules are executed in top-to-bottom order. For details, see [Priority of Rules to Take Effect](https://www.tencentcloud.com/document/product/1552/70901?from_cn_redirect=1#.E4.BC.98.E5.85.88.E7.BA.A7).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: teoL7AccRules121601RuleEngineItemAttributes(0),
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoL7AccRules121601DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoL7AccRules121601DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeL7AccRulesRequest := teov20220901.NewDescribeL7AccRulesRequest()
	if !config.ZoneId.IsNull() && !config.ZoneId.IsUnknown() {
		describeL7AccRulesRequest.ZoneId = config.ZoneId.ValueStringPointer()
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoL7AccRules121601FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		describeL7AccRulesRequest.Filters = make([]*teov20220901.Filter, 0, len(filters))
		for i := range filters {
			filter := &teov20220901.Filter{}
			filter.Name = fwHelper.StringPointerFromValue(filters[i].Name)
			filter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			describeL7AccRulesRequest.Filters = append(describeL7AccRulesRequest.Filters, filter)
		}
	}

	service := NewTeoService(d.Client())

	rules, err := service.DescribeTeoL7AccRules(ctx, describeL7AccRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO L7 acceleration rules",
			fmt.Sprintf("DescribeL7AccRules failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoL7AccRules121601RuleEngineItemModel, 0, len(rules))
	for _, rule := range rules {
		if rule == nil {
			continue
		}

		items = append(items, flattenteoL7AccRules121601RuleEngineItemModel(ctx, rule, 0, &resp.Diagnostics))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoL7AccRules121601RuleEngineItemAttrTypes}, items)
	resp.Diagnostics.Append(listDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Rules = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// teoL7AccRules121601RuleEngineItemAttributes returns the schema attributes of RuleEngineItem.
func teoL7AccRules121601RuleEngineItemAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"status": schema.StringAttribute{
			Computed:    true,
			Description: "Rule status. Valid values:; enable: Enable;; disable: Disabled.",
		},
		"rule_id": schema.StringAttribute{
			Computed:    true,
			Description: "Rule ID. The unique identifier of a rule. This parameter is required when calling ModifyL7AccRule.",
		},
		"rule_name": schema.StringAttribute{
			Computed:    true,
			Description: "Rule name. The name can contain no more than 255 characters.",
		},
		"description": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "Rule note. Multiple notes can be filled.",
		},
		"custom_variables": schema.ListNestedAttribute{
			Computed:    true,
			Description: "List of rule-level custom variables. CustomVariable.Name requires the use of user.rule. as a prefix. Variables are initialized sequentially in the array order. InitialValue supports referencing site-level custom variables and rule-level custom variables before the current variable. It does not support referencing the current variable itself or rule-level custom variables after it. Site-level custom variables can be queried through the DescribeZoneCustomVariables API. When Branches is empty, CustomVariable cannot be filled in, and any entry is invalid.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomVariableAttributes(depth),
			},
		},
		"custom_variable_operations": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Operation details of rule-level custom variables. You can reference site-level custom variables and rule-level custom variables defined in the current rule during operations. Site-level custom variables can be queried through the DescribeZoneCustomVariables API. This list currently only supports filling in one rule; additional entries are invalid. When Branches is empty, CustomVariableOperations is not allowed to be filled in, and any entry will be invalid.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomVariableOperationAttributes(depth),
			},
		},
		"branches": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Sub-rule branch. This list currently only supports filling in one rule. Additional rules are invalid.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601RuleBranchAttributes(depth),
			},
		},
		"rule_priority": schema.Int64Attribute{
			Computed:    true,
			Description: "Rule priority. Output only.",
		},
	}
	return result
}

// teoL7AccRules121601CustomVariableAttributes returns the schema attributes of CustomVariable.
func teoL7AccRules121601CustomVariableAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "Variable name. The complete prefix must be filled in: user.zone.* refers to a site-level custom variable, and user.rule.* refers to a rule-level custom variable. The custom part after the prefix supports only uppercase and lowercase letters, digits, and underscores. Variable names are case-sensitive and cannot exceed 50 characters in length. Once a variable is created successfully, its name cannot be modified.",
		},
		"initial_value": schema.StringAttribute{
			Computed:    true,
			Description: "Initial value of the variable. Supports the use of constant strings, variables, and formulas. Length cannot exceed 255 characters.",
		},
		"description": schema.StringAttribute{
			Computed:    true,
			Description: "Variable description. Length limited to no more than 60 characters.",
		},
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationAttributes returns the schema attributes of CustomVariableOperation.
func teoL7AccRules121601CustomVariableOperationAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"branches": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Sub-rule branch. This list currently only supports filling in one rule. Additional rules are invalid.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomVariableOperationRuleBranchAttributes(depth),
			},
		},
		"description": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "Rule annotation. Multiple annotations can be filled.",
		},
	}
	return result
}

// teoL7AccRules121601RuleBranchAttributes returns the schema attributes of RuleBranch.
func teoL7AccRules121601RuleBranchAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"condition": schema.StringAttribute{
			Computed:    true,
			Description: "[Match condition](https://www.tencentcloud.com/document/product/1552/90438?from_cn_redirect=1#33f65828-c6c6-4b66-a011-25a20b548d5d).",
		},
		"actions": schema.ListNestedAttribute{
			Computed:    true,
			Description: "[Operate](https://www.tencentcloud.com/document/product/1552/90438?from_cn_redirect=1#c7bd7e02-9247-4a72-b0e4-11c27cadb198). Note: Actions and SubRules cannot be empty at the same time.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601RuleEngineActionAttributes(depth),
			},
		},
	}
	if depth < teoL7AccRules121601MaxSubRuleDepth {
		result["sub_rules"] = schema.ListNestedAttribute{
			Computed:    true,
			Description: "Sub-rule list. If there are multiple rules in the list, they are executed in order from top to bottom. Note: SubRules and Actions cannot be empty at the same time. Currently only one level of SubRules is supported.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601RuleEngineSubRuleAttributes(depth),
			},
		}
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationRuleBranchAttributes returns the schema attributes of CustomVariableOperationRuleBranch.
func teoL7AccRules121601CustomVariableOperationRuleBranchAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"condition": schema.StringAttribute{
			Computed:    true,
			Description: "Match condition.",
		},
		"actions": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Operate. Note: Actions and SubRules cannot be empty at the same time.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomVariableOperationRuleActionAttributes(depth),
			},
		},
	}
	if depth < teoL7AccRules121601MaxSubRuleDepth {
		result["sub_rules"] = schema.ListNestedAttribute{
			Computed:    true,
			Description: "Sub-rule list. If there are multiple rules in the list, they are executed in order from top to bottom. Note: SubRules and Actions cannot be empty at the same time. Currently, only one level of SubRules is supported.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomVariableOperationSubRuleAttributes(depth),
			},
		}
	}
	return result
}

// teoL7AccRules121601RuleEngineActionAttributes returns the schema attributes of RuleEngineAction.
func teoL7AccRules121601RuleEngineActionAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "Operation Name. The Name must correspond to the parameter structure. For example, if Name=Cache, CacheParameters is required.; Cache: node Cache TTL;; CacheKey: custom Cache Key;; CachePrefresh: Cache pre-refresh;; AccessURLRedirect: access URL redirection;; UpstreamURLRewrite: origin-pull URL rewrite;; QUIC: QUIC;; WebSocket: WebSocket;; Authentication: Token Authentication;; MaxAge: browser Cache TTL;; StatusCodeCache: status code Cache TTL;; OfflineCache: offline Cache;; SmartRouting: smart acceleration;; AdvancedOriginRouting: advanced origin optimization;; RangeOriginPull: range-based origin pull;; UpstreamHTTP2: HTTP2 origin pull;; HostHeader: Host Header rewrite;; ForceRedirectHTTPS: forced HTTPS redirect configuration for access protocol;; OriginPullProtocol: origin-pull HTTPS;; Compression: intelligent Compression configuration;; HSTS: HSTS;; ClientIPHeader: Header information configuration for storing client request IP;; OCSPStapling: OCSP stapling;; HTTP2: HTTP2 integration;; PostMaxSize: maximum limit configuration for streaming transmission of POST request upload files;; ClientIPCountry: carry the regional information of the client IP during origin-pull;; UpstreamFollowRedirect: origin-pull follow redirect parameter configuration;; UpstreamRequest: origin-pull request parameters;; Shield: origin server uninstallation configuration;; TLSConfig: SSL/TLS security;; ModifyOrigin: modify origin server;; SiteFailover: origin server fault migration;; HTTPUpstreamTimeout: Layer 7 origin pull timeout configuration;; HttpResponse: HTTP response;; ErrorPage: custom error page;; ModifyResponseHeader: modify HTTP node response Header;; ModifyRequestHeader: modify HTTP node request Header;; ResponseSpeedLimit: single connection download speed limit;; SetContentIdentifier: set content identifier;; Vary: Vary feature configuration;; ContentCompression: content Compression configuration;; OriginAuthentication: origin-pull Authentication configuration;; CustomAction: custom configuration.",
		},
		"cache_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Node cache TTL configuration parameter. This parameter is required when Name is Cache.",
			Attributes:  teoL7AccRules121601CacheParametersAttributes(depth),
		},
		"cache_key_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Custom Cache Key configuration parameter. When Name is CacheKey, this parameter is required.",
			Attributes:  teoL7AccRules121601CacheKeyParametersAttributes(depth),
		},
		"cache_prefresh_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Cache pre-refresh configuration parameter. This parameter is required when Name value is CachePrefresh.",
			Attributes:  teoL7AccRules121601CachePrefreshParametersAttributes(depth),
		},
		"access_url_redirect_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Access URL redirection configuration parameter. This parameter is required when Name is AccessURLRedirect.",
			Attributes:  teoL7AccRules121601AccessURLRedirectParametersAttributes(depth),
		},
		"upstream_url_rewrite_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin-pull URL rewrite configuration parameter. This parameter is required if Name is UpstreamURLRewrite.",
			Attributes:  teoL7AccRules121601UpstreamURLRewriteParametersAttributes(depth),
		},
		"quic_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "QUIC configuration parameter. This parameter is required when the value of Name is QUIC.",
			Attributes:  teoL7AccRules121601QUICParametersAttributes(depth),
		},
		"web_socket_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "WebSocket configuration parameter. This parameter is required when Name is WebSocket.",
			Attributes:  teoL7AccRules121601WebSocketParametersAttributes(depth),
		},
		"authentication_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Token authentication configuration parameter. When the value of Name is Authentication, this parameter is required.",
			Attributes:  teoL7AccRules121601AuthenticationParametersAttributes(depth),
		},
		"max_age_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Browser cache TTL configuration parameter. This parameter is required when Name is MaxAge.",
			Attributes:  teoL7AccRules121601MaxAgeParametersAttributes(depth),
		},
		"status_code_cache_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Status code cache TTL configuration parameter. This parameter is required when Name is StatusCodeCache.",
			Attributes:  teoL7AccRules121601StatusCodeCacheParametersAttributes(depth),
		},
		"offline_cache_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Offline cache configuration parameter. This parameter is required when Name value is OfflineCache.",
			Attributes:  teoL7AccRules121601OfflineCacheParametersAttributes(depth),
		},
		"smart_routing_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Smart acceleration configuration parameter. This parameter is required when the value of Name is SmartRouting.",
			Attributes:  teoL7AccRules121601SmartRoutingParametersAttributes(depth),
		},
		"advanced_origin_routing_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Advanced origin-pull optimization configuration parameters. When the value of Name is AdvancedOriginRouting, this parameter is required.",
			Attributes:  teoL7AccRules121601AdvancedOriginRoutingParametersAttributes(depth),
		},
		"range_origin_pull_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Range-based origin pull configuration parameter. This parameter is required when Name is RangeOriginPull.",
			Attributes:  teoL7AccRules121601RangeOriginPullParametersAttributes(depth),
		},
		"upstream_http2_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "HTTP2 origin-pull configuration parameter. This parameter is required if Name is UpstreamHTTP2.",
			Attributes:  teoL7AccRules121601UpstreamHTTP2ParametersAttributes(depth),
		},
		"host_header_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Host Header rewrite configuration parameters. When the value of Name is HostHeader, this parameter is required.",
			Attributes:  teoL7AccRules121601HostHeaderParametersAttributes(depth),
		},
		"force_redirect_https_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Access protocol forced HTTPS redirect configuration. This parameter is required when Name is ForceRedirectHTTPS.",
			Attributes:  teoL7AccRules121601ForceRedirectHTTPSParametersAttributes(depth),
		},
		"origin_pull_protocol_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin-pull HTTPS configuration parameter. This is required if Name is OriginPullProtocol.",
			Attributes:  teoL7AccRules121601OriginPullProtocolParametersAttributes(depth),
		},
		"compression_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Intelligent compression configuration. This parameter is required when the value of Name is Compression.",
			Attributes:  teoL7AccRules121601CompressionParametersAttributes(depth),
		},
		"hsts_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "HSTS configuration parameter. This parameter is required when the value of Name is HSTS.",
			Attributes:  teoL7AccRules121601HSTSParametersAttributes(depth),
		},
		"client_ip_header_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Header information configuration for storing client request IPs. This parameter is required when Name is ClientIPHeader.",
			Attributes:  teoL7AccRules121601ClientIPHeaderParametersAttributes(depth),
		},
		"ocsp_stapling_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "OCSP stapling configuration parameter. This parameter is required when Name is OCSPStapling.",
			Attributes:  teoL7AccRules121601OCSPStaplingParametersAttributes(depth),
		},
		"http2_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "HTTP2 integration configuration parameter. This parameter is required when Name is HTTP2.",
			Attributes:  teoL7AccRules121601HTTP2ParametersAttributes(depth),
		},
		"post_max_size_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "POST request upload file streaming transmission maximum limit configuration. When the value of Name is PostMaxSize, this parameter is required.",
			Attributes:  teoL7AccRules121601PostMaxSizeParametersAttributes(depth),
		},
		"client_ip_country_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Configuration parameter for carrying the client IP region information during origin-pull. This parameter is required when the value of Name is ClientIPCountry.",
			Attributes:  teoL7AccRules121601ClientIPCountryParametersAttributes(depth),
		},
		"upstream_follow_redirect_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin-pull follow redirect parameter configuration. When the value of Name is UpstreamFollowRedirect, this parameter is required.",
			Attributes:  teoL7AccRules121601UpstreamFollowRedirectParametersAttributes(depth),
		},
		"upstream_request_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin-pull request parameter configuration parameter. This parameter is required when Name is UpstreamRequest.",
			Attributes:  teoL7AccRules121601UpstreamRequestParametersAttributes(depth),
		},
		"shield_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin server uninstallation configuration parameter. This parameter is required when the value of Name is Shield.",
			Attributes:  teoL7AccRules121601ShieldParametersAttributes(depth),
		},
		"tls_config_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "SSL/TLS security configuration parameter. This parameter is required when Name is TLSConfig.",
			Attributes:  teoL7AccRules121601TLSConfigParametersAttributes(depth),
		},
		"modify_origin_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Modify origin configuration parameters. When the value of Name is ModifyOrigin, this parameter is required.",
			Attributes:  teoL7AccRules121601ModifyOriginParametersAttributes(depth),
		},
		"site_failover_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin server failover configuration parameter. This parameter is required when Name is SiteFailover.",
			Attributes:  teoL7AccRules121601SiteFailoverParametersAttributes(depth),
		},
		"http_upstream_timeout_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Layer 7 origin pull timeout configuration. This parameter is required when Name is HTTPUpstreamTimeout.",
			Attributes:  teoL7AccRules121601HTTPUpstreamTimeoutParametersAttributes(depth),
		},
		"http_response_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "HTTP response configuration parameter. This parameter is required when Name is HttpResponse.",
			Attributes:  teoL7AccRules121601HTTPResponseParametersAttributes(depth),
		},
		"error_page_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Custom error page configuration parameter. This parameter is required when Name is ErrorPage.",
			Attributes:  teoL7AccRules121601ErrorPageParametersAttributes(depth),
		},
		"modify_response_header_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Modify HTTP node response header configuration parameters. This parameter is required when Name is ModifyResponseHeader.",
			Attributes:  teoL7AccRules121601ModifyResponseHeaderParametersAttributes(depth),
		},
		"modify_request_header_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Modify the HTTP node request header configuration parameter. This parameter is required if Name is ModifyRequestHeader.",
			Attributes:  teoL7AccRules121601ModifyRequestHeaderParametersAttributes(depth),
		},
		"response_speed_limit_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Single connection download speed limit configuration parameter. This parameter is required when Name is ResponseSpeedLimit.",
			Attributes:  teoL7AccRules121601ResponseSpeedLimitParametersAttributes(depth),
		},
		"set_content_identifier_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Content identification configuration parameter. This parameter is required when the value of Name is SetContentIdentifier.",
			Attributes:  teoL7AccRules121601SetContentIdentifierParametersAttributes(depth),
		},
		"vary_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Vary feature configuration parameter. When the value of Name is Vary, this parameter is required.",
			Attributes:  teoL7AccRules121601VaryParametersAttributes(depth),
		},
		"content_compression_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Content compression configuration parameter. When the value of Name is ContentCompression, this parameter is required. This parameter is an allowlist feature. If needed, contact Tencent Cloud Engineers.",
			Attributes:  teoL7AccRules121601ContentCompressionParametersAttributes(depth),
		},
		"origin_authentication_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin authentication configuration parameter. When the value of Name is OriginAuthentication, this parameter is required. This parameter is an allowlist feature. If needed, contact Tencent Cloud Engineers.",
			Attributes:  teoL7AccRules121601OriginAuthenticationParametersAttributes(depth),
		},
		"custom_action_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Custom configuration operation parameter. This parameter is required when the value of Name is CustomAction. You can get the list of currently supported custom configuration items through the returned value CustomActionSet of the DescribeAvailableCustomActionsForRuleEngine API.",
			Attributes:  teoL7AccRules121601CustomActionParametersAttributes(depth),
		},
	}
	return result
}

// teoL7AccRules121601RuleEngineSubRuleAttributes returns the schema attributes of RuleEngineSubRule.
func teoL7AccRules121601RuleEngineSubRuleAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"branches": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Sub-rule branch.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601RuleBranchAttributes(depth + 1),
			},
		},
		"description": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "Rule note.",
		},
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationRuleActionAttributes returns the schema attributes of CustomVariableOperationRuleAction.
func teoL7AccRules121601CustomVariableOperationRuleActionAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "Operation name. The name should correspond to the parameter structure. For example, if Name=Set, SetParameters is required. Currently only support filling in Set.; Set: Custom Variable settings;.",
		},
		"set_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Custom Variable parameter settings. If there are multiple operations in this parameter, they are executed in sequence according to the array order. When the value of Name is Set, this parameter is required.",
			Attributes:  teoL7AccRules121601SetParametersAttributes(depth),
		},
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationSubRuleAttributes returns the schema attributes of CustomVariableOperationSubRule.
func teoL7AccRules121601CustomVariableOperationSubRuleAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"branches": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Sub-rule branch.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomVariableOperationRuleBranchAttributes(depth + 1),
			},
		},
		"description": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "Rule note.",
		},
	}
	return result
}

// teoL7AccRules121601CacheParametersAttributes returns the schema attributes of CacheParameters.
func teoL7AccRules121601CacheParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"follow_origin": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Cache follows the origin site. Leave unset means this configuration is not set. At most one of FollowOrigin, NoCache, and CustomTime can be configured with Switch on.",
			Attributes:  teoL7AccRules121601FollowOriginAttributes(depth),
		},
		"no_cache": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "No cache. If left empty, this configuration is not set. Among FollowOrigin, NoCache, and CustomTime, only one can have Switch set to on.",
			Attributes:  teoL7AccRules121601NoCacheAttributes(depth),
		},
		"custom_time": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Custom cache time. Leave it unset means this configuration is not set. A maximum of one of FollowOrigin, NoCache, and CustomTime can be configured with Switch on.",
			Attributes:  teoL7AccRules121601CustomTimeAttributes(depth),
		},
	}
	return result
}

// teoL7AccRules121601CacheKeyParametersAttributes returns the schema attributes of CacheKeyParameters.
func teoL7AccRules121601CacheKeyParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"full_url_cache": schema.StringAttribute{
			Computed:    true,
			Description: "Switch to retain all query strings. Valid values:; `on`: Enable;; off: disabled. Note: At least one configuration must be set for FullURLCache, IgnoreCase, Header, Scheme, and Cookie. This field and QueryString.Switch must be set both at the same time, but they cannot both be on.",
		},
		"query_string": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Query string reserved configuration parameter. This field and FullURLCache must be set simultaneously, but cannot both be on.",
			Attributes:  teoL7AccRules121601CacheKeyQueryStringAttributes(depth),
		},
		"ignore_case": schema.StringAttribute{
			Computed:    true,
			Description: "Case-insensitive switch. Valid values:; `on`: Enable;; off: disabled. Note: Configure at least one of FullURLCache, IgnoreCase, Header, Scheme, and Cookie.",
		},
		"header": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "HTTP request header configuration parameters. Set at least one configuration for FullURLCache, IgnoreCase, Header, Scheme, or Cookie.",
			Attributes:  teoL7AccRules121601CacheKeyHeaderAttributes(depth),
		},
		"scheme": schema.StringAttribute{
			Computed:    true,
			Description: "Request protocol switch. Valid values:; `on`: Enable;; off: disabled. Note: Configure at least one of FullURLCache, IgnoreCase, Header, Scheme, and Cookie.",
		},
		"cookie": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Cookie configuration parameters. Set at least one configuration for FullURLCache, IgnoreCase, Header, Scheme, or Cookie.",
			Attributes:  teoL7AccRules121601CacheKeyCookieAttributes(depth),
		},
	}
	return result
}

// teoL7AccRules121601CachePrefreshParametersAttributes returns the schema attributes of CachePrefreshParameters.
func teoL7AccRules121601CachePrefreshParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Cache pre-refresh switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"cache_time_percent": schema.Int64Attribute{
			Computed:    true,
			Description: "The pre-refresh time is set to a percentage value of the node cache time. Value range: 1-99. Note: When Switch is on, this field is required. When Switch is off, no need to specify this field. If specified, it does not take effect.",
		},
	}
	return result
}

// teoL7AccRules121601AccessURLRedirectParametersAttributes returns the schema attributes of AccessURLRedirectParameters.
func teoL7AccRules121601AccessURLRedirectParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"status_code": schema.Int64Attribute{
			Computed:    true,
			Description: "Status code, value is one of 301, 302, 303, 307, 308.",
		},
		"protocol": schema.StringAttribute{
			Computed:    true,
			Description: "Target request protocol. Enumeration values:; http: The target request protocol is HTTP.; https: The target request protocol is HTTPS.; follow: Follow request.",
		},
		"host_name": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Target HostName.",
			Attributes:  teoL7AccRules121601HostNameAttributes(depth),
		},
		"url_path": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Target path.",
			Attributes:  teoL7AccRules121601URLPathAttributes(depth),
		},
		"query_string": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Query string.",
			Attributes:  teoL7AccRules121601AccessURLRedirectQueryStringAttributes(depth),
		},
		"port": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Target port configuration. If this parameter is not specified, it is processed in FollowProtocol mode, meaning the redirect address does not explicitly specify a port. The target protocol uses the default port: 80 for HTTP and 443 for HTTPS.",
			Attributes:  teoL7AccRules121601AccessURLRedirectPortAttributes(depth),
		},
	}
	return result
}

// teoL7AccRules121601UpstreamURLRewriteParametersAttributes returns the schema attributes of UpstreamURLRewriteParameters.
func teoL7AccRules121601UpstreamURLRewriteParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"type": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull URL rewrite type. Only Path is supported.",
		},
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull URL rewrite action. Valid values:; replace: Replaces the full Path. It is used to replace the complete request URL Path with the specified Path.; addPrefix: Add a path prefix. It is used to add the specified path prefix to the request URL Path.; rmvPrefix: removes the path prefix. It is used to remove the specified path prefix from the request URL Path.; regexReplace: regular replacement full path. Used to match and replace the full path through Google RE2 regular expressions.",
		},
		"value": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull URL rewrite value. It should meet the URL Path specification and ensure the rewritten Path starts with / to prevent the Host of the origin-pull URL from being modified. Length range: 1-1024. When Action is addPrefix, it cannot end with /. When Action is rmvPrefix, * cannot exist. When Action is regexReplace, $NUM can be used to refer to a regular expression capture group, where NUM represents the group number, for example $1, with support up to $9.",
		},
		"regex": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull URL rewrite uses a regex replacement to match the regular expression of the full path. It should meet the Google RE2 specification with a length range of 1-1024. This field is required when Action is regexReplace. Otherwise, no need to specify this field.",
		},
	}
	return result
}

// teoL7AccRules121601QUICParametersAttributes returns the schema attributes of QUICParameters.
func teoL7AccRules121601QUICParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "QUIC configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601WebSocketParametersAttributes returns the schema attributes of WebSocketParameters.
func teoL7AccRules121601WebSocketParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "WebSocket timeout configuration switch. Valid values:; on: Use Timeout as the WebSocket timeout period;; off: The platform still supports WebSocket connections, and the system default timeout period of 15 seconds is used.",
		},
		"timeout": schema.Int64Attribute{
			Computed:    true,
			Description: "Timeout period, in seconds. Maximum timeout time: 120 seconds. Note: This field is required when Switch is on. Otherwise, it is ineffective.",
		},
	}
	return result
}

// teoL7AccRules121601AuthenticationParametersAttributes returns the schema attributes of AuthenticationParameters.
func teoL7AccRules121601AuthenticationParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"auth_type": schema.StringAttribute{
			Computed:    true,
			Description: "Authentication type. Valid values:; TypeA: authentication method type A. For its specific meaning, refer to [Authentication Method A](https://www.tencentcloud.com/document/product/1552/109329?from_cn_redirect=1);; TypeB: authentication method B type. For its specific meaning, refer to [Authentication Method B](https://www.tencentcloud.com/document/product/1552/109330?from_cn_redirect=1);; TypeC: authentication method C type. For its specific meaning, refer to [Authentication Method C](https://www.tencentcloud.com/document/product/1552/109331?from_cn_redirect=1);; TypeD: authentication method D type. For its specific meaning, refer to [Authentication Method D](https://www.tencentcloud.com/document/product/1552/109332?from_cn_redirect=1);; TypeVOD: authentication method V type. For its specific meaning, refer to [Authentication Method V](https://www.tencentcloud.com/document/product/1552/109333?from_cn_redirect=1).",
		},
		"secret_key": schema.StringAttribute{
			Computed:    true,
			Sensitive:   true,
			Description: "Primary authentication key. It contains 6-40 uppercase/lowercase letters or digits and cannot contain \" or $.",
		},
		"timeout": schema.Int64Attribute{
			Computed:    true,
			Description: "Valid duration of the authentication URL, in seconds. Value range: 1-630720000. It is used to determine whether the client access request is expired:; If the current time exceeds the \"timestamp + valid duration\" time, the request is expired and 403 is returned directly.; If the current time has not exceeded the \"timestamp + valid duration\" time, the request is not expired. Proceed to validate the md5 string. Note: This field is required when AuthType is one of TypeA, TypeB, TypeC, or TypeD.",
		},
		"backup_secret_key": schema.StringAttribute{
			Computed:    true,
			Sensitive:   true,
			Description: "Backup authentication key. It contains 6-40 uppercase/lowercase letters or digits and cannot contain \" or $.",
		},
		"auth_param": schema.StringAttribute{
			Computed:    true,
			Description: "Authentication parameter name. The node will validate the value corresponding to this parameter name. It consists of 1-100 upper- and lower-case letters, digits, or underscores. Note: This field is required when AuthType is one of TypeA and TypeD.",
		},
		"time_param": schema.StringAttribute{
			Computed:    true,
			Description: "Authentication timestamp. It cannot be the same as the AuthParam field value. Note: This field is required when AuthType is TypeD.",
		},
		"time_format": schema.StringAttribute{
			Computed:    true,
			Description: "Authentication time format. Valid values:; dec: decimal;; hex: hexadecimal. Note: This field is required when AuthType is TypeD. Default value: hex.",
		},
	}
	return result
}

// teoL7AccRules121601MaxAgeParametersAttributes returns the schema attributes of MaxAgeParameters.
func teoL7AccRules121601MaxAgeParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"follow_origin": schema.StringAttribute{
			Computed:    true,
			Description: "Follow the origin server Cache-Control switch. Valid values:; on: follow the origin site and ignore the CacheTime setting;; off: Do not follow the origin site. Use the CacheTime time setting.",
		},
		"cache_time": schema.Int64Attribute{
			Computed:    true,
			Description: "Custom cache time value in seconds. Value range: 0-315360000. Note: When FollowOrigin is off, it means not to follow the origin site and use CacheTime to set the cache time. Otherwise, this field is ineffective.",
		},
	}
	return result
}

// teoL7AccRules121601StatusCodeCacheParametersAttributes returns the schema attributes of StatusCodeCacheParameters.
func teoL7AccRules121601StatusCodeCacheParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"status_code_cache_params": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Status code cache TTL.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601StatusCodeCacheParamAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601OfflineCacheParametersAttributes returns the schema attributes of OfflineCacheParameters.
func teoL7AccRules121601OfflineCacheParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Offline cache switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601SmartRoutingParametersAttributes returns the schema attributes of SmartRoutingParameters.
func teoL7AccRules121601SmartRoutingParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Smart acceleration configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601AdvancedOriginRoutingParametersAttributes returns the schema attributes of AdvancedOriginRoutingParameters.
func teoL7AccRules121601AdvancedOriginRoutingParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"direction": schema.StringAttribute{
			Computed:    true,
			Description: "Origin optimization direction. Valid values:; MainlandChinaAndGlobalAdaptive: self-adaptation. The domain name needs to enable \"smart acceleration\" simultaneously to take effect. EdgeOne will automatically match the optimal origin-pull optimization direction based on the actual geographical locations of the client and the origin server, with no need to manually specify. For example, if www.example.com enables \"advanced origin optimization\", but \"smart acceleration\" is turned off or only partially enabled for match conditions, \"advanced origin optimization\" will not be effective.",
		},
	}
	return result
}

// teoL7AccRules121601RangeOriginPullParametersAttributes returns the schema attributes of RangeOriginPullParameters.
func teoL7AccRules121601RangeOriginPullParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Range-based origin pull switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601UpstreamHTTP2ParametersAttributes returns the schema attributes of UpstreamHTTP2Parameters.
func teoL7AccRules121601UpstreamHTTP2ParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "HTTP/2 origin-pull configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601HostHeaderParametersAttributes returns the schema attributes of HostHeaderParameters.
func teoL7AccRules121601HostHeaderParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Execution action. Valid values:; `followOrigin`: Follow source site domain;; custom: Custom.",
		},
		"server_name": schema.StringAttribute{
			Computed:    true,
			Description: "Host Header rewrite requires a complete domain name. Note: When Switch is on, this field is required. When Switch is off, no need to specify this field, and if specified, it does not take effect.",
		},
	}
	return result
}

// teoL7AccRules121601ForceRedirectHTTPSParametersAttributes returns the schema attributes of ForceRedirectHTTPSParameters.
func teoL7AccRules121601ForceRedirectHTTPSParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Access forced redirect configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"redirect_status_code": schema.Int64Attribute{
			Computed:    true,
			Description: "Redirection status code. When Switch is on, this field is required; otherwise, it is ineffective. Valid values:; 301: 301 redirect;; 302: 302 redirection.",
		},
	}
	return result
}

// teoL7AccRules121601OriginPullProtocolParametersAttributes returns the schema attributes of OriginPullProtocolParameters.
func teoL7AccRules121601OriginPullProtocolParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"protocol": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull protocol configuration, with values:; http: Use HTTP protocol for origin-pull;; https: Use the HTTPS protocol for origin-pull;; follow: follow protocol.",
		},
	}
	return result
}

// teoL7AccRules121601CompressionParametersAttributes returns the schema attributes of CompressionParameters.
func teoL7AccRules121601CompressionParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Intelligent compression configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"algorithms": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "List of supported compression algorithms. Required if Switch is on, unless it is ineffective. Valid values:; brotli: brotli algorithm;; gzip: gzip algorithm.",
		},
	}
	return result
}

// teoL7AccRules121601HSTSParametersAttributes returns the schema attributes of HSTSParameters.
func teoL7AccRules121601HSTSParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "HSTS configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"timeout": schema.Int64Attribute{
			Computed:    true,
			Description: "Cache HSTS header time in seconds. Value range: 1-31536000. Note: This field is required when Switch is on. When Switch is off, no need to specify this field, and it does not take effect if specified.",
		},
		"include_sub_domains": schema.StringAttribute{
			Computed:    true,
			Description: "Whether other subdomains are allowed to inherit the same HSTS header. Valid values:; on: Allow other subdomains to inherit the same HSTS header;; off: Other subdomains cannot inherit the same HSTS header. Note: This field is required when Switch is on. When Switch is off, no need to specify this field, and it does not take effect if specified.",
		},
		"preload": schema.StringAttribute{
			Computed:    true,
			Description: "Whether the browser is allowed to preload the HSTS header. Valid values:; on: Allow the browser to preload the HSTS header;; off: The browser is not allowed to preload the HSTS header. Note: This field is required when Switch is on. When Switch is off, no need to specify this field, and it does not take effect if specified.",
		},
	}
	return result
}

// teoL7AccRules121601ClientIPHeaderParametersAttributes returns the schema attributes of ClientIPHeaderParameters.
func teoL7AccRules121601ClientIPHeaderParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"header_name": schema.StringAttribute{
			Computed:    true,
			Description: "Name of the request header containing the client IP address for origin-pull. When Switch is on, this parameter is required. X-Forwarded-For is not allowed for this parameter.",
		},
	}
	return result
}

// teoL7AccRules121601OCSPStaplingParametersAttributes returns the schema attributes of OCSPStaplingParameters.
func teoL7AccRules121601OCSPStaplingParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "OCSP stapling configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601HTTP2ParametersAttributes returns the schema attributes of HTTP2Parameters.
func teoL7AccRules121601HTTP2ParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "HTTP/2 integration configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601PostMaxSizeParametersAttributes returns the schema attributes of PostMaxSizeParameters.
func teoL7AccRules121601PostMaxSizeParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Whether to enable the upload file limit for POST requests, in bytes. The platform defaults to a limit of 32 * 2 20 bytes. Valid values:; on: enable the limit;; off: disable the limit.",
		},
		"max_size": schema.Int64Attribute{
			Computed:    true,
			Description: "Maximum limit for file streaming transmission in a POST request upload. This field is valid only when Switch is on. Value range: 1-800 MB, in bytes.",
		},
	}
	return result
}

// teoL7AccRules121601ClientIPCountryParametersAttributes returns the schema attributes of ClientIPCountryParameters.
func teoL7AccRules121601ClientIPCountryParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"header_name": schema.StringAttribute{
			Computed:    true,
			Description: "Request header name for storing the region of the client IP address. Valid when Switch is on. If empty, the default value EO-Client-IPCountry is used.",
		},
	}
	return result
}

// teoL7AccRules121601UpstreamFollowRedirectParametersAttributes returns the schema attributes of UpstreamFollowRedirectParameters.
func teoL7AccRules121601UpstreamFollowRedirectParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Configuration switch for origin-pull follow redirect. Valid values:; `on`: Enable;; off: Disable.",
		},
		"max_times": schema.Int64Attribute{
			Computed:    true,
			Description: "Maximum number of redirects. Value range: 1-5. Note: This field is required when Switch is on. When Switch is off, no need to specify this field. If specified, it does not take effect.",
		},
	}
	return result
}

// teoL7AccRules121601UpstreamRequestParametersAttributes returns the schema attributes of UpstreamRequestParameters.
func teoL7AccRules121601UpstreamRequestParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"query_string": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "String configuration query. This is an optional configuration. No configuration is applied if this parameter is left empty.",
			Attributes:  teoL7AccRules121601UpstreamRequestQueryStringAttributes(depth),
		},
		"cookie": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Cookie configuration. This is an optional configuration item. Leaving it blank means no configuration.",
			Attributes:  teoL7AccRules121601UpstreamRequestCookieAttributes(depth),
		},
	}
	return result
}

// teoL7AccRules121601ShieldParametersAttributes returns the schema attributes of ShieldParameters.
func teoL7AccRules121601ShieldParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"shield_space_id": schema.StringAttribute{
			Computed:    true,
			Description: "Origin server uninstallation space ID.",
		},
	}
	return result
}

// teoL7AccRules121601TLSConfigParametersAttributes returns the schema attributes of TLSConfigParameters.
func teoL7AccRules121601TLSConfigParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"version": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "TLS version. At least one is required. If multiple versions are specified, they need to be consecutive version numbers. For example, if you enable TLS 1, 1.1, 1.2, and 1.3, you cannot only enable 1 and 1.2 while disabling 1.1. Valid values:; TLSv1: TLSv1 version; TLSv1.1: TLSv1.1 version; TLSv1.2: TLSv1.2 version; TLSv1.3: TLSv1.3 version.",
		},
		"cipher_suite": schema.StringAttribute{
			Computed:    true,
			Description: "Cipher suite. For details, see [TLS version and cipher suite description](https://www.tencentcloud.com/document/product/1552/86545?from_cn_redirect=1). Valid values:; loose-v2023: loose-v2023 cipher suite;; general-v2023: general-v2023 cipher suite;; strict-v2023: strict-v2023 cipher suite.",
		},
	}
	return result
}

// teoL7AccRules121601ModifyOriginParametersAttributes returns the schema attributes of ModifyOriginParameters.
func teoL7AccRules121601ModifyOriginParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"origin_type": schema.StringAttribute{
			Computed:    true,
			Description: "Origin server type. Valid values:; IPDomain: IPV4, IPV6, or domain type origin server;; OriginGroup: origin server group type origin server;; LoadBalance: load balancing. This feature is in beta test. If needed, submit a ticket;; COS: Tencent Cloud COS origin server;; AWSS3: supports all COS origin servers using the AWS S3 protocol.",
		},
		"origin": schema.StringAttribute{
			Computed:    true,
			Description: "Origin server address, which varies according to the value of OriginType:; When OriginType = IPDomain, fill in an IPV4 address, an IPV6 address, or a domain name;; When OriginType = COS, specify the access domain of the COS bucket;; When OriginType = AWSS3, fill in the access domain name of the S3 bucket;; When OriginType = OriginGroup, fill in the origin server group ID. As an output parameter, if an origin server group from another site is referenced, the format is {origin server group ID}@{ZoneID}. For example: og-testorigin@zone-38moq1z10wwwy;; When OriginType = LoadBalance, specify the Cloud Load Balancer instance ID. This feature is currently only available to the allowlist. As an output parameter, if a load balancer from another site is referenced, the format is {load balancer ID}@{ZoneID}. For example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy.",
		},
		"origin_protocol": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull protocol configuration. This parameter is required when OriginType is IPDomain, OriginGroup, or LoadBalance. Valid values:; http: use HTTP protocol;; https: Use HTTPS protocol;; follow: follow protocol.",
		},
		"http_origin_port": schema.Int64Attribute{
			Computed:    true,
			Description: "HTTP origin-pull port, value ranges from 1 to 65535. This parameter is required when the origin-pull protocol OriginProtocol is http or follow.",
		},
		"https_origin_port": schema.Int64Attribute{
			Computed:    true,
			Description: "HTTPS origin-pull port, value range: 1-65535. This parameter is required when OriginProtocol is https or follow.",
		},
		"private_access": schema.StringAttribute{
			Computed:    true,
			Description: "Whether access to the private object storage origin server is allowed. This parameter is required when the origin server type OriginType is COS or AWSS3. Valid values:; on: Enable private authentication;; off: Disable private authentication.",
		},
		"private_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Private authentication parameter. This parameter is valid only when OriginType = AWSS3 and PrivateAccess = on.",
			Attributes:  teoL7AccRules121601OriginPrivateParametersAttributes(depth),
		},
	}
	return result
}

// teoL7AccRules121601SiteFailoverParametersAttributes returns the schema attributes of SiteFailoverParameters.
func teoL7AccRules121601SiteFailoverParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"site_failover_status_codes": schema.ListAttribute{
			Computed:    true,
			ElementType: types.Int64Type,
			Description: "Status code for origin fault migration condition. Origin migration is executed as specified in SiteFailoverParams only when the response status code returned by the origin hits the value of this field. The parameter value is one of 4xx and 5xx.",
		},
		"site_failover_params": schema.ListNestedAttribute{
			Computed:    true,
			Description: "List of origin server failover configuration parameters. Minimum length: 1. Maximum length: 2.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601SiteFailoverAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601HTTPUpstreamTimeoutParametersAttributes returns the schema attributes of HTTPUpstreamTimeoutParameters.
func teoL7AccRules121601HTTPUpstreamTimeoutParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"response_timeout": schema.Int64Attribute{
			Computed:    true,
			Description: "HTTP response timeout. Valid values: [5, 600] Unit: seconds Default value: 15 The node starts timing after sending the request to the origin server. If no data is returned by the origin server within the specified time, a timeout is determined. After the response starts to be received, if the interval between two consecutive data receptions exceeds the specified value, a timeout is also determined. When the node uploads the request body to the origin server, the interval between two consecutive data transmissions is also limited by this value. This value does not limit the total duration of the entire response. As long as the origin server keeps returning data, large file downloads will not be interrupted. Note: This parameter is not returned in the output when it is not set.",
		},
		"tcp_connect_timeout": schema.Int64Attribute{
			Computed:    true,
			Description: "Timeout for establishing a TCP connection to the origin server. Valid values: [5, 120] Unit: seconds Default value: 5 After the node initiates a TCP connection to the origin server, if the origin server does not complete the response within the specified time, the connection establishment is determined to have timed out. This value only constrains the TCP connection establishment itself. The time to wait for the origin server response after the connection is established is controlled by ResponseTimeout. Note: This parameter is not returned in the output when it is not set.",
		},
		"keepalive_timeout": schema.Int64Attribute{
			Computed:    true,
			Description: "Idle timeout for persistent connections to the origin server. Valid values: [5, 600] Unit: seconds After an origin-pull request is completed, the connection between the node and the origin server is returned to the connection pool and enters the idle state. If no new origin-pull request reuses this connection within the specified time, the node actively closes the connection. This parameter only applies to connections that directly connect to the origin server. Internal connections between EdgeOne nodes are not affected. This parameter only takes effect for HTTP/1.x connections. HTTP/2 and HTTP/3 (QUIC) connections are not affected. It is recommended that this value be smaller than the persistent connection timeout of the origin server (for example, the default keepalive_timeout of Nginx is 75 seconds). Otherwise, the node may reuse a connection that has been closed by the origin server, causing origin-pull failure or retries. Note: This parameter is not returned in the output when it is not set.",
		},
	}
	return result
}

// teoL7AccRules121601HTTPResponseParametersAttributes returns the schema attributes of HTTPResponseParameters.
func teoL7AccRules121601HTTPResponseParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"status_code": schema.Int64Attribute{
			Computed:    true,
			Description: "status code. Supports 2XX, 4XX, 5XX, excluding 499, 514, 101, 301, 302, 303, 509, 520-599.",
		},
		"response_page": schema.StringAttribute{
			Computed:    true,
			Description: "page ID.",
		},
	}
	return result
}

// teoL7AccRules121601ErrorPageParametersAttributes returns the schema attributes of ErrorPageParameters.
func teoL7AccRules121601ErrorPageParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"error_page_params": schema.ListNestedAttribute{
			Computed:    true,
			Description: "List of custom error page configurations.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601ErrorPageAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601ModifyResponseHeaderParametersAttributes returns the schema attributes of ModifyResponseHeaderParameters.
func teoL7AccRules121601ModifyResponseHeaderParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"header_actions": schema.ListNestedAttribute{
			Computed:    true,
			Description: "List of HTTP origin-pull header rules.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601HeaderActionAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601ModifyRequestHeaderParametersAttributes returns the schema attributes of ModifyRequestHeaderParameters.
func teoL7AccRules121601ModifyRequestHeaderParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"header_actions": schema.ListNestedAttribute{
			Computed:    true,
			Description: "HTTP header setting rule list.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601HeaderActionAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601ResponseSpeedLimitParametersAttributes returns the schema attributes of ResponseSpeedLimitParameters.
func teoL7AccRules121601ResponseSpeedLimitParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"mode": schema.StringAttribute{
			Computed:    true,
			Description: "Download speed limit mode. Valid values:; LimitUponDownload: download speed limit for the entire process;; LimitAfterSpecificBytesDownloaded: Start speed limit after downloading specific bytes at full speed;; LimitAfterSpecificSecondsDownloaded: Start rate limiting after downloading at full speed for a specified time.",
		},
		"max_speed": schema.StringAttribute{
			Computed:    true,
			Description: "Rate-limiting value. Specify the rate limit. Fill in a value with a unit or a variable. Currently supported unit: KB/s.",
		},
		"start_at": schema.StringAttribute{
			Computed:    true,
			Description: "Speed limit start value, which can be the download size or specified duration. Fill in a value with a unit or a variable to specify the download size or duration. -When Mode is LimitAfterSpecificBytesDownloaded, valid values of the unit are: KB; -When Mode is LimitAfterSpecificSecondsDownloaded, valid values of the measurement unit: s.",
		},
	}
	return result
}

// teoL7AccRules121601SetContentIdentifierParametersAttributes returns the schema attributes of SetContentIdentifierParameters.
func teoL7AccRules121601SetContentIdentifierParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"content_identifier": schema.StringAttribute{
			Computed:    true,
			Description: "Content identifier ID.",
		},
	}
	return result
}

// teoL7AccRules121601VaryParametersAttributes returns the schema attributes of VaryParameters.
func teoL7AccRules121601VaryParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Vary feature configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601ContentCompressionParametersAttributes returns the schema attributes of ContentCompressionParameters.
func teoL7AccRules121601ContentCompressionParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Content compression configuration switch. Valid values:; `on`: Enable;; off: Disable. When Switch is on, brotli and gzip compression algorithms are simultaneously supported.",
		},
	}
	return result
}

// teoL7AccRules121601OriginAuthenticationParametersAttributes returns the schema attributes of OriginAuthenticationParameters.
func teoL7AccRules121601OriginAuthenticationParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"request_properties": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Origin-pull authentication request attributes.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601OriginAuthenticationRequestPropertiesAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601CustomActionParametersAttributes returns the schema attributes of CustomActionParameters.
func teoL7AccRules121601CustomActionParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"custom_actions": schema.ListNestedAttribute{
			Computed:    true,
			Description: "List of custom configurations that need to be configured.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomActionAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601SetParametersAttributes returns the schema attributes of SetParameters.
func teoL7AccRules121601SetParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "Custom Variable name. A Custom Variable must be defined before it can be used in operations.",
		},
		"value": schema.StringAttribute{
			Computed:    true,
			Description: "Assign values to custom variables. Supports using constant strings, variables, and formulas. Chinese characters are not allowed. Length cannot exceed 1000 characters.",
		},
	}
	return result
}

// teoL7AccRules121601FollowOriginAttributes returns the schema attributes of FollowOrigin.
func teoL7AccRules121601FollowOriginAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Follow the origin site configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"default_cache": schema.StringAttribute{
			Computed:    true,
			Description: "Whether to cache when an origin server does not return the Cache-Control header. This field is required when Switch is on. When Switch is off, no need to specify this field, and it does not take effect if specified. Valid values:; `on`: cache;; off: Do not cache.",
		},
		"default_cache_strategy": schema.StringAttribute{
			Computed:    true,
			Description: "Whether to use the default caching policy when an origin server does not return the Cache-Control header. This field is required when DefaultCache is on; otherwise, it is ineffective. This field must be off when DefaultCacheTime is not 0. Valid values:; on: Use the default caching policy;; off: Do not use the default caching policy.",
		},
		"default_cache_time": schema.Int64Attribute{
			Computed:    true,
			Description: "The default cache time in seconds when an origin server does not return the Cache-Control header. Value range: 0-315360000. This field is required when DefaultCache is set to on; otherwise, it is ineffective. When DefaultCacheStrategy is on, this field must be 0.",
		},
	}
	return result
}

// teoL7AccRules121601NoCacheAttributes returns the schema attributes of NoCache.
func teoL7AccRules121601NoCacheAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "No cache configuration switch. Valid values:; `on`: Enable;; off: Disable.",
		},
	}
	return result
}

// teoL7AccRules121601CustomTimeAttributes returns the schema attributes of CustomTime.
func teoL7AccRules121601CustomTimeAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Custom cache time switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"ignore_cache_control": schema.StringAttribute{
			Computed:    true,
			Description: "Ignore the origin-pull CacheControl switch. Valid values:; `on`: Enable;; off: disabled. Note: When Switch is on, this field is required; when Switch is off, no need to specify this field, and if specified, it does not take effect.",
		},
		"cache_time": schema.Int64Attribute{
			Computed:    true,
			Description: "Custom cache time value, in seconds. Value range: 0-315360000. Note: This field is required when Switch is on. When Switch is off, this field is not required and does not take effect if specified.",
		},
	}
	return result
}

// teoL7AccRules121601CacheKeyQueryStringAttributes returns the schema attributes of CacheKeyQueryString.
func teoL7AccRules121601CacheKeyQueryStringAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Switch to reserve or ignore specified parameters in the query string. Valid values:; `on`: Enable;; off: Disable.",
		},
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Action to reserve or ignore specified parameters in the query string. Valid values:; includeCustom: means to reserve some parameters;; excludeCustom: means to ignore some parameters. Note: This field is required when Switch is on. When Switch is off, this field is not required and does not take effect if filled in.",
		},
		"values": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "List of parameter names to reserve/ignore in the query string. Note: When Switch is on, this field is required; when Switch is off, no need to specify this field, and if specified, it does not take effect.",
		},
	}
	return result
}

// teoL7AccRules121601CacheKeyHeaderAttributes returns the schema attributes of CacheKeyHeader.
func teoL7AccRules121601CacheKeyHeaderAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Function switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"values": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "List of custom Cache Key HTTP request headers. Note: This field is required when Switch is on. It is not required when Switch is off, and will not take effect if specified.",
		},
	}
	return result
}

// teoL7AccRules121601CacheKeyCookieAttributes returns the schema attributes of CacheKeyCookie.
func teoL7AccRules121601CacheKeyCookieAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Function switch. Valid values:; `on`: Enable;; off: Disable.",
		},
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Cache action, with values:; full: retain all;; ignore: ignore all;; includeCustom: retain specified parameters;; excludeCustom: ignore specified parameter. Note: When Switch is on, this field is required; when Switch is off, no need to specify this field. If specified, it does not take effect.",
		},
		"values": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "List of custom Cache Key Cookie names. Note: This field is required when Action is includeCustom or excludeCustom. It is not required when Action is full or ignore, and will not take effect if specified.",
		},
	}
	return result
}

// teoL7AccRules121601HostNameAttributes returns the schema attributes of HostName.
func teoL7AccRules121601HostNameAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Target HostName configuration. Valid values:; follow: follow request;; custom: Custom.",
		},
		"value": schema.StringAttribute{
			Computed:    true,
			Description: "custom value of the target HostName. Maximum length: 1024. Note: This field is required when Action is custom, and it is ineffective when Action is follow.",
		},
	}
	return result
}

// teoL7AccRules121601URLPathAttributes returns the schema attributes of URLPath.
func teoL7AccRules121601URLPathAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Execution action. Valid values:; follow: follow request;; custom: Custom;; regex: regular expression matching.",
		},
		"regex": schema.StringAttribute{
			Computed:    true,
			Description: "Regular expression for matching, with a length range of 1-1024. Note: This field is required when Action is regex. When Action is follow or custom, no need to specify this field, and it does not take effect if specified.",
		},
		"value": schema.StringAttribute{
			Computed:    true,
			Description: "Target URL for redirection. Length range: 1-1024. Note: This field is required when Action is regex or custom. When Action is follow, no need to specify this field, and it does not take effect if specified.",
		},
	}
	return result
}

// teoL7AccRules121601AccessURLRedirectQueryStringAttributes returns the schema attributes of AccessURLRedirectQueryString.
func teoL7AccRules121601AccessURLRedirectQueryStringAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Execution action. Valid values:; full: retain all;; ignore: Ignore all.",
		},
	}
	return result
}

// teoL7AccRules121601AccessURLRedirectPortAttributes returns the schema attributes of AccessURLRedirectPort.
func teoL7AccRules121601AccessURLRedirectPortAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Target port configuration Enumeration values:; FollowProtocol: Use the default port of the target protocol. The port is not explicitly specified in the redirect address. The target protocol uses its default port: 80 for HTTP and 443 for HTTPS.; FollowRequest: Follow the target port of the client request. If the request address explicitly carries a port, continue to use that port. If not, the redirect address does not carry a port.; Custom: Use the designated custom port.",
		},
		"value": schema.Int64Attribute{
			Computed:    true,
			Description: "Custom destination port. Value range: [1, 65535] Required when Action is Custom. It is ineffective when Action is FollowProtocol or FollowRequest.",
		},
	}
	return result
}

// teoL7AccRules121601StatusCodeCacheParamAttributes returns the schema attributes of StatusCodeCacheParam.
func teoL7AccRules121601StatusCodeCacheParamAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"status_code": schema.Int64Attribute{
			Computed:    true,
			Description: "Status code. Value is one of 400, 401, 403, 404, 405, 407, 414, 500, 501, 502, 503, 504, 509, 514.",
		},
		"cache_time": schema.Int64Attribute{
			Computed:    true,
			Description: "Cache time value, in seconds. Value range: 0-31536000.",
		},
	}
	return result
}

// teoL7AccRules121601UpstreamRequestQueryStringAttributes returns the schema attributes of UpstreamRequestQueryString.
func teoL7AccRules121601UpstreamRequestQueryStringAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Configuration switch for the origin-pull request parameter query string. Valid values:; `on`: Enable;; off: Disable.",
		},
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Query string mode. This parameter is required when Switch is on. Valid values:; full: retain all;; ignore: Ignore all;; includeCustom: reserve some parameters;; excludeCustom: ignore some parameters.",
		},
		"values": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "Specified parameter values. This parameter takes effect only when the string mode Action is includeCustom or excludeCustom. It is used to specify parameters to keep or ignore. Supports up to 10 parameters.",
		},
	}
	return result
}

// teoL7AccRules121601UpstreamRequestCookieAttributes returns the schema attributes of UpstreamRequestCookie.
func teoL7AccRules121601UpstreamRequestCookieAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"switch": schema.StringAttribute{
			Computed:    true,
			Description: "Cookie configuration switch for origin-pull request parameters. Valid values:; `on`: Enable;; off: Disable.",
		},
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "Cookie mode for origin-pull requests. This parameter is required when Switch is on. Valid values:; full: retain all;; ignore: ignore all;; includeCustom: means to reserve some parameters;; excludeCustom: means to ignore some parameters.",
		},
		"values": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "Specified parameter values. This parameter takes effect only when the query string mode Action is includeCustom or excludeCustom, and is used to specify the parameters to keep or ignore. Supports up to 10 parameters.",
		},
	}
	return result
}

// teoL7AccRules121601OriginPrivateParametersAttributes returns the schema attributes of OriginPrivateParameters.
func teoL7AccRules121601OriginPrivateParametersAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"access_key_id": schema.StringAttribute{
			Computed:    true,
			Description: "Access Key ID authentication parameter.",
		},
		"secret_access_key": schema.StringAttribute{
			Computed:    true,
			Sensitive:   true,
			Description: "Secret Access Key authentication parameter.",
		},
		"signature_version": schema.StringAttribute{
			Computed:    true,
			Description: "Authentication version. Valid values:; v2: v2 version;; v4: v4 version.",
		},
		"region": schema.StringAttribute{
			Computed:    true,
			Description: "Bucket region.",
		},
	}
	return result
}

// teoL7AccRules121601SiteFailoverAttributes returns the schema attributes of SiteFailover.
func teoL7AccRules121601SiteFailoverAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"mode": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull failover type. Valid values:; FailoverToHost: Failover to the specified IP/domain;; FailoverToCOS: Failover to Tencent Cloud COS;; FailoverToS3CompatibleObjectStorage: Failover to S3-compatible storage;; FailoverRedirectToURL: redirect to the specified URL;; FailoverCustomResponsePage: Use a custom response page.",
		},
		"origin": schema.StringAttribute{
			Computed:    true,
			Description: "Origin server address, divided into the following scenarios based on the value of Mode:; When Mode = FailoverToHost, fill in an IPV4 address, an IPV6 address, or a domain name;; When Mode = FailoverToCOS, fill in the access domain name of the COS bucket;; When Mode = FailoverToS3CompatibleObjectStorage, fill in the access domain name of the S3 bucket.",
		},
		"origin_protocol": schema.StringAttribute{
			Computed:    true,
			Description: "Origin-pull protocol configuration. This parameter is required when Mode is FailoverToHost. Valid values:; http: use HTTP protocol;; https: Use HTTPS protocol;; follow: follow protocol.",
		},
		"http_origin_port": schema.Int64Attribute{
			Computed:    true,
			Description: "HTTP origin-pull port. Value range: 1-65535. This parameter is required when the origin-pull protocol OriginProtocol is http or follow.",
		},
		"https_origin_port": schema.Int64Attribute{
			Computed:    true,
			Description: "HTTPS origin-pull port, in the range of 1-65535. This parameter is required when OriginProtocol is https or follow.",
		},
		"upstream_host_header": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Host Header rewrite configuration for origin-pull.",
			Attributes:  teoL7AccRules121601HostHeaderParametersAttributes(depth),
		},
		"upstream_url_rewrite": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin-pull URL rewrite configuration.",
			Attributes:  teoL7AccRules121601UpstreamURLRewriteParametersAttributes(depth),
		},
		"upstream_request_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Origin-pull request parameter configuration.",
			Attributes:  teoL7AccRules121601UpstreamRequestParametersAttributes(depth),
		},
		"upstream_http2_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "HTTP/2 origin-pull configuration parameter.",
			Attributes:  teoL7AccRules121601UpstreamHTTP2ParametersAttributes(depth),
		},
		"private_access": schema.StringAttribute{
			Computed:    true,
			Description: "Whether access to the private object storage origin server is allowed. This parameter is required when the origin server type Mode is FailoverToCOS or FailoverToS3CompatibleObjectStorage. Valid values:; on: Enable private authentication;; off: Disable private authentication.",
		},
		"private_parameters": schema.SingleNestedAttribute{
			Computed:    true,
			Description: "Private authentication parameter. This parameter is valid only when Mode = FailoverToS3CompatibleObjectStorage and PrivateAccess = on.",
			Attributes:  teoL7AccRules121601OriginPrivateParametersAttributes(depth),
		},
		"redirect_url": schema.StringAttribute{
			Computed:    true,
			Description: "Redirect target URL. This parameter is required when Mode is FailoverRedirectToURL.",
		},
		"response_page_id": schema.StringAttribute{
			Computed:    true,
			Description: "page ID. This parameter is required when Mode is FailoverCustomResponsePage.",
		},
		"status_code": schema.Int64Attribute{
			Computed:    true,
			Description: "status code. This parameter is required when Mode is FailoverRedirectToURL or FailoverCustomResponsePage. Valid values:; When Mode = FailoverRedirectToURL, the parameter value is one of 301, 302, 303, 307, 308;; When Mode = FailoverCustomResponsePage, the parameter value is one of 400, 403, 404, 405, 414, 416, 451, 500, 501, 502, 503, 504.",
		},
	}
	return result
}

// teoL7AccRules121601ErrorPageAttributes returns the schema attributes of ErrorPage.
func teoL7AccRules121601ErrorPageAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"status_code": schema.Int64Attribute{
			Computed:    true,
			Description: "Status code. Supported values: 400, 403, 404, 405, 414, 416, 451, 500, 501, 502, 503, 504.",
		},
		"redirect_url": schema.StringAttribute{
			Computed:    true,
			Description: "Redirect URL. It needs to be a complete jump path, for example, https://www.test.com/error.html.",
		},
	}
	return result
}

// teoL7AccRules121601HeaderActionAttributes returns the schema attributes of HeaderAction.
func teoL7AccRules121601HeaderActionAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"action": schema.StringAttribute{
			Computed:    true,
			Description: "HTTP header setting method. Valid values:; set: Set. Change the value of the specified header parameter to the value after setting;; del: delete. Delete the specified header parameter;; add: Add. Add the specified header parameter.",
		},
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "HTTP header name.",
		},
		"value": schema.StringAttribute{
			Computed:    true,
			Description: "HTTP header value. This parameter is required when Action is set or add, and not required when Action is del.",
		},
	}
	return result
}

// teoL7AccRules121601OriginAuthenticationRequestPropertiesAttributes returns the schema attributes of OriginAuthenticationRequestProperties.
func teoL7AccRules121601OriginAuthenticationRequestPropertiesAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"type": schema.StringAttribute{
			Computed:    true,
			Description: "Set the origin-pull authentication parameter type. Valid values:; QueryString: Set the origin-pull authentication parameter type to query string.; Header: Set the origin-pull authentication parameter type to request header.",
		},
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "Name of the parameter corresponding to the origin-pull authentication type.",
		},
		"value": schema.StringAttribute{
			Computed:    true,
			Description: "Set the parameter value corresponding to the origin-pull authentication type.",
		},
	}
	return result
}

// teoL7AccRules121601CustomActionAttributes returns the schema attributes of CustomAction.
func teoL7AccRules121601CustomActionAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"action_id": schema.StringAttribute{
			Computed:    true,
			Description: "Configuration item ID for custom configuration. You can get it through the returned value CustomActionSet[].ActionId of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"parameters": schema.ListNestedAttribute{
			Computed:    true,
			Description: "Values of each parameter field under this custom configuration item. You can obtain them through the CustomActionSet[].Parameters field in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: teoL7AccRules121601CustomActionParameterAttributes(depth),
			},
		},
	}
	return result
}

// teoL7AccRules121601CustomActionParameterAttributes returns the schema attributes of CustomActionParameter.
func teoL7AccRules121601CustomActionParameterAttributes(depth int) map[string]schema.Attribute {
	result := map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "Name of the parameter field under the custom configuration item. You can obtain it from CustomActionSet[].Parameters[].Name in the return value of the DescribeAvailableCustomActionsForRuleEngine API, such as \"Seconds\", \"Ports\", and \"StatusCode\".",
		},
		"value_type": schema.StringAttribute{
			Computed:    true,
			Description: "Type of the parameter field value under the custom configuration item. Enum values: String: string type; Integer: integer type; Float: float type; Boolean: boolean type; ArrayOfString: string array type; ArrayOfInteger: integer array type; ArrayOfFloat: float array type. You can obtain it from CustomActionSet[].Parameters[].Type in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"string_value": schema.StringAttribute{
			Computed:    true,
			Description: "String type parameter value. This parameter is required when ValueType is String. You can obtain the default value, unit, limit and other descriptions of the parameter value from CustomActionSet[].Parameters in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"integer_value": schema.Int64Attribute{
			Computed:    true,
			Description: "Integer type parameter value. This parameter is required when ValueType is Integer. You can obtain the default value, unit, limit and other descriptions of the parameter value from CustomActionSet[].Parameters in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"float_value": schema.Float64Attribute{
			Computed:    true,
			Description: "Float type parameter value. This parameter is required when ValueType is Float. You can obtain the default value, unit, limit and other descriptions of the parameter value from CustomActionSet[].Parameters in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"boolean_value": schema.BoolAttribute{
			Computed:    true,
			Description: "Boolean type parameter value. This parameter is required when ValueType is Boolean. You can obtain the default value, unit, limit and other descriptions of the parameter value from CustomActionSet[].Parameters in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"string_array_value": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
			Description: "String array type parameter value. This parameter is required when ValueType is ArrayOfString. You can obtain the default value, unit, limit and other descriptions of the parameter value from CustomActionSet[].Parameters in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"integer_array_value": schema.ListAttribute{
			Computed:    true,
			ElementType: types.Int64Type,
			Description: "Integer array type parameter value. This parameter is required when ValueType is ArrayOfInteger. You can obtain the default value, unit, limit and other descriptions of the parameter value from CustomActionSet[].Parameters in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
		"float_array_value": schema.ListAttribute{
			Computed:    true,
			ElementType: types.Float64Type,
			Description: "Float array type parameter value. This parameter is required when ValueType is ArrayOfFloat. You can obtain the default value, unit, limit and other descriptions of the parameter value from CustomActionSet[].Parameters in the return value of the DescribeAvailableCustomActionsForRuleEngine API.",
		},
	}
	return result
}

// teoL7AccRules121601RuleEngineItemAttrTypes returns the attribute types of RuleEngineItem at the given SubRules depth.
func teoL7AccRules121601RuleEngineItemAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"status":                     types.StringType,
		"rule_id":                    types.StringType,
		"rule_name":                  types.StringType,
		"description":                types.ListType{ElemType: types.StringType},
		"custom_variables":           types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableAttrTypes(depth)}},
		"custom_variable_operations": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationAttrTypes(depth)}},
		"branches":                   types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601RuleBranchAttrTypes(depth)}},
		"rule_priority":              types.Int64Type,
	}
	return result
}

// teoL7AccRules121601CustomVariableAttrTypes returns the attribute types of CustomVariable at the given SubRules depth.
func teoL7AccRules121601CustomVariableAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"name":          types.StringType,
		"initial_value": types.StringType,
		"description":   types.StringType,
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationAttrTypes returns the attribute types of CustomVariableOperation at the given SubRules depth.
func teoL7AccRules121601CustomVariableOperationAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"branches":    types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationRuleBranchAttrTypes(depth)}},
		"description": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601RuleBranchAttrTypes returns the attribute types of RuleBranch at the given SubRules depth.
func teoL7AccRules121601RuleBranchAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"condition": types.StringType,
		"actions":   types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601RuleEngineActionAttrTypes(depth)}},
	}
	if depth < teoL7AccRules121601MaxSubRuleDepth {
		result["sub_rules"] = types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601RuleEngineSubRuleAttrTypes(depth)}}
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationRuleBranchAttrTypes returns the attribute types of CustomVariableOperationRuleBranch at the given SubRules depth.
func teoL7AccRules121601CustomVariableOperationRuleBranchAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"condition": types.StringType,
		"actions":   types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationRuleActionAttrTypes(depth)}},
	}
	if depth < teoL7AccRules121601MaxSubRuleDepth {
		result["sub_rules"] = types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationSubRuleAttrTypes(depth)}}
	}
	return result
}

// teoL7AccRules121601RuleEngineActionAttrTypes returns the attribute types of RuleEngineAction at the given SubRules depth.
func teoL7AccRules121601RuleEngineActionAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"name":                                types.StringType,
		"cache_parameters":                    types.ObjectType{AttrTypes: teoL7AccRules121601CacheParametersAttrTypes(depth)},
		"cache_key_parameters":                types.ObjectType{AttrTypes: teoL7AccRules121601CacheKeyParametersAttrTypes(depth)},
		"cache_prefresh_parameters":           types.ObjectType{AttrTypes: teoL7AccRules121601CachePrefreshParametersAttrTypes(depth)},
		"access_url_redirect_parameters":      types.ObjectType{AttrTypes: teoL7AccRules121601AccessURLRedirectParametersAttrTypes(depth)},
		"upstream_url_rewrite_parameters":     types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamURLRewriteParametersAttrTypes(depth)},
		"quic_parameters":                     types.ObjectType{AttrTypes: teoL7AccRules121601QUICParametersAttrTypes(depth)},
		"web_socket_parameters":               types.ObjectType{AttrTypes: teoL7AccRules121601WebSocketParametersAttrTypes(depth)},
		"authentication_parameters":           types.ObjectType{AttrTypes: teoL7AccRules121601AuthenticationParametersAttrTypes(depth)},
		"max_age_parameters":                  types.ObjectType{AttrTypes: teoL7AccRules121601MaxAgeParametersAttrTypes(depth)},
		"status_code_cache_parameters":        types.ObjectType{AttrTypes: teoL7AccRules121601StatusCodeCacheParametersAttrTypes(depth)},
		"offline_cache_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601OfflineCacheParametersAttrTypes(depth)},
		"smart_routing_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601SmartRoutingParametersAttrTypes(depth)},
		"advanced_origin_routing_parameters":  types.ObjectType{AttrTypes: teoL7AccRules121601AdvancedOriginRoutingParametersAttrTypes(depth)},
		"range_origin_pull_parameters":        types.ObjectType{AttrTypes: teoL7AccRules121601RangeOriginPullParametersAttrTypes(depth)},
		"upstream_http2_parameters":           types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamHTTP2ParametersAttrTypes(depth)},
		"host_header_parameters":              types.ObjectType{AttrTypes: teoL7AccRules121601HostHeaderParametersAttrTypes(depth)},
		"force_redirect_https_parameters":     types.ObjectType{AttrTypes: teoL7AccRules121601ForceRedirectHTTPSParametersAttrTypes(depth)},
		"origin_pull_protocol_parameters":     types.ObjectType{AttrTypes: teoL7AccRules121601OriginPullProtocolParametersAttrTypes(depth)},
		"compression_parameters":              types.ObjectType{AttrTypes: teoL7AccRules121601CompressionParametersAttrTypes(depth)},
		"hsts_parameters":                     types.ObjectType{AttrTypes: teoL7AccRules121601HSTSParametersAttrTypes(depth)},
		"client_ip_header_parameters":         types.ObjectType{AttrTypes: teoL7AccRules121601ClientIPHeaderParametersAttrTypes(depth)},
		"ocsp_stapling_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601OCSPStaplingParametersAttrTypes(depth)},
		"http2_parameters":                    types.ObjectType{AttrTypes: teoL7AccRules121601HTTP2ParametersAttrTypes(depth)},
		"post_max_size_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601PostMaxSizeParametersAttrTypes(depth)},
		"client_ip_country_parameters":        types.ObjectType{AttrTypes: teoL7AccRules121601ClientIPCountryParametersAttrTypes(depth)},
		"upstream_follow_redirect_parameters": types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamFollowRedirectParametersAttrTypes(depth)},
		"upstream_request_parameters":         types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamRequestParametersAttrTypes(depth)},
		"shield_parameters":                   types.ObjectType{AttrTypes: teoL7AccRules121601ShieldParametersAttrTypes(depth)},
		"tls_config_parameters":               types.ObjectType{AttrTypes: teoL7AccRules121601TLSConfigParametersAttrTypes(depth)},
		"modify_origin_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601ModifyOriginParametersAttrTypes(depth)},
		"site_failover_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601SiteFailoverParametersAttrTypes(depth)},
		"http_upstream_timeout_parameters":    types.ObjectType{AttrTypes: teoL7AccRules121601HTTPUpstreamTimeoutParametersAttrTypes(depth)},
		"http_response_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601HTTPResponseParametersAttrTypes(depth)},
		"error_page_parameters":               types.ObjectType{AttrTypes: teoL7AccRules121601ErrorPageParametersAttrTypes(depth)},
		"modify_response_header_parameters":   types.ObjectType{AttrTypes: teoL7AccRules121601ModifyResponseHeaderParametersAttrTypes(depth)},
		"modify_request_header_parameters":    types.ObjectType{AttrTypes: teoL7AccRules121601ModifyRequestHeaderParametersAttrTypes(depth)},
		"response_speed_limit_parameters":     types.ObjectType{AttrTypes: teoL7AccRules121601ResponseSpeedLimitParametersAttrTypes(depth)},
		"set_content_identifier_parameters":   types.ObjectType{AttrTypes: teoL7AccRules121601SetContentIdentifierParametersAttrTypes(depth)},
		"vary_parameters":                     types.ObjectType{AttrTypes: teoL7AccRules121601VaryParametersAttrTypes(depth)},
		"content_compression_parameters":      types.ObjectType{AttrTypes: teoL7AccRules121601ContentCompressionParametersAttrTypes(depth)},
		"origin_authentication_parameters":    types.ObjectType{AttrTypes: teoL7AccRules121601OriginAuthenticationParametersAttrTypes(depth)},
		"custom_action_parameters":            types.ObjectType{AttrTypes: teoL7AccRules121601CustomActionParametersAttrTypes(depth)},
	}
	return result
}

// teoL7AccRules121601RuleEngineSubRuleAttrTypes returns the attribute types of RuleEngineSubRule at the given SubRules depth.
func teoL7AccRules121601RuleEngineSubRuleAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"branches":    types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601RuleBranchAttrTypes(depth + 1)}},
		"description": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationRuleActionAttrTypes returns the attribute types of CustomVariableOperationRuleAction at the given SubRules depth.
func teoL7AccRules121601CustomVariableOperationRuleActionAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"name":           types.StringType,
		"set_parameters": types.ObjectType{AttrTypes: teoL7AccRules121601SetParametersAttrTypes(depth)},
	}
	return result
}

// teoL7AccRules121601CustomVariableOperationSubRuleAttrTypes returns the attribute types of CustomVariableOperationSubRule at the given SubRules depth.
func teoL7AccRules121601CustomVariableOperationSubRuleAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"branches":    types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationRuleBranchAttrTypes(depth + 1)}},
		"description": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601CacheParametersAttrTypes returns the attribute types of CacheParameters at the given SubRules depth.
func teoL7AccRules121601CacheParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"follow_origin": types.ObjectType{AttrTypes: teoL7AccRules121601FollowOriginAttrTypes(depth)},
		"no_cache":      types.ObjectType{AttrTypes: teoL7AccRules121601NoCacheAttrTypes(depth)},
		"custom_time":   types.ObjectType{AttrTypes: teoL7AccRules121601CustomTimeAttrTypes(depth)},
	}
	return result
}

// teoL7AccRules121601CacheKeyParametersAttrTypes returns the attribute types of CacheKeyParameters at the given SubRules depth.
func teoL7AccRules121601CacheKeyParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"full_url_cache": types.StringType,
		"query_string":   types.ObjectType{AttrTypes: teoL7AccRules121601CacheKeyQueryStringAttrTypes(depth)},
		"ignore_case":    types.StringType,
		"header":         types.ObjectType{AttrTypes: teoL7AccRules121601CacheKeyHeaderAttrTypes(depth)},
		"scheme":         types.StringType,
		"cookie":         types.ObjectType{AttrTypes: teoL7AccRules121601CacheKeyCookieAttrTypes(depth)},
	}
	return result
}

// teoL7AccRules121601CachePrefreshParametersAttrTypes returns the attribute types of CachePrefreshParameters at the given SubRules depth.
func teoL7AccRules121601CachePrefreshParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":             types.StringType,
		"cache_time_percent": types.Int64Type,
	}
	return result
}

// teoL7AccRules121601AccessURLRedirectParametersAttrTypes returns the attribute types of AccessURLRedirectParameters at the given SubRules depth.
func teoL7AccRules121601AccessURLRedirectParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"status_code":  types.Int64Type,
		"protocol":     types.StringType,
		"host_name":    types.ObjectType{AttrTypes: teoL7AccRules121601HostNameAttrTypes(depth)},
		"url_path":     types.ObjectType{AttrTypes: teoL7AccRules121601URLPathAttrTypes(depth)},
		"query_string": types.ObjectType{AttrTypes: teoL7AccRules121601AccessURLRedirectQueryStringAttrTypes(depth)},
		"port":         types.ObjectType{AttrTypes: teoL7AccRules121601AccessURLRedirectPortAttrTypes(depth)},
	}
	return result
}

// teoL7AccRules121601UpstreamURLRewriteParametersAttrTypes returns the attribute types of UpstreamURLRewriteParameters at the given SubRules depth.
func teoL7AccRules121601UpstreamURLRewriteParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"type":   types.StringType,
		"action": types.StringType,
		"value":  types.StringType,
		"regex":  types.StringType,
	}
	return result
}

// teoL7AccRules121601QUICParametersAttrTypes returns the attribute types of QUICParameters at the given SubRules depth.
func teoL7AccRules121601QUICParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601WebSocketParametersAttrTypes returns the attribute types of WebSocketParameters at the given SubRules depth.
func teoL7AccRules121601WebSocketParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":  types.StringType,
		"timeout": types.Int64Type,
	}
	return result
}

// teoL7AccRules121601AuthenticationParametersAttrTypes returns the attribute types of AuthenticationParameters at the given SubRules depth.
func teoL7AccRules121601AuthenticationParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"auth_type":         types.StringType,
		"secret_key":        types.StringType,
		"timeout":           types.Int64Type,
		"backup_secret_key": types.StringType,
		"auth_param":        types.StringType,
		"time_param":        types.StringType,
		"time_format":       types.StringType,
	}
	return result
}

// teoL7AccRules121601MaxAgeParametersAttrTypes returns the attribute types of MaxAgeParameters at the given SubRules depth.
func teoL7AccRules121601MaxAgeParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"follow_origin": types.StringType,
		"cache_time":    types.Int64Type,
	}
	return result
}

// teoL7AccRules121601StatusCodeCacheParametersAttrTypes returns the attribute types of StatusCodeCacheParameters at the given SubRules depth.
func teoL7AccRules121601StatusCodeCacheParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"status_code_cache_params": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601StatusCodeCacheParamAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601OfflineCacheParametersAttrTypes returns the attribute types of OfflineCacheParameters at the given SubRules depth.
func teoL7AccRules121601OfflineCacheParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601SmartRoutingParametersAttrTypes returns the attribute types of SmartRoutingParameters at the given SubRules depth.
func teoL7AccRules121601SmartRoutingParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601AdvancedOriginRoutingParametersAttrTypes returns the attribute types of AdvancedOriginRoutingParameters at the given SubRules depth.
func teoL7AccRules121601AdvancedOriginRoutingParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"direction": types.StringType,
	}
	return result
}

// teoL7AccRules121601RangeOriginPullParametersAttrTypes returns the attribute types of RangeOriginPullParameters at the given SubRules depth.
func teoL7AccRules121601RangeOriginPullParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601UpstreamHTTP2ParametersAttrTypes returns the attribute types of UpstreamHTTP2Parameters at the given SubRules depth.
func teoL7AccRules121601UpstreamHTTP2ParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601HostHeaderParametersAttrTypes returns the attribute types of HostHeaderParameters at the given SubRules depth.
func teoL7AccRules121601HostHeaderParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"action":      types.StringType,
		"server_name": types.StringType,
	}
	return result
}

// teoL7AccRules121601ForceRedirectHTTPSParametersAttrTypes returns the attribute types of ForceRedirectHTTPSParameters at the given SubRules depth.
func teoL7AccRules121601ForceRedirectHTTPSParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":               types.StringType,
		"redirect_status_code": types.Int64Type,
	}
	return result
}

// teoL7AccRules121601OriginPullProtocolParametersAttrTypes returns the attribute types of OriginPullProtocolParameters at the given SubRules depth.
func teoL7AccRules121601OriginPullProtocolParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"protocol": types.StringType,
	}
	return result
}

// teoL7AccRules121601CompressionParametersAttrTypes returns the attribute types of CompressionParameters at the given SubRules depth.
func teoL7AccRules121601CompressionParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":     types.StringType,
		"algorithms": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601HSTSParametersAttrTypes returns the attribute types of HSTSParameters at the given SubRules depth.
func teoL7AccRules121601HSTSParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":              types.StringType,
		"timeout":             types.Int64Type,
		"include_sub_domains": types.StringType,
		"preload":             types.StringType,
	}
	return result
}

// teoL7AccRules121601ClientIPHeaderParametersAttrTypes returns the attribute types of ClientIPHeaderParameters at the given SubRules depth.
func teoL7AccRules121601ClientIPHeaderParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":      types.StringType,
		"header_name": types.StringType,
	}
	return result
}

// teoL7AccRules121601OCSPStaplingParametersAttrTypes returns the attribute types of OCSPStaplingParameters at the given SubRules depth.
func teoL7AccRules121601OCSPStaplingParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601HTTP2ParametersAttrTypes returns the attribute types of HTTP2Parameters at the given SubRules depth.
func teoL7AccRules121601HTTP2ParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601PostMaxSizeParametersAttrTypes returns the attribute types of PostMaxSizeParameters at the given SubRules depth.
func teoL7AccRules121601PostMaxSizeParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":   types.StringType,
		"max_size": types.Int64Type,
	}
	return result
}

// teoL7AccRules121601ClientIPCountryParametersAttrTypes returns the attribute types of ClientIPCountryParameters at the given SubRules depth.
func teoL7AccRules121601ClientIPCountryParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":      types.StringType,
		"header_name": types.StringType,
	}
	return result
}

// teoL7AccRules121601UpstreamFollowRedirectParametersAttrTypes returns the attribute types of UpstreamFollowRedirectParameters at the given SubRules depth.
func teoL7AccRules121601UpstreamFollowRedirectParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":    types.StringType,
		"max_times": types.Int64Type,
	}
	return result
}

// teoL7AccRules121601UpstreamRequestParametersAttrTypes returns the attribute types of UpstreamRequestParameters at the given SubRules depth.
func teoL7AccRules121601UpstreamRequestParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"query_string": types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamRequestQueryStringAttrTypes(depth)},
		"cookie":       types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamRequestCookieAttrTypes(depth)},
	}
	return result
}

// teoL7AccRules121601ShieldParametersAttrTypes returns the attribute types of ShieldParameters at the given SubRules depth.
func teoL7AccRules121601ShieldParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"shield_space_id": types.StringType,
	}
	return result
}

// teoL7AccRules121601TLSConfigParametersAttrTypes returns the attribute types of TLSConfigParameters at the given SubRules depth.
func teoL7AccRules121601TLSConfigParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"version":      types.ListType{ElemType: types.StringType},
		"cipher_suite": types.StringType,
	}
	return result
}

// teoL7AccRules121601ModifyOriginParametersAttrTypes returns the attribute types of ModifyOriginParameters at the given SubRules depth.
func teoL7AccRules121601ModifyOriginParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"origin_type":        types.StringType,
		"origin":             types.StringType,
		"origin_protocol":    types.StringType,
		"http_origin_port":   types.Int64Type,
		"https_origin_port":  types.Int64Type,
		"private_access":     types.StringType,
		"private_parameters": types.ObjectType{AttrTypes: teoL7AccRules121601OriginPrivateParametersAttrTypes(depth)},
	}
	return result
}

// teoL7AccRules121601SiteFailoverParametersAttrTypes returns the attribute types of SiteFailoverParameters at the given SubRules depth.
func teoL7AccRules121601SiteFailoverParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"site_failover_status_codes": types.ListType{ElemType: types.Int64Type},
		"site_failover_params":       types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601SiteFailoverAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601HTTPUpstreamTimeoutParametersAttrTypes returns the attribute types of HTTPUpstreamTimeoutParameters at the given SubRules depth.
func teoL7AccRules121601HTTPUpstreamTimeoutParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"response_timeout":    types.Int64Type,
		"tcp_connect_timeout": types.Int64Type,
		"keepalive_timeout":   types.Int64Type,
	}
	return result
}

// teoL7AccRules121601HTTPResponseParametersAttrTypes returns the attribute types of HTTPResponseParameters at the given SubRules depth.
func teoL7AccRules121601HTTPResponseParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"status_code":   types.Int64Type,
		"response_page": types.StringType,
	}
	return result
}

// teoL7AccRules121601ErrorPageParametersAttrTypes returns the attribute types of ErrorPageParameters at the given SubRules depth.
func teoL7AccRules121601ErrorPageParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"error_page_params": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601ErrorPageAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601ModifyResponseHeaderParametersAttrTypes returns the attribute types of ModifyResponseHeaderParameters at the given SubRules depth.
func teoL7AccRules121601ModifyResponseHeaderParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"header_actions": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601HeaderActionAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601ModifyRequestHeaderParametersAttrTypes returns the attribute types of ModifyRequestHeaderParameters at the given SubRules depth.
func teoL7AccRules121601ModifyRequestHeaderParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"header_actions": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601HeaderActionAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601ResponseSpeedLimitParametersAttrTypes returns the attribute types of ResponseSpeedLimitParameters at the given SubRules depth.
func teoL7AccRules121601ResponseSpeedLimitParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"mode":      types.StringType,
		"max_speed": types.StringType,
		"start_at":  types.StringType,
	}
	return result
}

// teoL7AccRules121601SetContentIdentifierParametersAttrTypes returns the attribute types of SetContentIdentifierParameters at the given SubRules depth.
func teoL7AccRules121601SetContentIdentifierParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"content_identifier": types.StringType,
	}
	return result
}

// teoL7AccRules121601VaryParametersAttrTypes returns the attribute types of VaryParameters at the given SubRules depth.
func teoL7AccRules121601VaryParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601ContentCompressionParametersAttrTypes returns the attribute types of ContentCompressionParameters at the given SubRules depth.
func teoL7AccRules121601ContentCompressionParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601OriginAuthenticationParametersAttrTypes returns the attribute types of OriginAuthenticationParameters at the given SubRules depth.
func teoL7AccRules121601OriginAuthenticationParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"request_properties": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601OriginAuthenticationRequestPropertiesAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601CustomActionParametersAttrTypes returns the attribute types of CustomActionParameters at the given SubRules depth.
func teoL7AccRules121601CustomActionParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"custom_actions": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomActionAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601SetParametersAttrTypes returns the attribute types of SetParameters at the given SubRules depth.
func teoL7AccRules121601SetParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"name":  types.StringType,
		"value": types.StringType,
	}
	return result
}

// teoL7AccRules121601FollowOriginAttrTypes returns the attribute types of FollowOrigin at the given SubRules depth.
func teoL7AccRules121601FollowOriginAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":                 types.StringType,
		"default_cache":          types.StringType,
		"default_cache_strategy": types.StringType,
		"default_cache_time":     types.Int64Type,
	}
	return result
}

// teoL7AccRules121601NoCacheAttrTypes returns the attribute types of NoCache at the given SubRules depth.
func teoL7AccRules121601NoCacheAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
	}
	return result
}

// teoL7AccRules121601CustomTimeAttrTypes returns the attribute types of CustomTime at the given SubRules depth.
func teoL7AccRules121601CustomTimeAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch":               types.StringType,
		"ignore_cache_control": types.StringType,
		"cache_time":           types.Int64Type,
	}
	return result
}

// teoL7AccRules121601CacheKeyQueryStringAttrTypes returns the attribute types of CacheKeyQueryString at the given SubRules depth.
func teoL7AccRules121601CacheKeyQueryStringAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
		"action": types.StringType,
		"values": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601CacheKeyHeaderAttrTypes returns the attribute types of CacheKeyHeader at the given SubRules depth.
func teoL7AccRules121601CacheKeyHeaderAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
		"values": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601CacheKeyCookieAttrTypes returns the attribute types of CacheKeyCookie at the given SubRules depth.
func teoL7AccRules121601CacheKeyCookieAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
		"action": types.StringType,
		"values": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601HostNameAttrTypes returns the attribute types of HostName at the given SubRules depth.
func teoL7AccRules121601HostNameAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"action": types.StringType,
		"value":  types.StringType,
	}
	return result
}

// teoL7AccRules121601URLPathAttrTypes returns the attribute types of URLPath at the given SubRules depth.
func teoL7AccRules121601URLPathAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"action": types.StringType,
		"regex":  types.StringType,
		"value":  types.StringType,
	}
	return result
}

// teoL7AccRules121601AccessURLRedirectQueryStringAttrTypes returns the attribute types of AccessURLRedirectQueryString at the given SubRules depth.
func teoL7AccRules121601AccessURLRedirectQueryStringAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"action": types.StringType,
	}
	return result
}

// teoL7AccRules121601AccessURLRedirectPortAttrTypes returns the attribute types of AccessURLRedirectPort at the given SubRules depth.
func teoL7AccRules121601AccessURLRedirectPortAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"action": types.StringType,
		"value":  types.Int64Type,
	}
	return result
}

// teoL7AccRules121601StatusCodeCacheParamAttrTypes returns the attribute types of StatusCodeCacheParam at the given SubRules depth.
func teoL7AccRules121601StatusCodeCacheParamAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"status_code": types.Int64Type,
		"cache_time":  types.Int64Type,
	}
	return result
}

// teoL7AccRules121601UpstreamRequestQueryStringAttrTypes returns the attribute types of UpstreamRequestQueryString at the given SubRules depth.
func teoL7AccRules121601UpstreamRequestQueryStringAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
		"action": types.StringType,
		"values": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601UpstreamRequestCookieAttrTypes returns the attribute types of UpstreamRequestCookie at the given SubRules depth.
func teoL7AccRules121601UpstreamRequestCookieAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"switch": types.StringType,
		"action": types.StringType,
		"values": types.ListType{ElemType: types.StringType},
	}
	return result
}

// teoL7AccRules121601OriginPrivateParametersAttrTypes returns the attribute types of OriginPrivateParameters at the given SubRules depth.
func teoL7AccRules121601OriginPrivateParametersAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"access_key_id":     types.StringType,
		"secret_access_key": types.StringType,
		"signature_version": types.StringType,
		"region":            types.StringType,
	}
	return result
}

// teoL7AccRules121601SiteFailoverAttrTypes returns the attribute types of SiteFailover at the given SubRules depth.
func teoL7AccRules121601SiteFailoverAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"mode":                        types.StringType,
		"origin":                      types.StringType,
		"origin_protocol":             types.StringType,
		"http_origin_port":            types.Int64Type,
		"https_origin_port":           types.Int64Type,
		"upstream_host_header":        types.ObjectType{AttrTypes: teoL7AccRules121601HostHeaderParametersAttrTypes(depth)},
		"upstream_url_rewrite":        types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamURLRewriteParametersAttrTypes(depth)},
		"upstream_request_parameters": types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamRequestParametersAttrTypes(depth)},
		"upstream_http2_parameters":   types.ObjectType{AttrTypes: teoL7AccRules121601UpstreamHTTP2ParametersAttrTypes(depth)},
		"private_access":              types.StringType,
		"private_parameters":          types.ObjectType{AttrTypes: teoL7AccRules121601OriginPrivateParametersAttrTypes(depth)},
		"redirect_url":                types.StringType,
		"response_page_id":            types.StringType,
		"status_code":                 types.Int64Type,
	}
	return result
}

// teoL7AccRules121601ErrorPageAttrTypes returns the attribute types of ErrorPage at the given SubRules depth.
func teoL7AccRules121601ErrorPageAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"status_code":  types.Int64Type,
		"redirect_url": types.StringType,
	}
	return result
}

// teoL7AccRules121601HeaderActionAttrTypes returns the attribute types of HeaderAction at the given SubRules depth.
func teoL7AccRules121601HeaderActionAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"action": types.StringType,
		"name":   types.StringType,
		"value":  types.StringType,
	}
	return result
}

// teoL7AccRules121601OriginAuthenticationRequestPropertiesAttrTypes returns the attribute types of OriginAuthenticationRequestProperties at the given SubRules depth.
func teoL7AccRules121601OriginAuthenticationRequestPropertiesAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"type":  types.StringType,
		"name":  types.StringType,
		"value": types.StringType,
	}
	return result
}

// teoL7AccRules121601CustomActionAttrTypes returns the attribute types of CustomAction at the given SubRules depth.
func teoL7AccRules121601CustomActionAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"action_id":  types.StringType,
		"parameters": types.ListType{ElemType: types.ObjectType{AttrTypes: teoL7AccRules121601CustomActionParameterAttrTypes(depth)}},
	}
	return result
}

// teoL7AccRules121601CustomActionParameterAttrTypes returns the attribute types of CustomActionParameter at the given SubRules depth.
func teoL7AccRules121601CustomActionParameterAttrTypes(depth int) map[string]attr.Type {
	result := map[string]attr.Type{
		"name":                types.StringType,
		"value_type":          types.StringType,
		"string_value":        types.StringType,
		"integer_value":       types.Int64Type,
		"float_value":         types.Float64Type,
		"boolean_value":       types.BoolType,
		"string_array_value":  types.ListType{ElemType: types.StringType},
		"integer_array_value": types.ListType{ElemType: types.Int64Type},
		"float_array_value":   types.ListType{ElemType: types.Float64Type},
	}
	return result
}

// flattenteoL7AccRules121601CustomVariable maps CustomVariable from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomVariable(ctx context.Context, item *teov20220901.CustomVariable, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomVariableAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["name"] = fwHelper.StringPointerValueOrNull(item.Name)
	attrs["initial_value"] = fwHelper.StringPointerValueOrNull(item.InitialValue)
	attrs["description"] = fwHelper.StringPointerValueOrNull(item.Description)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomVariableOperation maps CustomVariableOperation from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomVariableOperation(ctx context.Context, item *teov20220901.CustomVariableOperation, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomVariableOperationAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.Branches))
		for _, element := range item.Branches {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601CustomVariableOperationRuleBranch(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationRuleBranchAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["branches"] = list
	}
	attrs["description"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Description, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601RuleBranch maps RuleBranch from the SDK response into a framework object.
func flattenteoL7AccRules121601RuleBranch(ctx context.Context, item *teov20220901.RuleBranch, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601RuleBranchAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["condition"] = fwHelper.StringPointerValueOrNull(item.Condition)
	{
		elements := make([]attr.Value, 0, len(item.Actions))
		for _, element := range item.Actions {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601RuleEngineAction(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601RuleEngineActionAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["actions"] = list
	}
	if depth < teoL7AccRules121601MaxSubRuleDepth {
		{
			elements := make([]attr.Value, 0, len(item.SubRules))
			for _, element := range item.SubRules {
				if element == nil {
					continue
				}
				elements = append(elements, flattenteoL7AccRules121601RuleEngineSubRule(ctx, element, depth, diags))
			}
			list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601RuleEngineSubRuleAttrTypes(depth)}, elements)
			diags.Append(listDiags...)
			attrs["sub_rules"] = list
		}
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomVariableOperationRuleBranch maps CustomVariableOperationRuleBranch from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomVariableOperationRuleBranch(ctx context.Context, item *teov20220901.CustomVariableOperationRuleBranch, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomVariableOperationRuleBranchAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["condition"] = fwHelper.StringPointerValueOrNull(item.Condition)
	{
		elements := make([]attr.Value, 0, len(item.Actions))
		for _, element := range item.Actions {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601CustomVariableOperationRuleAction(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationRuleActionAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["actions"] = list
	}
	if depth < teoL7AccRules121601MaxSubRuleDepth {
		{
			elements := make([]attr.Value, 0, len(item.SubRules))
			for _, element := range item.SubRules {
				if element == nil {
					continue
				}
				elements = append(elements, flattenteoL7AccRules121601CustomVariableOperationSubRule(ctx, element, depth, diags))
			}
			list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationSubRuleAttrTypes(depth)}, elements)
			diags.Append(listDiags...)
			attrs["sub_rules"] = list
		}
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601RuleEngineAction maps RuleEngineAction from the SDK response into a framework object.
func flattenteoL7AccRules121601RuleEngineAction(ctx context.Context, item *teov20220901.RuleEngineAction, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601RuleEngineActionAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["name"] = fwHelper.StringPointerValueOrNull(item.Name)
	attrs["cache_parameters"] = flattenteoL7AccRules121601CacheParameters(ctx, item.CacheParameters, depth, diags)
	attrs["cache_key_parameters"] = flattenteoL7AccRules121601CacheKeyParameters(ctx, item.CacheKeyParameters, depth, diags)
	attrs["cache_prefresh_parameters"] = flattenteoL7AccRules121601CachePrefreshParameters(ctx, item.CachePrefreshParameters, depth, diags)
	attrs["access_url_redirect_parameters"] = flattenteoL7AccRules121601AccessURLRedirectParameters(ctx, item.AccessURLRedirectParameters, depth, diags)
	attrs["upstream_url_rewrite_parameters"] = flattenteoL7AccRules121601UpstreamURLRewriteParameters(ctx, item.UpstreamURLRewriteParameters, depth, diags)
	attrs["quic_parameters"] = flattenteoL7AccRules121601QUICParameters(ctx, item.QUICParameters, depth, diags)
	attrs["web_socket_parameters"] = flattenteoL7AccRules121601WebSocketParameters(ctx, item.WebSocketParameters, depth, diags)
	attrs["authentication_parameters"] = flattenteoL7AccRules121601AuthenticationParameters(ctx, item.AuthenticationParameters, depth, diags)
	attrs["max_age_parameters"] = flattenteoL7AccRules121601MaxAgeParameters(ctx, item.MaxAgeParameters, depth, diags)
	attrs["status_code_cache_parameters"] = flattenteoL7AccRules121601StatusCodeCacheParameters(ctx, item.StatusCodeCacheParameters, depth, diags)
	attrs["offline_cache_parameters"] = flattenteoL7AccRules121601OfflineCacheParameters(ctx, item.OfflineCacheParameters, depth, diags)
	attrs["smart_routing_parameters"] = flattenteoL7AccRules121601SmartRoutingParameters(ctx, item.SmartRoutingParameters, depth, diags)
	attrs["advanced_origin_routing_parameters"] = flattenteoL7AccRules121601AdvancedOriginRoutingParameters(ctx, item.AdvancedOriginRoutingParameters, depth, diags)
	attrs["range_origin_pull_parameters"] = flattenteoL7AccRules121601RangeOriginPullParameters(ctx, item.RangeOriginPullParameters, depth, diags)
	attrs["upstream_http2_parameters"] = flattenteoL7AccRules121601UpstreamHTTP2Parameters(ctx, item.UpstreamHTTP2Parameters, depth, diags)
	attrs["host_header_parameters"] = flattenteoL7AccRules121601HostHeaderParameters(ctx, item.HostHeaderParameters, depth, diags)
	attrs["force_redirect_https_parameters"] = flattenteoL7AccRules121601ForceRedirectHTTPSParameters(ctx, item.ForceRedirectHTTPSParameters, depth, diags)
	attrs["origin_pull_protocol_parameters"] = flattenteoL7AccRules121601OriginPullProtocolParameters(ctx, item.OriginPullProtocolParameters, depth, diags)
	attrs["compression_parameters"] = flattenteoL7AccRules121601CompressionParameters(ctx, item.CompressionParameters, depth, diags)
	attrs["hsts_parameters"] = flattenteoL7AccRules121601HSTSParameters(ctx, item.HSTSParameters, depth, diags)
	attrs["client_ip_header_parameters"] = flattenteoL7AccRules121601ClientIPHeaderParameters(ctx, item.ClientIPHeaderParameters, depth, diags)
	attrs["ocsp_stapling_parameters"] = flattenteoL7AccRules121601OCSPStaplingParameters(ctx, item.OCSPStaplingParameters, depth, diags)
	attrs["http2_parameters"] = flattenteoL7AccRules121601HTTP2Parameters(ctx, item.HTTP2Parameters, depth, diags)
	attrs["post_max_size_parameters"] = flattenteoL7AccRules121601PostMaxSizeParameters(ctx, item.PostMaxSizeParameters, depth, diags)
	attrs["client_ip_country_parameters"] = flattenteoL7AccRules121601ClientIPCountryParameters(ctx, item.ClientIPCountryParameters, depth, diags)
	attrs["upstream_follow_redirect_parameters"] = flattenteoL7AccRules121601UpstreamFollowRedirectParameters(ctx, item.UpstreamFollowRedirectParameters, depth, diags)
	attrs["upstream_request_parameters"] = flattenteoL7AccRules121601UpstreamRequestParameters(ctx, item.UpstreamRequestParameters, depth, diags)
	attrs["shield_parameters"] = flattenteoL7AccRules121601ShieldParameters(ctx, item.ShieldParameters, depth, diags)
	attrs["tls_config_parameters"] = flattenteoL7AccRules121601TLSConfigParameters(ctx, item.TLSConfigParameters, depth, diags)
	attrs["modify_origin_parameters"] = flattenteoL7AccRules121601ModifyOriginParameters(ctx, item.ModifyOriginParameters, depth, diags)
	attrs["site_failover_parameters"] = flattenteoL7AccRules121601SiteFailoverParameters(ctx, item.SiteFailoverParameters, depth, diags)
	attrs["http_upstream_timeout_parameters"] = flattenteoL7AccRules121601HTTPUpstreamTimeoutParameters(ctx, item.HTTPUpstreamTimeoutParameters, depth, diags)
	attrs["http_response_parameters"] = flattenteoL7AccRules121601HTTPResponseParameters(ctx, item.HttpResponseParameters, depth, diags)
	attrs["error_page_parameters"] = flattenteoL7AccRules121601ErrorPageParameters(ctx, item.ErrorPageParameters, depth, diags)
	attrs["modify_response_header_parameters"] = flattenteoL7AccRules121601ModifyResponseHeaderParameters(ctx, item.ModifyResponseHeaderParameters, depth, diags)
	attrs["modify_request_header_parameters"] = flattenteoL7AccRules121601ModifyRequestHeaderParameters(ctx, item.ModifyRequestHeaderParameters, depth, diags)
	attrs["response_speed_limit_parameters"] = flattenteoL7AccRules121601ResponseSpeedLimitParameters(ctx, item.ResponseSpeedLimitParameters, depth, diags)
	attrs["set_content_identifier_parameters"] = flattenteoL7AccRules121601SetContentIdentifierParameters(ctx, item.SetContentIdentifierParameters, depth, diags)
	attrs["vary_parameters"] = flattenteoL7AccRules121601VaryParameters(ctx, item.VaryParameters, depth, diags)
	attrs["content_compression_parameters"] = flattenteoL7AccRules121601ContentCompressionParameters(ctx, item.ContentCompressionParameters, depth, diags)
	attrs["origin_authentication_parameters"] = flattenteoL7AccRules121601OriginAuthenticationParameters(ctx, item.OriginAuthenticationParameters, depth, diags)
	attrs["custom_action_parameters"] = flattenteoL7AccRules121601CustomActionParameters(ctx, item.CustomActionParameters, depth, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601RuleEngineSubRule maps RuleEngineSubRule from the SDK response into a framework object.
func flattenteoL7AccRules121601RuleEngineSubRule(ctx context.Context, item *teov20220901.RuleEngineSubRule, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601RuleEngineSubRuleAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.Branches))
		for _, element := range item.Branches {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601RuleBranch(ctx, element, depth+1, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601RuleBranchAttrTypes(depth + 1)}, elements)
		diags.Append(listDiags...)
		attrs["branches"] = list
	}
	attrs["description"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Description, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomVariableOperationRuleAction maps CustomVariableOperationRuleAction from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomVariableOperationRuleAction(ctx context.Context, item *teov20220901.CustomVariableOperationRuleAction, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomVariableOperationRuleActionAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["name"] = fwHelper.StringPointerValueOrNull(item.Name)
	attrs["set_parameters"] = flattenteoL7AccRules121601SetParameters(ctx, item.SetParameters, depth, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomVariableOperationSubRule maps CustomVariableOperationSubRule from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomVariableOperationSubRule(ctx context.Context, item *teov20220901.CustomVariableOperationSubRule, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomVariableOperationSubRuleAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.Branches))
		for _, element := range item.Branches {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601CustomVariableOperationRuleBranch(ctx, element, depth+1, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationRuleBranchAttrTypes(depth + 1)}, elements)
		diags.Append(listDiags...)
		attrs["branches"] = list
	}
	attrs["description"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Description, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CacheParameters maps CacheParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601CacheParameters(ctx context.Context, item *teov20220901.CacheParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CacheParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["follow_origin"] = flattenteoL7AccRules121601FollowOrigin(ctx, item.FollowOrigin, depth, diags)
	attrs["no_cache"] = flattenteoL7AccRules121601NoCache(ctx, item.NoCache, depth, diags)
	attrs["custom_time"] = flattenteoL7AccRules121601CustomTime(ctx, item.CustomTime, depth, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CacheKeyParameters maps CacheKeyParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601CacheKeyParameters(ctx context.Context, item *teov20220901.CacheKeyParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CacheKeyParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["full_url_cache"] = fwHelper.StringPointerValueOrNull(item.FullURLCache)
	attrs["query_string"] = flattenteoL7AccRules121601CacheKeyQueryString(ctx, item.QueryString, depth, diags)
	attrs["ignore_case"] = fwHelper.StringPointerValueOrNull(item.IgnoreCase)
	attrs["header"] = flattenteoL7AccRules121601CacheKeyHeader(ctx, item.Header, depth, diags)
	attrs["scheme"] = fwHelper.StringPointerValueOrNull(item.Scheme)
	attrs["cookie"] = flattenteoL7AccRules121601CacheKeyCookie(ctx, item.Cookie, depth, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CachePrefreshParameters maps CachePrefreshParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601CachePrefreshParameters(ctx context.Context, item *teov20220901.CachePrefreshParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CachePrefreshParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["cache_time_percent"] = fwHelper.Int64ValueOrNull(item.CacheTimePercent)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601AccessURLRedirectParameters maps AccessURLRedirectParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601AccessURLRedirectParameters(ctx context.Context, item *teov20220901.AccessURLRedirectParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601AccessURLRedirectParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["status_code"] = fwHelper.Int64ValueOrNull(item.StatusCode)
	attrs["protocol"] = fwHelper.StringPointerValueOrNull(item.Protocol)
	attrs["host_name"] = flattenteoL7AccRules121601HostName(ctx, item.HostName, depth, diags)
	attrs["url_path"] = flattenteoL7AccRules121601URLPath(ctx, item.URLPath, depth, diags)
	attrs["query_string"] = flattenteoL7AccRules121601AccessURLRedirectQueryString(ctx, item.QueryString, depth, diags)
	attrs["port"] = flattenteoL7AccRules121601AccessURLRedirectPort(ctx, item.Port, depth, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601UpstreamURLRewriteParameters maps UpstreamURLRewriteParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601UpstreamURLRewriteParameters(ctx context.Context, item *teov20220901.UpstreamURLRewriteParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601UpstreamURLRewriteParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["type"] = fwHelper.StringPointerValueOrNull(item.Type)
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["value"] = fwHelper.StringPointerValueOrNull(item.Value)
	attrs["regex"] = fwHelper.StringPointerValueOrNull(item.Regex)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601QUICParameters maps QUICParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601QUICParameters(ctx context.Context, item *teov20220901.QUICParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601QUICParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601WebSocketParameters maps WebSocketParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601WebSocketParameters(ctx context.Context, item *teov20220901.WebSocketParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601WebSocketParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["timeout"] = fwHelper.Int64ValueOrNull(item.Timeout)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601AuthenticationParameters maps AuthenticationParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601AuthenticationParameters(ctx context.Context, item *teov20220901.AuthenticationParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601AuthenticationParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["auth_type"] = fwHelper.StringPointerValueOrNull(item.AuthType)
	attrs["secret_key"] = fwHelper.StringPointerValueOrNull(item.SecretKey)
	attrs["timeout"] = fwHelper.Int64ValueOrNull(item.Timeout)
	attrs["backup_secret_key"] = fwHelper.StringPointerValueOrNull(item.BackupSecretKey)
	attrs["auth_param"] = fwHelper.StringPointerValueOrNull(item.AuthParam)
	attrs["time_param"] = fwHelper.StringPointerValueOrNull(item.TimeParam)
	attrs["time_format"] = fwHelper.StringPointerValueOrNull(item.TimeFormat)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601MaxAgeParameters maps MaxAgeParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601MaxAgeParameters(ctx context.Context, item *teov20220901.MaxAgeParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601MaxAgeParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["follow_origin"] = fwHelper.StringPointerValueOrNull(item.FollowOrigin)
	attrs["cache_time"] = fwHelper.Int64ValueOrNull(item.CacheTime)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601StatusCodeCacheParameters maps StatusCodeCacheParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601StatusCodeCacheParameters(ctx context.Context, item *teov20220901.StatusCodeCacheParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601StatusCodeCacheParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.StatusCodeCacheParams))
		for _, element := range item.StatusCodeCacheParams {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601StatusCodeCacheParam(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601StatusCodeCacheParamAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["status_code_cache_params"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601OfflineCacheParameters maps OfflineCacheParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601OfflineCacheParameters(ctx context.Context, item *teov20220901.OfflineCacheParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601OfflineCacheParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601SmartRoutingParameters maps SmartRoutingParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601SmartRoutingParameters(ctx context.Context, item *teov20220901.SmartRoutingParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601SmartRoutingParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601AdvancedOriginRoutingParameters maps AdvancedOriginRoutingParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601AdvancedOriginRoutingParameters(ctx context.Context, item *teov20220901.AdvancedOriginRoutingParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601AdvancedOriginRoutingParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["direction"] = fwHelper.StringPointerValueOrNull(item.Direction)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601RangeOriginPullParameters maps RangeOriginPullParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601RangeOriginPullParameters(ctx context.Context, item *teov20220901.RangeOriginPullParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601RangeOriginPullParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601UpstreamHTTP2Parameters maps UpstreamHTTP2Parameters from the SDK response into a framework object.
func flattenteoL7AccRules121601UpstreamHTTP2Parameters(ctx context.Context, item *teov20220901.UpstreamHTTP2Parameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601UpstreamHTTP2ParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601HostHeaderParameters maps HostHeaderParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601HostHeaderParameters(ctx context.Context, item *teov20220901.HostHeaderParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601HostHeaderParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["server_name"] = fwHelper.StringPointerValueOrNull(item.ServerName)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ForceRedirectHTTPSParameters maps ForceRedirectHTTPSParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ForceRedirectHTTPSParameters(ctx context.Context, item *teov20220901.ForceRedirectHTTPSParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ForceRedirectHTTPSParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["redirect_status_code"] = fwHelper.Int64ValueOrNull(item.RedirectStatusCode)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601OriginPullProtocolParameters maps OriginPullProtocolParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601OriginPullProtocolParameters(ctx context.Context, item *teov20220901.OriginPullProtocolParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601OriginPullProtocolParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["protocol"] = fwHelper.StringPointerValueOrNull(item.Protocol)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CompressionParameters maps CompressionParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601CompressionParameters(ctx context.Context, item *teov20220901.CompressionParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CompressionParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["algorithms"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Algorithms, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601HSTSParameters maps HSTSParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601HSTSParameters(ctx context.Context, item *teov20220901.HSTSParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601HSTSParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["timeout"] = fwHelper.Int64ValueOrNull(item.Timeout)
	attrs["include_sub_domains"] = fwHelper.StringPointerValueOrNull(item.IncludeSubDomains)
	attrs["preload"] = fwHelper.StringPointerValueOrNull(item.Preload)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ClientIPHeaderParameters maps ClientIPHeaderParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ClientIPHeaderParameters(ctx context.Context, item *teov20220901.ClientIPHeaderParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ClientIPHeaderParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["header_name"] = fwHelper.StringPointerValueOrNull(item.HeaderName)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601OCSPStaplingParameters maps OCSPStaplingParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601OCSPStaplingParameters(ctx context.Context, item *teov20220901.OCSPStaplingParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601OCSPStaplingParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601HTTP2Parameters maps HTTP2Parameters from the SDK response into a framework object.
func flattenteoL7AccRules121601HTTP2Parameters(ctx context.Context, item *teov20220901.HTTP2Parameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601HTTP2ParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601PostMaxSizeParameters maps PostMaxSizeParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601PostMaxSizeParameters(ctx context.Context, item *teov20220901.PostMaxSizeParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601PostMaxSizeParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["max_size"] = fwHelper.Int64ValueOrNull(item.MaxSize)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ClientIPCountryParameters maps ClientIPCountryParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ClientIPCountryParameters(ctx context.Context, item *teov20220901.ClientIPCountryParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ClientIPCountryParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["header_name"] = fwHelper.StringPointerValueOrNull(item.HeaderName)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601UpstreamFollowRedirectParameters maps UpstreamFollowRedirectParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601UpstreamFollowRedirectParameters(ctx context.Context, item *teov20220901.UpstreamFollowRedirectParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601UpstreamFollowRedirectParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["max_times"] = fwHelper.Int64ValueOrNull(item.MaxTimes)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601UpstreamRequestParameters maps UpstreamRequestParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601UpstreamRequestParameters(ctx context.Context, item *teov20220901.UpstreamRequestParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601UpstreamRequestParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["query_string"] = flattenteoL7AccRules121601UpstreamRequestQueryString(ctx, item.QueryString, depth, diags)
	attrs["cookie"] = flattenteoL7AccRules121601UpstreamRequestCookie(ctx, item.Cookie, depth, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ShieldParameters maps ShieldParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ShieldParameters(ctx context.Context, item *teov20220901.ShieldParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ShieldParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["shield_space_id"] = fwHelper.StringPointerValueOrNull(item.ShieldSpaceId)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601TLSConfigParameters maps TLSConfigParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601TLSConfigParameters(ctx context.Context, item *teov20220901.TLSConfigParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601TLSConfigParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["version"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Version, diags)
	attrs["cipher_suite"] = fwHelper.StringPointerValueOrNull(item.CipherSuite)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ModifyOriginParameters maps ModifyOriginParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ModifyOriginParameters(ctx context.Context, item *teov20220901.ModifyOriginParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ModifyOriginParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["origin_type"] = fwHelper.StringPointerValueOrNull(item.OriginType)
	attrs["origin"] = fwHelper.StringPointerValueOrNull(item.Origin)
	attrs["origin_protocol"] = fwHelper.StringPointerValueOrNull(item.OriginProtocol)
	attrs["http_origin_port"] = fwHelper.Int64ValueOrNull(item.HTTPOriginPort)
	attrs["https_origin_port"] = fwHelper.Int64ValueOrNull(item.HTTPSOriginPort)
	attrs["private_access"] = fwHelper.StringPointerValueOrNull(item.PrivateAccess)
	attrs["private_parameters"] = flattenteoL7AccRules121601OriginPrivateParameters(ctx, item.PrivateParameters, depth, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601SiteFailoverParameters maps SiteFailoverParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601SiteFailoverParameters(ctx context.Context, item *teov20220901.SiteFailoverParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601SiteFailoverParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["site_failover_status_codes"] = fwHelper.ListFromPointers(ctx, types.Int64Type, item.SiteFailoverStatusCodes, diags)
	{
		elements := make([]attr.Value, 0, len(item.SiteFailoverParams))
		for _, element := range item.SiteFailoverParams {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601SiteFailover(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601SiteFailoverAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["site_failover_params"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601HTTPUpstreamTimeoutParameters maps HTTPUpstreamTimeoutParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601HTTPUpstreamTimeoutParameters(ctx context.Context, item *teov20220901.HTTPUpstreamTimeoutParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601HTTPUpstreamTimeoutParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["response_timeout"] = fwHelper.Int64ValueOrNull(item.ResponseTimeout)
	attrs["tcp_connect_timeout"] = fwHelper.Int64ValueOrNull(item.TCPConnectTimeout)
	attrs["keepalive_timeout"] = fwHelper.Int64ValueOrNull(item.KeepaliveTimeout)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601HTTPResponseParameters maps HTTPResponseParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601HTTPResponseParameters(ctx context.Context, item *teov20220901.HTTPResponseParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601HTTPResponseParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["status_code"] = fwHelper.Int64ValueOrNull(item.StatusCode)
	attrs["response_page"] = fwHelper.StringPointerValueOrNull(item.ResponsePage)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ErrorPageParameters maps ErrorPageParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ErrorPageParameters(ctx context.Context, item *teov20220901.ErrorPageParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ErrorPageParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.ErrorPageParams))
		for _, element := range item.ErrorPageParams {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601ErrorPage(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601ErrorPageAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["error_page_params"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ModifyResponseHeaderParameters maps ModifyResponseHeaderParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ModifyResponseHeaderParameters(ctx context.Context, item *teov20220901.ModifyResponseHeaderParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ModifyResponseHeaderParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.HeaderActions))
		for _, element := range item.HeaderActions {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601HeaderAction(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601HeaderActionAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["header_actions"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ModifyRequestHeaderParameters maps ModifyRequestHeaderParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ModifyRequestHeaderParameters(ctx context.Context, item *teov20220901.ModifyRequestHeaderParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ModifyRequestHeaderParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.HeaderActions))
		for _, element := range item.HeaderActions {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601HeaderAction(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601HeaderActionAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["header_actions"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ResponseSpeedLimitParameters maps ResponseSpeedLimitParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ResponseSpeedLimitParameters(ctx context.Context, item *teov20220901.ResponseSpeedLimitParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ResponseSpeedLimitParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["mode"] = fwHelper.StringPointerValueOrNull(item.Mode)
	attrs["max_speed"] = fwHelper.StringPointerValueOrNull(item.MaxSpeed)
	attrs["start_at"] = fwHelper.StringPointerValueOrNull(item.StartAt)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601SetContentIdentifierParameters maps SetContentIdentifierParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601SetContentIdentifierParameters(ctx context.Context, item *teov20220901.SetContentIdentifierParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601SetContentIdentifierParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["content_identifier"] = fwHelper.StringPointerValueOrNull(item.ContentIdentifier)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601VaryParameters maps VaryParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601VaryParameters(ctx context.Context, item *teov20220901.VaryParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601VaryParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ContentCompressionParameters maps ContentCompressionParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601ContentCompressionParameters(ctx context.Context, item *teov20220901.ContentCompressionParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ContentCompressionParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601OriginAuthenticationParameters maps OriginAuthenticationParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601OriginAuthenticationParameters(ctx context.Context, item *teov20220901.OriginAuthenticationParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601OriginAuthenticationParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.RequestProperties))
		for _, element := range item.RequestProperties {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601OriginAuthenticationRequestProperties(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601OriginAuthenticationRequestPropertiesAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["request_properties"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomActionParameters maps CustomActionParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomActionParameters(ctx context.Context, item *teov20220901.CustomActionParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomActionParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	{
		elements := make([]attr.Value, 0, len(item.CustomActions))
		for _, element := range item.CustomActions {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601CustomAction(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomActionAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["custom_actions"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601SetParameters maps SetParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601SetParameters(ctx context.Context, item *teov20220901.SetParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601SetParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["name"] = fwHelper.StringPointerValueOrNull(item.Name)
	attrs["value"] = fwHelper.StringPointerValueOrNull(item.Value)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601FollowOrigin maps FollowOrigin from the SDK response into a framework object.
func flattenteoL7AccRules121601FollowOrigin(ctx context.Context, item *teov20220901.FollowOrigin, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601FollowOriginAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["default_cache"] = fwHelper.StringPointerValueOrNull(item.DefaultCache)
	attrs["default_cache_strategy"] = fwHelper.StringPointerValueOrNull(item.DefaultCacheStrategy)
	attrs["default_cache_time"] = fwHelper.Int64ValueOrNull(item.DefaultCacheTime)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601NoCache maps NoCache from the SDK response into a framework object.
func flattenteoL7AccRules121601NoCache(ctx context.Context, item *teov20220901.NoCache, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601NoCacheAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomTime maps CustomTime from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomTime(ctx context.Context, item *teov20220901.CustomTime, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomTimeAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["ignore_cache_control"] = fwHelper.StringPointerValueOrNull(item.IgnoreCacheControl)
	attrs["cache_time"] = fwHelper.Int64ValueOrNull(item.CacheTime)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CacheKeyQueryString maps CacheKeyQueryString from the SDK response into a framework object.
func flattenteoL7AccRules121601CacheKeyQueryString(ctx context.Context, item *teov20220901.CacheKeyQueryString, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CacheKeyQueryStringAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["values"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Values, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CacheKeyHeader maps CacheKeyHeader from the SDK response into a framework object.
func flattenteoL7AccRules121601CacheKeyHeader(ctx context.Context, item *teov20220901.CacheKeyHeader, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CacheKeyHeaderAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["values"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Values, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CacheKeyCookie maps CacheKeyCookie from the SDK response into a framework object.
func flattenteoL7AccRules121601CacheKeyCookie(ctx context.Context, item *teov20220901.CacheKeyCookie, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CacheKeyCookieAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["values"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Values, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601HostName maps HostName from the SDK response into a framework object.
func flattenteoL7AccRules121601HostName(ctx context.Context, item *teov20220901.HostName, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601HostNameAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["value"] = fwHelper.StringPointerValueOrNull(item.Value)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601URLPath maps URLPath from the SDK response into a framework object.
func flattenteoL7AccRules121601URLPath(ctx context.Context, item *teov20220901.URLPath, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601URLPathAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["regex"] = fwHelper.StringPointerValueOrNull(item.Regex)
	attrs["value"] = fwHelper.StringPointerValueOrNull(item.Value)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601AccessURLRedirectQueryString maps AccessURLRedirectQueryString from the SDK response into a framework object.
func flattenteoL7AccRules121601AccessURLRedirectQueryString(ctx context.Context, item *teov20220901.AccessURLRedirectQueryString, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601AccessURLRedirectQueryStringAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601AccessURLRedirectPort maps AccessURLRedirectPort from the SDK response into a framework object.
func flattenteoL7AccRules121601AccessURLRedirectPort(ctx context.Context, item *teov20220901.AccessURLRedirectPort, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601AccessURLRedirectPortAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["value"] = fwHelper.Int64ValueOrNull(item.Value)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601StatusCodeCacheParam maps StatusCodeCacheParam from the SDK response into a framework object.
func flattenteoL7AccRules121601StatusCodeCacheParam(ctx context.Context, item *teov20220901.StatusCodeCacheParam, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601StatusCodeCacheParamAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["status_code"] = fwHelper.Int64ValueOrNull(item.StatusCode)
	attrs["cache_time"] = fwHelper.Int64ValueOrNull(item.CacheTime)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601UpstreamRequestQueryString maps UpstreamRequestQueryString from the SDK response into a framework object.
func flattenteoL7AccRules121601UpstreamRequestQueryString(ctx context.Context, item *teov20220901.UpstreamRequestQueryString, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601UpstreamRequestQueryStringAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["values"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Values, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601UpstreamRequestCookie maps UpstreamRequestCookie from the SDK response into a framework object.
func flattenteoL7AccRules121601UpstreamRequestCookie(ctx context.Context, item *teov20220901.UpstreamRequestCookie, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601UpstreamRequestCookieAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["switch"] = fwHelper.StringPointerValueOrNull(item.Switch)
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["values"] = fwHelper.ListFromPointers(ctx, types.StringType, item.Values, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601OriginPrivateParameters maps OriginPrivateParameters from the SDK response into a framework object.
func flattenteoL7AccRules121601OriginPrivateParameters(ctx context.Context, item *teov20220901.OriginPrivateParameters, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601OriginPrivateParametersAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["access_key_id"] = fwHelper.StringPointerValueOrNull(item.AccessKeyId)
	attrs["secret_access_key"] = fwHelper.StringPointerValueOrNull(item.SecretAccessKey)
	attrs["signature_version"] = fwHelper.StringPointerValueOrNull(item.SignatureVersion)
	attrs["region"] = fwHelper.StringPointerValueOrNull(item.Region)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601SiteFailover maps SiteFailover from the SDK response into a framework object.
func flattenteoL7AccRules121601SiteFailover(ctx context.Context, item *teov20220901.SiteFailover, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601SiteFailoverAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["mode"] = fwHelper.StringPointerValueOrNull(item.Mode)
	attrs["origin"] = fwHelper.StringPointerValueOrNull(item.Origin)
	attrs["origin_protocol"] = fwHelper.StringPointerValueOrNull(item.OriginProtocol)
	attrs["http_origin_port"] = fwHelper.Int64ValueOrNull(item.HTTPOriginPort)
	attrs["https_origin_port"] = fwHelper.Int64ValueOrNull(item.HTTPSOriginPort)
	attrs["upstream_host_header"] = flattenteoL7AccRules121601HostHeaderParameters(ctx, item.UpstreamHostHeader, depth, diags)
	attrs["upstream_url_rewrite"] = flattenteoL7AccRules121601UpstreamURLRewriteParameters(ctx, item.UpstreamURLRewrite, depth, diags)
	attrs["upstream_request_parameters"] = flattenteoL7AccRules121601UpstreamRequestParameters(ctx, item.UpstreamRequestParameters, depth, diags)
	attrs["upstream_http2_parameters"] = flattenteoL7AccRules121601UpstreamHTTP2Parameters(ctx, item.UpstreamHTTP2Parameters, depth, diags)
	attrs["private_access"] = fwHelper.StringPointerValueOrNull(item.PrivateAccess)
	attrs["private_parameters"] = flattenteoL7AccRules121601OriginPrivateParameters(ctx, item.PrivateParameters, depth, diags)
	attrs["redirect_url"] = fwHelper.StringPointerValueOrNull(item.RedirectURL)
	attrs["response_page_id"] = fwHelper.StringPointerValueOrNull(item.ResponsePageId)
	attrs["status_code"] = fwHelper.Int64ValueOrNull(item.StatusCode)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601ErrorPage maps ErrorPage from the SDK response into a framework object.
func flattenteoL7AccRules121601ErrorPage(ctx context.Context, item *teov20220901.ErrorPage, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601ErrorPageAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["status_code"] = fwHelper.Int64ValueOrNull(item.StatusCode)
	attrs["redirect_url"] = fwHelper.StringPointerValueOrNull(item.RedirectURL)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601HeaderAction maps HeaderAction from the SDK response into a framework object.
func flattenteoL7AccRules121601HeaderAction(ctx context.Context, item *teov20220901.HeaderAction, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601HeaderActionAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["action"] = fwHelper.StringPointerValueOrNull(item.Action)
	attrs["name"] = fwHelper.StringPointerValueOrNull(item.Name)
	attrs["value"] = fwHelper.StringPointerValueOrNull(item.Value)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601OriginAuthenticationRequestProperties maps OriginAuthenticationRequestProperties from the SDK response into a framework object.
func flattenteoL7AccRules121601OriginAuthenticationRequestProperties(ctx context.Context, item *teov20220901.OriginAuthenticationRequestProperties, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601OriginAuthenticationRequestPropertiesAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["type"] = fwHelper.StringPointerValueOrNull(item.Type)
	attrs["name"] = fwHelper.StringPointerValueOrNull(item.Name)
	attrs["value"] = fwHelper.StringPointerValueOrNull(item.Value)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomAction maps CustomAction from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomAction(ctx context.Context, item *teov20220901.CustomAction, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomActionAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["action_id"] = fwHelper.StringPointerValueOrNull(item.ActionId)
	{
		elements := make([]attr.Value, 0, len(item.Parameters))
		for _, element := range item.Parameters {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601CustomActionParameter(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomActionParameterAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		attrs["parameters"] = list
	}
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenteoL7AccRules121601CustomActionParameter maps CustomActionParameter from the SDK response into a framework object.
func flattenteoL7AccRules121601CustomActionParameter(ctx context.Context, item *teov20220901.CustomActionParameter, depth int, diags *diag.Diagnostics) types.Object {
	attrTypes := teoL7AccRules121601CustomActionParameterAttrTypes(depth)
	if item == nil {
		return types.ObjectNull(attrTypes)
	}
	attrs := make(map[string]attr.Value, len(attrTypes))
	attrs["name"] = fwHelper.StringPointerValueOrNull(item.Name)
	attrs["value_type"] = fwHelper.StringPointerValueOrNull(item.ValueType)
	attrs["string_value"] = fwHelper.StringPointerValueOrNull(item.StringValue)
	attrs["integer_value"] = fwHelper.Int64ValueOrNull(item.IntegerValue)
	attrs["float_value"] = types.Float64PointerValue(item.FloatValue)
	attrs["boolean_value"] = fwHelper.BoolValueOrNull(item.BooleanValue)
	attrs["string_array_value"] = fwHelper.ListFromPointers(ctx, types.StringType, item.StringArrayValue, diags)
	attrs["integer_array_value"] = fwHelper.ListFromPointers(ctx, types.Int64Type, item.IntegerArrayValue, diags)
	attrs["float_array_value"] = fwHelper.ListFromPointers(ctx, types.Float64Type, item.FloatArrayValue, diags)
	value, valueDiags := types.ObjectValue(attrTypes, attrs)
	diags.Append(valueDiags...)
	return value
}

// flattenTeoL7AccRules121601RuleEngineItemModel maps one SDK RuleEngineItem into its model.
func flattenteoL7AccRules121601RuleEngineItemModel(ctx context.Context, item *teov20220901.RuleEngineItem, depth int, diags *diag.Diagnostics) TeoL7AccRules121601RuleEngineItemModel {
	model := TeoL7AccRules121601RuleEngineItemModel{}
	if item == nil {
		return model
	}
	model.Status = fwHelper.StringPointerValueOrNull(item.Status)
	model.RuleId = fwHelper.StringPointerValueOrNull(item.RuleId)
	model.RuleName = fwHelper.StringPointerValueOrNull(item.RuleName)
	model.Description = fwHelper.ListFromPointers(ctx, types.StringType, item.Description, diags)
	{
		elements := make([]attr.Value, 0, len(item.CustomVariables))
		for _, element := range item.CustomVariables {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601CustomVariable(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		model.CustomVariables = list
	}
	{
		elements := make([]attr.Value, 0, len(item.CustomVariableOperations))
		for _, element := range item.CustomVariableOperations {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601CustomVariableOperation(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601CustomVariableOperationAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		model.CustomVariableOperations = list
	}
	{
		elements := make([]attr.Value, 0, len(item.Branches))
		for _, element := range item.Branches {
			if element == nil {
				continue
			}
			elements = append(elements, flattenteoL7AccRules121601RuleBranch(ctx, element, depth, diags))
		}
		list, listDiags := types.ListValue(types.ObjectType{AttrTypes: teoL7AccRules121601RuleBranchAttrTypes(depth)}, elements)
		diags.Append(listDiags...)
		model.Branches = list
	}
	model.RulePriority = fwHelper.Int64ValueOrNull(item.RulePriority)
	return model
}
