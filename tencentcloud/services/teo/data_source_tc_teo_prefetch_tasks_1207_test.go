package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func teoPrefetchTasks1207Str(s string) *string { return &s }

// teoPrefetchTasks1207Schema returns the framework data source schema used to
// build the raw config/state value.
func teoPrefetchTasks1207Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoPrefetchTasks1207DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoPrefetchTasks1207FilterType builds the tftypes.Object type for a filters
// element.
func teoPrefetchTasks1207FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoPrefetchTasks1207TaskType builds the tftypes.Object type for a tasks
// element.
func teoPrefetchTasks1207TaskType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"job_id":       tftypes.String,
			"target":       tftypes.String,
			"type":         tftypes.String,
			"method":       tftypes.String,
			"status":       tftypes.String,
			"create_time":  tftypes.String,
			"update_time":  tftypes.String,
			"fail_type":    tftypes.String,
			"fail_message": tftypes.String,
		},
	}
}

// teoPrefetchTasks1207RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoPrefetchTasks1207RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"zone_id":    tftypes.String,
			"start_time": tftypes.String,
			"end_time":   tftypes.String,
			"filters":    tftypes.List{ElementType: teoPrefetchTasks1207FilterType()},
			"tasks":      tftypes.List{ElementType: teoPrefetchTasks1207TaskType()},
		},
	}
}

// buildTeoPrefetchTasks1207RawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildTeoPrefetchTasks1207RawValue(zoneId, startTime, endTime string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"zone_id":    tftypes.NewValue(tftypes.String, zoneId),
		"start_time": tftypes.NewValue(tftypes.String, startTime),
		"end_time":   tftypes.NewValue(tftypes.String, endTime),
		"filters":    tftypes.NewValue(tftypes.List{ElementType: teoPrefetchTasks1207FilterType()}, nil),
		"tasks":      tftypes.NewValue(tftypes.List{ElementType: teoPrefetchTasks1207TaskType()}, nil),
	}

	return tftypes.NewValue(teoPrefetchTasks1207RootType(), attrs)
}

// setTeoPrefetchTasks1207Client injects a mock connectivity client into the
// data source instance via the Configure method.
func setTeoPrefetchTasks1207Client(d *svteo.TeoPrefetchTasks1207DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoPrefetchTasks1207ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoPrefetchTasks1207ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoPrefetchTasks1207" -v -count=1 -gcflags="all=-l"

// TestTeoPrefetchTasks1207_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoPrefetchTasks1207_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoPrefetchTasks1207DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_prefetch_tasks_1207", metaResp.TypeName)

	sch := teoPrefetchTasks1207Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["start_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["end_time"].(schema.StringAttribute).Optional)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Optional)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Optional)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	tasks := attrs["tasks"].(schema.ListNestedAttribute)
	assert.True(t, tasks.Computed)
	assert.True(t, tasks.NestedObject.Attributes["job_id"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["target"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["type"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["method"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["status"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["create_time"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["update_time"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["fail_type"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["fail_message"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoPrefetchTasks1207_ReadBasic tests a successful read with one task and
// asserts every leaf field is read back.
func TestTeoPrefetchTasks1207_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribePrefetchTasks", func(request *teov20220901.DescribePrefetchTasksRequest) (*teov20220901.DescribePrefetchTasksResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if request.StartTime == nil || *request.StartTime != "2024-01-01T00:00:00+08:00" {
			t.Errorf("expected start time to be passed to the API request, got %v", request.StartTime)
		}

		if request.EndTime == nil || *request.EndTime != "2024-01-02T00:00:00+08:00" {
			t.Errorf("expected end time to be passed to the API request, got %v", request.EndTime)
		}

		return &teov20220901.DescribePrefetchTasksResponse{Response: &teov20220901.DescribePrefetchTasksResponseParams{
			TotalCount: func(v uint64) *uint64 { return &v }(1),
			Tasks: []*teov20220901.Task{
				{
					JobId:       teoPrefetchTasks1207Str("job-12345"),
					Target:      teoPrefetchTasks1207Str("http://www.qq.com/1.txt"),
					Type:        teoPrefetchTasks1207Str("prefetch"),
					Method:      teoPrefetchTasks1207Str("delete"),
					Status:      teoPrefetchTasks1207Str("success"),
					CreateTime:  teoPrefetchTasks1207Str("2024-01-01 00:00:00"),
					UpdateTime:  teoPrefetchTasks1207Str("2024-01-01 00:00:10"),
					FailType:    teoPrefetchTasks1207Str(""),
					FailMessage: teoPrefetchTasks1207Str(""),
				},
			},
			RequestId: teoPrefetchTasks1207Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoPrefetchTasks1207DataSource().(*svteo.TeoPrefetchTasks1207DataSource)
	setTeoPrefetchTasks1207Client(ds, client)

	sch := teoPrefetchTasks1207Schema(t)
	raw := buildTeoPrefetchTasks1207RawValue("zone-12345678", "2024-01-01T00:00:00+08:00", "2024-01-02T00:00:00+08:00")
	req := newTeoPrefetchTasks1207ReadRequest(sch, raw)
	resp := newTeoPrefetchTasks1207ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoPrefetchTasks1207DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Tasks.IsNull())

	var items []svteo.TeoPrefetchTasks1207TaskModel
	resp.Diagnostics.Append(result.Tasks.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "job-12345", items[0].JobId.ValueString())
	assert.Equal(t, "http://www.qq.com/1.txt", items[0].Target.ValueString())
	assert.Equal(t, "prefetch", items[0].Type.ValueString())
	assert.Equal(t, "delete", items[0].Method.ValueString())
	assert.Equal(t, "success", items[0].Status.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-01 00:00:10", items[0].UpdateTime.ValueString())
}

// TestTeoPrefetchTasks1207_ReadWithFilters tests that the filters query input
// is expanded into the SDK request.
func TestTeoPrefetchTasks1207_ReadWithFilters(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribePrefetchTasks", func(request *teov20220901.DescribePrefetchTasksRequest) (*teov20220901.DescribePrefetchTasksResponse, error) {
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter to be passed to the API request, got %d", len(request.Filters))
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "statuses" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "success" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != true {
			t.Errorf("expected filter fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribePrefetchTasksResponse{Response: &teov20220901.DescribePrefetchTasksResponseParams{
			Tasks:     []*teov20220901.Task{},
			RequestId: teoPrefetchTasks1207Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoPrefetchTasks1207DataSource().(*svteo.TeoPrefetchTasks1207DataSource)
	setTeoPrefetchTasks1207Client(ds, client)

	sch := teoPrefetchTasks1207Schema(t)
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"zone_id":    tftypes.NewValue(tftypes.String, "zone-12345678"),
		"start_time": tftypes.NewValue(tftypes.String, nil),
		"end_time":   tftypes.NewValue(tftypes.String, nil),
		"filters": tftypes.NewValue(tftypes.List{ElementType: teoPrefetchTasks1207FilterType()}, []tftypes.Value{
			tftypes.NewValue(teoPrefetchTasks1207FilterType(), map[string]tftypes.Value{
				"name": tftypes.NewValue(tftypes.String, "statuses"),
				"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "success"),
				}),
				"fuzzy": tftypes.NewValue(tftypes.Bool, true),
			}),
		}),
		"tasks": tftypes.NewValue(tftypes.List{ElementType: teoPrefetchTasks1207TaskType()}, nil),
	}
	raw := tftypes.NewValue(teoPrefetchTasks1207RootType(), attrs)
	req := newTeoPrefetchTasks1207ReadRequest(sch, raw)
	resp := newTeoPrefetchTasks1207ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoPrefetchTasks1207DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Id.IsNull())
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestTeoPrefetchTasks1207_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestTeoPrefetchTasks1207_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribePrefetchTasks", func(request *teov20220901.DescribePrefetchTasksRequest) (*teov20220901.DescribePrefetchTasksResponse, error) {
		return &teov20220901.DescribePrefetchTasksResponse{Response: &teov20220901.DescribePrefetchTasksResponseParams{}}, nil
	})

	ds := svteo.NewTeoPrefetchTasks1207DataSource().(*svteo.TeoPrefetchTasks1207DataSource)
	setTeoPrefetchTasks1207Client(ds, client)

	sch := teoPrefetchTasks1207Schema(t)
	raw := buildTeoPrefetchTasks1207RawValue("", "", "")
	req := newTeoPrefetchTasks1207ReadRequest(sch, raw)
	resp := newTeoPrefetchTasks1207ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoPrefetchTasks1207DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Tasks.IsNull())

	var items []svteo.TeoPrefetchTasks1207TaskModel
	resp.Diagnostics.Append(result.Tasks.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoPrefetchTasks1207_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTeoPrefetchTasks1207_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribePrefetchTasks", func(request *teov20220901.DescribePrefetchTasksRequest) (*teov20220901.DescribePrefetchTasksResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoPrefetchTasks1207DataSource().(*svteo.TeoPrefetchTasks1207DataSource)
	setTeoPrefetchTasks1207Client(ds, client)

	sch := teoPrefetchTasks1207Schema(t)
	raw := buildTeoPrefetchTasks1207RawValue("zone-12345678", "", "")
	req := newTeoPrefetchTasks1207ReadRequest(sch, raw)
	resp := newTeoPrefetchTasks1207ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoPrefetchTasks1207Service_ReadAllPages verifies that the service layer
// loops through every page and returns the complete set (the total count stays
// internal).
func TestTeoPrefetchTasks1207Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribePrefetchTasks", func(request *teov20220901.DescribePrefetchTasksRequest) (*teov20220901.DescribePrefetchTasksResponse, error) {
		callCount++

		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}

		var offset int64
		if request.Offset != nil {
			offset = *request.Offset
		}

		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}

			tasks := make([]*teov20220901.Task, 0, 100)
			for i := 0; i < 100; i++ {
				tasks = append(tasks, &teov20220901.Task{
					JobId:  teoPrefetchTasks1207Str(fmt.Sprintf("job-page1-%d", i)),
					Status: teoPrefetchTasks1207Str("success"),
				})
			}

			return &teov20220901.DescribePrefetchTasksResponse{Response: &teov20220901.DescribePrefetchTasksResponseParams{
				TotalCount: func(v uint64) *uint64 { return &v }(101),
				Tasks:      tasks,
				RequestId:  teoPrefetchTasks1207Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribePrefetchTasksResponse{Response: &teov20220901.DescribePrefetchTasksResponseParams{
				TotalCount: func(v uint64) *uint64 { return &v }(101),
				Tasks: []*teov20220901.Task{
					{JobId: teoPrefetchTasks1207Str("job-page2-0"), Status: teoPrefetchTasks1207Str("failed")},
				},
				RequestId: teoPrefetchTasks1207Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribePrefetchTasksResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describePrefetchTasksRequest := teov20220901.NewDescribePrefetchTasksRequest()
	describePrefetchTasksRequest.ZoneId = teoPrefetchTasks1207Str("zone-12345678")

	tasks, err := service.DescribeTeoPrefetchTasks(context.Background(), describePrefetchTasksRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(tasks) != 101 {
		t.Fatalf("expected 101 tasks across pages, got %d", len(tasks))
	}

	if tasks[0].JobId == nil || *tasks[0].JobId != "job-page1-0" {
		t.Errorf("unexpected first task id: %v", tasks[0].JobId)
	}

	if tasks[100].JobId == nil || *tasks[100].JobId != "job-page2-0" {
		t.Errorf("unexpected last task id: %v", tasks[100].JobId)
	}
}
