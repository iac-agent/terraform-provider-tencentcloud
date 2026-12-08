package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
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
// the tencentcloud_alb_p0_verify data source.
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

// AlbP0VerifyTargetItemModel is the element type of targets.
type AlbP0VerifyTargetItemModel struct {
	EniId        types.String `tfsdk:"eni_id"`
	Port         types.Int64  `tfsdk:"port"`
	TargetId     types.String `tfsdk:"target_id"`
	TargetIp     types.String `tfsdk:"target_ip"`
	TargetName   types.String `tfsdk:"target_name"`
	TargetStatus types.String `tfsdk:"target_status"`
	TargetType   types.String `tfsdk:"target_type"`
	Weight       types.Int64  `tfsdk:"weight"`
}

// AlbP0VerifyTargetItemAttrTypes is the object type of the targets elements.
var AlbP0VerifyTargetItemAttrTypes = map[string]attr.Type{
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
		Description: "Use this data source to query the backend services in an ALB target group.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning - it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"target_group_id": schema.StringAttribute{
				Required:    true,
				Description: "Target group ID, in the format of `lbtg-` followed by 8 alphanumeric characters.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions used to query backend services. Supported: - Name is TargetId: filter backend services by resource ID, effective when the target group backend type is Instance, where Values holds the resource IDs of CVM or ENI. - Name is TargetIp: filter backend services by resource IP, effective when the target group backend type is Ip, where Values holds the backend service IPs. - Filter by tags.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Array of filter values.",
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
							Description: "Backend service instance ID. The CVM instance format is `ins-` followed by 8 alphanumeric characters.",
						},
						"target_ip": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service IP. At least one of TargetIp and TargetId must be specified. When the server group is of type Instance, this parameter is the primary private IP or secondary private IP of the ENI.",
						},
						"target_name": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service name. Currently only backend services of the CVM backend type return a valid name.",
						},
						"target_status": schema.StringAttribute{
							Computed:    true,
							Description: "Status of the backend service. Values: Adding (being added), Active (normal and available), Configuring (being configured), Removing (being removed).",
						},
						"target_type": schema.StringAttribute{
							Computed:    true,
							Description: "Backend service type.",
						},
						"weight": schema.Int64Attribute{
							Computed:    true,
							Description: "Weight of the backend service. Value range: 0 - 100. Default value: 100. If the weight is set to 0, requests are not forwarded to this backend service.",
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

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []AlbP0VerifyFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*albv20251030.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filters = append(filters, &albv20251030.Filter{
				Name:   fwHelper.StringPointerFromValue(fm.Name),
				Values: fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics),
			})
		}
		if resp.Diagnostics.HasError() {
			return
		}

		describeTargetGroupTargetsRequest.Filters = filters
	}

	service := NewAlbService(d.Client())

	// The service method pages through the whole result set internally
	// (MaxResults/NextToken), so a single call returns every backend service.
	targets, err := service.DescribeTargetGroupTargets(ctx, describeTargetGroupTargetsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB target group targets",
			fmt.Sprintf("DescribeTargetGroupTargets failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbP0VerifyTargetItemModel, 0, len(targets))
	for _, item := range targets {
		if item == nil {
			continue
		}

		items = append(items, AlbP0VerifyTargetItemModel{
			EniId:        types.StringPointerValue(item.EniId),
			Port:         fwHelper.Int64ValueFromUint(item.Port),
			TargetId:     types.StringPointerValue(item.TargetId),
			TargetIp:     types.StringPointerValue(item.TargetIp),
			TargetName:   types.StringPointerValue(item.TargetName),
			TargetStatus: types.StringPointerValue(item.TargetStatus),
			TargetType:   types.StringPointerValue(item.TargetType),
			Weight:       fwHelper.Int64ValueFromUint(item.Weight),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbP0VerifyTargetItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Targets = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
