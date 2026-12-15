package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TeoMultiPathGateways1215DataSource{}

// NewTeoMultiPathGateways1215DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoMultiPathGateways1215DataSource() datasource.DataSource {
	return &TeoMultiPathGateways1215DataSource{}
}

// TeoMultiPathGateways1215DataSource implements datasource.DataSource for
// tencentcloud_teo_multi_path_gateways_1215.
type TeoMultiPathGateways1215DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoMultiPathGateways1215DataSourceModel maps the schema attributes.
type TeoMultiPathGateways1215DataSourceModel struct {
	Id       types.String `tfsdk:"id"`
	ZoneId   types.String `tfsdk:"zone_id"`
	Filters  types.List   `tfsdk:"filters"`
	Gateways types.List   `tfsdk:"gateways"`
}

// TeoMultiPathGateways1215FilterModel is the element type of filters.
type TeoMultiPathGateways1215FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// TeoMultiPathGateways1215FilterAttrTypes is the object type of the filters
// elements.
var TeoMultiPathGateways1215FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// TeoMultiPathGateways1215LineModel is the element type of gateways.lines.
type TeoMultiPathGateways1215LineModel struct {
	LineId      types.String `tfsdk:"line_id"`
	LineType    types.String `tfsdk:"line_type"`
	LineAddress types.String `tfsdk:"line_address"`
	ProxyId     types.String `tfsdk:"proxy_id"`
	RuleId      types.String `tfsdk:"rule_id"`
}

// TeoMultiPathGateways1215LineAttrTypes is the object type of the lines
// elements.
var TeoMultiPathGateways1215LineAttrTypes = map[string]attr.Type{
	"line_id":      types.StringType,
	"line_type":    types.StringType,
	"line_address": types.StringType,
	"proxy_id":     types.StringType,
	"rule_id":      types.StringType,
}

// TeoMultiPathGateways1215GatewayModel is the element type of gateways.
type TeoMultiPathGateways1215GatewayModel struct {
	GatewayId   types.String `tfsdk:"gateway_id"`
	GatewayName types.String `tfsdk:"gateway_name"`
	GatewayType types.String `tfsdk:"gateway_type"`
	GatewayPort types.Int64  `tfsdk:"gateway_port"`
	Status      types.String `tfsdk:"status"`
	GatewayIP   types.String `tfsdk:"gateway_ip"`
	RegionId    types.String `tfsdk:"region_id"`
	Lines       types.List   `tfsdk:"lines"`
	NeedConfirm types.String `tfsdk:"need_confirm"`
}

// TeoMultiPathGateways1215GatewayAttrTypes is the object type of the gateways
// elements.
var TeoMultiPathGateways1215GatewayAttrTypes = map[string]attr.Type{
	"gateway_id":   types.StringType,
	"gateway_name": types.StringType,
	"gateway_type": types.StringType,
	"gateway_port": types.Int64Type,
	"status":       types.StringType,
	"gateway_ip":   types.StringType,
	"region_id":    types.StringType,
	"lines":        types.ListType{ElemType: types.ObjectType{AttrTypes: TeoMultiPathGateways1215LineAttrTypes}},
	"need_confirm": types.StringType,
}

func (d *TeoMultiPathGateways1215DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_multi_path_gateways_1215"
}

func (d *TeoMultiPathGateways1215DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of multi-path gateways.",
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
				Description: "Filter fields for the gateway list. If this parameter is not specified, all gateway information under the current appid is returned. Detailed filter conditions are as follows: gateway-type: filter by gateway type, supporting values cloud and private, representing filtering cloud gateways and private gateways respectively; keyword: filter by gateway name keyword.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "The field to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "The filter values of the field.",
						},
					},
				},
			},
			"gateways": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Gateway details.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"gateway_id": schema.StringAttribute{
							Computed:    true,
							Description: "Gateway ID.",
						},
						"gateway_name": schema.StringAttribute{
							Computed:    true,
							Description: "Gateway name.",
						},
						"gateway_type": schema.StringAttribute{
							Computed:    true,
							Description: "Gateway type. Valid values: cloud: cloud gateway created and managed by Tencent Cloud; private: private gateway deployed by users.",
						},
						"gateway_port": schema.Int64Attribute{
							Computed:    true,
							Description: "Gateway port, range 1 to 65535 (excluding 8888).",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Gateway status. Valid values: creating: creating; online: online; offline: offline; disable: disabled.",
						},
						"gateway_ip": schema.StringAttribute{
							Computed:    true,
							Description: "Gateway IP, in IPv4 format.",
						},
						"region_id": schema.StringAttribute{
							Computed:    true,
							Description: "Gateway region ID. The RegionId list can be obtained from the DescribeMultiPathGatewayRegions API.",
						},
						"lines": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Line information. This is returned when querying gateway details with DescribeMultiPathGateway, and is not returned when querying the gateway list with DescribeMultiPathGateways.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"line_id": schema.StringAttribute{
										Computed:    true,
										Description: "Line ID. line-0 and line-1 are system built-in line IDs. Valid values: line-0: direct connection line, does not support adding, editing, or deleting; line-1: EdgeOne layer-4 proxy line, supports modifying instances and rules, does not support deleting; line-2 and above: EdgeOne layer-4 proxy line or custom line, supports modifying and deleting instances and rules.",
									},
									"line_type": schema.StringAttribute{
										Computed:    true,
										Description: "Line type. Valid values: direct: direct connection line, does not support editing or deleting; proxy: EdgeOne layer-4 proxy line, supports editing instances and rules, does not support deleting; custom: custom line, supports editing and deleting.",
									},
									"line_address": schema.StringAttribute{
										Computed:    true,
										Description: "Line address, in host:port format.",
									},
									"proxy_id": schema.StringAttribute{
										Computed:    true,
										Description: "Layer-4 proxy instance ID. Returned when the line type LineType is proxy (EdgeOne layer-4 proxy).",
									},
									"rule_id": schema.StringAttribute{
										Computed:    true,
										Description: "Forwarding rule ID. Returned when the line type LineType is proxy (EdgeOne layer-4 proxy).",
									},
								},
							},
						},
						"need_confirm": schema.StringAttribute{
							Computed:    true,
							Description: "Whether the gateway origin IP list has changed and needs to be reconfirmed. Valid values: true: the origin IP list has changed and needs confirmation; false: the origin IP list has not changed, no confirmation needed.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoMultiPathGateways1215DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoMultiPathGateways1215DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeMultiPathGatewaysRequest := teov20220901.NewDescribeMultiPathGatewaysRequest()
	describeMultiPathGatewaysRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoMultiPathGateways1215FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		gatewayFilters := make([]*teov20220901.Filter, 0, len(filters))
		for i := range filters {
			gatewayFilter := &teov20220901.Filter{}
			gatewayFilter.Name = fwHelper.StringPointerFromValue(filters[i].Name)

			gatewayFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			gatewayFilters = append(gatewayFilters, gatewayFilter)
		}

		describeMultiPathGatewaysRequest.Filters = gatewayFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// gateway list; the total count stays an internal paging detail.
	gateways, err := service.DescribeTeoMultiPathGateways(ctx, describeMultiPathGatewaysRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO multi-path gateways",
			fmt.Sprintf("DescribeMultiPathGateways failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoMultiPathGateways1215GatewayModel, 0, len(gateways))
	for _, item := range gateways {
		if item == nil {
			continue
		}

		lineItems := make([]TeoMultiPathGateways1215LineModel, 0, len(item.Lines))
		for _, line := range item.Lines {
			if line == nil {
				continue
			}

			lineItems = append(lineItems, TeoMultiPathGateways1215LineModel{
				LineId:      fwHelper.StringPointerValueOrNull(line.LineId),
				LineType:    fwHelper.StringPointerValueOrNull(line.LineType),
				LineAddress: fwHelper.StringPointerValueOrNull(line.LineAddress),
				ProxyId:     fwHelper.StringPointerValueOrNull(line.ProxyId),
				RuleId:      fwHelper.StringPointerValueOrNull(line.RuleId),
			})
		}

		lines, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoMultiPathGateways1215LineAttrTypes}, lineItems)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, TeoMultiPathGateways1215GatewayModel{
			GatewayId:   fwHelper.StringPointerValueOrNull(item.GatewayId),
			GatewayName: fwHelper.StringPointerValueOrNull(item.GatewayName),
			GatewayType: fwHelper.StringPointerValueOrNull(item.GatewayType),
			GatewayPort: fwHelper.Int64ValueOrNull(item.GatewayPort),
			Status:      fwHelper.StringPointerValueOrNull(item.Status),
			GatewayIP:   fwHelper.StringPointerValueOrNull(item.GatewayIP),
			RegionId:    fwHelper.StringPointerValueOrNull(item.RegionId),
			Lines:       lines,
			NeedConfirm: fwHelper.StringPointerValueOrNull(item.NeedConfirm),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoMultiPathGateways1215GatewayAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Gateways = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
