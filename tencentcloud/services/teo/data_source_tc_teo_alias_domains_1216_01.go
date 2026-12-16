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

var _ datasource.DataSourceWithConfigure = &TeoAliasDomains121601DataSource{}

// NewTeoAliasDomains121601DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoAliasDomains121601DataSource() datasource.DataSource {
	return &TeoAliasDomains121601DataSource{}
}

// TeoAliasDomains121601DataSource implements datasource.DataSource for
// tencentcloud_teo_alias_domains_1216_01.
type TeoAliasDomains121601DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoAliasDomains121601DataSourceModel maps the schema attributes.
type TeoAliasDomains121601DataSourceModel struct {
	Id           types.String `tfsdk:"id"`
	ZoneId       types.String `tfsdk:"zone_id"`
	Filters      types.List   `tfsdk:"filters"`
	AliasDomains types.List   `tfsdk:"alias_domains"`
}

// TeoAliasDomains121601FilterModel is the element type of filters.
type TeoAliasDomains121601FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoAliasDomains121601FilterAttrTypes is the object type of the filters
// elements.
var TeoAliasDomains121601FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoAliasDomains121601AliasDomainModel is the element type of
// alias_domains.
type TeoAliasDomains121601AliasDomainModel struct {
	AliasName  types.String `tfsdk:"alias_name"`
	ZoneId     types.String `tfsdk:"zone_id"`
	TargetName types.String `tfsdk:"target_name"`
	Status     types.String `tfsdk:"status"`
	ForbidMode types.Int64  `tfsdk:"forbid_mode"`
	CreatedOn  types.String `tfsdk:"created_on"`
	ModifiedOn types.String `tfsdk:"modified_on"`
}

// TeoAliasDomains121601AliasDomainAttrTypes is the object type of the
// alias_domains elements.
var TeoAliasDomains121601AliasDomainAttrTypes = map[string]attr.Type{
	"alias_name":  types.StringType,
	"zone_id":     types.StringType,
	"target_name": types.StringType,
	"status":      types.StringType,
	"forbid_mode": types.Int64Type,
	"created_on":  types.StringType,
	"modified_on": types.StringType,
}

func (d *TeoAliasDomains121601DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_alias_domains_1216_01"
}

func (d *TeoAliasDomains121601DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of alias domains.",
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
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. The upper limit of Filters.Values is 20. The detailed filter conditions are as follows: target-name: filter by target domain name; alias-name: filter by alias domain name. Fuzzy query only supports the filter field name alias-name.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Field to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter values of the field.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable fuzzy query.",
						},
					},
				},
			},
			// ---- Query outputs ----
			"alias_domains": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Detailed information list of alias domains.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"alias_name": schema.StringAttribute{
							Computed:    true,
							Description: "Alias domain name.",
						},
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Site ID.",
						},
						"target_name": schema.StringAttribute{
							Computed:    true,
							Description: "Target domain name.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Alias domain status. Valid values: active (effective); pending (deploying); conflict (reclaimed); stop (stopped).",
						},
						"forbid_mode": schema.Int64Attribute{
							Computed:    true,
							Description: "Forbid mode. Valid values: 0 (not forbidden); 11 (compliance forbidden); 14 (unfiled forbidden).",
						},
						"created_on": schema.StringAttribute{
							Computed:    true,
							Description: "Alias domain creation time.",
						},
						"modified_on": schema.StringAttribute{
							Computed:    true,
							Description: "Alias domain modification time.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoAliasDomains121601DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoAliasDomains121601DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeAliasDomainsRequest := teov20220901.NewDescribeAliasDomainsRequest()
	describeAliasDomainsRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoAliasDomains121601FilterModel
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

		describeAliasDomainsRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// alias domain list; the total count stays an internal paging detail.
	aliasDomains, err := service.DescribeTeoAliasDomains(ctx, describeAliasDomainsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO alias domains",
			fmt.Sprintf("DescribeAliasDomains failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoAliasDomains121601AliasDomainModel, 0, len(aliasDomains))
	for _, item := range aliasDomains {
		if item == nil {
			continue
		}

		items = append(items, TeoAliasDomains121601AliasDomainModel{
			AliasName:  fwHelper.StringPointerValueOrNull(item.AliasName),
			ZoneId:     fwHelper.StringPointerValueOrNull(item.ZoneId),
			TargetName: fwHelper.StringPointerValueOrNull(item.TargetName),
			Status:     fwHelper.StringPointerValueOrNull(item.Status),
			ForbidMode: fwHelper.Int64ValueOrNull(item.ForbidMode),
			CreatedOn:  fwHelper.StringPointerValueOrNull(item.CreatedOn),
			ModifiedOn: fwHelper.StringPointerValueOrNull(item.ModifiedOn),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAliasDomains121601AliasDomainAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.AliasDomains = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
