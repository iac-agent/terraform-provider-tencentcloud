package antiddos

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	antiddosv20200309 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20200309"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AntiddosPortAclListDataSource{}

// NewAntiddosPortAclListDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAntiddosPortAclListDataSource() datasource.DataSource {
	return &AntiddosPortAclListDataSource{}
}

// AntiddosPortAclListDataSource implements datasource.DataSource for
// tencentcloud_antiddos_port_acl_list.
type AntiddosPortAclListDataSource struct {
	fw.DataSourceWithConfigure
}

// AntiddosPortAclListDataSourceModel maps the schema attributes.
type AntiddosPortAclListDataSourceModel struct {
	Id               types.String `tfsdk:"id"`
	FilterInstanceId types.String `tfsdk:"filter_instance_id"`
	FilterIp         types.String `tfsdk:"filter_ip"`
	AclList          types.List   `tfsdk:"acl_list"`
}

// AntiddosPortAclListAclConfigModel is the element type of acl_list[].acl_config.
type AntiddosPortAclListAclConfigModel struct {
	ForwardProtocol types.String `tfsdk:"forward_protocol"`
	DPortStart      types.Int64  `tfsdk:"d_port_start"`
	DPortEnd        types.Int64  `tfsdk:"d_port_end"`
	SPortStart      types.Int64  `tfsdk:"s_port_start"`
	SPortEnd        types.Int64  `tfsdk:"s_port_end"`
	Action          types.String `tfsdk:"action"`
	Priority        types.Int64  `tfsdk:"priority"`
}

// AntiddosPortAclListAclConfigAttrTypes is the object type of
// acl_list[].acl_config.
var AntiddosPortAclListAclConfigAttrTypes = map[string]attr.Type{
	"forward_protocol": types.StringType,
	"d_port_start":     types.Int64Type,
	"d_port_end":       types.Int64Type,
	"s_port_start":     types.Int64Type,
	"s_port_end":       types.Int64Type,
	"action":           types.StringType,
	"priority":         types.Int64Type,
}

// AntiddosPortAclListInstanceDetailModel is the element type of
// acl_list[].instance_detail_list.
type AntiddosPortAclListInstanceDetailModel struct {
	EipList    types.List   `tfsdk:"eip_list"`
	InstanceId types.String `tfsdk:"instance_id"`
}

// AntiddosPortAclListInstanceDetailAttrTypes is the object type of
// acl_list[].instance_detail_list elements.
var AntiddosPortAclListInstanceDetailAttrTypes = map[string]attr.Type{
	"eip_list":    types.ListType{ElemType: types.StringType},
	"instance_id": types.StringType,
}

// AntiddosPortAclListItemModel is the element type of acl_list.
type AntiddosPortAclListItemModel struct {
	AclConfig          types.Object `tfsdk:"acl_config"`
	InstanceDetailList types.List   `tfsdk:"instance_detail_list"`
}

// AntiddosPortAclListItemAttrTypes is the object type of the acl_list
// elements.
var AntiddosPortAclListItemAttrTypes = map[string]attr.Type{
	"acl_config":           types.ObjectType{AttrTypes: AntiddosPortAclListAclConfigAttrTypes},
	"instance_detail_list": types.ListType{ElemType: types.ObjectType{AttrTypes: AntiddosPortAclListInstanceDetailAttrTypes}},
}

func (d *AntiddosPortAclListDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_antiddos_port_acl_list"
}

func (d *AntiddosPortAclListDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the port ACL policy list of AntiDDoS.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"filter_instance_id": schema.StringAttribute{
				Required:    true,
				Description: "Search by resource instance ID. Prefix wildcard search is supported, for example, bgp-* indicates to query resource instances of the BGP protection package type.",
			},
			"filter_ip": schema.StringAttribute{
				Optional:    true,
				Description: "Search by IP.",
			},
			// ---- Query outputs: Computed ----
			"acl_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Port ACL policy.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"acl_config": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "ACL policy.",
							Attributes: map[string]schema.Attribute{
								"forward_protocol": schema.StringAttribute{
									Computed:    true,
									Description: "Protocol type. Valid values: tcp, udp, all.",
								},
								"d_port_start": schema.Int64Attribute{
									Computed:    true,
									Description: "Start of the destination port. Value range: 0~65535.",
								},
								"d_port_end": schema.Int64Attribute{
									Computed:    true,
									Description: "End of the destination port. Value range: 0~65535.",
								},
								"s_port_start": schema.Int64Attribute{
									Computed:    true,
									Description: "Start of the source port. Value range: 0~65535.",
								},
								"s_port_end": schema.Int64Attribute{
									Computed:    true,
									Description: "End of the source port. Value range: 0~65535.",
								},
								"action": schema.StringAttribute{
									Computed:    true,
									Description: "Action. Valid values: drop, transmit, forward.",
								},
								"priority": schema.Int64Attribute{
									Computed:    true,
									Description: "Policy priority. The smaller the number, the higher the level, and the earlier the rule is matched. Value range: 1-1000.",
								},
							},
						},
						"instance_detail_list": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Instance list.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"eip_list": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "IPs of the resource instance.",
									},
									"instance_id": schema.StringAttribute{
										Computed:    true,
										Description: "ID of the resource instance.",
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
func (d *AntiddosPortAclListDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeListPortAclListRequest := antiddosv20200309.NewDescribeListPortAclListRequest()
	describeListPortAclListRequest.FilterInstanceId = fwHelper.StringPointerFromValue(config.FilterInstanceId)
	describeListPortAclListRequest.FilterIp = fwHelper.StringPointerFromValue(config.FilterIp)

	service := NewAntiddosService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// port ACL policy list; the total count stays an internal paging detail.
	aclList, err := service.DescribeAntiddosPortAclListByFilter(ctx, describeListPortAclListRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying AntiDDoS port ACL list",
			fmt.Sprintf("DescribeListPortAclList failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AntiddosPortAclListItemModel, 0, len(aclList))
	for _, item := range aclList {
		if item == nil {
			continue
		}

		aclConfig, aclConfigDiags := flattenAntiddosPortAclListAclConfig(ctx, item.AclConfig)
		resp.Diagnostics.Append(aclConfigDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		instanceDetails, instanceDetailDiags := flattenAntiddosPortAclListInstanceDetails(ctx, item.InstanceDetailList)
		resp.Diagnostics.Append(instanceDetailDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, AntiddosPortAclListItemModel{
			AclConfig:          aclConfig,
			InstanceDetailList: instanceDetails,
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AntiddosPortAclListItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.AclList = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenAntiddosPortAclListAclConfig maps the optional ACL config block; a
// nil cloud value maps to a null object.
func flattenAntiddosPortAclListAclConfig(ctx context.Context, aclConfig *antiddosv20200309.AclConfig) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics

	if aclConfig == nil {
		return types.ObjectNull(AntiddosPortAclListAclConfigAttrTypes), diags
	}

	model := AntiddosPortAclListAclConfigModel{
		ForwardProtocol: fwHelper.StringPointerValueOrNull(aclConfig.ForwardProtocol),
		DPortStart:      fwHelper.Int64ValueFromUint(aclConfig.DPortStart),
		DPortEnd:        fwHelper.Int64ValueFromUint(aclConfig.DPortEnd),
		SPortStart:      fwHelper.Int64ValueFromUint(aclConfig.SPortStart),
		SPortEnd:        fwHelper.Int64ValueFromUint(aclConfig.SPortEnd),
		Action:          fwHelper.StringPointerValueOrNull(aclConfig.Action),
		Priority:        fwHelper.Int64ValueFromUint(aclConfig.Priority),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, AntiddosPortAclListAclConfigAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenAntiddosPortAclListInstanceDetails maps the instance detail list; a
// nil cloud slice yields an empty list.
func flattenAntiddosPortAclListInstanceDetails(ctx context.Context, details []*antiddosv20200309.InstanceRelation) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics

	items := make([]AntiddosPortAclListInstanceDetailModel, 0, len(details))
	for _, detail := range details {
		if detail == nil {
			continue
		}

		eipList := fwHelper.ListFromPointers(ctx, types.StringType, detail.EipList, &diags)
		if diags.HasError() {
			return types.ListNull(types.ObjectType{AttrTypes: AntiddosPortAclListInstanceDetailAttrTypes}), diags
		}

		items = append(items, AntiddosPortAclListInstanceDetailModel{
			EipList:    eipList,
			InstanceId: fwHelper.StringPointerValueOrNull(detail.InstanceId),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AntiddosPortAclListInstanceDetailAttrTypes}, items)
	diags.Append(listDiags...)

	return list, diags
}
