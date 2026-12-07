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

var _ datasource.DataSourceWithConfigure = &TeoPrefetchTasks1207DataSource{}

// NewTeoPrefetchTasks1207DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoPrefetchTasks1207DataSource() datasource.DataSource {
	return &TeoPrefetchTasks1207DataSource{}
}

// TeoPrefetchTasks1207DataSource implements datasource.DataSource for
// tencentcloud_teo_prefetch_tasks_1207.
type TeoPrefetchTasks1207DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoPrefetchTasks1207DataSourceModel maps the schema attributes.
type TeoPrefetchTasks1207DataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	ZoneId    types.String `tfsdk:"zone_id"`
	StartTime types.String `tfsdk:"start_time"`
	EndTime   types.String `tfsdk:"end_time"`
	Filters   types.List   `tfsdk:"filters"`
	Tasks     types.List   `tfsdk:"tasks"`
}

// TeoPrefetchTasks1207FilterModel is the element type of filters.
type TeoPrefetchTasks1207FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoPrefetchTasks1207FilterAttrTypes is the object type of the filters
// elements.
var TeoPrefetchTasks1207FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoPrefetchTasks1207TaskModel is the element type of tasks.
type TeoPrefetchTasks1207TaskModel struct {
	JobId       types.String `tfsdk:"job_id"`
	Target      types.String `tfsdk:"target"`
	Type        types.String `tfsdk:"type"`
	Method      types.String `tfsdk:"method"`
	Status      types.String `tfsdk:"status"`
	CreateTime  types.String `tfsdk:"create_time"`
	UpdateTime  types.String `tfsdk:"update_time"`
	FailType    types.String `tfsdk:"fail_type"`
	FailMessage types.String `tfsdk:"fail_message"`
}

// TeoPrefetchTasks1207TaskAttrTypes is the object type of the tasks elements.
var TeoPrefetchTasks1207TaskAttrTypes = map[string]attr.Type{
	"job_id":       types.StringType,
	"target":       types.StringType,
	"type":         types.StringType,
	"method":       types.StringType,
	"status":       types.StringType,
	"create_time":  types.StringType,
	"update_time":  types.StringType,
	"fail_type":    types.StringType,
	"fail_message": types.StringType,
}

func (d *TeoPrefetchTasks1207DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_prefetch_tasks_1207"
}

func (d *TeoPrefetchTasks1207DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of prefetch tasks.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Optional:    true,
				Description: "Site ID. This parameter will change from optional to required after May 30, 2024, see the announcement: Tencent Cloud EdgeOne API change notice.",
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Query start time. Either the time or job-id is required.",
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Query end time. Either the time or job-id is required.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. The maximum value of Filters.Values is 20. Detailed filter conditions: job-id (filter by task ID, of the form 1379afjk91u32h; multiple values and fuzzy query are not supported), target (filter by target resource information, of the form http://www.qq.com/1.txt; multiple values and fuzzy query are not supported), domains (filter by domain name, of the form www.qq.com; fuzzy query is not supported), statuses (filter by task status; fuzzy query is not supported. Valid values: processing (processing), success (success), failed (failed), timeout (timeout), canceled (canceled), invalid (invalid, that is, the origin responds with a non-2xx status code, please check the origin service)).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Field to be filtered.",
						},
						"values": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Value of the field to be filtered.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable fuzzy query.",
						},
					},
				},
			},
			"tasks": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Task result list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"job_id": schema.StringAttribute{
							Computed:    true,
							Description: "Task ID.",
						},
						"target": schema.StringAttribute{
							Computed:    true,
							Description: "Resource.",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "Task type.",
						},
						"method": schema.StringAttribute{
							Computed:    true,
							Description: "Node cache purge method. Valid values: invalidate (mark as expired, the origin verification is triggered when a user requests the resource, that is, an HTTP conditional request carrying the If-None-Match and If-Modified-Since headers is sent. If the origin responds with 200, the node pulls the new resource from the origin and updates the cache; if the origin responds with 304, the node does not update the cache), delete (directly delete the node cache, and the resource is pulled from the origin when a user requests it).",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Status. Valid values: processing (processing), success (success), failed (failed), timeout (timeout), canceled (canceled).",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Task creation time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Task completion time.",
						},
						"fail_type": schema.StringAttribute{
							Computed:    true,
							Description: "Failure type of the purge or prefetch. Valid values: taskFailed (task failed), quotaExceeded (quota exceeded), downloadManifestFailed (failed to download the manifest file), accessDenied (access denied), originPullFailed (origin pull failed).",
						},
						"fail_message": schema.StringAttribute{
							Computed:    true,
							Description: "Description of the failure reason of the cache purge or prefetch.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoPrefetchTasks1207DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoPrefetchTasks1207DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describePrefetchTasksRequest := teov20220901.NewDescribePrefetchTasksRequest()
	if !config.ZoneId.IsNull() && !config.ZoneId.IsUnknown() {
		describePrefetchTasksRequest.ZoneId = config.ZoneId.ValueStringPointer()
	}

	if !config.StartTime.IsNull() && !config.StartTime.IsUnknown() {
		describePrefetchTasksRequest.StartTime = config.StartTime.ValueStringPointer()
	}

	if !config.EndTime.IsNull() && !config.EndTime.IsUnknown() {
		describePrefetchTasksRequest.EndTime = config.EndTime.ValueStringPointer()
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoPrefetchTasks1207FilterModel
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

		describePrefetchTasksRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// task list; the total count stays an internal paging detail.
	tasks, err := service.DescribeTeoPrefetchTasks(ctx, describePrefetchTasksRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO prefetch tasks",
			fmt.Sprintf("DescribePrefetchTasks failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoPrefetchTasks1207TaskModel, 0, len(tasks))
	for _, item := range tasks {
		if item == nil {
			continue
		}

		items = append(items, TeoPrefetchTasks1207TaskModel{
			JobId:       fwHelper.StringPointerValueOrNull(item.JobId),
			Target:      fwHelper.StringPointerValueOrNull(item.Target),
			Type:        fwHelper.StringPointerValueOrNull(item.Type),
			Method:      fwHelper.StringPointerValueOrNull(item.Method),
			Status:      fwHelper.StringPointerValueOrNull(item.Status),
			CreateTime:  fwHelper.StringPointerValueOrNull(item.CreateTime),
			UpdateTime:  fwHelper.StringPointerValueOrNull(item.UpdateTime),
			FailType:    fwHelper.StringPointerValueOrNull(item.FailType),
			FailMessage: fwHelper.StringPointerValueOrNull(item.FailMessage),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoPrefetchTasks1207TaskAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Tasks = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
