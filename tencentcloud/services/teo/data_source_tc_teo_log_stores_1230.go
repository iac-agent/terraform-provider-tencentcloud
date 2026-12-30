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

var _ datasource.DataSourceWithConfigure = &TeoLogStores1230DataSource{}

// NewTeoLogStores1230DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoLogStores1230DataSource() datasource.DataSource {
	return &TeoLogStores1230DataSource{}
}

// TeoLogStores1230DataSource implements datasource.DataSource for
// tencentcloud_teo_log_stores_1230.
type TeoLogStores1230DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoLogStores1230DataSourceModel maps the schema attributes.
type TeoLogStores1230DataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	ZoneIds   types.List   `tfsdk:"zone_ids"`
	Filters   types.List   `tfsdk:"filters"`
	LogStores types.List   `tfsdk:"log_stores"`
}

// TeoLogStores1230FilterModel is the element type of filters.
type TeoLogStores1230FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoLogStores1230FilterAttrTypes is the object type of the filters elements.
var TeoLogStores1230FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoLogStores1230LogStoreDataSourceModel is the element type of
// log_stores[].data_sources.
type TeoLogStores1230LogStoreDataSourceModel struct {
	ZoneId                    types.String `tfsdk:"zone_id"`
	RealtimeLogDeliveryTaskId types.String `tfsdk:"realtime_log_delivery_task_id"`
}

// TeoLogStores1230LogStoreDataSourceAttrTypes is the object type of the
// log_stores[].data_sources elements.
var TeoLogStores1230LogStoreDataSourceAttrTypes = map[string]attr.Type{
	"zone_id":                       types.StringType,
	"realtime_log_delivery_task_id": types.StringType,
}

// TeoLogStores1230LogStoreModel is the element type of log_stores.
type TeoLogStores1230LogStoreModel struct {
	ZoneId          types.String `tfsdk:"zone_id"`
	LogStoreId      types.String `tfsdk:"log_store_id"`
	LogType         types.String `tfsdk:"log_type"`
	Area            types.String `tfsdk:"area"`
	UsedStorageSize types.Int64  `tfsdk:"used_storage_size"`
	RetentionDays   types.Int64  `tfsdk:"retention_days"`
	DataSources     types.List   `tfsdk:"data_sources"`
	CreateTime      types.String `tfsdk:"create_time"`
	UpdateTime      types.String `tfsdk:"update_time"`
}

// TeoLogStores1230LogStoreAttrTypes is the object type of the log_stores
// elements.
var TeoLogStores1230LogStoreAttrTypes = map[string]attr.Type{
	"zone_id":           types.StringType,
	"log_store_id":      types.StringType,
	"log_type":          types.StringType,
	"area":              types.StringType,
	"used_storage_size": types.Int64Type,
	"retention_days":    types.Int64Type,
	"data_sources": types.ListType{
		ElemType: types.ObjectType{AttrTypes: TeoLogStores1230LogStoreDataSourceAttrTypes},
	},
	"create_time": types.StringType,
	"update_time": types.StringType,
}

func (d *TeoLogStores1230DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_log_stores_1230"
}

func (d *TeoLogStores1230DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TEO log stores.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_ids": schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "List of zone IDs. You can pass in up to 100 zone IDs. To query data of all zones under the Tencent Cloud root account, use [\"*\"] instead. To query account-level data, you must have permissions for all zone resources of this API.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter criteria. The maximum number of Filters.Values is 20. The detailed filter criteria are as follows: log-store-id: filters by log store ID; area: filters by data area. Valid values: mainland: Chinese mainland; overseas: global (excluding the Chinese mainland); log-type: filters by log type. Valid values: l7-access-logs: L7 access logs; web-attack: managed rule logs.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Fields to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter value of the field.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Indicates whether fuzzy query is enabled.",
						},
					},
				},
			},
			"log_stores": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of log stores that meet the conditions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the zone to which the log store belongs.",
						},
						"log_store_id": schema.StringAttribute{
							Computed:    true,
							Description: "Log store ID.",
						},
						"log_type": schema.StringAttribute{
							Computed:    true,
							Description: "Log type. Valid values: l7-access-logs: L7 access logs; web-attack: Managed rule logs.",
						},
						"area": schema.StringAttribute{
							Computed:    true,
							Description: "Data area. Valid values: mainland: Chinese mainland; overseas: Global (excluding the Chinese mainland).",
						},
						"used_storage_size": schema.Int64Attribute{
							Computed:    true,
							Description: "Current storage capacity of the log store, in the unit of Byte.",
						},
						"retention_days": schema.Int64Attribute{
							Computed:    true,
							Description: "Retention period of logs in the log store, in the unit of days. Valid values: 31; 183; 365.",
						},
						"data_sources": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of log source details in the log store.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"zone_id": schema.StringAttribute{
										Computed:    true,
										Description: "ID of the zone to which the log store belongs.",
									},
									"realtime_log_delivery_task_id": schema.StringAttribute{
										Computed:    true,
										Description: "ID of the real-time log shipping task that writes to this log store.",
									},
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Update time.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoLogStores1230DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoLogStores1230DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLogStoresRequest := teov20220901.NewDescribeLogStoresRequest()
	describeLogStoresRequest.ZoneIds = fwHelper.PointersFromList[string](ctx, config.ZoneIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoLogStores1230FilterModel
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

		describeLogStoresRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// log store list; the total count stays an internal paging detail.
	logStores, err := service.DescribeTeoLogStores(ctx, describeLogStoresRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO log stores",
			fmt.Sprintf("DescribeLogStores failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoLogStores1230LogStoreModel, 0, len(logStores))
	for _, item := range logStores {
		if item == nil {
			continue
		}

		logStore, diags := flattenTeoLogStores1230LogStore(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, logStore)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoLogStores1230LogStoreAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.LogStores = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoLogStores1230LogStore maps one SDK log store into its model.
func flattenTeoLogStores1230LogStore(ctx context.Context, logStore *teov20220901.LogStore) (model TeoLogStores1230LogStoreModel, diags diag.Diagnostics) {
	dataSources := make([]TeoLogStores1230LogStoreDataSourceModel, 0, len(logStore.DataSources))
	for _, dataSource := range logStore.DataSources {
		if dataSource == nil {
			continue
		}

		dataSources = append(dataSources, TeoLogStores1230LogStoreDataSourceModel{
			ZoneId:                    fwHelper.StringPointerValueOrNull(dataSource.ZoneId),
			RealtimeLogDeliveryTaskId: fwHelper.StringPointerValueOrNull(dataSource.RealtimeLogDeliveryTaskId),
		})
	}

	dataSourceList, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoLogStores1230LogStoreDataSourceAttrTypes}, dataSources)
	diags.Append(listDiags...)

	return TeoLogStores1230LogStoreModel{
		ZoneId:          fwHelper.StringPointerValueOrNull(logStore.ZoneId),
		LogStoreId:      fwHelper.StringPointerValueOrNull(logStore.LogStoreId),
		LogType:         fwHelper.StringPointerValueOrNull(logStore.LogType),
		Area:            fwHelper.StringPointerValueOrNull(logStore.Area),
		UsedStorageSize: fwHelper.Int64ValueOrNull(logStore.UsedStorageSize),
		RetentionDays:   fwHelper.Int64ValueOrNull(logStore.RetentionDays),
		DataSources:     dataSourceList,
		CreateTime:      fwHelper.StringPointerValueOrNull(logStore.CreateTime),
		UpdateTime:      fwHelper.StringPointerValueOrNull(logStore.UpdateTime),
	}, diags
}
