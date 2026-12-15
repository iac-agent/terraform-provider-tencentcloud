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

var _ datasource.DataSourceWithConfigure = &TeoCustomErrorPages1215DataSource{}

// NewTeoCustomErrorPages1215DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoCustomErrorPages1215DataSource() datasource.DataSource {
	return &TeoCustomErrorPages1215DataSource{}
}

// TeoCustomErrorPages1215DataSource implements datasource.DataSource for
// tencentcloud_teo_custom_error_pages_1215.
type TeoCustomErrorPages1215DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoCustomErrorPages1215DataSourceModel maps the schema attributes.
type TeoCustomErrorPages1215DataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	ZoneId     types.String `tfsdk:"zone_id"`
	Filters    types.List   `tfsdk:"filters"`
	ErrorPages types.List   `tfsdk:"error_pages"`
}

// TeoCustomErrorPages1215FilterModel is the element type of filters.
type TeoCustomErrorPages1215FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoCustomErrorPages1215FilterAttrTypes is the object type of the filters
// elements.
var TeoCustomErrorPages1215FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoCustomErrorPages1215ReferenceModel is the element type of
// error_pages[].references.
type TeoCustomErrorPages1215ReferenceModel struct {
	BusinessId types.String `tfsdk:"business_id"`
}

// TeoCustomErrorPages1215ReferenceAttrTypes is the object type of the
// error_pages[].references elements.
var TeoCustomErrorPages1215ReferenceAttrTypes = map[string]attr.Type{
	"business_id": types.StringType,
}

// TeoCustomErrorPages1215ErrorPageModel is the element type of error_pages.
type TeoCustomErrorPages1215ErrorPageModel struct {
	PageId      types.String `tfsdk:"page_id"`
	ZoneId      types.String `tfsdk:"zone_id"`
	Name        types.String `tfsdk:"name"`
	ContentType types.String `tfsdk:"content_type"`
	Description types.String `tfsdk:"description"`
	Content     types.String `tfsdk:"content"`
	References  types.List   `tfsdk:"references"`
}

// TeoCustomErrorPages1215ErrorPageAttrTypes is the object type of the
// error_pages elements.
var TeoCustomErrorPages1215ErrorPageAttrTypes = map[string]attr.Type{
	"page_id":      types.StringType,
	"zone_id":      types.StringType,
	"name":         types.StringType,
	"content_type": types.StringType,
	"description":  types.StringType,
	"content":      types.StringType,
	"references":   types.ListType{ElemType: types.ObjectType{AttrTypes: TeoCustomErrorPages1215ReferenceAttrTypes}},
}

func (d *TeoCustomErrorPages1215DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_custom_error_pages_1215"
}

func (d *TeoCustomErrorPages1215DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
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
				Description: "Filter conditions. The upper limit of Filters.Values is 20. The detailed filter condition Name values are as follows: page-id: filter by page ID; name: filter by page name; description: filter by page description; content-type: filter by page type.",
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
										Description: "The referenced business ID, such as the custom block rule ID.",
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
func (d *TeoCustomErrorPages1215DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoCustomErrorPages1215DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCustomErrorPagesRequest := teov20220901.NewDescribeCustomErrorPagesRequest()
	describeCustomErrorPagesRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoCustomErrorPages1215FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		advancedFilters := make([]*teov20220901.AdvancedFilter, 0, len(filters))
		for i := range filters {
			advancedFilter := &teov20220901.AdvancedFilter{
				Name: filters[i].Name.ValueStringPointer(),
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
	items := make([]TeoCustomErrorPages1215ErrorPageModel, 0, len(errorPages))
	for _, item := range errorPages {
		if item == nil {
			continue
		}

		errorPage, diags := flattenTeoCustomErrorPages1215ErrorPage(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, errorPage)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoCustomErrorPages1215ErrorPageAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.ErrorPages = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoCustomErrorPages1215ErrorPage maps one SDK custom error page into
// its model.
func flattenTeoCustomErrorPages1215ErrorPage(ctx context.Context, errorPage *teov20220901.CustomErrorPage) (model TeoCustomErrorPages1215ErrorPageModel, diags diag.Diagnostics) {
	references := make([]TeoCustomErrorPages1215ReferenceModel, 0, len(errorPage.References))
	for _, reference := range errorPage.References {
		if reference == nil {
			continue
		}

		references = append(references, TeoCustomErrorPages1215ReferenceModel{
			BusinessId: fwHelper.StringPointerValueOrNull(reference.BusinessId),
		})
	}

	referenceList, referenceDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoCustomErrorPages1215ReferenceAttrTypes}, references)
	diags.Append(referenceDiags...)
	if diags.HasError() {
		return
	}

	model = TeoCustomErrorPages1215ErrorPageModel{
		PageId:      fwHelper.StringPointerValueOrNull(errorPage.PageId),
		ZoneId:      fwHelper.StringPointerValueOrNull(errorPage.ZoneId),
		Name:        fwHelper.StringPointerValueOrNull(errorPage.Name),
		ContentType: fwHelper.StringPointerValueOrNull(errorPage.ContentType),
		Description: fwHelper.StringPointerValueOrNull(errorPage.Description),
		Content:     fwHelper.StringPointerValueOrNull(errorPage.Content),
		References:  referenceList,
	}

	return
}
