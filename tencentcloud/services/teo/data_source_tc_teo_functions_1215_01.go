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

var _ datasource.DataSourceWithConfigure = &TeoFunctions121501DataSource{}

// NewTeoFunctions121501DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoFunctions121501DataSource() datasource.DataSource {
	return &TeoFunctions121501DataSource{}
}

// TeoFunctions121501DataSource implements datasource.DataSource for
// tencentcloud_teo_functions_1215_01.
type TeoFunctions121501DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoFunctions121501DataSourceModel maps the schema attributes.
type TeoFunctions121501DataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	ZoneId      types.String `tfsdk:"zone_id"`
	FunctionIds types.List   `tfsdk:"function_ids"`
	Filters     types.List   `tfsdk:"filters"`
	Functions   types.List   `tfsdk:"functions"`
}

// TeoFunctions121501FilterModel is the element type of filters.
type TeoFunctions121501FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// TeoFunctions121501FilterAttrTypes is the object type of the filters
// elements.
var TeoFunctions121501FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// TeoFunctions121501ComplianceRestrictionModel is the element type of
// functions[].domain_compliance_restrictions.
type TeoFunctions121501ComplianceRestrictionModel struct {
	Reason types.String `tfsdk:"reason"`
	Region types.String `tfsdk:"region"`
}

// TeoFunctions121501ComplianceRestrictionAttrTypes is the object type of the
// functions[].domain_compliance_restrictions elements.
var TeoFunctions121501ComplianceRestrictionAttrTypes = map[string]attr.Type{
	"reason": types.StringType,
	"region": types.StringType,
}

// TeoFunctions121501FunctionModel is the element type of functions.
type TeoFunctions121501FunctionModel struct {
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

// TeoFunctions121501FunctionAttrTypes is the object type of the functions
// elements.
var TeoFunctions121501FunctionAttrTypes = map[string]attr.Type{
	"function_id":                    types.StringType,
	"zone_id":                        types.StringType,
	"name":                           types.StringType,
	"remark":                         types.StringType,
	"content":                        types.StringType,
	"domain":                         types.StringType,
	"domain_compliance_restrictions": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoFunctions121501ComplianceRestrictionAttrTypes}},
	"create_time":                    types.StringType,
	"update_time":                    types.StringType,
}

func (d *TeoFunctions121501DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_functions_1215_01"
}

func (d *TeoFunctions121501DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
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
				Description: "Filter by the list of function IDs.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "List of filter conditions. Multiple conditions are in AND relationship. The upper limit of Filters.Values is 20. The detailed filter conditions are as follows:\n<li>name: fuzzy match by [function name].</li>\n<li>remark: fuzzy match by [function description].</li>",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "The field to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter values of the field.",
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
							Description: "List of region access restrictions generated by compliance issues of the edge function default domain.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"reason": schema.StringAttribute{
										Computed:    true,
										Description: "Reason for issuing the access restriction. Valid values: ICP_RECORD_REQUIRED: no ICP filing; GOVERNMENT_ORDER: government order.",
									},
									"region": schema.StringAttribute{
										Computed:    true,
										Description: "The specific country/region code of the restricted access region, using the \"ISO 3166 country/region code standard\". Parameter format: see link: https://www.iso.org/iso-3166-country-codes.html.",
									},
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time. The time is in UTC and follows the ISO 8601 standard date and time format.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Modification time. The time is in UTC and follows the ISO 8601 standard date and time format.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoFunctions121501DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoFunctions121501DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)
	describeFunctionsRequest.FunctionIds = fwHelper.PointersFromList[string](ctx, config.FunctionIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	filters := expandTeoFunctions121501Filters(ctx, config.Filters, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	describeFunctionsRequest.Filters = filters

	service := NewTeoService(d.Client())

	functions, err := service.DescribeTeoFunctions(ctx, describeFunctionsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO functions",
			fmt.Sprintf("DescribeFunctions failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoFunctions121501FunctionModel, 0, len(functions))
	for _, item := range functions {
		if item == nil {
			continue
		}

		restrictions := make([]TeoFunctions121501ComplianceRestrictionModel, 0, len(item.DomainComplianceRestrictions))
		for _, restriction := range item.DomainComplianceRestrictions {
			if restriction == nil {
				continue
			}

			restrictions = append(restrictions, TeoFunctions121501ComplianceRestrictionModel{
				Reason: fwHelper.StringPointerValueOrNull(restriction.Reason),
				Region: fwHelper.StringPointerValueOrNull(restriction.Region),
			})
		}

		restrictionList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoFunctions121501ComplianceRestrictionAttrTypes}, restrictions)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, TeoFunctions121501FunctionModel{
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

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoFunctions121501FunctionAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Functions = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// expandTeoFunctions121501Filters converts the schema filter list into the SDK
// filter list.
func expandTeoFunctions121501Filters(ctx context.Context, filters types.List, diags *diag.Diagnostics) []*teov20220901.Filter {
	if filters.IsNull() || filters.IsUnknown() {
		return nil
	}

	var models []TeoFunctions121501FilterModel
	diags.Append(filters.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*teov20220901.Filter, 0, len(models))
	for _, model := range models {
		filter := &teov20220901.Filter{
			Name: fwHelper.StringPointerFromValue(model.Name),
		}
		filter.Values = fwHelper.PointersFromList[string](ctx, model.Values, diags)
		if diags.HasError() {
			return nil
		}

		result = append(result, filter)
	}

	return result
}
