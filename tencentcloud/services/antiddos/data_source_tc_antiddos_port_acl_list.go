package antiddos

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	antiddos "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20200309"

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

// AntiddosPortAclListItemModel is the element type of acl_list.
type AntiddosPortAclListItemModel struct {
	AclConfig          types.List `tfsdk:"acl_config"`
	InstanceDetailList types.List `tfsdk:"instance_detail_list"`
}

// AntiddosPortAclListAclConfigModel is the element type of
// acl_list[].acl_config.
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
// acl_list[].instance_detail_list.
type AntiddosPortAclListInstanceDetailModel struct {
	EipList    types.List   `tfsdk:"eip_list"`
	InstanceId types.String `tfsdk:"instance_id"`
}

// AntiddosPortAclListAclConfigAttrTypes is the object type of the
// acl_list[].acl_config elements.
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
// acl_list[].instance_detail_list elements.
var AntiddosPortAclListInstanceDetailAttrTypes = map[string]attr.Type{
	"eip_list":    types.ListType{ElemType: types.StringType},
	"instance_id": types.StringType,
}

// AntiddosPortAclListItemAttrTypes is the object type of the acl_list
// elements.
var AntiddosPortAclListItemAttrTypes = map[string]attr.Type{
	"acl_config":           types.ListType{ElemType: types.ObjectType{AttrTypes: AntiddosPortAclListAclConfigAttrTypes}},
	"instance_detail_list": types.ListType{ElemType: types.ObjectType{AttrTypes: AntiddosPortAclListInstanceDetailAttrTypes}},
}

func (d *AntiddosPortAclListDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_antiddos_port_acl_list"
}

func (d *AntiddosPortAclListDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the port ACL policy list of Anti-DDoS (DDoS protection) resources.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"filter_instance_id": schema.StringAttribute{
				Required:    true,
				Description: "Anti-DDoS instance ID filter. For example, you can filter the Anti-DDoS Advanced instance ID by `bgpip-00000001`.",
			},
			"filter_ip": schema.StringAttribute{
				Optional:    true,
				Description: "Specifies a blocklist/allowlist IP.",
			},
			// ---- Query outputs: Computed ----
			"acl_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Port ACL policy list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"acl_config": schema.ListNestedAttribute{
							Computed:    true,
							Description: "ACL policy.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"forward_protocol": schema.StringAttribute{
										Computed:    true,
										Description: "Forwarding protocol. Valid values: `TCP` `UDP` ].",
									},
									"d_port_start": schema.Int64Attribute{
										Computed:    true,
										Description: "Start of the destination port range. Value range: 0-65535.",
									},
									"d_port_end": schema.Int64Attribute{
										Computed:    true,
										Description: "End of the destination port range. Value range: 0-65535.",
									},
									"s_port_start": schema.Int64Attribute{
										Computed:    true,
										Description: "Start of the source port range. Value range: 0-65535.",
									},
									"s_port_end": schema.Int64Attribute{
										Computed:    true,
										Description: "End of the source port range. Value range: 0-65535.",
									},
									"action": schema.StringAttribute{
										Computed:    true,
										Description: "Action of limiting request frequency. Valid values: `alg` (limit request frequency via verification codes) and `drop`(drop requests).",
									},
									"priority": schema.Int64Attribute{
										Computed:    true,
										Description: "Policy priority. The smaller the number, the higher the priority, so the rule is matched earlier. Value range: 1-1000.",
									},
								},
							},
						},
						"instance_detail_list": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Anti-DDoS instance configured.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"eip_list": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Instance IP.",
									},
									"instance_id": schema.StringAttribute{
										Computed:    true,
										Description: "Anti-DDoS instance ID.",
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

	describeListPortAclListRequest := antiddos.NewDescribeListPortAclListRequest()
	describeListPortAclListRequest.FilterInstanceId = fwHelper.StringPointerFromValue(config.FilterInstanceId)
	describeListPortAclListRequest.FilterIp = fwHelper.StringPointerFromValue(config.FilterIp)

	service := NewAntiddosService(d.Client())

	// The service method loops through every page internally and returns the
	// full ACL policy list; the page knobs and the total count stay internal.
	aclRelations, err := service.DescribePortAclList(ctx, describeListPortAclListRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Anti-DDoS port ACL policies",
			fmt.Sprintf("DescribeListPortAclList failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AntiddosPortAclListItemModel, 0, len(aclRelations))
	for _, relation := range aclRelations {
		if relation == nil {
			continue
		}

		aclConfigs := make([]AntiddosPortAclListAclConfigModel, 0, 1)
		if relation.AclConfig != nil {
			aclConfigs = append(aclConfigs, AntiddosPortAclListAclConfigModel{
				ForwardProtocol: fwHelper.StringPointerValueOrNull(relation.AclConfig.ForwardProtocol),
				DPortStart:      fwHelper.Int64ValueFromUint(relation.AclConfig.DPortStart),
				DPortEnd:        fwHelper.Int64ValueFromUint(relation.AclConfig.DPortEnd),
				SPortStart:      fwHelper.Int64ValueFromUint(relation.AclConfig.SPortStart),
				SPortEnd:        fwHelper.Int64ValueFromUint(relation.AclConfig.SPortEnd),
				Action:          fwHelper.StringPointerValueOrNull(relation.AclConfig.Action),
				Priority:        fwHelper.Int64ValueFromUint(relation.AclConfig.Priority),
			})
		}

		aclConfigList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AntiddosPortAclListAclConfigAttrTypes}, aclConfigs)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		instanceDetails := make([]AntiddosPortAclListInstanceDetailModel, 0, len(relation.InstanceDetailList))
		for _, instanceRelation := range relation.InstanceDetailList {
			if instanceRelation == nil {
				continue
			}

			instanceDetails = append(instanceDetails, AntiddosPortAclListInstanceDetailModel{
				EipList:    fwHelper.ListFromPointers[string](ctx, types.StringType, instanceRelation.EipList, &resp.Diagnostics),
				InstanceId: fwHelper.StringPointerValueOrNull(instanceRelation.InstanceId),
			})
		}
		if resp.Diagnostics.HasError() {
			return
		}

		instanceDetailList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AntiddosPortAclListInstanceDetailAttrTypes}, instanceDetails)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, AntiddosPortAclListItemModel{
			AclConfig:          aclConfigList,
			InstanceDetailList: instanceDetailList,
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
