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

var _ datasource.DataSourceWithConfigure = &TeoRealtimeLogDeliveryTasks1208DataSource{}

// NewTeoRealtimeLogDeliveryTasks1208DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoRealtimeLogDeliveryTasks1208DataSource() datasource.DataSource {
	return &TeoRealtimeLogDeliveryTasks1208DataSource{}
}

// TeoRealtimeLogDeliveryTasks1208DataSource implements datasource.DataSource
// for tencentcloud_teo_realtime_log_delivery_tasks_1208.
type TeoRealtimeLogDeliveryTasks1208DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoRealtimeLogDeliveryTasks1208DataSourceModel maps the schema attributes.
type TeoRealtimeLogDeliveryTasks1208DataSourceModel struct {
	Id                       types.String `tfsdk:"id"`
	ZoneId                   types.String `tfsdk:"zone_id"`
	Filters                  types.List   `tfsdk:"filters"`
	RealtimeLogDeliveryTasks types.List   `tfsdk:"realtime_log_delivery_tasks"`
}

// TeoRealtimeLogDeliveryTasks1208FilterModel is the element type of filters.
type TeoRealtimeLogDeliveryTasks1208FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoRealtimeLogDeliveryTasks1208FilterAttrTypes is the object type of the
// filters elements.
var TeoRealtimeLogDeliveryTasks1208FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoRealtimeLogDeliveryTasks1208CustomFieldModel is the element type of
// realtime_log_delivery_tasks[].custom_fields.
type TeoRealtimeLogDeliveryTasks1208CustomFieldModel struct {
	Name    types.String `tfsdk:"name"`
	Value   types.String `tfsdk:"value"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

// TeoRealtimeLogDeliveryTasks1208CustomFieldAttrTypes is the object type of
// the custom_fields elements.
var TeoRealtimeLogDeliveryTasks1208CustomFieldAttrTypes = map[string]attr.Type{
	"name":    types.StringType,
	"value":   types.StringType,
	"enabled": types.BoolType,
}

// TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldModel is the element
// type of realtime_log_delivery_tasks[].custom_expression_fields.
type TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldModel struct {
	Name       types.String `tfsdk:"name"`
	Expression types.String `tfsdk:"expression"`
	Enabled    types.Bool   `tfsdk:"enabled"`
}

// TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldAttrTypes is the object
// type of the custom_expression_fields elements.
var TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldAttrTypes = map[string]attr.Type{
	"name":       types.StringType,
	"expression": types.StringType,
	"enabled":    types.BoolType,
}

// TeoRealtimeLogDeliveryTasks1208ConditionModel is the element type of
// realtime_log_delivery_tasks[].delivery_conditions[].conditions.
type TeoRealtimeLogDeliveryTasks1208ConditionModel struct {
	Key      types.String `tfsdk:"key"`
	Operator types.String `tfsdk:"operator"`
	Value    types.List   `tfsdk:"value"`
}

// TeoRealtimeLogDeliveryTasks1208ConditionAttrTypes is the object type of the
// conditions elements.
var TeoRealtimeLogDeliveryTasks1208ConditionAttrTypes = map[string]attr.Type{
	"key":      types.StringType,
	"operator": types.StringType,
	"value":    types.ListType{ElemType: types.StringType},
}

// TeoRealtimeLogDeliveryTasks1208DeliveryConditionModel is the element type of
// realtime_log_delivery_tasks[].delivery_conditions.
type TeoRealtimeLogDeliveryTasks1208DeliveryConditionModel struct {
	Conditions types.List `tfsdk:"conditions"`
}

// TeoRealtimeLogDeliveryTasks1208DeliveryConditionAttrTypes is the object type
// of the delivery_conditions elements.
var TeoRealtimeLogDeliveryTasks1208DeliveryConditionAttrTypes = map[string]attr.Type{
	"conditions": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208ConditionAttrTypes}},
}

// TeoRealtimeLogDeliveryTasks1208LogFormatModel is the shape of
// realtime_log_delivery_tasks[].log_format.
type TeoRealtimeLogDeliveryTasks1208LogFormatModel struct {
	FormatType      types.String `tfsdk:"format_type"`
	BatchPrefix     types.String `tfsdk:"batch_prefix"`
	BatchSuffix     types.String `tfsdk:"batch_suffix"`
	RecordPrefix    types.String `tfsdk:"record_prefix"`
	RecordSuffix    types.String `tfsdk:"record_suffix"`
	RecordDelimiter types.String `tfsdk:"record_delimiter"`
	RecordTemplate  types.String `tfsdk:"record_template"`
	FieldDelimiter  types.String `tfsdk:"field_delimiter"`
}

// TeoRealtimeLogDeliveryTasks1208LogFormatAttrTypes is the object type of
// log_format.
var TeoRealtimeLogDeliveryTasks1208LogFormatAttrTypes = map[string]attr.Type{
	"format_type":      types.StringType,
	"batch_prefix":     types.StringType,
	"batch_suffix":     types.StringType,
	"record_prefix":    types.StringType,
	"record_suffix":    types.StringType,
	"record_delimiter": types.StringType,
	"record_template":  types.StringType,
	"field_delimiter":  types.StringType,
}

// TeoRealtimeLogDeliveryTasks1208ClsModel is the shape of
// realtime_log_delivery_tasks[].cls.
type TeoRealtimeLogDeliveryTasks1208ClsModel struct {
	LogSetId     types.String `tfsdk:"log_set_id"`
	TopicId      types.String `tfsdk:"topic_id"`
	LogSetRegion types.String `tfsdk:"log_set_region"`
}

// TeoRealtimeLogDeliveryTasks1208ClsAttrTypes is the object type of cls.
var TeoRealtimeLogDeliveryTasks1208ClsAttrTypes = map[string]attr.Type{
	"log_set_id":     types.StringType,
	"topic_id":       types.StringType,
	"log_set_region": types.StringType,
}

// TeoRealtimeLogDeliveryTasks1208HeaderModel is the element type of
// realtime_log_delivery_tasks[].custom_endpoint.headers.
type TeoRealtimeLogDeliveryTasks1208HeaderModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// TeoRealtimeLogDeliveryTasks1208HeaderAttrTypes is the object type of the
// headers elements.
var TeoRealtimeLogDeliveryTasks1208HeaderAttrTypes = map[string]attr.Type{
	"name":  types.StringType,
	"value": types.StringType,
}

// TeoRealtimeLogDeliveryTasks1208CustomEndpointModel is the shape of
// realtime_log_delivery_tasks[].custom_endpoint.
type TeoRealtimeLogDeliveryTasks1208CustomEndpointModel struct {
	Url          types.String `tfsdk:"url"`
	AccessId     types.String `tfsdk:"access_id"`
	AccessKey    types.String `tfsdk:"access_key"`
	CompressType types.String `tfsdk:"compress_type"`
	Protocol     types.String `tfsdk:"protocol"`
	Headers      types.List   `tfsdk:"headers"`
}

// TeoRealtimeLogDeliveryTasks1208CustomEndpointAttrTypes is the object type of
// custom_endpoint.
var TeoRealtimeLogDeliveryTasks1208CustomEndpointAttrTypes = map[string]attr.Type{
	"url":           types.StringType,
	"access_id":     types.StringType,
	"access_key":    types.StringType,
	"compress_type": types.StringType,
	"protocol":      types.StringType,
	"headers":       types.ListType{ElemType: types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208HeaderAttrTypes}},
}

// TeoRealtimeLogDeliveryTasks1208S3Model is the shape of
// realtime_log_delivery_tasks[].s3.
type TeoRealtimeLogDeliveryTasks1208S3Model struct {
	Endpoint     types.String `tfsdk:"endpoint"`
	Region       types.String `tfsdk:"region"`
	Bucket       types.String `tfsdk:"bucket"`
	AccessId     types.String `tfsdk:"access_id"`
	AccessKey    types.String `tfsdk:"access_key"`
	CompressType types.String `tfsdk:"compress_type"`
}

// TeoRealtimeLogDeliveryTasks1208S3AttrTypes is the object type of s3.
var TeoRealtimeLogDeliveryTasks1208S3AttrTypes = map[string]attr.Type{
	"endpoint":      types.StringType,
	"region":        types.StringType,
	"bucket":        types.StringType,
	"access_id":     types.StringType,
	"access_key":    types.StringType,
	"compress_type": types.StringType,
}

// TeoRealtimeLogDeliveryTasks1208AwsS3Model is the shape of
// realtime_log_delivery_tasks[].aws_s3.
type TeoRealtimeLogDeliveryTasks1208AwsS3Model struct {
	Endpoint     types.String `tfsdk:"endpoint"`
	BucketName   types.String `tfsdk:"bucket_name"`
	Path         types.String `tfsdk:"path"`
	RoleArn      types.String `tfsdk:"role_arn"`
	CompressType types.String `tfsdk:"compress_type"`
}

// TeoRealtimeLogDeliveryTasks1208AwsS3AttrTypes is the object type of aws_s3.
var TeoRealtimeLogDeliveryTasks1208AwsS3AttrTypes = map[string]attr.Type{
	"endpoint":      types.StringType,
	"bucket_name":   types.StringType,
	"path":          types.StringType,
	"role_arn":      types.StringType,
	"compress_type": types.StringType,
}

// TeoRealtimeLogDeliveryTasks1208TaskModel is the element type of
// realtime_log_delivery_tasks.
type TeoRealtimeLogDeliveryTasks1208TaskModel struct {
	TaskId                 types.String `tfsdk:"task_id"`
	TaskName               types.String `tfsdk:"task_name"`
	DeliveryStatus         types.String `tfsdk:"delivery_status"`
	TaskType               types.String `tfsdk:"task_type"`
	EntityList             types.List   `tfsdk:"entity_list"`
	LogType                types.String `tfsdk:"log_type"`
	Area                   types.String `tfsdk:"area"`
	Fields                 types.List   `tfsdk:"fields"`
	CustomFields           types.List   `tfsdk:"custom_fields"`
	CustomExpressionFields types.List   `tfsdk:"custom_expression_fields"`
	DeliveryConditions     types.List   `tfsdk:"delivery_conditions"`
	Sample                 types.Int64  `tfsdk:"sample"`
	LogFormat              types.Object `tfsdk:"log_format"`
	Cls                    types.Object `tfsdk:"cls"`
	CustomEndpoint         types.Object `tfsdk:"custom_endpoint"`
	S3                     types.Object `tfsdk:"s3"`
	AwsS3                  types.Object `tfsdk:"aws_s3"`
	CreateTime             types.String `tfsdk:"create_time"`
	UpdateTime             types.String `tfsdk:"update_time"`
}

// TeoRealtimeLogDeliveryTasks1208TaskAttrTypes is the object type of the
// realtime_log_delivery_tasks elements.
var TeoRealtimeLogDeliveryTasks1208TaskAttrTypes = map[string]attr.Type{
	"task_id":                  types.StringType,
	"task_name":                types.StringType,
	"delivery_status":          types.StringType,
	"task_type":                types.StringType,
	"entity_list":              types.ListType{ElemType: types.StringType},
	"log_type":                 types.StringType,
	"area":                     types.StringType,
	"fields":                   types.ListType{ElemType: types.StringType},
	"custom_fields":            types.ListType{ElemType: types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208CustomFieldAttrTypes}},
	"custom_expression_fields": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldAttrTypes}},
	"delivery_conditions":      types.ListType{ElemType: types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208DeliveryConditionAttrTypes}},
	"sample":                   types.Int64Type,
	"log_format":               types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208LogFormatAttrTypes},
	"cls":                      types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208ClsAttrTypes},
	"custom_endpoint":          types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208CustomEndpointAttrTypes},
	"s3":                       types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208S3AttrTypes},
	"aws_s3":                   types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208AwsS3AttrTypes},
	"create_time":              types.StringType,
	"update_time":              types.StringType,
}

func (d *TeoRealtimeLogDeliveryTasks1208DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_realtime_log_delivery_tasks_1208"
}

func (d *TeoRealtimeLogDeliveryTasks1208DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of realtime log delivery tasks.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. The upper limit of Filters.Values is 20. When this parameter is not specified, all realtime log delivery task information under the current zone-id is returned. The detailed filter conditions are as follows: task-id: filter by realtime log delivery task ID; fuzzy query is not supported. task-name: filter by realtime log delivery task name; fuzzy query is supported, and only one realtime log delivery task name can be specified when fuzzy query is used. entity-list: filter by the entity corresponding to the realtime log delivery task; fuzzy query is not supported. Example values: domain.example.com or sid-2s69eb5wcms7. task-type: filter by realtime log delivery task type; fuzzy query is not supported. Valid values: cls (deliver to Tencent Cloud CLS); custom_endpoint (deliver to a custom HTTP(S) address); s3 (deliver to an S3 compatible bucket address); log_analysis (deliver to EdgeOne log analysis).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Field to be filtered.",
						},
						"values": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Filter value of the field.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable fuzzy query.",
						},
					},
				},
			},
			"realtime_log_delivery_tasks": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of all realtime log delivery tasks that meet the query conditions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"task_id": schema.StringAttribute{
							Computed:    true,
							Description: "Realtime log delivery task ID.",
						},
						"task_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the realtime log delivery task.",
						},
						"delivery_status": schema.StringAttribute{
							Computed:    true,
							Description: "Status of the realtime log delivery task. Valid values: enabled (enabled); disabled (disabled); deleted (abnormally deleted status, please check whether the destination Tencent Cloud CLS logset/log topic has been deleted).",
						},
						"task_type": schema.StringAttribute{
							Computed:    true,
							Description: "Realtime log delivery task type. Valid values: cls (deliver to Tencent Cloud CLS); custom_endpoint (deliver to a custom HTTP(S) address); s3 (deliver to an S3 compatible (SigV4 authentication algorithm compatible) object storage address); aws_s3 (deliver to an AWS S3 bucket address); log_analysis (deliver to EdgeOne log analysis).",
						},
						"entity_list": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "List of entities (layer-7 domain names or layer-4 proxy instances) corresponding to the realtime log delivery task. Example values: layer-7 domain name: domain.example.com; layer-4 proxy instance: sid-2s69eb5wcms7.",
						},
						"log_type": schema.StringAttribute{
							Computed:    true,
							Description: "Data delivery type. Valid values: l7-access-logs (layer-7 access logs); application (layer-4 proxy logs); function (edge function running logs); web-attack (managed rule logs); domain (site acceleration logs); web-rateLiming (rate limiting and CC attack protection logs); web-rule (custom rule logs); web-bot (bot management logs).",
						},
						"area": schema.StringAttribute{
							Computed:    true,
							Description: "Data delivery area. Valid values: mainland (within mainland China); overseas (worldwide, excluding mainland China).",
						},
						"fields": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "List of preset fields for delivery.",
						},
						"custom_fields": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of custom fields for delivery.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Computed:    true,
										Description: "Custom log field type. Data is extracted from the specified location in the HTTP request and response. Valid values: ReqHeader (extract the specified field value from the HTTP request header); RspHeader (extract the specified field value from the HTTP response header); Cookie (extract the specified field value from the Cookie); ReqBody (extract the specified content from the HTTP request body through a Google RE2 regular expression).",
									},
									"value": schema.StringAttribute{
										Computed:    true,
										Description: "Fill in the definition of the field value according to the field type (Name). It is case-sensitive. When the field type is ReqHeader, RspHeader or Cookie, fill in the name of the parameter whose value needs to be extracted, for example: Accept-Language. 1-100 characters can be entered; allowed characters start with a letter, contain letters, digits and - in the middle, and end with a letter or digit. When the field type is ReqBody, fill in a Google RE2 regular expression; the regular expression length is limited to 4KB.",
									},
									"enabled": schema.BoolAttribute{
										Computed:    true,
										Description: "Whether to deliver this field. If not specified, this field is not delivered.",
									},
								},
							},
						},
						"custom_expression_fields": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of custom expression fields for delivery.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Computed:    true,
										Description: "Custom log field name. 1-100 characters can be entered; allowed characters are letters, digits and _; it must start with a letter, and the name cannot be repeated.",
									},
									"expression": schema.StringAttribute{
										Computed:    true,
										Description: "Value expression of the custom log field. The expression length is limited to 4KB. For syntax details, see Custom log field expression.",
									},
									"enabled": schema.BoolAttribute{
										Computed:    true,
										Description: "Whether to deliver this field. If not specified, this field is not delivered.",
									},
								},
							},
						},
						"delivery_conditions": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Filter conditions for log delivery.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"conditions": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Log filter conditions. The detailed filter conditions are as follows: EdgeResponseStatusCode: filter by the status code returned by the EdgeOne node to the client. Supported operators: equal, great, less, great_equal, less_equal; value range: any integer greater than or equal to 0. OriginResponseStatusCode: filter by the origin response status code. Supported operators: equal, great, less, great_equal, less_equal; value range: any integer greater than or equal to -1. SecurityAction: filter by the final disposal action after the request hits a security rule. Supported operators: equal; valid values: - (unknown/not hit), Monitor (observe), JSChallenge (JavaScript challenge), Deny (block), Allow (allow), BlockIP (IP ban), Redirect (redirect), ReturnCustomPage (return custom page), ManagedChallenge (managed challenge), Silence (silence), LongDelay (respond after a long wait), ShortDelay (respond after a short wait). SecurityModule: filter by the name of the security module that finally handles the request. Supported operators: equal; valid values: - (unknown/not hit), CustomRule (web protection - custom rule), RateLimitingCustomRule (web protection - rate limiting rule), ManagedRule (web protection - managed rule), L7DDoS (web protection - CC attack protection), BotManagement (bot management - bot basic management), BotClientReputation (bot management - client reputation analysis), BotBehaviorAnalysis (bot management - bot behavior analysis), BotCustomRule (bot management - custom bot rule), BotActiveDetection (bot management - active detection).",
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"key": schema.StringAttribute{
													Computed:    true,
													Description: "Key of the filter condition.",
												},
												"operator": schema.StringAttribute{
													Computed:    true,
													Description: "Query condition operator. Operation types are: equals (equal); notEquals (not equal); include (include); notInclude (not include); startWith (start with value); notStartWith (not start with value); endWith (end with value); notEndWith (not end with value).",
												},
												"value": schema.ListAttribute{
													Computed:    true,
													ElementType: types.StringType,
													Description: "Value of the filter condition.",
												},
											},
										},
									},
								},
							},
						},
						"sample": schema.Int64Attribute{
							Computed:    true,
							Description: "Sampling ratio in thousandths, ranging from 1 to 1000. For example, 605 means the sampling ratio is 60.5%.",
						},
						"log_format": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Output format of log delivery. A null output indicates the default format. The default format logic is as follows: when TaskType is custom_endpoint, the default format is an array of multiple JSON objects, each JSON object being one log; when TaskType is s3, the default format is JSON Lines. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"format_type": schema.StringAttribute{
									Computed:    true,
									Description: "Log output format. Valid values: json (use the preset JSON Lines log output format, where fields in a single log are presented as key-value pairs); csv (use the preset csv log output format, where only field values are presented in a single log, without field names); template (use a user-defined output template, where a single log supports custom layout and concatenation according to the custom template, and must be used together with the RecordTemplate field).",
								},
								"batch_prefix": schema.StringAttribute{
									Computed:    true,
									Description: "String added before each log delivery batch. Each log delivery batch may contain multiple log records.",
								},
								"batch_suffix": schema.StringAttribute{
									Computed:    true,
									Description: "String appended after each log delivery batch.",
								},
								"record_prefix": schema.StringAttribute{
									Computed:    true,
									Description: "Single log prefix, a string added before each log record.",
								},
								"record_suffix": schema.StringAttribute{
									Computed:    true,
									Description: "Single log suffix, a string appended after each log record.",
								},
								"record_delimiter": schema.StringAttribute{
									Computed:    true,
									Description: "Log delimiter, a string inserted between log records as a separator. Valid values: \\n newline character; \\t tab character; ，full-width comma.",
								},
								"record_template": schema.StringAttribute{
									Computed:    true,
									Description: "Log template, the output template of a single log, with a length limit of 4KB. Takes effect only when FormatType = template. Supports custom layout and concatenation of configured push fields according to the template.",
								},
								"field_delimiter": schema.StringAttribute{
									Computed:    true,
									Description: "Field delimiter, a string inserted between fields as a separator within a single log record. Takes effect only when FormatType = csv. Valid values: \\t tab character; ，full-width comma; ; semicolon.",
								},
							},
						},
						"cls": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "CLS configuration information. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"log_set_id": schema.StringAttribute{
									Computed:    true,
									Description: "Tencent Cloud CLS logset ID.",
								},
								"topic_id": schema.StringAttribute{
									Computed:    true,
									Description: "Tencent Cloud CLS log topic ID.",
								},
								"log_set_region": schema.StringAttribute{
									Computed:    true,
									Description: "Region of the Tencent Cloud CLS logset.",
								},
							},
						},
						"custom_endpoint": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Configuration information of the custom HTTP service. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"url": schema.StringAttribute{
									Computed:    true,
									Description: "Custom HTTP endpoint address for realtime log delivery. Currently only the HTTP/HTTPS protocol is supported.",
								},
								"access_id": schema.StringAttribute{
									Computed:    true,
									Description: "Custom SecretId used to generate the encryption signature. This parameter is required if the origin requires authentication.",
								},
								"access_key": schema.StringAttribute{
									Computed:    true,
									Sensitive:   true,
									Description: "Custom SecretKey used to generate the encryption signature. This parameter is required if the origin requires authentication.",
								},
								"compress_type": schema.StringAttribute{
									Computed:    true,
									Description: "Data compression type. Valid values: gzip (compress using gzip). If not specified, compression is not enabled.",
								},
								"protocol": schema.StringAttribute{
									Computed:    true,
									Description: "Application-layer protocol type used when delivering logs through POST requests. Valid values: http (HTTP protocol); https (HTTPS protocol). If not specified, the protocol type is parsed from the specified URL address by default.",
								},
								"headers": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Custom request headers carried when delivering logs. If the header name you fill in is a header carried by default for EdgeOne log push such as Content-Type, the header value you fill in will override the default value. The header value references the single variable ${batchSize} to obtain the number of log entries contained in each POST request.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Computed:    true,
												Description: "HTTP header name.",
											},
											"value": schema.StringAttribute{
												Computed:    true,
												Description: "HTTP header value.",
											},
										},
									},
								},
							},
						},
						"s3": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Configuration information of the S3 compatible (SigV4 authentication algorithm compatible) object storage. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"endpoint": schema.StringAttribute{
									Computed:    true,
									Description: "URL that does not contain the bucket name or path, for example: https://storage.googleapis.com, https://s3.ap-northeast-2.amazonaws.com, https://cos.ap-nanjing.myqcloud.com.",
								},
								"region": schema.StringAttribute{
									Computed:    true,
									Description: "Region where the bucket is located, for example: ap-northeast-2.",
								},
								"bucket": schema.StringAttribute{
									Computed:    true,
									Description: "Bucket name and log storage directory, for example: your_bucket_name/EO-logs/. If this directory does not exist in the bucket, it is created automatically.",
								},
								"access_id": schema.StringAttribute{
									Computed:    true,
									Description: "Access Key ID used to access the bucket.",
								},
								"access_key": schema.StringAttribute{
									Computed:    true,
									Sensitive:   true,
									Description: "Secret key used to access the bucket.",
								},
								"compress_type": schema.StringAttribute{
									Computed:    true,
									Description: "Data compression type. Valid values: gzip (gzip compression). If not specified, compression is not enabled.",
								},
							},
						},
						"aws_s3": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Configuration information of the AWS S3 object storage, which uses IAM role authorization without long-term keys and applies only to native AWS S3. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"endpoint": schema.StringAttribute{
									Computed:    true,
									Description: "Service endpoint domain name corresponding to the AWS S3 bucket. For values, see AWS service endpoints. For example: s3.us-west-2.amazonaws.com.",
								},
								"bucket_name": schema.StringAttribute{
									Computed:    true,
									Description: "AWS S3 bucket name. You can view the corresponding bucket name in the Buckets list of the AWS S3 console. The length must be 3-63 characters, can contain only lowercase letters, digits, periods (.) and hyphens (-), and must start and end with a letter or digit.",
								},
								"path": schema.StringAttribute{
									Computed:    true,
									Description: "Storage directory path of log files in the AWS S3 bucket. Multi-level directories can be created separated by /. Relative path segments such as ./.. cannot be included, and the total path length must not exceed 1024 bytes. If the directory path exists, it is used directly; if it does not exist, it is created automatically. Directory names can contain only letters, digits and !-_.*'(). Example: eo-logs/l7-access-logs.",
								},
								"role_arn": schema.StringAttribute{
									Computed:    true,
									Description: "ARN of the IAM role that authorizes EdgeOne to access the AWS S3 bucket. You need to first create an IAM role that grants EdgeOne write permission in your AWS account (see Push to AWS S3 for details on how to create it); after creation, you can view and copy the ARN of the role at the top of the role details page in the AWS IAM console. Example: arn:aws:iam::123456789012:role/eo-logs.",
								},
								"compress_type": schema.StringAttribute{
									Computed:    true,
									Description: "Data compression type. Valid values: gzip (gzip compression). If not specified, compression is not enabled.",
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Update time.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoRealtimeLogDeliveryTasks1208DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoRealtimeLogDeliveryTasks1208DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeRealtimeLogDeliveryTasksRequest := teov20220901.NewDescribeRealtimeLogDeliveryTasksRequest()
	if !config.ZoneId.IsNull() && !config.ZoneId.IsUnknown() {
		describeRealtimeLogDeliveryTasksRequest.ZoneId = config.ZoneId.ValueStringPointer()
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoRealtimeLogDeliveryTasks1208FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		advancedFilters := make([]*teov20220901.AdvancedFilter, 0, len(filters))
		for i := range filters {
			advancedFilter := &teov20220901.AdvancedFilter{}
			if !filters[i].Name.IsNull() && !filters[i].Name.IsUnknown() {
				advancedFilter.Name = filters[i].Name.ValueStringPointer()
			}

			advancedFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			if !filters[i].Fuzzy.IsNull() && !filters[i].Fuzzy.IsUnknown() {
				advancedFilter.Fuzzy = filters[i].Fuzzy.ValueBoolPointer()
			}

			advancedFilters = append(advancedFilters, advancedFilter)
		}

		describeRealtimeLogDeliveryTasksRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// task list; the total count stays an internal paging detail.
	tasks, err := service.DescribeTeoRealtimeLogDeliveryTasks(ctx, describeRealtimeLogDeliveryTasksRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO realtime log delivery tasks",
			fmt.Sprintf("DescribeRealtimeLogDeliveryTasks failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoRealtimeLogDeliveryTasks1208TaskModel, 0, len(tasks))
	for _, item := range tasks {
		if item == nil {
			continue
		}

		task, diags := flattenTeoRealtimeLogDeliveryTasks1208Task(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, task)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208TaskAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.RealtimeLogDeliveryTasks = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoRealtimeLogDeliveryTasks1208Task maps one SDK task into its model.
func flattenTeoRealtimeLogDeliveryTasks1208Task(ctx context.Context, task *teov20220901.RealtimeLogDeliveryTask) (model TeoRealtimeLogDeliveryTasks1208TaskModel, diags diag.Diagnostics) {
	customFields := make([]TeoRealtimeLogDeliveryTasks1208CustomFieldModel, 0, len(task.CustomFields))
	for _, customField := range task.CustomFields {
		if customField == nil {
			continue
		}

		customFields = append(customFields, TeoRealtimeLogDeliveryTasks1208CustomFieldModel{
			Name:    fwHelper.StringPointerValueOrNull(customField.Name),
			Value:   fwHelper.StringPointerValueOrNull(customField.Value),
			Enabled: fwHelper.BoolValueOrNull(customField.Enabled),
		})
	}

	customFieldList, customFieldDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208CustomFieldAttrTypes}, customFields)
	diags.Append(customFieldDiags...)
	if diags.HasError() {
		return
	}

	customExpressionFields := make([]TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldModel, 0, len(task.CustomExpressionFields))
	for _, customExpressionField := range task.CustomExpressionFields {
		if customExpressionField == nil {
			continue
		}

		customExpressionFields = append(customExpressionFields, TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldModel{
			Name:       fwHelper.StringPointerValueOrNull(customExpressionField.Name),
			Expression: fwHelper.StringPointerValueOrNull(customExpressionField.Expression),
			Enabled:    fwHelper.BoolValueOrNull(customExpressionField.Enabled),
		})
	}

	customExpressionFieldList, customExpressionFieldDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldAttrTypes}, customExpressionFields)
	diags.Append(customExpressionFieldDiags...)
	if diags.HasError() {
		return
	}

	deliveryConditions := make([]TeoRealtimeLogDeliveryTasks1208DeliveryConditionModel, 0, len(task.DeliveryConditions))
	for _, deliveryCondition := range task.DeliveryConditions {
		if deliveryCondition == nil {
			continue
		}

		conditions := make([]TeoRealtimeLogDeliveryTasks1208ConditionModel, 0, len(deliveryCondition.Conditions))
		for _, condition := range deliveryCondition.Conditions {
			if condition == nil {
				continue
			}

			conditions = append(conditions, TeoRealtimeLogDeliveryTasks1208ConditionModel{
				Key:      fwHelper.StringPointerValueOrNull(condition.Key),
				Operator: fwHelper.StringPointerValueOrNull(condition.Operator),
				Value:    fwHelper.ListFromPointers(ctx, types.StringType, condition.Value, &diags),
			})
			if diags.HasError() {
				return
			}
		}

		conditionList, conditionDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208ConditionAttrTypes}, conditions)
		diags.Append(conditionDiags...)
		if diags.HasError() {
			return
		}

		deliveryConditions = append(deliveryConditions, TeoRealtimeLogDeliveryTasks1208DeliveryConditionModel{
			Conditions: conditionList,
		})
	}

	deliveryConditionList, deliveryConditionDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208DeliveryConditionAttrTypes}, deliveryConditions)
	diags.Append(deliveryConditionDiags...)
	if diags.HasError() {
		return
	}

	model = TeoRealtimeLogDeliveryTasks1208TaskModel{
		TaskId:                 fwHelper.StringPointerValueOrNull(task.TaskId),
		TaskName:               fwHelper.StringPointerValueOrNull(task.TaskName),
		DeliveryStatus:         fwHelper.StringPointerValueOrNull(task.DeliveryStatus),
		TaskType:               fwHelper.StringPointerValueOrNull(task.TaskType),
		EntityList:             fwHelper.ListFromPointers(ctx, types.StringType, task.EntityList, &diags),
		LogType:                fwHelper.StringPointerValueOrNull(task.LogType),
		Area:                   fwHelper.StringPointerValueOrNull(task.Area),
		Fields:                 fwHelper.ListFromPointers(ctx, types.StringType, task.Fields, &diags),
		CustomFields:           customFieldList,
		CustomExpressionFields: customExpressionFieldList,
		DeliveryConditions:     deliveryConditionList,
		Sample:                 fwHelper.Int64ValueFromUint(task.Sample),
		CreateTime:             fwHelper.StringPointerValueOrNull(task.CreateTime),
		UpdateTime:             fwHelper.StringPointerValueOrNull(task.UpdateTime),
	}
	if diags.HasError() {
		return
	}

	model.LogFormat, diags = flattenTeoRealtimeLogDeliveryTasks1208LogFormat(ctx, task.LogFormat, diags)
	if diags.HasError() {
		return
	}

	model.Cls, diags = flattenTeoRealtimeLogDeliveryTasks1208Cls(ctx, task.CLS, diags)
	if diags.HasError() {
		return
	}

	model.CustomEndpoint, diags = flattenTeoRealtimeLogDeliveryTasks1208CustomEndpoint(ctx, task.CustomEndpoint, diags)
	if diags.HasError() {
		return
	}

	model.S3, diags = flattenTeoRealtimeLogDeliveryTasks1208S3(ctx, task.S3, diags)
	if diags.HasError() {
		return
	}

	model.AwsS3, diags = flattenTeoRealtimeLogDeliveryTasks1208AwsS3(ctx, task.AWSS3, diags)

	return
}

// flattenTeoRealtimeLogDeliveryTasks1208LogFormat maps the optional log format
// block; a nil cloud value maps to a null object.
func flattenTeoRealtimeLogDeliveryTasks1208LogFormat(ctx context.Context, logFormat *teov20220901.LogFormat, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if logFormat == nil {
		return types.ObjectNull(TeoRealtimeLogDeliveryTasks1208LogFormatAttrTypes), diags
	}

	model := TeoRealtimeLogDeliveryTasks1208LogFormatModel{
		FormatType:      fwHelper.StringPointerValueOrNull(logFormat.FormatType),
		BatchPrefix:     fwHelper.StringPointerValueOrNull(logFormat.BatchPrefix),
		BatchSuffix:     fwHelper.StringPointerValueOrNull(logFormat.BatchSuffix),
		RecordPrefix:    fwHelper.StringPointerValueOrNull(logFormat.RecordPrefix),
		RecordSuffix:    fwHelper.StringPointerValueOrNull(logFormat.RecordSuffix),
		RecordDelimiter: fwHelper.StringPointerValueOrNull(logFormat.RecordDelimiter),
		RecordTemplate:  fwHelper.StringPointerValueOrNull(logFormat.RecordTemplate),
		FieldDelimiter:  fwHelper.StringPointerValueOrNull(logFormat.FieldDelimiter),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoRealtimeLogDeliveryTasks1208LogFormatAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoRealtimeLogDeliveryTasks1208Cls maps the optional CLS block; a nil
// cloud value maps to a null object.
func flattenTeoRealtimeLogDeliveryTasks1208Cls(ctx context.Context, cls *teov20220901.CLSTopic, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if cls == nil {
		return types.ObjectNull(TeoRealtimeLogDeliveryTasks1208ClsAttrTypes), diags
	}

	model := TeoRealtimeLogDeliveryTasks1208ClsModel{
		LogSetId:     fwHelper.StringPointerValueOrNull(cls.LogSetId),
		TopicId:      fwHelper.StringPointerValueOrNull(cls.TopicId),
		LogSetRegion: fwHelper.StringPointerValueOrNull(cls.LogSetRegion),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoRealtimeLogDeliveryTasks1208ClsAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoRealtimeLogDeliveryTasks1208CustomEndpoint maps the optional custom
// endpoint block; a nil cloud value maps to a null object.
func flattenTeoRealtimeLogDeliveryTasks1208CustomEndpoint(ctx context.Context, customEndpoint *teov20220901.CustomEndpoint, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if customEndpoint == nil {
		return types.ObjectNull(TeoRealtimeLogDeliveryTasks1208CustomEndpointAttrTypes), diags
	}

	headers := make([]TeoRealtimeLogDeliveryTasks1208HeaderModel, 0, len(customEndpoint.Headers))
	for _, header := range customEndpoint.Headers {
		if header == nil {
			continue
		}

		headers = append(headers, TeoRealtimeLogDeliveryTasks1208HeaderModel{
			Name:  fwHelper.StringPointerValueOrNull(header.Name),
			Value: fwHelper.StringPointerValueOrNull(header.Value),
		})
	}

	headerList, headerDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoRealtimeLogDeliveryTasks1208HeaderAttrTypes}, headers)
	diags.Append(headerDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoRealtimeLogDeliveryTasks1208CustomEndpointAttrTypes), diags
	}

	model := TeoRealtimeLogDeliveryTasks1208CustomEndpointModel{
		Url:          fwHelper.StringPointerValueOrNull(customEndpoint.Url),
		AccessId:     fwHelper.StringPointerValueOrNull(customEndpoint.AccessId),
		AccessKey:    fwHelper.StringPointerValueOrNull(customEndpoint.AccessKey),
		CompressType: fwHelper.StringPointerValueOrNull(customEndpoint.CompressType),
		Protocol:     fwHelper.StringPointerValueOrNull(customEndpoint.Protocol),
		Headers:      headerList,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoRealtimeLogDeliveryTasks1208CustomEndpointAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoRealtimeLogDeliveryTasks1208S3 maps the optional S3 block; a nil
// cloud value maps to a null object.
func flattenTeoRealtimeLogDeliveryTasks1208S3(ctx context.Context, s3 *teov20220901.S3, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if s3 == nil {
		return types.ObjectNull(TeoRealtimeLogDeliveryTasks1208S3AttrTypes), diags
	}

	model := TeoRealtimeLogDeliveryTasks1208S3Model{
		Endpoint:     fwHelper.StringPointerValueOrNull(s3.Endpoint),
		Region:       fwHelper.StringPointerValueOrNull(s3.Region),
		Bucket:       fwHelper.StringPointerValueOrNull(s3.Bucket),
		AccessId:     fwHelper.StringPointerValueOrNull(s3.AccessId),
		AccessKey:    fwHelper.StringPointerValueOrNull(s3.AccessKey),
		CompressType: fwHelper.StringPointerValueOrNull(s3.CompressType),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoRealtimeLogDeliveryTasks1208S3AttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoRealtimeLogDeliveryTasks1208AwsS3 maps the optional AWS S3 block; a
// nil cloud value maps to a null object.
func flattenTeoRealtimeLogDeliveryTasks1208AwsS3(ctx context.Context, awsS3 *teov20220901.AWSS3, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if awsS3 == nil {
		return types.ObjectNull(TeoRealtimeLogDeliveryTasks1208AwsS3AttrTypes), diags
	}

	model := TeoRealtimeLogDeliveryTasks1208AwsS3Model{
		Endpoint:     fwHelper.StringPointerValueOrNull(awsS3.Endpoint),
		BucketName:   fwHelper.StringPointerValueOrNull(awsS3.BucketName),
		Path:         fwHelper.StringPointerValueOrNull(awsS3.Path),
		RoleArn:      fwHelper.StringPointerValueOrNull(awsS3.RoleARN),
		CompressType: fwHelper.StringPointerValueOrNull(awsS3.CompressType),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoRealtimeLogDeliveryTasks1208AwsS3AttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}
