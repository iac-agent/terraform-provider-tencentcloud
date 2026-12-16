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

var _ datasource.DataSourceWithConfigure = &TeoFunctionReplicas121602DataSource{}

// NewTeoFunctionReplicas121602DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoFunctionReplicas121602DataSource() datasource.DataSource {
	return &TeoFunctionReplicas121602DataSource{}
}

// TeoFunctionReplicas121602DataSource implements datasource.DataSource for
// tencentcloud_teo_function_replicas_1216_02.
type TeoFunctionReplicas121602DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoFunctionReplicas121602DataSourceModel maps the schema attributes.
type TeoFunctionReplicas121602DataSourceModel struct {
	Id               types.String `tfsdk:"id"`
	ZoneId           types.String `tfsdk:"zone_id"`
	FunctionId       types.String `tfsdk:"function_id"`
	SortBy           types.String `tfsdk:"sort_by"`
	SortOrder        types.String `tfsdk:"sort_order"`
	Filters          types.List   `tfsdk:"filters"`
	FunctionReplicas types.List   `tfsdk:"function_replicas"`
}

// TeoFunctionReplicas121602FilterModel is the element type of filters.
type TeoFunctionReplicas121602FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoFunctionReplicas121602FilterAttrTypes is the object type of the filters
// elements.
var TeoFunctionReplicas121602FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoFunctionReplicas121602ReplicaModel is the element type of
// function_replicas.
type TeoFunctionReplicas121602ReplicaModel struct {
	FunctionId  types.String `tfsdk:"function_id"`
	ReplicaName types.String `tfsdk:"replica_name"`
	Content     types.String `tfsdk:"content"`
	Remark      types.String `tfsdk:"remark"`
	CreatedOn   types.String `tfsdk:"created_on"`
	ModifiedOn  types.String `tfsdk:"modified_on"`
}

// TeoFunctionReplicas121602ReplicaAttrTypes is the object type of the
// function_replicas elements.
var TeoFunctionReplicas121602ReplicaAttrTypes = map[string]attr.Type{
	"function_id":  types.StringType,
	"replica_name": types.StringType,
	"content":      types.StringType,
	"remark":       types.StringType,
	"created_on":   types.StringType,
	"modified_on":  types.StringType,
}

func (d *TeoFunctionReplicas121602DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_function_replicas_1216_02"
}

func (d *TeoFunctionReplicas121602DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of edge function replicas.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID.",
			},
			"function_id": schema.StringAttribute{
				Required:    true,
				Description: "Function ID.",
			},
			"sort_by": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting field. Valid values: created-on (creation time). Defaults to sorting by the created-on attribute.",
			},
			"sort_order": schema.StringAttribute{
				Optional:    true,
				Description: "List sorting order. Valid values: asc (ascending order), desc (descending order). Default value: asc.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. The upper limit of Filters.Values is 20. If this parameter is not specified, all function replicas under the function ID are returned. Detailed filter conditions are as follows: replica-name: filter by function replica name, fuzzy query is supported.",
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
			"function_replicas": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Edge function replica list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"function_id": schema.StringAttribute{
							Computed:    true,
							Description: "Function ID.",
						},
						"replica_name": schema.StringAttribute{
							Computed:    true,
							Description: "Edge function replica name.",
						},
						"content": schema.StringAttribute{
							Computed:    true,
							Description: "Edge function replica content. The format is JavaScript code.",
						},
						"remark": schema.StringAttribute{
							Computed:    true,
							Description: "Edge function replica description.",
						},
						"created_on": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time of the edge function replica.",
						},
						"modified_on": schema.StringAttribute{
							Computed:    true,
							Description: "Update time of the edge function replica.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoFunctionReplicas121602DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoFunctionReplicas121602DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeFunctionReplicasRequest := teov20220901.NewDescribeFunctionReplicasRequest()
	describeFunctionReplicasRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)
	describeFunctionReplicasRequest.FunctionId = fwHelper.StringPointerFromValue(config.FunctionId)
	describeFunctionReplicasRequest.SortBy = fwHelper.StringPointerFromValue(config.SortBy)
	describeFunctionReplicasRequest.SortOrder = fwHelper.StringPointerFromValue(config.SortOrder)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoFunctionReplicas121602FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		advancedFilters := make([]*teov20220901.AdvancedFilter, 0, len(filters))
		for i := range filters {
			advancedFilter := &teov20220901.AdvancedFilter{}
			advancedFilter.Name = fwHelper.StringPointerFromValue(filters[i].Name)

			advancedFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			advancedFilter.Fuzzy = fwHelper.BoolPointerFromValue(filters[i].Fuzzy)

			advancedFilters = append(advancedFilters, advancedFilter)
		}

		describeFunctionReplicasRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// replica list; the total count stays an internal paging detail.
	replicas, err := service.DescribeTeoFunctionReplicas(ctx, describeFunctionReplicasRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO function replicas",
			fmt.Sprintf("DescribeFunctionReplicas failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoFunctionReplicas121602ReplicaModel, 0, len(replicas))
	for _, item := range replicas {
		if item == nil {
			continue
		}

		items = append(items, TeoFunctionReplicas121602ReplicaModel{
			FunctionId:  fwHelper.StringPointerValueOrNull(item.FunctionId),
			ReplicaName: fwHelper.StringPointerValueOrNull(item.ReplicaName),
			Content:     fwHelper.StringPointerValueOrNull(item.Content),
			Remark:      fwHelper.StringPointerValueOrNull(item.Remark),
			CreatedOn:   fwHelper.StringPointerValueOrNull(item.CreatedOn),
			ModifiedOn:  fwHelper.StringPointerValueOrNull(item.ModifiedOn),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoFunctionReplicas121602ReplicaAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.FunctionReplicas = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
