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

var _ datasource.DataSourceWithConfigure = &TeoFunctions1215DataSource{}

// NewTeoFunctions1215DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoFunctions1215DataSource() datasource.DataSource {
	return &TeoFunctions1215DataSource{}
}

// TeoFunctions1215DataSource implements datasource.DataSource for
// tencentcloud_teo_functions_1215.
type TeoFunctions1215DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoFunctions1215DataSourceModel maps the schema attributes.
type TeoFunctions1215DataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	ZoneId      types.String `tfsdk:"zone_id"`
	FunctionIds types.List   `tfsdk:"function_ids"`
	Filters     types.List   `tfsdk:"filters"`
	Functions   types.List   `tfsdk:"functions"`
}

// TeoFunctions1215FilterModel is the element type of filters.
type TeoFunctions1215FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// TeoFunctions1215FilterAttrTypes is the object type of the filters elements.
var TeoFunctions1215FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// TeoFunctions1215ComplianceRestrictionModel is the element type of
// functions[].domain_compliance_restrictions.
type TeoFunctions1215ComplianceRestrictionModel struct {
	Reason types.String `tfsdk:"reason"`
	Region types.String `tfsdk:"region"`
}

// TeoFunctions1215ComplianceRestrictionAttrTypes is the object type of the
// domain_compliance_restrictions elements.
var TeoFunctions1215ComplianceRestrictionAttrTypes = map[string]attr.Type{
	"reason": types.StringType,
	"region": types.StringType,
}

// TeoFunctions1215FunctionModel is the element type of functions.
type TeoFunctions1215FunctionModel struct {
	FunctionId                   types.String `tfsdk:"function_id"`
	ZoneId                       types.String `tfsdk:"zone_id"`
	Name                         types.String `tfsdk:"name"`
	Remark                       types.String `tfsdk:"remark"`
	Content                      types.String `tfsdk:"content"`
	Domain                       types.String `tfsdk:"domain"`
	DomainComplianceRestrictions types.List   `tfsdk:"domain_compliance_restrictions"`
	CreateTime                   types.String `tfsdk:"create_time"`
	UpdateTime                   types.String `tfsdk:"update_time"`
}

// TeoFunctions1215FunctionAttrTypes is the object type of the functions
// elements.
var TeoFunctions1215FunctionAttrTypes = map[string]attr.Type{
	"function_id":                    types.StringType,
	"zone_id":                        types.StringType,
	"name":                           types.StringType,
	"remark":                         types.StringType,
	"content":                        types.StringType,
	"domain":                         types.StringType,
	"domain_compliance_restrictions": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoFunctions1215ComplianceRestrictionAttrTypes}},
	"create_time":                    types.StringType,
	"update_time":                    types.StringType,
}

func (d *TeoFunctions1215DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_functions_1215"
}

func (d *TeoFunctions1215DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of edge functions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID.",
			},
			"function_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Filter by function ID list.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter condition list. Multiple conditions are in AND relation, and the upper limit of Filters.Values is 20. Detailed filter conditions are as follows: name: fuzzy match by function name. remark: fuzzy match by function description.",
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
					},
				},
			},
			"functions": schema.ListNestedAttribute{
				Computed:    true,
				Description: "All function information that meets the query conditions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"function_id": schema.StringAttribute{
							Computed:    true,
							Description: "Function ID.",
						},
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Site ID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Function name.",
						},
						"remark": schema.StringAttribute{
							Computed:    true,
							Description: "Function description.",
						},
						"content": schema.StringAttribute{
							Computed:    true,
							Description: "Function content.",
						},
						"domain": schema.StringAttribute{
							Computed:    true,
							Description: "Function default domain.",
						},
						"domain_compliance_restrictions": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Region access restriction list caused by compliance issues for the edge function default domain.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"reason": schema.StringAttribute{
										Computed:    true,
										Description: "Reason for issuing the access restriction. Valid values: ICP_RECORD_REQUIRED: no ICP filing; GOVERNMENT_ORDER: government order.",
									},
									"region": schema.StringAttribute{
										Computed:    true,
										Description: "Specific country/region code of the restricted access region, using the ISO 3166 country/region code standard. Parameter format: see https://www.iso.org/iso-3166-country-codes.html.",
									},
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time. The time is in UTC, following the ISO 8601 date and time format.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Modification time. The time is in UTC, following the ISO 8601 date and time format.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoFunctions1215DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoFunctions1215DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	if !config.ZoneId.IsNull() && !config.ZoneId.IsUnknown() {
		describeFunctionsRequest.ZoneId = config.ZoneId.ValueStringPointer()
	}

	describeFunctionsRequest.FunctionIds = fwHelper.PointersFromList[string](ctx, config.FunctionIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoFunctions1215FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		apiFilters := make([]*teov20220901.Filter, 0, len(filters))
		for i := range filters {
			apiFilter := &teov20220901.Filter{}
			if !filters[i].Name.IsNull() && !filters[i].Name.IsUnknown() {
				apiFilter.Name = filters[i].Name.ValueStringPointer()
			}

			apiFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			apiFilters = append(apiFilters, apiFilter)
		}

		describeFunctionsRequest.Filters = apiFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// function list; the total count stays an internal paging detail.
	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO functions",
			fmt.Sprintf("DescribeFunctions failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoFunctions1215FunctionModel, 0, len(functions))
	for _, item := range functions {
		if item == nil {
			continue
		}

		restrictions := make([]TeoFunctions1215ComplianceRestrictionModel, 0, len(item.DomainComplianceRestrictions))
		for _, restriction := range item.DomainComplianceRestrictions {
			if restriction == nil {
				continue
			}

			restrictions = append(restrictions, TeoFunctions1215ComplianceRestrictionModel{
				Reason: fwHelper.StringPointerValueOrNull(restriction.Reason),
				Region: fwHelper.StringPointerValueOrNull(restriction.Region),
			})
		}

		restrictionList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoFunctions1215ComplianceRestrictionAttrTypes}, restrictions)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, TeoFunctions1215FunctionModel{
			FunctionId:                   fwHelper.StringPointerValueOrNull(item.FunctionId),
			ZoneId:                       fwHelper.StringPointerValueOrNull(item.ZoneId),
			Name:                         fwHelper.StringPointerValueOrNull(item.Name),
			Remark:                       fwHelper.StringPointerValueOrNull(item.Remark),
			Content:                      fwHelper.StringPointerValueOrNull(item.Content),
			Domain:                       fwHelper.StringPointerValueOrNull(item.Domain),
			DomainComplianceRestrictions: restrictionList,
			CreateTime:                   fwHelper.StringPointerValueOrNull(item.CreateTime),
			UpdateTime:                   fwHelper.StringPointerValueOrNull(item.UpdateTime),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoFunctions1215FunctionAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Functions = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
