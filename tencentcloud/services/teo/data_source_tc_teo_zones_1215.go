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

var _ datasource.DataSourceWithConfigure = &TeoZones1215DataSource{}

// NewTeoZones1215DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoZones1215DataSource() datasource.DataSource {
	return &TeoZones1215DataSource{}
}

// TeoZones1215DataSource implements datasource.DataSource for
// tencentcloud_teo_zones_1215.
type TeoZones1215DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoZones1215DataSourceModel maps the schema attributes.
type TeoZones1215DataSourceModel struct {
	Id      types.String `tfsdk:"id"`
	Filters types.List   `tfsdk:"filters"`
	Zones   types.List   `tfsdk:"zones"`
}

// TeoZones1215FilterModel is the element type of filters.
type TeoZones1215FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoZones1215FilterAttrTypes is the object type of the filters elements.
var TeoZones1215FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoZones1215TagModel is the element type of zones[].tags.
type TeoZones1215TagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// TeoZones1215TagAttrTypes is the object type of the tags elements.
var TeoZones1215TagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// TeoZones1215SvModel is the element type of zones[].resources[].sv.
type TeoZones1215SvModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// TeoZones1215SvAttrTypes is the object type of the sv elements.
var TeoZones1215SvAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

// TeoZones1215ResourceModel is the element type of zones[].resources.
type TeoZones1215ResourceModel struct {
	Id            types.String `tfsdk:"id"`
	PayMode       types.Int64  `tfsdk:"pay_mode"`
	CreateTime    types.String `tfsdk:"create_time"`
	EnableTime    types.String `tfsdk:"enable_time"`
	ExpireTime    types.String `tfsdk:"expire_time"`
	Status        types.String `tfsdk:"status"`
	Sv            types.List   `tfsdk:"sv"`
	AutoRenewFlag types.Int64  `tfsdk:"auto_renew_flag"`
	PlanId        types.String `tfsdk:"plan_id"`
	Area          types.String `tfsdk:"area"`
}

// TeoZones1215ResourceAttrTypes is the object type of the resources elements.
var TeoZones1215ResourceAttrTypes = map[string]attr.Type{
	"id":              types.StringType,
	"pay_mode":        types.Int64Type,
	"create_time":     types.StringType,
	"enable_time":     types.StringType,
	"expire_time":     types.StringType,
	"status":          types.StringType,
	"sv":              types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones1215SvAttrTypes}},
	"auto_renew_flag": types.Int64Type,
	"plan_id":         types.StringType,
	"area":            types.StringType,
}

// TeoZones1215ZoneModel is the element type of zones.
type TeoZones1215ZoneModel struct {
	ZoneId              types.String `tfsdk:"zone_id"`
	ZoneName            types.String `tfsdk:"zone_name"`
	OriginalNameServers types.List   `tfsdk:"original_name_servers"`
	NameServers         types.List   `tfsdk:"name_servers"`
	Status              types.String `tfsdk:"status"`
	Type                types.String `tfsdk:"type"`
	Paused              types.Bool   `tfsdk:"paused"`
	CnameSpeedUp        types.String `tfsdk:"cname_speed_up"`
	CnameStatus         types.String `tfsdk:"cname_status"`
	Tags                types.List   `tfsdk:"tags"`
	Resources           types.List   `tfsdk:"resources"`
	CreatedOn           types.String `tfsdk:"created_on"`
	ModifiedOn          types.String `tfsdk:"modified_on"`
	Area                types.String `tfsdk:"area"`
}

// TeoZones1215ZoneAttrTypes is the object type of the zones elements.
var TeoZones1215ZoneAttrTypes = map[string]attr.Type{
	"zone_id":               types.StringType,
	"zone_name":             types.StringType,
	"original_name_servers": types.ListType{ElemType: types.StringType},
	"name_servers":          types.ListType{ElemType: types.StringType},
	"status":                types.StringType,
	"type":                  types.StringType,
	"paused":                types.BoolType,
	"cname_speed_up":        types.StringType,
	"cname_status":          types.StringType,
	"tags":                  types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones1215TagAttrTypes}},
	"resources":             types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones1215ResourceAttrTypes}},
	"created_on":            types.StringType,
	"modified_on":           types.StringType,
	"area":                  types.StringType,
}

func (d *TeoZones1215DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_zones_1215"
}

func (d *TeoZones1215DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TEO zones.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Query condition filters, a complex type.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Filter field name. Supported fields are as follows: name: site name; status: site status; tagKey: tag key; tagValue: tag value.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter field values.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable fuzzy query. Only the field named name is supported for fuzzy query. When fuzzy query is enabled, the length of Values is at most 1. Default value: false.",
						},
					},
				},
			},
			"zones": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Site details list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Site ID.",
						},
						"zone_name": schema.StringAttribute{
							Computed:    true,
							Description: "Site name.",
						},
						"original_name_servers": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "NS list currently used by the site.",
						},
						"name_servers": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "NS list assigned by Tencent Cloud.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Site status. Valid values: active: NS switched; pending: NS not switched; moved: NS moved away; deactivated: banned.",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "Site access method. Valid values: full: NS access; partial: CNAME access.",
						},
						"paused": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether the site is disabled.",
						},
						"cname_speed_up": schema.StringAttribute{
							Computed:    true,
							Description: "Whether CNAME acceleration is enabled. Valid values: enabled: enabled; disabled: disabled.",
						},
						"cname_status": schema.StringAttribute{
							Computed:    true,
							Description: "CNAME access status. Valid values: finished: site verified; pending: site being verified.",
						},
						"tags": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Resource tag list.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag_key": schema.StringAttribute{
										Computed:    true,
										Description: "Tag key. Note: This field may return null, indicating that no valid value can be obtained.",
									},
									"tag_value": schema.StringAttribute{
										Computed:    true,
										Description: "Tag value. Note: This field may return null, indicating that no valid value can be obtained.",
									},
								},
							},
						},
						"resources": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Billing resource list.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Computed:    true,
										Description: "Resource ID.",
									},
									"pay_mode": schema.Int64Attribute{
										Computed:    true,
										Description: "Billing mode. Valid values: 0: pay-as-you-go.",
									},
									"create_time": schema.StringAttribute{
										Computed:    true,
										Description: "Creation time.",
									},
									"enable_time": schema.StringAttribute{
										Computed:    true,
										Description: "Effective time.",
									},
									"expire_time": schema.StringAttribute{
										Computed:    true,
										Description: "Expiration time.",
									},
									"status": schema.StringAttribute{
										Computed:    true,
										Description: "Plan status. Valid values: normal: normal; isolated: isolated; destroyed: destroyed.",
									},
									"sv": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Pricing query parameters.",
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"key": schema.StringAttribute{
													Computed:    true,
													Description: "Pricing query parameter key.",
												},
												"value": schema.StringAttribute{
													Computed:    true,
													Description: "Pricing query parameter value.",
												},
											},
										},
									},
									"auto_renew_flag": schema.Int64Attribute{
										Computed:    true,
										Description: "Whether to enable auto-renewal. Valid values: 0: default status; 1: enable auto-renewal; 2: disable auto-renewal.",
									},
									"plan_id": schema.StringAttribute{
										Computed:    true,
										Description: "Resource ID associated with the plan.",
									},
									"area": schema.StringAttribute{
										Computed:    true,
										Description: "Region. Valid values: mainland: Chinese mainland; overseas: overseas.",
									},
								},
							},
						},
						"created_on": schema.StringAttribute{
							Computed:    true,
							Description: "Site creation time.",
						},
						"modified_on": schema.StringAttribute{
							Computed:    true,
							Description: "Site modification time.",
						},
						"area": schema.StringAttribute{
							Computed:    true,
							Description: "Site access region. Valid values: global: global; mainland: Chinese mainland; overseas: overseas region.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoZones1215DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoZones1215DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeZonesRequest := teov20220901.NewDescribeZonesRequest()
	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoZones1215FilterModel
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

		describeZonesRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// zone list; the total count stays an internal paging detail.
	zones, err := service.DescribeTeoZones(ctx, describeZonesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO zones",
			fmt.Sprintf("DescribeZones failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoZones1215ZoneModel, 0, len(zones))
	for _, item := range zones {
		if item == nil {
			continue
		}

		zone, diags := flattenTeoZones1215Zone(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, zone)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones1215ZoneAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Zones = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoZones1215Zone maps one SDK zone into its model.
func flattenTeoZones1215Zone(ctx context.Context, zone *teov20220901.Zone) (model TeoZones1215ZoneModel, diags diag.Diagnostics) {
	tags := make([]TeoZones1215TagModel, 0, len(zone.Tags))
	for _, tag := range zone.Tags {
		if tag == nil {
			continue
		}

		tags = append(tags, TeoZones1215TagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
	}

	tagList, tagDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones1215TagAttrTypes}, tags)
	diags.Append(tagDiags...)
	if diags.HasError() {
		return
	}

	resources := make([]TeoZones1215ResourceModel, 0, len(zone.Resources))
	for _, resource := range zone.Resources {
		if resource == nil {
			continue
		}

		svs := make([]TeoZones1215SvModel, 0, len(resource.Sv))
		for _, sv := range resource.Sv {
			if sv == nil {
				continue
			}

			svs = append(svs, TeoZones1215SvModel{
				Key:   fwHelper.StringPointerValueOrNull(sv.Key),
				Value: fwHelper.StringPointerValueOrNull(sv.Value),
			})
		}

		svList, svDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones1215SvAttrTypes}, svs)
		diags.Append(svDiags...)
		if diags.HasError() {
			return
		}

		resources = append(resources, TeoZones1215ResourceModel{
			Id:            fwHelper.StringPointerValueOrNull(resource.Id),
			PayMode:       fwHelper.Int64ValueOrNull(resource.PayMode),
			CreateTime:    fwHelper.StringPointerValueOrNull(resource.CreateTime),
			EnableTime:    fwHelper.StringPointerValueOrNull(resource.EnableTime),
			ExpireTime:    fwHelper.StringPointerValueOrNull(resource.ExpireTime),
			Status:        fwHelper.StringPointerValueOrNull(resource.Status),
			Sv:            svList,
			AutoRenewFlag: fwHelper.Int64ValueOrNull(resource.AutoRenewFlag),
			PlanId:        fwHelper.StringPointerValueOrNull(resource.PlanId),
			Area:          fwHelper.StringPointerValueOrNull(resource.Area),
		})
	}

	resourceList, resourceDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones1215ResourceAttrTypes}, resources)
	diags.Append(resourceDiags...)
	if diags.HasError() {
		return
	}

	model = TeoZones1215ZoneModel{
		ZoneId:              fwHelper.StringPointerValueOrNull(zone.ZoneId),
		ZoneName:            fwHelper.StringPointerValueOrNull(zone.ZoneName),
		OriginalNameServers: fwHelper.ListFromPointers(ctx, types.StringType, zone.OriginalNameServers, &diags),
		NameServers:         fwHelper.ListFromPointers(ctx, types.StringType, zone.NameServers, &diags),
		Status:              fwHelper.StringPointerValueOrNull(zone.Status),
		Type:                fwHelper.StringPointerValueOrNull(zone.Type),
		Paused:              fwHelper.BoolValueOrNull(zone.Paused),
		CnameSpeedUp:        fwHelper.StringPointerValueOrNull(zone.CnameSpeedUp),
		CnameStatus:         fwHelper.StringPointerValueOrNull(zone.CnameStatus),
		Tags:                tagList,
		Resources:           resourceList,
		CreatedOn:           fwHelper.StringPointerValueOrNull(zone.CreatedOn),
		ModifiedOn:          fwHelper.StringPointerValueOrNull(zone.ModifiedOn),
		Area:                fwHelper.StringPointerValueOrNull(zone.Area),
	}
	if diags.HasError() {
		return
	}

	return
}
