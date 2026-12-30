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

func teoLogStores1230Str(s string) *string { return &s }

func teoLogStores1230Int64(v int64) *int64 { return &v }

// teoLogStores1230Schema returns the framework data source schema used to
// build the raw config/state value.
func teoLogStores1230Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoLogStores1230DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoLogStores1230FilterType builds the tftypes.Object type for a filters
// element.
func teoLogStores1230FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoLogStores1230LogStoreDataSourceType builds the tftypes.Object type for a
// log_stores[].data_sources element.
func teoLogStores1230LogStoreDataSourceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":                       tftypes.String,
			"realtime_log_delivery_task_id": tftypes.String,
		},
	}
}

// teoLogStores1230LogStoreType builds the tftypes.Object type for a
// log_stores element.
func teoLogStores1230LogStoreType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":           tftypes.String,
			"log_store_id":      tftypes.String,
			"log_type":          tftypes.String,
			"area":              tftypes.String,
			"used_storage_size": tftypes.Number,
			"retention_days":    tftypes.Number,
			"data_sources":      tftypes.List{ElementType: teoLogStores1230LogStoreDataSourceType()},
			"create_time":       tftypes.String,
			"update_time":       tftypes.String,
		},
	}
}

// teoLogStores1230RootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func teoLogStores1230RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"zone_ids":   tftypes.List{ElementType: tftypes.String},
			"filters":    tftypes.List{ElementType: teoLogStores1230FilterType()},
			"log_stores": tftypes.List{ElementType: teoLogStores1230LogStoreType()},
		},
	}
}

// buildTeoLogStores1230RawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildTeoLogStores1230RawValue(zoneIds []tftypes.Value, filters []tftypes.Value) tftypes.Value {
	zoneIdsValue := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	if zoneIds != nil {
		zoneIdsValue = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, zoneIds)
	}

	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoLogStores1230FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoLogStores1230FilterType()}, filters)
	}

	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"zone_ids":   zoneIdsValue,
		"filters":    filtersValue,
		"log_stores": tftypes.NewValue(tftypes.List{ElementType: teoLogStores1230LogStoreType()}, nil),
	}

	return tftypes.NewValue(teoLogStores1230RootType(), attrs)
}

// setTeoLogStores1230Client injects a mock connectivity client into the data
// source instance via the Configure method.
func setTeoLogStores1230Client(d *svteo.TeoLogStores1230DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoLogStores1230ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoLogStores1230ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTeoLogStores1230_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoLogStores1230_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoLogStores1230DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_log_stores_1230", metaResp.TypeName)

	sch := teoLogStores1230Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["zone_ids"].(schema.ListAttribute).Required)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["log_stores"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	filtersAttrs := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filtersAttrs["name"].(schema.StringAttribute).Required)
	assert.True(t, filtersAttrs["values"].(schema.ListAttribute).Required)
	assert.True(t, filtersAttrs["fuzzy"].(schema.BoolAttribute).Optional)

	logStoreAttrs := attrs["log_stores"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, logStoreAttrs["log_store_id"].(schema.StringAttribute).Computed)
	assert.True(t, logStoreAttrs["used_storage_size"].(schema.Int64Attribute).Computed)
	assert.True(t, logStoreAttrs["data_sources"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoLogStores1230_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestTeoLogStores1230_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeLogStores", func(request *teov20220901.DescribeLogStoresRequest) (*teov20220901.DescribeLogStoresResponse, error) {
		if len(request.ZoneIds) != 1 || request.ZoneIds[0] == nil || *request.ZoneIds[0] != "zone-12345" {
			t.Errorf("expected zone_ids to be passed to the API request, got %v", request.ZoneIds)
		}
		if len(request.Filters) != 1 || request.Filters[0].Name == nil || *request.Filters[0].Name != "log-store-id" {
			t.Errorf("expected filters to be passed to the API request, got %v", request.Filters)
		}
		if request.Filters[0].Fuzzy == nil || !*request.Filters[0].Fuzzy {
			t.Errorf("expected fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribeLogStoresResponse{Response: &teov20220901.DescribeLogStoresResponseParams{
			LogStores: []*teov20220901.LogStore{
				{
					ZoneId:          teoLogStores1230Str("zone-12345"),
					LogStoreId:      teoLogStores1230Str("logstore-12345"),
					LogType:         teoLogStores1230Str("l7-access-logs"),
					Area:            teoLogStores1230Str("mainland"),
					UsedStorageSize: teoLogStores1230Int64(1024),
					RetentionDays:   teoLogStores1230Int64(31),
					DataSources: []*teov20220901.LogStoreDataSource{
						{
							ZoneId:                    teoLogStores1230Str("zone-12345"),
							RealtimeLogDeliveryTaskId: teoLogStores1230Str("task-12345"),
						},
					},
					CreateTime: teoLogStores1230Str("2024-01-01 00:00:00"),
					UpdateTime: teoLogStores1230Str("2024-01-02 00:00:00"),
				},
			},
			TotalCount: teoLogStores1230Int64(1),
			RequestId:  teoLogStores1230Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoLogStores1230DataSource().(*svteo.TeoLogStores1230DataSource)
	setTeoLogStores1230Client(ds, client)

	sch := teoLogStores1230Schema(t)
	raw := buildTeoLogStores1230RawValue([]tftypes.Value{
		tftypes.NewValue(tftypes.String, "zone-12345"),
	}, []tftypes.Value{
		tftypes.NewValue(teoLogStores1230FilterType(), map[string]tftypes.Value{
			"name":   tftypes.NewValue(tftypes.String, "log-store-id"),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "logstore-12345")}),
			"fuzzy":  tftypes.NewValue(tftypes.Bool, true),
		}),
	})
	req := newTeoLogStores1230ReadRequest(sch, raw)
	resp := newTeoLogStores1230ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoLogStores1230DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.LogStores.IsNull())

	var items []svteo.TeoLogStores1230LogStoreModel
	resp.Diagnostics.Append(result.LogStores.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "zone-12345", items[0].ZoneId.ValueString())
	assert.Equal(t, "logstore-12345", items[0].LogStoreId.ValueString())
	assert.Equal(t, "l7-access-logs", items[0].LogType.ValueString())
	assert.Equal(t, "mainland", items[0].Area.ValueString())
	assert.Equal(t, int64(1024), items[0].UsedStorageSize.ValueInt64())
	assert.Equal(t, int64(31), items[0].RetentionDays.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].UpdateTime.ValueString())

	var dataSources []svteo.TeoLogStores1230LogStoreDataSourceModel
	resp.Diagnostics.Append(items[0].DataSources.ElementsAs(context.Background(), &dataSources, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, dataSources, 1)
	assert.Equal(t, "zone-12345", dataSources[0].ZoneId.ValueString())
	assert.Equal(t, "task-12345", dataSources[0].RealtimeLogDeliveryTaskId.ValueString())
}

// TestTeoLogStores1230_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestTeoLogStores1230_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeLogStores", func(request *teov20220901.DescribeLogStoresRequest) (*teov20220901.DescribeLogStoresResponse, error) {
		return &teov20220901.DescribeLogStoresResponse{Response: &teov20220901.DescribeLogStoresResponseParams{}}, nil
	})

	ds := svteo.NewTeoLogStores1230DataSource().(*svteo.TeoLogStores1230DataSource)
	setTeoLogStores1230Client(ds, client)

	sch := teoLogStores1230Schema(t)
	raw := buildTeoLogStores1230RawValue([]tftypes.Value{
		tftypes.NewValue(tftypes.String, "zone-empty"),
	}, nil)
	req := newTeoLogStores1230ReadRequest(sch, raw)
	resp := newTeoLogStores1230ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoLogStores1230DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.LogStores.IsNull())

	var items []svteo.TeoLogStores1230LogStoreModel
	resp.Diagnostics.Append(result.LogStores.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoLogStores1230_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTeoLogStores1230_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeLogStores", func(request *teov20220901.DescribeLogStoresRequest) (*teov20220901.DescribeLogStoresResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoLogStores1230DataSource().(*svteo.TeoLogStores1230DataSource)
	setTeoLogStores1230Client(ds, client)

	sch := teoLogStores1230Schema(t)
	raw := buildTeoLogStores1230RawValue([]tftypes.Value{
		tftypes.NewValue(tftypes.String, "zone-12345"),
	}, nil)
	req := newTeoLogStores1230ReadRequest(sch, raw)
	resp := newTeoLogStores1230ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoLogStores1230_ReadAllPages verifies that the service layer loops
// through every page with the fixed page size and returns the complete set.
func TestTeoLogStores1230_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeLogStores", func(request *teov20220901.DescribeLogStoresRequest) (*teov20220901.DescribeLogStoresResponse, error) {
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
			logStores := make([]*teov20220901.LogStore, 0, 100)
			for i := 0; i < 100; i++ {
				logStores = append(logStores, &teov20220901.LogStore{
					LogStoreId: teoLogStores1230Str(fmt.Sprintf("logstore-page1-%d", i)),
				})
			}

			return &teov20220901.DescribeLogStoresResponse{Response: &teov20220901.DescribeLogStoresResponseParams{
				TotalCount: teoLogStores1230Int64(101),
				LogStores:  logStores,
				RequestId:  teoLogStores1230Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeLogStoresResponse{Response: &teov20220901.DescribeLogStoresResponseParams{
				TotalCount: teoLogStores1230Int64(101),
				LogStores: []*teov20220901.LogStore{
					{LogStoreId: teoLogStores1230Str("logstore-page2-0")},
				},
				RequestId: teoLogStores1230Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeLogStoresResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeLogStoresRequest := teov20220901.NewDescribeLogStoresRequest()
	describeLogStoresRequest.ZoneIds = []*string{teoLogStores1230Str("zone-12345")}

	logStores, err := service.DescribeTeoLogStores(context.Background(), describeLogStoresRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(logStores) != 101 {
		t.Fatalf("expected 101 log stores across pages, got %d", len(logStores))
	}
	if logStores[0].LogStoreId == nil || *logStores[0].LogStoreId != "logstore-page1-0" {
		t.Errorf("unexpected first log store id: %v", logStores[0].LogStoreId)
	}
	if logStores[100].LogStoreId == nil || *logStores[100].LogStoreId != "logstore-page2-0" {
		t.Errorf("unexpected last log store id: %v", logStores[100].LogStoreId)
	}
}
