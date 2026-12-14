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

var _ datasource.DataSourceWithConfigure = &TeoCustomGroups1207DataSource{}

// NewTeoCustomGroups1207DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoCustomGroups1207DataSource() datasource.DataSource {
	return &TeoCustomGroups1207DataSource{}
}

// TeoCustomGroups1207DataSource implements datasource.DataSource for
// tencentcloud_teo_custom_groups_1207.
type TeoCustomGroups1207DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoCustomGroups1207DataSourceModel maps the schema attributes.
type TeoCustomGroups1207DataSourceModel struct {
	Id           types.String `tfsdk:"id"`
	ZoneId       types.String `tfsdk:"zone_id"`
	GroupTypes   types.List   `tfsdk:"group_types"`
	CustomGroups types.List   `tfsdk:"custom_groups"`
}

// TeoCustomGroups1207GroupItemModel is the element type of
// custom_groups[].group_items.
type TeoCustomGroups1207GroupItemModel struct {
	Content  types.String `tfsdk:"content"`
	ItemType types.String `tfsdk:"item_type"`
}

// TeoCustomGroups1207GroupItemAttrTypes is the object type of the
// custom_groups[].group_items elements.
var TeoCustomGroups1207GroupItemAttrTypes = map[string]attr.Type{
	"content":   types.StringType,
	"item_type": types.StringType,
}

// TeoCustomGroups1207CustomGroupModel is the element type of custom_groups.
type TeoCustomGroups1207CustomGroupModel struct {
	GroupId             types.String `tfsdk:"group_id"`
	GroupName           types.String `tfsdk:"group_name"`
	GroupType           types.String `tfsdk:"group_type"`
	GroupItems          types.List   `tfsdk:"group_items"`
	GroupItemTotalCount types.Int64  `tfsdk:"group_item_total_count"`
	RefCount            types.Int64  `tfsdk:"ref_count"`
}

// TeoCustomGroups1207CustomGroupAttrTypes is the object type of the
// custom_groups elements.
var TeoCustomGroups1207CustomGroupAttrTypes = map[string]attr.Type{
	"group_id":               types.StringType,
	"group_name":             types.StringType,
	"group_type":             types.StringType,
	"group_items":            types.ListType{ElemType: types.ObjectType{AttrTypes: TeoCustomGroups1207GroupItemAttrTypes}},
	"group_item_total_count": types.Int64Type,
	"ref_count":              types.Int64Type,
}

func (d *TeoCustomGroups1207DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_custom_groups_1207"
}

func (d *TeoCustomGroups1207DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of custom groups.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID.",
			},
			"group_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Custom group type list. If this parameter is not specified, the list of all types is queried.",
			},
			"custom_groups": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Custom group list that meets the type list condition.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"group_id": schema.StringAttribute{
							Computed:    true,
							Description: "Unique identifier ID of the custom group.",
						},
						"group_name": schema.StringAttribute{
							Computed:    true,
							Description: "Custom group name.",
						},
						"group_type": schema.StringAttribute{
							Computed:    true,
							Description: "Custom group type. Valid values: TLSFingerprint (TLS fingerprint group), UA (UA group), Referer (Referer group).",
						},
						"group_items": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Custom group item list.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"content": schema.StringAttribute{
										Computed:    true,
										Description: "Item content.",
									},
									"item_type": schema.StringAttribute{
										Computed:    true,
										Description: "Item type. Valid values: JA3 (JA3 fingerprint, available only when the GroupType of the group is TLSFingerprint), JA4 (JA4 fingerprint, available only when the GroupType of the group is TLSFingerprint), UA (UA value, available only when the GroupType of the group is UA), Referer (Referer value, available only when the GroupType of the group is Referer).",
									},
								},
							},
						},
						"group_item_total_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Total number of custom group items.",
						},
						"ref_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of times the custom group is referenced.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoCustomGroups1207DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoCustomGroups1207DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCustomGroupsRequest := teov20220901.NewDescribeCustomGroupsRequest()
	if !config.ZoneId.IsNull() && !config.ZoneId.IsUnknown() {
		describeCustomGroupsRequest.ZoneId = config.ZoneId.ValueStringPointer()
	}

	describeCustomGroupsRequest.GroupTypes = fwHelper.PointersFromList[string](ctx, config.GroupTypes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// custom group list; the total count stays an internal paging detail.
	customGroups, err := service.DescribeTeoCustomGroups(ctx, describeCustomGroupsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO custom groups",
			fmt.Sprintf("DescribeCustomGroups failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoCustomGroups1207CustomGroupModel, 0, len(customGroups))
	for _, item := range customGroups {
		if item == nil {
			continue
		}

		groupItems := make([]TeoCustomGroups1207GroupItemModel, 0, len(item.GroupItems))
		for _, groupItem := range item.GroupItems {
			if groupItem == nil {
				continue
			}

			groupItems = append(groupItems, TeoCustomGroups1207GroupItemModel{
				Content:  fwHelper.StringPointerValueOrNull(groupItem.Content),
				ItemType: fwHelper.StringPointerValueOrNull(groupItem.ItemType),
			})
		}

		groupItemList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoCustomGroups1207GroupItemAttrTypes}, groupItems)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, TeoCustomGroups1207CustomGroupModel{
			GroupId:             fwHelper.StringPointerValueOrNull(item.GroupId),
			GroupName:           fwHelper.StringPointerValueOrNull(item.GroupName),
			GroupType:           fwHelper.StringPointerValueOrNull(item.GroupType),
			GroupItems:          groupItemList,
			GroupItemTotalCount: fwHelper.Int64ValueOrNull(item.GroupItemTotalCount),
			RefCount:            fwHelper.Int64ValueOrNull(item.RefCount),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoCustomGroups1207CustomGroupAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.CustomGroups = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
