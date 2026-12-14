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

var _ datasource.DataSourceWithConfigure = &TeoCustomErrorPages1214DataSource{}

// NewTeoCustomErrorPages1214DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoCustomErrorPages1214DataSource() datasource.DataSource {
	return &TeoCustomErrorPages1214DataSource{}
}

// TeoCustomErrorPages1214DataSource implements datasource.DataSource for
// tencentcloud_teo_custom_error_pages_1214.
type TeoCustomErrorPages1214DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoCustomErrorPages1214DataSourceModel maps the schema attributes.
type TeoCustomErrorPages1214DataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	ZoneId     types.String `tfsdk:"zone_id"`
	Filters    types.List   `tfsdk:"filters"`
	ErrorPages types.List   `tfsdk:"error_pages"`
}

// TeoCustomErrorPages1214FilterModel is the element type of filters.
type TeoCustomErrorPages1214FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoCustomErrorPages1214FilterAttrTypes is the object type of the filters
// elements.
var TeoCustomErrorPages1214FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoCustomErrorPages1214ReferenceModel is the element type of
// error_pages[].references.
type TeoCustomErrorPages1214ReferenceModel struct {
	BusinessId types.String `tfsdk:"business_id"`
}

// TeoCustomErrorPages1214ReferenceAttrTypes is the object type of the
// error_pages[].references elements.
var TeoCustomErrorPages1214ReferenceAttrTypes = map[string]attr.Type{
	"business_id": types.StringType,
}

// TeoCustomErrorPages1214ErrorPageModel is the element type of error_pages.
type TeoCustomErrorPages1214ErrorPageModel struct {
	PageId      types.String `tfsdk:"page_id"`
	ZoneId      types.String `tfsdk:"zone_id"`
	Name        types.String `tfsdk:"name"`
	ContentType types.String `tfsdk:"content_type"`
	Description types.String `tfsdk:"description"`
	Content     types.String `tfsdk:"content"`
	References  types.List   `tfsdk:"references"`
}

// TeoCustomErrorPages1214ErrorPageAttrTypes is the object type of the
// error_pages elements.
var TeoCustomErrorPages1214ErrorPageAttrTypes = map[string]attr.Type{
	"page_id":      types.StringType,
	"zone_id":      types.StringType,
	"name":         types.StringType,
	"content_type": types.StringType,
	"description":  types.StringType,
	"content":      types.StringType,
	"references":   types.ListType{ElemType: types.ObjectType{AttrTypes: TeoCustomErrorPages1214ReferenceAttrTypes}},
}

func (d *TeoCustomErrorPages1214DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_custom_error_pages_1214"
}

func (d *TeoCustomErrorPages1214DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of custom error pages.",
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
				Description: "Filter conditions. The upper limit of Filters.Values is 20. The detailed filter conditions are as follows: page-id: filter by page ID; name: filter by page name; description: filter by page description; content-type: filter by page type.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Field to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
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
			"error_pages": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of custom error page data.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"page_id": schema.StringAttribute{
							Computed:    true,
							Description: "Custom error page ID.",
						},
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Site ID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Custom error page name.",
						},
						"content_type": schema.StringAttribute{
							Computed:    true,
							Description: "Custom error page type.",
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Custom error page description.",
						},
						"content": schema.StringAttribute{
							Computed:    true,
							Description: "Custom error page content.",
						},
						"references": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Custom error page references.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"business_id": schema.StringAttribute{
										Computed:    true,
										Description: "Business ID of the reference, such as the ID of a custom interception rule.",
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
func (d *TeoCustomErrorPages1214DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoCustomErrorPages1214DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCustomErrorPagesRequest := teov20220901.NewDescribeCustomErrorPagesRequest()
	if !config.ZoneId.IsNull() && !config.ZoneId.IsUnknown() {
		describeCustomErrorPagesRequest.ZoneId = config.ZoneId.ValueStringPointer()
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoCustomErrorPages1214FilterModel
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

		describeCustomErrorPagesRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// custom error page list; the total count stays an internal paging detail.
	errorPages, err := service.DescribeTeoCustomErrorPages(ctx, describeCustomErrorPagesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO custom error pages",
			fmt.Sprintf("DescribeCustomErrorPages failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoCustomErrorPages1214ErrorPageModel, 0, len(errorPages))
	for _, item := range errorPages {
		if item == nil {
			continue
		}

		references := make([]TeoCustomErrorPages1214ReferenceModel, 0, len(item.References))
		for _, reference := range item.References {
			if reference == nil {
				continue
			}

			references = append(references, TeoCustomErrorPages1214ReferenceModel{
				BusinessId: fwHelper.StringPointerValueOrNull(reference.BusinessId),
			})
		}

		referenceList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoCustomErrorPages1214ReferenceAttrTypes}, references)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, TeoCustomErrorPages1214ErrorPageModel{
			PageId:      fwHelper.StringPointerValueOrNull(item.PageId),
			ZoneId:      fwHelper.StringPointerValueOrNull(item.ZoneId),
			Name:        fwHelper.StringPointerValueOrNull(item.Name),
			ContentType: fwHelper.StringPointerValueOrNull(item.ContentType),
			Description: fwHelper.StringPointerValueOrNull(item.Description),
			Content:     fwHelper.StringPointerValueOrNull(item.Content),
			References:  referenceList,
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoCustomErrorPages1214ErrorPageAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.ErrorPages = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
