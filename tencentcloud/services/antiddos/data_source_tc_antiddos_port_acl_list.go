package antiddos

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwhelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AntiddosPortAclListDataSource{}

// NewAntiddosPortAclListDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAntiddosPortAclListDataSource() datasource.DataSource {
	return &AntiddosPortAclListDataSource{}
}

// AntiddosPortAclListDataSource implements datasource.DataSource for the
// tencentcloud_antiddos_port_acl_list data source.
type AntiddosPortAclListDataSource struct {
	fw.DataSourceWithConfigure
}

// AntiddosPortAclListDataSourceModel maps the schema attributes.
type AntiddosPortAclListDataSourceModel struct {
	FilterInstanceId types.String `tfsdk:"filter_instance_id"`
	FilterIp         types.String `tfsdk:"filter_ip"`

	Total   types.Int64 `tfsdk:"total"`
	AclList types.List  `tfsdk:"acl_list"`
}

// AntiddosPortAclListAclConfigModel is the element type of acl_list.acl_config.
type AntiddosPortAclListAclConfigModel struct {
	ForwardProtocol types.String `tfsdk:"forward_protocol"`
	DPortStart      types.Int64  `tfsdk:"d_port_start"`
	DPortEnd        types.Int64  `tfsdk:"d_port_end"`
	SPortStart      types.Int64  `tfsdk:"s_port_start"`
	SPortEnd        types.Int64  `tfsdk:"s_port_end"`
	Action          types.String `tfsdk:"action"`
	Priority        types.Int64  `tfsdk:"priority"`
}

// AntiddosPortAclListInstanceDetailModel is the element type of
// acl_list.instance_detail_list.
type AntiddosPortAclListInstanceDetailModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	EipList    types.Set    `tfsdk:"eip_list"`
}

// AntiddosPortAclListAclModel is the element type of acl_list.
type AntiddosPortAclListAclModel struct {
	AclConfig          types.List `tfsdk:"acl_config"`
	InstanceDetailList types.List `tfsdk:"instance_detail_list"`
}

// AntiddosPortAclListAclConfigAttrTypes is the object type of the acl_config
// elements.
var AntiddosPortAclListAclConfigAttrTypes = map[string]attr.Type{
	"forward_protocol": types.StringType,
	"d_port_start":     types.Int64Type,
	"d_port_end":       types.Int64Type,
	"s_port_start":     types.Int64Type,
	"s_port_end":       types.Int64Type,
	"action":           types.StringType,
	"priority":         types.Int64Type,
}

// AntiddosPortAclListInstanceDetailAttrTypes is the object type of the
// instance_detail_list elements.
var AntiddosPortAclListInstanceDetailAttrTypes = map[string]attr.Type{
	"instance_id": types.StringType,
	"eip_list":    types.SetType{ElemType: types.StringType},
}

// AntiddosPortAclListAttrTypes is the object type of the acl_list elements.
var AntiddosPortAclListAttrTypes = map[string]attr.Type{
	"acl_config": types.ListType{
		ElemType: types.ObjectType{AttrTypes: AntiddosPortAclListAclConfigAttrTypes},
	},
	"instance_detail_list": types.ListType{
		ElemType: types.ObjectType{AttrTypes: AntiddosPortAclListInstanceDetailAttrTypes},
	},
}

func (d *AntiddosPortAclListDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_antiddos_port_acl_list"
}

func (d *AntiddosPortAclListDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the port ACL strategy list of Anti-DDoS resources.",
		Attributes: map[string]schema.Attribute{
			// ---- Query inputs ----
			"filter_instance_id": schema.StringAttribute{
				Required:    true,
				Description: "Resource instance ID used for searching. Prefix wildcard search is supported, for example `bgp-*` returns the resource instances of the BGP package type.",
			},
			"filter_ip": schema.StringAttribute{
				Optional:    true,
				Description: "Resource IP used for searching.",
			},
			// ---- Query outputs: Computed ----
			"total": schema.Int64Attribute{
				Computed:    true,
				Description: "Total number of port ACL strategies matching the query.",
			},
			"acl_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Port ACL strategy list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"acl_config": schema.ListNestedAttribute{
							Computed:    true,
							Description: "ACL strategy.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"forward_protocol": schema.StringAttribute{
										Computed:    true,
										Description: "Protocol type. Valid values: `tcp`, `udp`, `all`.",
									},
									"d_port_start": schema.Int64Attribute{
										Computed:    true,
										Description: "Start of the destination port range. Valid values: 0 to 65535.",
									},
									"d_port_end": schema.Int64Attribute{
										Computed:    true,
										Description: "End of the destination port range. Valid values: 0 to 65535.",
									},
									"s_port_start": schema.Int64Attribute{
										Computed:    true,
										Description: "Start of the source port range. Valid values: 0 to 65535.",
									},
									"s_port_end": schema.Int64Attribute{
										Computed:    true,
										Description: "End of the source port range. Valid values: 0 to 65535.",
									},
									"action": schema.StringAttribute{
										Computed:    true,
										Description: "Action of the strategy. Valid values: `drop`, `transmit`, `forward`.",
									},
									"priority": schema.Int64Attribute{
										Computed:    true,
										Description: "Priority of the strategy. The smaller the number, the higher the priority and the earlier the rule is matched. Valid values: 1 to 1000.",
									},
								},
							},
						},
						"instance_detail_list": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Instance list.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"instance_id": schema.StringAttribute{
										Computed:    true,
										Description: "ID of the resource instance.",
									},
									"eip_list": schema.SetAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "IPs of the resource instance.",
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

// Read queries DescribeListPortAclList and writes the result into resp.State.
func (d *AntiddosPortAclListDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := ""
	if !config.FilterInstanceId.IsNull() && !config.FilterInstanceId.IsUnknown() {
		instanceId = config.FilterInstanceId.ValueString()
	}
	ip := ""
	if !config.FilterIp.IsNull() && !config.FilterIp.IsUnknown() {
		ip = config.FilterIp.ValueString()
	}

	service := NewAntiddosService(d.Client())
	relations, total, err := service.DescribeListPortAclListByFilter(ctx, instanceId, ip)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Anti-DDoS port ACL strategies",
			fmt.Sprintf("DescribeListPortAclList failed: %v", err),
		)
		return
	}

	// An empty AclList is a valid result: it only means nothing matched the
	// filter. A nil response never reaches this point because the service
	// layer reports it as an error.
	acls := make([]AntiddosPortAclListAclModel, 0, len(relations))
	for _, relation := range relations {
		if relation == nil {
			continue
		}

		aclConfig := make([]AntiddosPortAclListAclConfigModel, 0, 1)
		if relation.AclConfig != nil {
			aclConfig = append(aclConfig, AntiddosPortAclListAclConfigModel{
				ForwardProtocol: types.StringPointerValue(relation.AclConfig.ForwardProtocol),
				DPortStart:      fwhelper.Int64ValueFromUint(relation.AclConfig.DPortStart),
				DPortEnd:        fwhelper.Int64ValueFromUint(relation.AclConfig.DPortEnd),
				SPortStart:      fwhelper.Int64ValueFromUint(relation.AclConfig.SPortStart),
				SPortEnd:        fwhelper.Int64ValueFromUint(relation.AclConfig.SPortEnd),
				Action:          types.StringPointerValue(relation.AclConfig.Action),
				Priority:        fwhelper.Int64ValueFromUint(relation.AclConfig.Priority),
			})
		}
		aclConfigList, diags := types.ListValueFrom(ctx, types.ObjectType{
			AttrTypes: AntiddosPortAclListAclConfigAttrTypes,
		}, aclConfig)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		instanceDetails := make([]AntiddosPortAclListInstanceDetailModel, 0, len(relation.InstanceDetailList))
		for _, detail := range relation.InstanceDetailList {
			if detail == nil {
				continue
			}
			eips := make([]attr.Value, 0, len(detail.EipList))
			for _, eip := range detail.EipList {
				eips = append(eips, types.StringPointerValue(eip))
			}
			eipSet, diags := types.SetValue(types.StringType, eips)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			instanceDetails = append(instanceDetails, AntiddosPortAclListInstanceDetailModel{
				InstanceId: types.StringPointerValue(detail.InstanceId),
				EipList:    eipSet,
			})
		}
		instanceDetailList, diags := types.ListValueFrom(ctx, types.ObjectType{
			AttrTypes: AntiddosPortAclListInstanceDetailAttrTypes,
		}, instanceDetails)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		acls = append(acls, AntiddosPortAclListAclModel{
			AclConfig:          aclConfigList,
			InstanceDetailList: instanceDetailList,
		})
	}

	aclList, diags := types.ListValueFrom(ctx, types.ObjectType{
		AttrTypes: AntiddosPortAclListAttrTypes,
	}, acls)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Total = types.Int64Value(int64(total))
	config.AclList = aclList
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
