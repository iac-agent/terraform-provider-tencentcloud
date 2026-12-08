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

var _ datasource.DataSourceWithConfigure = &AlbRules1208DataSource{}

// NewAlbRules1208DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbRules1208DataSource() datasource.DataSource {
	return &AlbRules1208DataSource{}
}

// AlbRules1208DataSource implements datasource.DataSource for
// tencentcloud_alb_rules_1208.
type AlbRules1208DataSource struct {
	fw.DataSourceWithConfigure
}

// AlbRules1208DataSourceModel maps the schema attributes.
type AlbRules1208DataSourceModel struct {
	Id             types.String `tfsdk:"id"`
	ListenerId     types.String `tfsdk:"listener_id"`
	LoadBalancerId types.String `tfsdk:"load_balancer_id"`
	Filters        types.List   `tfsdk:"filters"`
	RuleIds        types.List   `tfsdk:"rule_ids"`
	Rules          types.List   `tfsdk:"rules"`
}

// AlbRules1208FilterModel is the element type of filters.
type AlbRules1208FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// AlbRules1208FilterAttrTypes is the object type of the filters elements.
var AlbRules1208FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// AlbRules1208TagModel is the element type of rules[].tags.
type AlbRules1208TagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbRules1208TagAttrTypes is the object type of the tags elements.
var AlbRules1208TagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// AlbRules1208FixedResponseConfigModel is the shape of
// rules[].actions[].fixed_response_config.
type AlbRules1208FixedResponseConfigModel struct {
	HttpCode    types.Int64  `tfsdk:"http_code"`
	Content     types.String `tfsdk:"content"`
	ContentType types.String `tfsdk:"content_type"`
}

// AlbRules1208FixedResponseConfigAttrTypes is the object type of
// fixed_response_config.
var AlbRules1208FixedResponseConfigAttrTypes = map[string]attr.Type{
	"http_code":    types.Int64Type,
	"content":      types.StringType,
	"content_type": types.StringType,
}

// AlbRules1208InsertHeaderConfigModel is the shape of
// rules[].actions[].insert_header_config.
type AlbRules1208InsertHeaderConfigModel struct {
	Key       types.String `tfsdk:"key"`
	Value     types.String `tfsdk:"value"`
	ValueType types.String `tfsdk:"value_type"`
}

// AlbRules1208InsertHeaderConfigAttrTypes is the object type of
// insert_header_config.
var AlbRules1208InsertHeaderConfigAttrTypes = map[string]attr.Type{
	"key":        types.StringType,
	"value":      types.StringType,
	"value_type": types.StringType,
}

// AlbRules1208RedirectConfigModel is the shape of
// rules[].actions[].redirect_config.
type AlbRules1208RedirectConfigModel struct {
	HttpCode types.Int64  `tfsdk:"http_code"`
	Host     types.String `tfsdk:"host"`
	Path     types.String `tfsdk:"path"`
	Port     types.String `tfsdk:"port"`
	Protocol types.String `tfsdk:"protocol"`
	Query    types.String `tfsdk:"query"`
}

// AlbRules1208RedirectConfigAttrTypes is the object type of redirect_config.
var AlbRules1208RedirectConfigAttrTypes = map[string]attr.Type{
	"http_code": types.Int64Type,
	"host":      types.StringType,
	"path":      types.StringType,
	"port":      types.StringType,
	"protocol":  types.StringType,
	"query":     types.StringType,
}

// AlbRules1208RemoveHeaderConfigModel is the shape of
// rules[].actions[].remove_header_config.
type AlbRules1208RemoveHeaderConfigModel struct {
	Key types.String `tfsdk:"key"`
}

// AlbRules1208RemoveHeaderConfigAttrTypes is the object type of
// remove_header_config.
var AlbRules1208RemoveHeaderConfigAttrTypes = map[string]attr.Type{
	"key": types.StringType,
}

// AlbRules1208RewriteConfigModel is the shape of
// rules[].actions[].rewrite_config.
type AlbRules1208RewriteConfigModel struct {
	Host  types.String `tfsdk:"host"`
	Path  types.String `tfsdk:"path"`
	Query types.String `tfsdk:"query"`
}

// AlbRules1208RewriteConfigAttrTypes is the object type of rewrite_config.
var AlbRules1208RewriteConfigAttrTypes = map[string]attr.Type{
	"host":  types.StringType,
	"path":  types.StringType,
	"query": types.StringType,
}

// AlbRules1208TargetGroupModel is the element type of
// rules[].actions[].target_group_config.target_groups.
type AlbRules1208TargetGroupModel struct {
	TargetGroupId types.String `tfsdk:"target_group_id"`
	Weight        types.Int64  `tfsdk:"weight"`
}

// AlbRules1208TargetGroupAttrTypes is the object type of the target_groups
// elements.
var AlbRules1208TargetGroupAttrTypes = map[string]attr.Type{
	"target_group_id": types.StringType,
	"weight":          types.Int64Type,
}

// AlbRules1208TargetGroupStickySessionModel is the shape of
// rules[].actions[].target_group_config.target_group_sticky_session.
type AlbRules1208TargetGroupStickySessionModel struct {
	Enabled types.Bool  `tfsdk:"enabled"`
	Timeout types.Int64 `tfsdk:"timeout"`
}

// AlbRules1208TargetGroupStickySessionAttrTypes is the object type of
// target_group_sticky_session.
var AlbRules1208TargetGroupStickySessionAttrTypes = map[string]attr.Type{
	"enabled": types.BoolType,
	"timeout": types.Int64Type,
}

// AlbRules1208TargetGroupConfigModel is the shape of
// rules[].actions[].target_group_config.
type AlbRules1208TargetGroupConfigModel struct {
	TargetGroups             types.List   `tfsdk:"target_groups"`
	TargetGroupStickySession types.Object `tfsdk:"target_group_sticky_session"`
}

// AlbRules1208TargetGroupConfigAttrTypes is the object type of
// target_group_config.
var AlbRules1208TargetGroupConfigAttrTypes = map[string]attr.Type{
	"target_groups":               types.ListType{ElemType: types.ObjectType{AttrTypes: AlbRules1208TargetGroupAttrTypes}},
	"target_group_sticky_session": types.ObjectType{AttrTypes: AlbRules1208TargetGroupStickySessionAttrTypes},
}

// AlbRules1208ActionModel is the element type of rules[].actions.
type AlbRules1208ActionModel struct {
	Order               types.Int64  `tfsdk:"order"`
	Type                types.String `tfsdk:"type"`
	FixedResponseConfig types.Object `tfsdk:"fixed_response_config"`
	InsertHeaderConfig  types.Object `tfsdk:"insert_header_config"`
	RedirectConfig      types.Object `tfsdk:"redirect_config"`
	RemoveHeaderConfig  types.Object `tfsdk:"remove_header_config"`
	RewriteConfig       types.Object `tfsdk:"rewrite_config"`
	TargetGroupConfig   types.Object `tfsdk:"target_group_config"`
}

// AlbRules1208ActionAttrTypes is the object type of the actions elements.
var AlbRules1208ActionAttrTypes = map[string]attr.Type{
	"order":                 types.Int64Type,
	"type":                  types.StringType,
	"fixed_response_config": types.ObjectType{AttrTypes: AlbRules1208FixedResponseConfigAttrTypes},
	"insert_header_config":  types.ObjectType{AttrTypes: AlbRules1208InsertHeaderConfigAttrTypes},
	"redirect_config":       types.ObjectType{AttrTypes: AlbRules1208RedirectConfigAttrTypes},
	"remove_header_config":  types.ObjectType{AttrTypes: AlbRules1208RemoveHeaderConfigAttrTypes},
	"rewrite_config":        types.ObjectType{AttrTypes: AlbRules1208RewriteConfigAttrTypes},
	"target_group_config":   types.ObjectType{AttrTypes: AlbRules1208TargetGroupConfigAttrTypes},
}

// AlbRules1208CookieConfigModel is the element type of
// rules[].conditions[].cookie_config.
type AlbRules1208CookieConfigModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// AlbRules1208CookieConfigAttrTypes is the object type of the cookie_config
// elements.
var AlbRules1208CookieConfigAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

// AlbRules1208HeaderConfigModel is the shape of
// rules[].conditions[].header_config.
type AlbRules1208HeaderConfigModel struct {
	Key    types.String `tfsdk:"key"`
	Values types.List   `tfsdk:"values"`
}

// AlbRules1208HeaderConfigAttrTypes is the object type of header_config.
var AlbRules1208HeaderConfigAttrTypes = map[string]attr.Type{
	"key":    types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// AlbRules1208QueryStringConfigModel is the element type of
// rules[].conditions[].query_string_config.
type AlbRules1208QueryStringConfigModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// AlbRules1208QueryStringConfigAttrTypes is the object type of the
// query_string_config elements.
var AlbRules1208QueryStringConfigAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

// AlbRules1208ConditionModel is the element type of rules[].conditions.
type AlbRules1208ConditionModel struct {
	Type              types.String `tfsdk:"type"`
	CookieConfig      types.List   `tfsdk:"cookie_config"`
	HeaderConfig      types.Object `tfsdk:"header_config"`
	HostConfig        types.List   `tfsdk:"host_config"`
	MethodConfig      types.List   `tfsdk:"method_config"`
	PathConfig        types.List   `tfsdk:"path_config"`
	QueryStringConfig types.List   `tfsdk:"query_string_config"`
	SourceIpConfig    types.List   `tfsdk:"source_ip_config"`
}

// AlbRules1208ConditionAttrTypes is the object type of the conditions
// elements.
var AlbRules1208ConditionAttrTypes = map[string]attr.Type{
	"type":                types.StringType,
	"cookie_config":       types.ListType{ElemType: types.ObjectType{AttrTypes: AlbRules1208CookieConfigAttrTypes}},
	"header_config":       types.ObjectType{AttrTypes: AlbRules1208HeaderConfigAttrTypes},
	"host_config":         types.ListType{ElemType: types.StringType},
	"method_config":       types.ListType{ElemType: types.StringType},
	"path_config":         types.ListType{ElemType: types.StringType},
	"query_string_config": types.ListType{ElemType: types.ObjectType{AttrTypes: AlbRules1208QueryStringConfigAttrTypes}},
	"source_ip_config":    types.ListType{ElemType: types.StringType},
}

// AlbRules1208RuleModel is the element type of rules.
type AlbRules1208RuleModel struct {
	Actions    types.List   `tfsdk:"actions"`
	Conditions types.List   `tfsdk:"conditions"`
	CreateTime types.String `tfsdk:"create_time"`
	Direction  types.String `tfsdk:"direction"`
	ModifyTime types.String `tfsdk:"modify_time"`
	Priority   types.Int64  `tfsdk:"priority"`
	RuleId     types.String `tfsdk:"rule_id"`
	RuleName   types.String `tfsdk:"rule_name"`
	Status     types.String `tfsdk:"status"`
	Tags       types.List   `tfsdk:"tags"`
}

// AlbRules1208RuleAttrTypes is the object type of the rules elements.
var AlbRules1208RuleAttrTypes = map[string]attr.Type{
	"actions":     types.ListType{ElemType: types.ObjectType{AttrTypes: AlbRules1208ActionAttrTypes}},
	"conditions":  types.ListType{ElemType: types.ObjectType{AttrTypes: AlbRules1208ConditionAttrTypes}},
	"create_time": types.StringType,
	"direction":   types.StringType,
	"modify_time": types.StringType,
	"priority":    types.Int64Type,
	"rule_id":     types.StringType,
	"rule_name":   types.StringType,
	"status":      types.StringType,
	"tags":        types.ListType{ElemType: types.ObjectType{AttrTypes: AlbRules1208TagAttrTypes}},
}

func (d *AlbRules1208DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_rules_1208"
}

func (d *AlbRules1208DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of ALB forwarding rules.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"listener_id": schema.StringAttribute{
				Required:    true,
				Description: "Listener ID, in the format of lst- followed by 8 alphanumeric characters.",
			},
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "Load balancer instance ID, in the format of alb- followed by 8 alphanumeric characters.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Supported filter conditions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Values of the filter.",
						},
					},
				},
			},
			"rule_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of forwarding rule IDs, in the format of rule- followed by 8 alphanumeric characters.",
			},
			// ---- Query outputs ----
			"rules": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of forwarding rules.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"actions": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of forwarding rule actions.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"order": schema.Int64Attribute{
										Computed:    true,
										Description: "Execution order of the forwarding action; it must be unique and actions are executed in ascending order. Value range: 1 to 50000.",
									},
									"type": schema.StringAttribute{
										Computed:    true,
										Description: "Type of the forwarding action. A forwarding action must contain one of TargetGroup, Redirect or FixedResponse, and it must be placed last in the execution order. Valid values: TargetGroup (forward to target group), Redirect (redirect), FixedResponse (return fixed content), Rewrite (rewrite), InsertHeader (insert HTTP header), RemoveHeader (remove HTTP header), Cors (CORS).",
									},
									"fixed_response_config": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Configuration of the fixed response content.",
										Attributes: map[string]schema.Attribute{
											"http_code": schema.Int64Attribute{
												Computed:    true,
												Description: "HTTP response code returned; 2xx, 4xx and 5xx are supported.",
											},
											"content": schema.StringAttribute{
												Computed:    true,
												Description: "Fixed content returned. Only ASCII characters are supported, up to 1KB.",
											},
											"content_type": schema.StringAttribute{
												Computed:    true,
												Description: "Format of the returned fixed content. Valid values: text/plain, text/css, text/html, application/javascript or application/json.",
											},
										},
									},
									"insert_header_config": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Configuration of the inserted HTTP header.",
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed:    true,
												Description: "Key of the inserted HTTP header, 1 to 40 characters. The supported character set is: a-z A-Z 0-9 - _ . Chinese is not supported, and Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host and x-forwarded-port are not supported.",
											},
											"value": schema.StringAttribute{
												Computed:    true,
												Description: "Type of the HTTP header value. When ValueType is SystemDefined, valid values are ClientPort (client port), ClientIp (client IP address), Protocol (protocol of the client request) and CLBPort (listening port of the load balancer instance). When ValueType is UserDefined, 1 to 128 printable characters are allowed; double quotes are not supported, spaces are not allowed at the beginning or the end, and the value cannot end with a backslash. When ValueType is ReferenceHeader, it references a header of the request; 1 to 128 printable characters are allowed, double quotes are not supported, spaces are not allowed at the beginning or the end, and the value cannot end with a backslash.",
											},
											"value_type": schema.StringAttribute{
												Computed:    true,
												Description: "Type of the HTTP header value. Valid values: SystemDefined (system-defined header), UserDefined (user-defined header), ReferenceHeader (reference a header of the request).",
											},
										},
									},
									"redirect_config": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Configuration of the redirect. Except for HttpCode, the other configurations cannot all use the default values.",
										Attributes: map[string]schema.Attribute{
											"http_code": schema.Int64Attribute{
												Computed:    true,
												Description: "HTTP code of the redirect; 301, 302, 303, 307 and 308 are supported.",
											},
											"host": schema.StringAttribute{
												Computed:    true,
												Description: "Host address of the redirect, default value ${host}. Length: 3 to 128 characters. The supported character set is: a-z 0-9 _ . -.",
											},
											"path": schema.StringAttribute{
												Computed:    true,
												Description: "Path of the redirect, default value ${path}. Length: 1 to 128 characters. The supported character set is: a-z A-Z 0-9 ? = _ . - / :.",
											},
											"port": schema.StringAttribute{
												Computed:    true,
												Description: "Port of the redirect, default value ${port}. Value range: 1 to 65535.",
											},
											"protocol": schema.StringAttribute{
												Computed:    true,
												Description: "Protocol of the redirect. Valid values: HTTP, HTTPS. Default value ${protocol}.",
											},
											"query": schema.StringAttribute{
												Computed:    true,
												Description: "Query string of the redirect, default value ${query}. Length: 1 to 128 characters. Printable characters are supported, and #[]{}|<>& and spaces are not supported.",
											},
										},
									},
									"remove_header_config": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Configuration of the removed HTTP header.",
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed:    true,
												Description: "Key of the HTTP header to be removed, 1 to 40 characters. The supported character set is: a-z A-Z 0-9 - _ . Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host, x-forwarded-port and server are not supported.",
											},
										},
									},
									"rewrite_config": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Configuration of the rewrite.",
										Attributes: map[string]schema.Attribute{
											"host": schema.StringAttribute{
												Computed:    true,
												Description: "Host address of the rewrite, default value ${host}. Length: 3 to 128 characters. The supported character set is: a-z 0-9 _ . -.",
											},
											"path": schema.StringAttribute{
												Computed:    true,
												Description: "Path of the rewrite, default value ${path}. Length: 1 to 128 characters. The supported character set is: a-z A-Z 0-9 ? = _ . - / :.",
											},
											"query": schema.StringAttribute{
												Computed:    true,
												Description: "Query string of the rewrite, default value ${query}. Length: 1 to 128 characters. Printable characters are supported, and #[]{}|<>& and spaces are not supported.",
											},
										},
									},
									"target_group_config": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Configuration of the forwarding target group.",
										Attributes: map[string]schema.Attribute{
											"target_groups": schema.ListNestedAttribute{
												Computed:    true,
												Description: "List of target groups.",
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"target_group_id": schema.StringAttribute{
															Computed:    true,
															Description: "Target group ID, in the format of lbtg- followed by 8 alphanumeric characters.",
														},
														"weight": schema.Int64Attribute{
															Computed:    true,
															Description: "Weight. Value range: [0, 100]. Default value: 10.",
														},
													},
												},
											},
											"target_group_sticky_session": schema.SingleNestedAttribute{
												Computed:    true,
												Description: "Session persistence between target groups.",
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed:    true,
														Description: "Whether to enable session persistence. Disabled by default.",
													},
													"timeout": schema.Int64Attribute{
														Computed:    true,
														Description: "Timeout in seconds. Value range: 1 to 86400. Default value: 1000.",
													},
												},
											},
										},
									},
								},
							},
						},
						"conditions": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of forwarding rule conditions.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"type": schema.StringAttribute{
										Computed:    true,
										Description: "Type of the forwarding condition. Valid values: Host (host), Path (path), Header (HTTP header field), QueryString (HTTP query string), Method (request method), Cookie (Cookie), SourceIp (source IP).",
									},
									"cookie_config": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Cookie configuration.",
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"key": schema.StringAttribute{
													Computed:    true,
													Description: "Key of the Cookie, 1 to 64 characters. Letters, digits and underscores are supported.",
												},
												"value": schema.StringAttribute{
													Computed:    true,
													Description: "Value of the Cookie, 1 to 128 characters. Printable characters are supported.",
												},
											},
										},
									},
									"header_config": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "HTTP header configuration.",
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed:    true,
												Description: "Key of the HTTP header, 1 to 40 characters. The supported character set is: a-z A-Z 0-9 - _ . Chinese is not supported, and Host and Cookie are not supported.",
											},
											"values": schema.ListAttribute{
												Computed:    true,
												ElementType: types.StringType,
												Description: "Value of the HTTP header, 1 to 128 characters. Printable characters are supported. Double quotes are not supported, spaces are not allowed at the beginning or the end, and the value cannot end with a backslash.",
											},
										},
									},
									"host_config": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Host name. The host configuration can appear only once in a rule. Length: 3 to 128 characters. Exact match, regular expression match and wildcard match are supported. It cannot start or end with a half-width period (.) or underscore (_). For exact match, the supported character set is: a-z 0-9 . - _ . For regular expression match, a leading tilde (~) indicates a regular expression match, and the supported character set is: a-z 0-9 . - ? = ~ _ - + \\ ^ * ! $ & | ( ) [ ] . For wildcard match, the asterisk (*) matches multiple characters and the half-width question mark (?) matches a single character, and the supported character set is: a-z 0-9 . - _ * ?.",
									},
									"method_config": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Request method. Valid values: HEAD, GET, POST, OPTIONS, PUT, PATCH, DELETE.",
									},
									"path_config": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Forwarding path. Length: 1 to 128 characters. Exact match, regular expression match and wildcard match are supported. For exact match, the supported character set is: a-z A-Z 0-9 . - _ / = :. For regular expression match, the path must start with ~; ~ indicates a case-sensitive match and ~* indicates a case-insensitive match, and the supported character set is: a-z A-Z 0-9 . - _ / = ? ~ ^ * $ : ( ) [ ] + |. For wildcard match, * matches multiple characters and ? matches a single character, and the supported character set is: a-z A-Z 0-9 . - _ / = :.",
									},
									"query_string_config": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Query string configuration.",
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"key": schema.StringAttribute{
													Computed:    true,
													Description: "Key of the query string, 1 to 16 characters. Printable characters are supported, and spaces and #[]{}\\|<>& are not supported. * matches multiple characters and ? matches a single character.",
												},
												"value": schema.StringAttribute{
													Computed:    true,
													Description: "Value of the query string, 1 to 128 characters. Printable characters are supported, and spaces and #[]{}\\|<>& are not supported. * matches multiple characters and ? matches a single character.",
												},
											},
										},
									},
									"source_ip_config": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Source IP match configuration, in CIDR format. IP address x.x.x.x/32, IP range x.x.x.x/24.",
									},
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"direction": schema.StringAttribute{
							Computed:    true,
							Description: "Direction of the forwarding rule. Request: the request direction from the client to the load balancer; Response: the response direction from the backend server to the load balancer.",
						},
						"modify_time": schema.StringAttribute{
							Computed:    true,
							Description: "Last modification time.",
						},
						"priority": schema.Int64Attribute{
							Computed:    true,
							Description: "Priority. A smaller value indicates a higher priority. Value range: 1 to 10000.",
						},
						"rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Forwarding rule ID, in the format of rule- followed by 8 alphanumeric characters.",
						},
						"rule_name": schema.StringAttribute{
							Computed:    true,
							Description: "Forwarding rule name.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Forwarding rule status. Provisioning: being created; Active: running; Configuring: being configured.",
						},
						"tags": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of tags.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag_key": schema.StringAttribute{
										Computed:    true,
										Description: "Tag key.",
									},
									"tag_value": schema.StringAttribute{
										Computed:    true,
										Description: "Tag value.",
									},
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
func (d *AlbRules1208DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbRules1208DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeRulesRequest := albv20251030.NewDescribeRulesRequest()
	describeRulesRequest.ListenerId = fwHelper.StringPointerFromValue(config.ListenerId)
	describeRulesRequest.LoadBalancerId = fwHelper.StringPointerFromValue(config.LoadBalancerId)
	describeRulesRequest.RuleIds = fwHelper.PointersFromList[string](ctx, config.RuleIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []AlbRules1208FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		sdkFilters := make([]*albv20251030.Filter, 0, len(filters))
		for i := range filters {
			sdkFilter := &albv20251030.Filter{
				Name: fwHelper.StringPointerFromValue(filters[i].Name),
			}

			sdkFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			sdkFilters = append(sdkFilters, sdkFilter)
		}

		describeRulesRequest.Filters = sdkFilters
	}

	service := NewAlbService(d.Client())

	// The service method pages internally (MaxResults/NextToken) and returns
	// the full rule list; the total count stays an internal paging detail.
	rules, err := service.DescribeAlbRules(ctx, describeRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB forwarding rules",
			fmt.Sprintf("DescribeRules failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbRules1208RuleModel, 0, len(rules))
	for _, item := range rules {
		if item == nil {
			continue
		}

		rule, diags := flattenAlbRules1208Rule(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, rule)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbRules1208RuleAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Rules = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenAlbRules1208Rule maps one SDK forwarding rule into its model.
func flattenAlbRules1208Rule(ctx context.Context, rule *albv20251030.RuleOutput) (model AlbRules1208RuleModel, diags diag.Diagnostics) {
	actions := make([]AlbRules1208ActionModel, 0, len(rule.Actions))
	for _, action := range rule.Actions {
		if action == nil {
			continue
		}

		item, actionDiags := flattenAlbRules1208Action(ctx, action)
		diags.Append(actionDiags...)
		if diags.HasError() {
			return
		}

		actions = append(actions, item)
	}

	actionList, actionListDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbRules1208ActionAttrTypes}, actions)
	diags.Append(actionListDiags...)
	if diags.HasError() {
		return
	}

	conditions := make([]AlbRules1208ConditionModel, 0, len(rule.Conditions))
	for _, condition := range rule.Conditions {
		if condition == nil {
			continue
		}

		item, conditionDiags := flattenAlbRules1208Condition(ctx, condition)
		diags.Append(conditionDiags...)
		if diags.HasError() {
			return
		}

		conditions = append(conditions, item)
	}

	conditionList, conditionListDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbRules1208ConditionAttrTypes}, conditions)
	diags.Append(conditionListDiags...)
	if diags.HasError() {
		return
	}

	tags := make([]AlbRules1208TagModel, 0, len(rule.Tags))
	for _, tag := range rule.Tags {
		if tag == nil {
			continue
		}

		tags = append(tags, AlbRules1208TagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
	}

	tagList, tagListDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbRules1208TagAttrTypes}, tags)
	diags.Append(tagListDiags...)
	if diags.HasError() {
		return
	}

	model = AlbRules1208RuleModel{
		Actions:    actionList,
		Conditions: conditionList,
		CreateTime: fwHelper.StringPointerValueOrNull(rule.CreateTime),
		Direction:  fwHelper.StringPointerValueOrNull(rule.Direction),
		ModifyTime: fwHelper.StringPointerValueOrNull(rule.ModifyTime),
		Priority:   fwHelper.Int64ValueOrNull(rule.Priority),
		RuleId:     fwHelper.StringPointerValueOrNull(rule.RuleId),
		RuleName:   fwHelper.StringPointerValueOrNull(rule.RuleName),
		Status:     fwHelper.StringPointerValueOrNull(rule.Status),
		Tags:       tagList,
	}

	return
}

// flattenAlbRules1208Action maps one SDK forwarding action into its model.
func flattenAlbRules1208Action(ctx context.Context, action *albv20251030.RuleAction) (model AlbRules1208ActionModel, diags diag.Diagnostics) {
	model.Order = fwHelper.Int64ValueOrNull(action.Order)
	model.Type = fwHelper.StringPointerValueOrNull(action.Type)

	model.FixedResponseConfig, diags = flattenAlbRules1208FixedResponseConfig(ctx, action.FixedResponseConfig, diags)
	if diags.HasError() {
		return
	}

	model.InsertHeaderConfig, diags = flattenAlbRules1208InsertHeaderConfig(ctx, action.InsertHeaderConfig, diags)
	if diags.HasError() {
		return
	}

	model.RedirectConfig, diags = flattenAlbRules1208RedirectConfig(ctx, action.RedirectConfig, diags)
	if diags.HasError() {
		return
	}

	model.RemoveHeaderConfig, diags = flattenAlbRules1208RemoveHeaderConfig(ctx, action.RemoveHeaderConfig, diags)
	if diags.HasError() {
		return
	}

	model.RewriteConfig, diags = flattenAlbRules1208RewriteConfig(ctx, action.RewriteConfig, diags)
	if diags.HasError() {
		return
	}

	model.TargetGroupConfig, diags = flattenAlbRules1208TargetGroupConfig(ctx, action.TargetGroupConfig, diags)

	return
}

// flattenAlbRules1208FixedResponseConfig maps the optional fixed response
// block; a nil cloud value maps to a null object.
func flattenAlbRules1208FixedResponseConfig(ctx context.Context, config *albv20251030.FixedResponseInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbRules1208FixedResponseConfigAttrTypes), diags
	}

	model := AlbRules1208FixedResponseConfigModel{
		HttpCode:    fwHelper.Int64ValueOrNull(config.HttpCode),
		Content:     fwHelper.StringPointerValueOrNull(config.Content),
		ContentType: fwHelper.StringPointerValueOrNull(config.ContentType),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208FixedResponseConfigAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenAlbRules1208InsertHeaderConfig maps the optional insert header
// block; a nil cloud value maps to a null object.
func flattenAlbRules1208InsertHeaderConfig(ctx context.Context, config *albv20251030.InsertHTTPHeaderInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbRules1208InsertHeaderConfigAttrTypes), diags
	}

	model := AlbRules1208InsertHeaderConfigModel{
		Key:       fwHelper.StringPointerValueOrNull(config.Key),
		Value:     fwHelper.StringPointerValueOrNull(config.Value),
		ValueType: fwHelper.StringPointerValueOrNull(config.ValueType),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208InsertHeaderConfigAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenAlbRules1208RedirectConfig maps the optional redirect block; a nil
// cloud value maps to a null object.
func flattenAlbRules1208RedirectConfig(ctx context.Context, config *albv20251030.HTTPRedirectInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbRules1208RedirectConfigAttrTypes), diags
	}

	model := AlbRules1208RedirectConfigModel{
		HttpCode: fwHelper.Int64ValueOrNull(config.HttpCode),
		Host:     fwHelper.StringPointerValueOrNull(config.Host),
		Path:     fwHelper.StringPointerValueOrNull(config.Path),
		Port:     fwHelper.StringPointerValueOrNull(config.Port),
		Protocol: fwHelper.StringPointerValueOrNull(config.Protocol),
		Query:    fwHelper.StringPointerValueOrNull(config.Query),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208RedirectConfigAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenAlbRules1208RemoveHeaderConfig maps the optional remove header
// block; a nil cloud value maps to a null object.
func flattenAlbRules1208RemoveHeaderConfig(ctx context.Context, config *albv20251030.RemoveHTTPHeaderInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbRules1208RemoveHeaderConfigAttrTypes), diags
	}

	model := AlbRules1208RemoveHeaderConfigModel{
		Key: fwHelper.StringPointerValueOrNull(config.Key),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208RemoveHeaderConfigAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenAlbRules1208RewriteConfig maps the optional rewrite block; a nil
// cloud value maps to a null object.
func flattenAlbRules1208RewriteConfig(ctx context.Context, config *albv20251030.HTTPRewriteInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbRules1208RewriteConfigAttrTypes), diags
	}

	model := AlbRules1208RewriteConfigModel{
		Host:  fwHelper.StringPointerValueOrNull(config.Host),
		Path:  fwHelper.StringPointerValueOrNull(config.Path),
		Query: fwHelper.StringPointerValueOrNull(config.Query),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208RewriteConfigAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenAlbRules1208TargetGroupConfig maps the optional target group block;
// a nil cloud value maps to a null object.
func flattenAlbRules1208TargetGroupConfig(ctx context.Context, config *albv20251030.TargetGroupConfig, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbRules1208TargetGroupConfigAttrTypes), diags
	}

	targetGroups := make([]AlbRules1208TargetGroupModel, 0, len(config.TargetGroups))
	for _, targetGroup := range config.TargetGroups {
		if targetGroup == nil {
			continue
		}

		targetGroups = append(targetGroups, AlbRules1208TargetGroupModel{
			TargetGroupId: fwHelper.StringPointerValueOrNull(targetGroup.TargetGroupId),
			Weight:        fwHelper.Int64ValueOrNull(targetGroup.Weight),
		})
	}

	targetGroupList, targetGroupDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbRules1208TargetGroupAttrTypes}, targetGroups)
	diags.Append(targetGroupDiags...)
	if diags.HasError() {
		return types.ObjectNull(AlbRules1208TargetGroupConfigAttrTypes), diags
	}

	stickySession := types.ObjectNull(AlbRules1208TargetGroupStickySessionAttrTypes)
	if config.TargetGroupStickySession != nil {
		stickySessionModel := AlbRules1208TargetGroupStickySessionModel{
			Enabled: fwHelper.BoolValueOrNull(config.TargetGroupStickySession.Enabled),
			Timeout: fwHelper.Int64ValueOrNull(config.TargetGroupStickySession.Timeout),
		}

		value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208TargetGroupStickySessionAttrTypes, stickySessionModel)
		diags.Append(valueDiags...)
		if diags.HasError() {
			return types.ObjectNull(AlbRules1208TargetGroupConfigAttrTypes), diags
		}

		stickySession = value
	}

	model := AlbRules1208TargetGroupConfigModel{
		TargetGroups:             targetGroupList,
		TargetGroupStickySession: stickySession,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208TargetGroupConfigAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenAlbRules1208Condition maps one SDK forwarding condition into its
// model.
func flattenAlbRules1208Condition(ctx context.Context, condition *albv20251030.RuleCondition) (model AlbRules1208ConditionModel, diags diag.Diagnostics) {
	cookieConfigs := make([]AlbRules1208CookieConfigModel, 0, len(condition.CookieConfig))
	for _, cookieConfig := range condition.CookieConfig {
		if cookieConfig == nil {
			continue
		}

		cookieConfigs = append(cookieConfigs, AlbRules1208CookieConfigModel{
			Key:   fwHelper.StringPointerValueOrNull(cookieConfig.Key),
			Value: fwHelper.StringPointerValueOrNull(cookieConfig.Value),
		})
	}

	cookieConfigList, cookieConfigDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbRules1208CookieConfigAttrTypes}, cookieConfigs)
	diags.Append(cookieConfigDiags...)
	if diags.HasError() {
		return
	}

	headerConfig := types.ObjectNull(AlbRules1208HeaderConfigAttrTypes)
	if condition.HeaderConfig != nil {
		headerConfigModel := AlbRules1208HeaderConfigModel{
			Key: fwHelper.StringPointerValueOrNull(condition.HeaderConfig.Key),
		}

		headerConfigModel.Values = fwHelper.ListFromPointers(ctx, types.StringType, condition.HeaderConfig.Values, &diags)
		if diags.HasError() {
			return
		}

		value, valueDiags := types.ObjectValueFrom(ctx, AlbRules1208HeaderConfigAttrTypes, headerConfigModel)
		diags.Append(valueDiags...)
		if diags.HasError() {
			return
		}

		headerConfig = value
	}

	queryStringConfigs := make([]AlbRules1208QueryStringConfigModel, 0, len(condition.QueryStringConfig))
	for _, queryStringConfig := range condition.QueryStringConfig {
		if queryStringConfig == nil {
			continue
		}

		queryStringConfigs = append(queryStringConfigs, AlbRules1208QueryStringConfigModel{
			Key:   fwHelper.StringPointerValueOrNull(queryStringConfig.Key),
			Value: fwHelper.StringPointerValueOrNull(queryStringConfig.Value),
		})
	}

	queryStringConfigList, queryStringConfigDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbRules1208QueryStringConfigAttrTypes}, queryStringConfigs)
	diags.Append(queryStringConfigDiags...)
	if diags.HasError() {
		return
	}

	model = AlbRules1208ConditionModel{
		Type:              fwHelper.StringPointerValueOrNull(condition.Type),
		CookieConfig:      cookieConfigList,
		HeaderConfig:      headerConfig,
		HostConfig:        fwHelper.ListFromPointers(ctx, types.StringType, condition.HostConfig, &diags),
		MethodConfig:      fwHelper.ListFromPointers(ctx, types.StringType, condition.MethodConfig, &diags),
		PathConfig:        fwHelper.ListFromPointers(ctx, types.StringType, condition.PathConfig, &diags),
		QueryStringConfig: queryStringConfigList,
		SourceIpConfig:    fwHelper.ListFromPointers(ctx, types.StringType, condition.SourceIpConfig, &diags),
	}

	return
}
