package alb

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbZonesDataSource{}

// NewAlbZonesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbZonesDataSource() datasource.DataSource {
	return &AlbZonesDataSource{}
}

// AlbZonesDataSource implements datasource.DataSource for the
// tencentcloud_alb_zones data source.
type AlbZonesDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbZonesDataSourceModel maps the schema attributes.
type AlbZonesDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	ZoneStatus types.String `tfsdk:"zone_status"`
	Zones      types.List   `tfsdk:"zones"`
}

// AlbZonesItemModel is the element type of zones.
type AlbZonesItemModel struct {
	LocalName  types.String `tfsdk:"local_name"`
	ZoneId     types.String `tfsdk:"zone_id"`
	ZoneStatus types.String `tfsdk:"zone_status"`
}

// AlbZonesItemAttrTypes is the object type of the zones elements.
var AlbZonesItemAttrTypes = map[string]attr.Type{
	"local_name":  types.StringType,
	"zone_id":     types.StringType,
	"zone_status": types.StringType,
}

func (d *AlbZonesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_zones"
}

func (d *AlbZonesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the availability zone list of the current region.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"zone_status": schema.StringAttribute{
				Optional:    true,
				Description: "Availability zone status used to filter the returned zones, e.g. `available`. The comparison is case-insensitive. If it is not specified, all availability zones are returned.",
			},
			"zones": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Availability zone list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"local_name": schema.StringAttribute{
							Computed:    true,
							Description: "Availability zone name.",
						},
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Availability zone ID.",
						},
						"zone_status": schema.StringAttribute{
							Computed:    true,
							Description: "Availability zone status.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbZonesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbZonesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeZonesRequest := albv20251030.NewDescribeZonesRequest()

	service := NewAlbService(d.Client())

	zones, err := service.DescribeZones(ctx, describeZonesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB availability zones",
			fmt.Sprintf("DescribeZones failed: %v", err),
		)

		return
	}

	// The API takes no query parameters, so the zone status filter is applied
	// locally on the full zone list returned by DescribeZones.
	zoneStatusFilter := ""
	if !config.ZoneStatus.IsNull() && !config.ZoneStatus.IsUnknown() {
		zoneStatusFilter = strings.TrimSpace(config.ZoneStatus.ValueString())
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbZonesItemModel, 0, len(zones))
	for _, item := range zones {
		if item == nil {
			continue
		}

		if !matchAlbZoneStatus(zoneStatusFilter, item) {
			continue
		}

		items = append(items, AlbZonesItemModel{
			LocalName:  types.StringPointerValue(item.LocalName),
			ZoneId:     types.StringPointerValue(item.ZoneId),
			ZoneStatus: types.StringPointerValue(item.ZoneStatus),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbZonesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Zones = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// matchAlbZoneStatus reports whether the zone satisfies the requested zone
// status. An empty filter matches every zone; otherwise the comparison ignores
// case and a zone without a status never matches.
func matchAlbZoneStatus(filter string, item *albv20251030.Zone) bool {
	if filter == "" {
		return true
	}

	if item.ZoneStatus == nil {
		return false
	}

	return strings.EqualFold(filter, strings.TrimSpace(*item.ZoneStatus))
}
