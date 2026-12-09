package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbP0VerifyDataSource{}

// NewAlbP0VerifyDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbP0VerifyDataSource() datasource.DataSource {
	return &AlbP0VerifyDataSource{}
}

// AlbP0VerifyDataSource implements datasource.DataSource for
// tencentcloud_alb_p0_verify.
type AlbP0VerifyDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbP0VerifyDataSourceModel maps the schema attributes.
type AlbP0VerifyDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	TargetGroupId types.String `tfsdk:"target_group_id"`
	Filters       types.List   `tfsdk:"filters"`
	Targets       types.List   `tfsdk:"targets"`
}

// AlbP0VerifyFilterModel is the element type of filters.
type AlbP0VerifyFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// AlbP0VerifyFilterAttrTypes is the object type of the filters elements.
var AlbP0VerifyFilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// AlbP0VerifyItemModel is the element type of targets.
type AlbP0VerifyItemModel struct {
	EniId        types.String `tfsdk:"eni_id"`
	Port         types.Int64  `tfsdk:"port"`
	TargetId     types.String `tfsdk:"target_id"`
	TargetIp     types.String `tfsdk:"target_ip"`
	TargetName   types.String `tfsdk:"target_name"`
	TargetStatus types.String `tfsdk:"target_status"`
	TargetType   types.String `tfsdk:"target_type"`
	Weight       types.Int64  `tfsdk:"weight"`
}

// AlbP0VerifyItemAttrTypes is the object type of the targets elements.
var AlbP0VerifyItemAttrTypes = map[string]attr.Type{
	"eni_id":        types.StringType,
	"port":          types.Int64Type,
	"target_id":     types.StringType,
	"target_ip":     types.StringType,
	"target_name":   types.StringType,
	"target_status": types.StringType,
	"target_type":   types.StringType,
	"weight":        types.Int64Type,
}

func (d *AlbP0VerifyDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_p0_verify"
}

func (d *AlbP0VerifyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the backend services in a target group.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"target_group_id": schema.StringAttribute{
				Required:    true,
				Description: "Target group ID, in the format of lbtg- followed by 8 alphanumeric characters.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter. Use the specified filter conditions to query backend services. Supported: - Name is TargetId, filtering backend services by resource ID, effective when the backend type of the target group is Instance; Values are resource IDs of CVM or ENI. - Name is TargetIp, filtering backend services by resource IP, effective when the backend type of the target group is Ip; Values are IPs of backend services. - Filter by tags.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Value array of the filter.",
						},
					},
				},
			},
			"targets": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Backend service information.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"eni_id": schema.StringAttribute{
							Computed:    true,
							Description: "Elastic network interface ID.",
						},
						"port": schema.Int64Attribute{
							Computed:    true,
							Description: "Port used by the backend server. Value range: 1 - 65535.",
						},
						"target_id": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service instance ID, in the format of ins- followed by 8 alphanumeric characters for CVM instances.",
						},
						"target_ip": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service IP. At least one of TargetIp and TargetId must be specified. When the server group is of type Instance, this parameter is the primary private IP or secondary private IP of the Eni.",
						},
						"target_name": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service name. Currently only backend services of CVM backend type return a valid name.",
						},
						"target_status": schema.StringAttribute{
							Computed:    true,
							Description: "Status of the backend service. Valid values: Adding (being added), Active (normally available), Configuring (being configured), Removing (being removed).",
						},
						"target_type": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service type.",
						},
						"weight": schema.Int64Attribute{
							Computed:    true,
							Description: "Weight of the backend service. Value range: 0 - 100. Default value: 100. If the weight is set to 0, requests will not be forwarded to this backend service.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbP0VerifyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbP0VerifyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeTargetGroupTargetsRequest := albv20251030.NewDescribeTargetGroupTargetsRequest()
	describeTargetGroupTargetsRequest.TargetGroupId = fwHelper.StringPointerFromValue(config.TargetGroupId)
	describeTargetGroupTargetsRequest.Filters = expandAlbP0VerifyFilters(ctx, config.Filters, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(d.Client())

	// The service method pages through NextToken internally and returns the
	// complete list — this file never loops and never surfaces the paging
	// knobs or the total count.
	targets, err := service.DescribeTargetGroupTargets(ctx, describeTargetGroupTargetsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB target group backend services",
			fmt.Sprintf("DescribeTargetGroupTargets failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbP0VerifyItemModel, 0, len(targets))
	for _, item := range targets {
		if item == nil {
			continue
		}

		items = append(items, AlbP0VerifyItemModel{
			EniId:        fwHelper.StringPointerValueOrNull(item.EniId),
			Port:         fwHelper.Int64ValueFromUint(item.Port),
			TargetId:     fwHelper.StringPointerValueOrNull(item.TargetId),
			TargetIp:     fwHelper.StringPointerValueOrNull(item.TargetIp),
			TargetName:   fwHelper.StringPointerValueOrNull(item.TargetName),
			TargetStatus: fwHelper.StringPointerValueOrNull(item.TargetStatus),
			TargetType:   fwHelper.StringPointerValueOrNull(item.TargetType),
			Weight:       fwHelper.Int64ValueFromUint(item.Weight),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbP0VerifyItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Targets = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// expandAlbP0VerifyFilters converts the schema filters list into the SDK
// filter objects expected by the query request. A null/unknown list means no
// filtering at all.
func expandAlbP0VerifyFilters(ctx context.Context, filters types.List, diags *diag.Diagnostics) []*albv20251030.Filter {
	if filters.IsNull() || filters.IsUnknown() {
		return nil
	}

	var items []AlbP0VerifyFilterModel
	diags.Append(filters.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*albv20251030.Filter, 0, len(items))
	for _, item := range items {
		result = append(result, &albv20251030.Filter{
			Name:   fwHelper.StringPointerFromValue(item.Name),
			Values: fwHelper.PointersFromList[string](ctx, item.Values, diags),
		})
	}

	return result
}
