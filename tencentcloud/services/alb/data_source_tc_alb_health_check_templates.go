package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbHealthCheckTemplatesDataSource{}

// NewAlbHealthCheckTemplatesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbHealthCheckTemplatesDataSource() datasource.DataSource {
	return &AlbHealthCheckTemplatesDataSource{}
}

// AlbHealthCheckTemplatesDataSource implements datasource.DataSource for
// the tencentcloud_alb_health_check_templates data source.
type AlbHealthCheckTemplatesDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbHealthCheckTemplatesDataSourceModel maps the schema attributes.
type AlbHealthCheckTemplatesDataSourceModel struct {
	Id                     types.String `tfsdk:"id"`
	Filters                types.List   `tfsdk:"filters"`
	HealthCheckTemplateIds types.List   `tfsdk:"health_check_template_ids"`
	HealthCheckTemplates   types.List   `tfsdk:"health_check_templates"`
}

// AlbHealthCheckTemplatesFilterModel is the element type of filters.
type AlbHealthCheckTemplatesFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// AlbHealthCheckTemplatesTagModel is the element type of
// health_check_templates[].tags.
type AlbHealthCheckTemplatesTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbHealthCheckTemplatesTagAttrTypes is the object type of the
// health_check_templates[].tags elements.
var AlbHealthCheckTemplatesTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// AlbHealthCheckTemplatesItemModel is the element type of
// health_check_templates.
type AlbHealthCheckTemplatesItemModel struct {
	CreateTime                    types.String `tfsdk:"create_time"`
	HealthCheckCodes              types.List   `tfsdk:"health_check_codes"`
	HealthCheckHealthyThreshold   types.Int64  `tfsdk:"health_check_healthy_threshold"`
	HealthCheckHost               types.String `tfsdk:"health_check_host"`
	HealthCheckHttpVersion        types.String `tfsdk:"health_check_http_version"`
	HealthCheckInterval           types.Int64  `tfsdk:"health_check_interval"`
	HealthCheckMethod             types.String `tfsdk:"health_check_method"`
	HealthCheckPath               types.String `tfsdk:"health_check_path"`
	HealthCheckPort               types.Int64  `tfsdk:"health_check_port"`
	HealthCheckProtocol           types.String `tfsdk:"health_check_protocol"`
	HealthCheckTemplateId         types.String `tfsdk:"health_check_template_id"`
	HealthCheckTemplateName       types.String `tfsdk:"health_check_template_name"`
	HealthCheckTimeout            types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckUnhealthyThreshold types.Int64  `tfsdk:"health_check_unhealthy_threshold"`
	ModifyTime                    types.String `tfsdk:"modify_time"`
	Tags                          types.List   `tfsdk:"tags"`
}

// AlbHealthCheckTemplatesItemAttrTypes is the object type of the
// health_check_templates elements.
var AlbHealthCheckTemplatesItemAttrTypes = map[string]attr.Type{
	"create_time":                      types.StringType,
	"health_check_codes":               types.ListType{ElemType: types.StringType},
	"health_check_healthy_threshold":   types.Int64Type,
	"health_check_host":                types.StringType,
	"health_check_http_version":        types.StringType,
	"health_check_interval":            types.Int64Type,
	"health_check_method":              types.StringType,
	"health_check_path":                types.StringType,
	"health_check_port":                types.Int64Type,
	"health_check_protocol":            types.StringType,
	"health_check_template_id":         types.StringType,
	"health_check_template_name":       types.StringType,
	"health_check_timeout":             types.Int64Type,
	"health_check_unhealthy_threshold": types.Int64Type,
	"modify_time":                      types.StringType,
	"tags":                             types.ListType{ElemType: types.ObjectType{AttrTypes: AlbHealthCheckTemplatesTagAttrTypes}},
}

func (d *AlbHealthCheckTemplatesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_health_check_templates"
}

func (d *AlbHealthCheckTemplatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the health check template list.",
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
				Description: "Filters. The following filter conditions are supported: when Name is HealthCheckTemplateName, health check templates are filtered by name and Values is the list of template names; when Name is HealthCheckProtocol, health check templates are filtered by health check protocol and Values is the list of protocols; filtering by tags is also supported.",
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
			"health_check_template_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of health check template IDs. The ID format is hct- followed by letters and digits.",
			},
			// ---- Query outputs: Computed ----
			"health_check_templates": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Health check template list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"health_check_codes": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Health check status codes. Valid values: when the health check protocol is HTTP/HTTPS: http_1xx, http_2xx (default), http_3xx, http_4xx, http_5xx; when the health check protocol is GRPC/GRPCS: the default value is 12, the value range is 0-99, and the input value can be a number, multiple numbers, a range, or a combination of them, such as \"20\" or \"0-99\".",
						},
						"health_check_healthy_threshold": schema.Int64Attribute{
							Computed:    true,
							Description: "Threshold for judging whether the backend service is healthy, that is, the number of consecutive successful health checks after which the backend service status changes from unhealthy to healthy. Value range: 2-10. Default value: 2.",
						},
						"health_check_host": schema.StringAttribute{
							Computed:    true,
							Description: "Health check domain name. Length limit: 1-255 characters. It can contain lowercase letters, digits, hyphens (-) and periods (.). Note: this parameter takes effect only when HealthCheckProtocol is set to HTTP/HTTPS/GRPC/GRPCS.",
						},
						"health_check_http_version": schema.StringAttribute{
							Computed:    true,
							Description: "Health check HTTP protocol version. Valid values: HTTP1.1 (default), HTTP1.0. Note: this parameter takes effect only when HealthCheckProtocol is set to HTTP or HTTPS.",
						},
						"health_check_interval": schema.Int64Attribute{
							Computed:    true,
							Description: "Interval of the health check. Unit: second. Value range: 2-300. Default value: 5.",
						},
						"health_check_method": schema.StringAttribute{
							Computed:    true,
							Description: "Health check method. Valid values: GET, HEAD (default). Note: this parameter takes effect only when HealthCheckProtocol is set to HTTP or HTTPS.",
						},
						"health_check_path": schema.StringAttribute{
							Computed:    true,
							Description: "Forwarding rule path of the health check. Length: 1-80 characters. Only letters, digits, the characters -/.%?#&= and the extended characters _;~!()*[]@$^:',+ can be used. The URL must start with a forward slash (/). Note: this parameter takes effect only when HealthCheckProtocol is HTTP/HTTPS/GRPC/GRPCS.",
						},
						"health_check_port": schema.Int64Attribute{
							Computed:    true,
							Description: "Port of the backend server accessed by the health check. Value range: 0-65535. Default value: 0, which indicates the port of the backend server.",
						},
						"health_check_protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Health check protocol. Valid values: HTTP (default): checks whether the server application is healthy by sending HEAD or GET requests to simulate browser access; HTTPS: checks whether the server application is healthy by sending HEAD or GET requests (data is encrypted, which is more secure than HTTP); TCP: detects whether the server port is alive by sending SYN handshake packets; GRPC: checks whether the server application is healthy by sending POST or GET requests; GRPCS: checks whether the server application is healthy by sending POST or GET requests.",
						},
						"health_check_template_id": schema.StringAttribute{
							Computed:    true,
							Description: "Health check template ID. The format is hct- followed by letters and digits. All APIs (create, query, modify, delete) use the hct- prefix.",
						},
						"health_check_template_name": schema.StringAttribute{
							Computed:    true,
							Description: "Health check template name. Length: 1-255 characters. It can contain digits, uppercase and lowercase letters, Chinese characters, periods (.), underscores (_) and hyphens (-).",
						},
						"health_check_timeout": schema.Int64Attribute{
							Computed:    true,
							Description: "Response timeout of the health check. Unit: second. Value range: 2-60. Default value: 2.",
						},
						"health_check_unhealthy_threshold": schema.Int64Attribute{
							Computed:    true,
							Description: "Threshold for judging whether the backend service is unhealthy, that is, the number of consecutive failed health checks after which the backend service status changes from healthy to unhealthy. Value range: 2-10. Default value: 2.",
						},
						"modify_time": schema.StringAttribute{
							Computed:    true,
							Description: "Modification time.",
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
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbHealthCheckTemplatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbHealthCheckTemplatesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []AlbHealthCheckTemplatesFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*albv20251030.Filter, 0, len(filterModels))
		for _, filterModel := range filterModels {
			filter := &albv20251030.Filter{
				Name: fwHelper.StringPointerFromValue(filterModel.Name),
			}

			filter.Values = fwHelper.PointersFromList[string](ctx, filterModel.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			filters = append(filters, filter)
		}

		describeHealthCheckTemplatesRequest.Filters = filters
	}

	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = fwHelper.PointersFromList[string](ctx, config.HealthCheckTemplateIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(d.Client())

	// The service method pages internally (NextToken) and returns the full
	// health check template list; the total count stays an internal paging
	// detail.
	templates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB health check templates",
			fmt.Sprintf("DescribeHealthCheckTemplates failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbHealthCheckTemplatesItemModel, 0, len(templates))
	for _, item := range templates {
		if item == nil {
			continue
		}

		tags := make([]AlbHealthCheckTemplatesTagModel, 0, len(item.Tags))
		for _, tag := range item.Tags {
			if tag == nil {
				continue
			}

			tags = append(tags, AlbHealthCheckTemplatesTagModel{
				TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
				TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
			})
		}

		tagList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbHealthCheckTemplatesTagAttrTypes}, tags)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, AlbHealthCheckTemplatesItemModel{
			CreateTime:                    fwHelper.StringPointerValueOrNull(item.CreateTime),
			HealthCheckCodes:              fwHelper.ListFromPointers(ctx, types.StringType, item.HealthCheckCodes, &resp.Diagnostics),
			HealthCheckHealthyThreshold:   fwHelper.Int64ValueFromUint(item.HealthCheckHealthyThreshold),
			HealthCheckHost:               fwHelper.StringPointerValueOrNull(item.HealthCheckHost),
			HealthCheckHttpVersion:        fwHelper.StringPointerValueOrNull(item.HealthCheckHttpVersion),
			HealthCheckInterval:           fwHelper.Int64ValueFromUint(item.HealthCheckInterval),
			HealthCheckMethod:             fwHelper.StringPointerValueOrNull(item.HealthCheckMethod),
			HealthCheckPath:               fwHelper.StringPointerValueOrNull(item.HealthCheckPath),
			HealthCheckPort:               fwHelper.Int64ValueFromUint(item.HealthCheckPort),
			HealthCheckProtocol:           fwHelper.StringPointerValueOrNull(item.HealthCheckProtocol),
			HealthCheckTemplateId:         fwHelper.StringPointerValueOrNull(item.HealthCheckTemplateId),
			HealthCheckTemplateName:       fwHelper.StringPointerValueOrNull(item.HealthCheckTemplateName),
			HealthCheckTimeout:            fwHelper.Int64ValueFromUint(item.HealthCheckTimeout),
			HealthCheckUnhealthyThreshold: fwHelper.Int64ValueFromUint(item.HealthCheckUnhealthyThreshold),
			ModifyTime:                    fwHelper.StringPointerValueOrNull(item.ModifyTime),
			Tags:                          tagList,
		})
	}
	if resp.Diagnostics.HasError() {
		return
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbHealthCheckTemplatesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.HealthCheckTemplates = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
