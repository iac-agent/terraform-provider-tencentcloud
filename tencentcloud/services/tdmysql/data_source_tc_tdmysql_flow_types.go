package tdmysql

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tdmysqlv20211122 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tdmysql/v20211122"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TdmysqlFlowTypesDataSource{}

// NewTdmysqlFlowTypesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTdmysqlFlowTypesDataSource() datasource.DataSource {
	return &TdmysqlFlowTypesDataSource{}
}

// TdmysqlFlowTypesDataSource implements datasource.DataSource for
// the tencentcloud_tdmysql_flow_types data source.
type TdmysqlFlowTypesDataSource struct {
	fw.DataSourceWithConfigure
}

// TdmysqlFlowTypesDataSourceModel maps the schema attributes.
type TdmysqlFlowTypesDataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	FlowTypes types.List   `tfsdk:"flow_types"`
}

// TdmysqlFlowTypesItemModel is the element type of flow_types.
type TdmysqlFlowTypesItemModel struct {
	FlowName types.String `tfsdk:"flow_name"`
	FlowDesc types.String `tfsdk:"flow_desc"`
}

// TdmysqlFlowTypesItemAttrTypes is the object type of the flow_types elements.
var TdmysqlFlowTypesItemAttrTypes = map[string]attr.Type{
	"flow_name": types.StringType,
	"flow_desc": types.StringType,
}

func (d *TdmysqlFlowTypesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tdmysql_flow_types"
}

func (d *TdmysqlFlowTypesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TDSQL Boundless flow types, which can be used for frontend dropdown filtering.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query outputs: Computed ----
			"flow_types": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Task flow type list, used for frontend dropdown filtering.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"flow_name": schema.StringAttribute{
							Computed:    true,
							Description: "Task flow type name, which can be used to filter the FlowName output of DescribeFlows. Note: this field may return null, indicating that no valid value is obtained.",
						},
						"flow_desc": schema.StringAttribute{
							Computed:    true,
							Description: "Chinese description of the task flow type. Note: this field may return null, indicating that no valid value is obtained.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TdmysqlFlowTypesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TdmysqlFlowTypesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeFlowTypesRequest := tdmysqlv20211122.NewDescribeFlowTypesRequest()

	service := NewTdmysqlService(d.Client())

	flowTypes, err := service.DescribeFlowTypes(ctx, describeFlowTypesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TDSQL Boundless flow types",
			fmt.Sprintf("DescribeFlowTypes failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TdmysqlFlowTypesItemModel, 0, len(flowTypes))
	for _, item := range flowTypes {
		if item == nil {
			continue
		}

		items = append(items, TdmysqlFlowTypesItemModel{
			FlowName: types.StringPointerValue(item.FlowName),
			FlowDesc: types.StringPointerValue(item.FlowDesc),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TdmysqlFlowTypesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.FlowTypes = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
