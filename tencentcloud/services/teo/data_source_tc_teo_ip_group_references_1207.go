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

var _ datasource.DataSourceWithConfigure = &TeoIpGroupReferences1207DataSource{}

// NewTeoIpGroupReferences1207DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoIpGroupReferences1207DataSource() datasource.DataSource {
	return &TeoIpGroupReferences1207DataSource{}
}

// TeoIpGroupReferences1207DataSource implements datasource.DataSource for
// tencentcloud_teo_ip_group_references_1207.
type TeoIpGroupReferences1207DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoIpGroupReferences1207DataSourceModel maps the schema attributes.
type TeoIpGroupReferences1207DataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	ZoneId     types.String `tfsdk:"zone_id"`
	GroupId    types.Int64  `tfsdk:"group_id"`
	References types.List   `tfsdk:"references"`
}

// TeoIpGroupReferences1207ItemModel is the element type of references.
type TeoIpGroupReferences1207ItemModel struct {
	ZoneId        types.String `tfsdk:"zone_id"`
	EntityType    types.String `tfsdk:"entity_type"`
	EntityId      types.String `tfsdk:"entity_id"`
	EntityName    types.String `tfsdk:"entity_name"`
	SubEntityType types.String `tfsdk:"sub_entity_type"`
	SubEntityId   types.String `tfsdk:"sub_entity_id"`
	SubEntityName types.String `tfsdk:"sub_entity_name"`
}

// TeoIpGroupReferences1207ItemAttrTypes is the object type of the references
// elements.
var TeoIpGroupReferences1207ItemAttrTypes = map[string]attr.Type{
	"zone_id":         types.StringType,
	"entity_type":     types.StringType,
	"entity_id":       types.StringType,
	"entity_name":     types.StringType,
	"sub_entity_type": types.StringType,
	"sub_entity_id":   types.StringType,
	"sub_entity_name": types.StringType,
}

func (d *TeoIpGroupReferences1207DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_ip_group_references_1207"
}

func (d *TeoIpGroupReferences1207DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the reference information of an IP group.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning - it is a random token
			// generated at read time.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID.",
			},
			"group_id": schema.Int64Attribute{
				Required:    true,
				Description: "IP group ID.",
			},
			// ---- Query outputs ----
			"references": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Configuration information referencing the IP group.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Site ID.",
						},
						"entity_type": schema.StringAttribute{
							Computed:    true,
							Description: "Entity type. Enum values: WebSec.ZonePolicy: site-level protection policy; WebSec.HostPolicy: domain-level protection policy; WebSec.Template: policy template; DDoS.L4Proxy: Layer-4 proxy DDoS protection; DDoS.L3Transit: Layer-3 transit DDoS protection.",
						},
						"entity_id": schema.StringAttribute{
							Computed:    true,
							Description: "Entity identifier, whose meaning depends on EntityType: WebSec.ZonePolicy: site ID; WebSec.HostPolicy: domain name; WebSec.Template: template ID; DDoS.L4Proxy: instance ID; DDoS.L3Transit: instance ID.",
						},
						"entity_name": schema.StringAttribute{
							Computed:    true,
							Description: "Entity identifier, whose meaning depends on EntityType: WebSec.ZonePolicy: empty; WebSec.HostPolicy: empty; WebSec.Template: template name; DDoS.L4Proxy: empty; DDoS.L3Transit: empty.",
						},
						"sub_entity_type": schema.StringAttribute{
							Computed:    true,
							Description: "Sub-entity type. Enum values: WebSec.ExceptionRule: protection exception rule; WebSec.BasicAccessRule: basic access control; WebSec.PreciseMatchRule: precise match rule; WebSec.RateLimitRule: precise rate limiting; WebSec.BotCustomRule: advanced bot management - custom rule; DDoS.L4Proxy.IpAccessControl: Layer-4 proxy DDoS protection - IP blocklist and allowlist; DDoS.L3Transit.IpAccessControl: Layer-3 transit DDoS protection - IP blocklist and allowlist.",
						},
						"sub_entity_id": schema.StringAttribute{
							Computed:    true,
							Description: "Sub-entity identifier, whose meaning depends on SubEntityType: WebSec.ExceptionRule: rule ID; WebSec.BasicAccessRule: rule ID; WebSec.PreciseMatchRule: rule ID; WebSec.RateLimitRule: rule ID; WebSec.BotCustomRule: rule ID; DDoS.L4Proxy.IpAccessControl: empty; DDoS.L3Transit.IpAccessControl: empty. EntityType and SubEntityType are in a corresponding relationship, and different EntityType supports different SubEntityType. WebSec.ZonePolicy, WebSec.HostPolicy and WebSec.Template support the following SubEntityType: WebSec.ExceptionRule; WebSec.BasicAccessRule; WebSec.PreciseMatchRule; WebSec.RateLimitRule; WebSec.BotCustomRule. DDoS.L4Proxy supports the following SubEntityType: DDoS.L4Proxy.IpAccessControl. DDoS.L3Transit supports the following SubEntityType: DDoS.L3Transit.IpAccessControl.",
						},
						"sub_entity_name": schema.StringAttribute{
							Computed:    true,
							Description: "Sub-entity name, whose meaning depends on SubEntityType: WebSec.ExceptionRule: rule name; WebSec.BasicAccessRule: rule name; WebSec.PreciseMatchRule: rule name; WebSec.RateLimitRule: rule name; WebSec.BotCustomRule: rule name; DDoS.L4Proxy.IpAccessControl: rule name, where block means blocklist and allow means allowlist; DDoS.L3Transit.IpAccessControl: rule name, where block means blocklist and allow means allowlist.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoIpGroupReferences1207DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoIpGroupReferences1207DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeIpGroupReferencesRequest := teov20220901.NewDescribeIPGroupReferencesRequest()
	describeIpGroupReferencesRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)
	describeIpGroupReferencesRequest.GroupId = fwHelper.Int64PointerFromValue(config.GroupId)

	service := NewTeoService(d.Client())

	references, err := service.DescribeTeoIpGroupReferences1207(ctx, describeIpGroupReferencesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO IP group references",
			fmt.Sprintf("DescribeIPGroupReferences failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoIpGroupReferences1207ItemModel, 0, len(references))
	for _, item := range references {
		if item == nil {
			continue
		}

		items = append(items, TeoIpGroupReferences1207ItemModel{
			ZoneId:        types.StringPointerValue(item.ZoneId),
			EntityType:    types.StringPointerValue(item.EntityType),
			EntityId:      types.StringPointerValue(item.EntityId),
			EntityName:    types.StringPointerValue(item.EntityName),
			SubEntityType: types.StringPointerValue(item.SubEntityType),
			SubEntityId:   types.StringPointerValue(item.SubEntityId),
			SubEntityName: types.StringPointerValue(item.SubEntityName),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoIpGroupReferences1207ItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.References = list

	// The state id is a random token.
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
