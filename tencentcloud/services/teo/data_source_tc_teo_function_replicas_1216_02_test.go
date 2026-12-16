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

func teoFunctionReplicas121602Str(s string) *string { return &s }
func teoFunctionReplicas121602Int64(v int64) *int64 { return &v }

// teoFunctionReplicas121602Schema returns the framework data source schema
// used to build the raw config/state value.
func teoFunctionReplicas121602Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoFunctionReplicas121602DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoFunctionReplicas121602FilterType builds the tftypes.Object type for a
// filters element.
func teoFunctionReplicas121602FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoFunctionReplicas121602ReplicaType builds the tftypes.Object type for a
// function_replicas element.
func teoFunctionReplicas121602ReplicaType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"function_id":  tftypes.String,
			"replica_name": tftypes.String,
			"content":      tftypes.String,
			"remark":       tftypes.String,
			"created_on":   tftypes.String,
			"modified_on":  tftypes.String,
		},
	}
}

// teoFunctionReplicas121602RootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func teoFunctionReplicas121602RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"zone_id":           tftypes.String,
			"function_id":       tftypes.String,
			"sort_by":           tftypes.String,
			"sort_order":        tftypes.String,
			"filters":           tftypes.List{ElementType: teoFunctionReplicas121602FilterType()},
			"function_replicas": tftypes.List{ElementType: teoFunctionReplicas121602ReplicaType()},
		},
	}
}

// buildTeoFunctionReplicas121602RawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildTeoFunctionReplicas121602RawValue(zoneId, functionId, sortBy, sortOrder string, filters tftypes.Value) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"zone_id":           tftypes.NewValue(tftypes.String, zoneId),
		"function_id":       tftypes.NewValue(tftypes.String, functionId),
		"sort_by":           tftypes.NewValue(tftypes.String, sortBy),
		"sort_order":        tftypes.NewValue(tftypes.String, sortOrder),
		"filters":           filters,
		"function_replicas": tftypes.NewValue(tftypes.List{ElementType: teoFunctionReplicas121602ReplicaType()}, nil),
	}

	return tftypes.NewValue(teoFunctionReplicas121602RootType(), attrs)
}

// setTeoFunctionReplicas121602Client injects a mock connectivity client into
// the data source instance via the Configure method.
func setTeoFunctionReplicas121602Client(d *svteo.TeoFunctionReplicas121602DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoFunctionReplicas121602ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoFunctionReplicas121602ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctionReplicas121602" -v -count=1 -gcflags="all=-l"

// TestTeoFunctionReplicas121602_MetadataAndSchema validates metadata and
// schema definition.
func TestTeoFunctionReplicas121602_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoFunctionReplicas121602DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_function_replicas_1216_02", metaResp.TypeName)

	sch := teoFunctionReplicas121602Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["function_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["sort_by"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["sort_order"].(schema.StringAttribute).Optional)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	replicas := attrs["function_replicas"].(schema.ListNestedAttribute)
	assert.True(t, replicas.Computed)
	assert.True(t, replicas.NestedObject.Attributes["function_id"].(schema.StringAttribute).Computed)
	assert.True(t, replicas.NestedObject.Attributes["replica_name"].(schema.StringAttribute).Computed)
	assert.True(t, replicas.NestedObject.Attributes["content"].(schema.StringAttribute).Computed)
	assert.True(t, replicas.NestedObject.Attributes["remark"].(schema.StringAttribute).Computed)
	assert.True(t, replicas.NestedObject.Attributes["created_on"].(schema.StringAttribute).Computed)
	assert.True(t, replicas.NestedObject.Attributes["modified_on"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoFunctionReplicas121602_ReadBasic tests a successful read with one
// replica and asserts every leaf field is read back.
func TestTeoFunctionReplicas121602_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctionReplicas", func(request *teov20220901.DescribeFunctionReplicasRequest) (*teov20220901.DescribeFunctionReplicasResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if request.FunctionId == nil || *request.FunctionId != "ef-12345678" {
			t.Errorf("expected function id to be passed to the API request, got %v", request.FunctionId)
		}

		if request.SortBy == nil || *request.SortBy != "created-on" {
			t.Errorf("expected sort by to be passed to the API request, got %v", request.SortBy)
		}

		if request.SortOrder == nil || *request.SortOrder != "desc" {
			t.Errorf("expected sort order to be passed to the API request, got %v", request.SortOrder)
		}

		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter to be passed to the API request, got %d", len(request.Filters))
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "replica-name" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "replica-a" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		if request.Filters[0].Fuzzy == nil || !*request.Filters[0].Fuzzy {
			t.Errorf("expected filter fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribeFunctionReplicasResponse{Response: &teov20220901.DescribeFunctionReplicasResponseParams{
			TotalCount: teoFunctionReplicas121602Int64(1),
			FunctionReplicas: []*teov20220901.FunctionReplica{
				{
					FunctionId:  teoFunctionReplicas121602Str("ef-12345678"),
					ReplicaName: teoFunctionReplicas121602Str("replica-a"),
					Content:     teoFunctionReplicas121602Str("addEventListener('fetch', e => e.respondWith(new Response('Hello World')))"),
					Remark:      teoFunctionReplicas121602Str("example replica"),
					CreatedOn:   teoFunctionReplicas121602Str("2024-01-01 00:00:00"),
					ModifiedOn:  teoFunctionReplicas121602Str("2024-01-02 00:00:00"),
				},
			},
			RequestId: teoFunctionReplicas121602Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoFunctionReplicas121602DataSource().(*svteo.TeoFunctionReplicas121602DataSource)
	setTeoFunctionReplicas121602Client(ds, client)

	sch := teoFunctionReplicas121602Schema(t)
	filters := tftypes.NewValue(
		tftypes.List{ElementType: teoFunctionReplicas121602FilterType()},
		[]tftypes.Value{
			tftypes.NewValue(
				teoFunctionReplicas121602FilterType(),
				map[string]tftypes.Value{
					"name": tftypes.NewValue(tftypes.String, "replica-name"),
					"values": tftypes.NewValue(
						tftypes.List{ElementType: tftypes.String},
						[]tftypes.Value{tftypes.NewValue(tftypes.String, "replica-a")},
					),
					"fuzzy": tftypes.NewValue(tftypes.Bool, true),
				},
			),
		},
	)
	raw := buildTeoFunctionReplicas121602RawValue("zone-12345678", "ef-12345678", "created-on", "desc", filters)
	req := newTeoFunctionReplicas121602ReadRequest(sch, raw)
	resp := newTeoFunctionReplicas121602ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoFunctionReplicas121602DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.FunctionReplicas.IsNull())

	var items []svteo.TeoFunctionReplicas121602ReplicaModel
	resp.Diagnostics.Append(result.FunctionReplicas.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "ef-12345678", items[0].FunctionId.ValueString())
	assert.Equal(t, "replica-a", items[0].ReplicaName.ValueString())
	assert.Equal(t, "addEventListener('fetch', e => e.respondWith(new Response('Hello World')))", items[0].Content.ValueString())
	assert.Equal(t, "example replica", items[0].Remark.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreatedOn.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].ModifiedOn.ValueString())
}

// TestTeoFunctionReplicas121602_ReadEmpty covers an empty result: a
// legitimate answer, not a failure.
func TestTeoFunctionReplicas121602_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctionReplicas", func(request *teov20220901.DescribeFunctionReplicasRequest) (*teov20220901.DescribeFunctionReplicasResponse, error) {
		return &teov20220901.DescribeFunctionReplicasResponse{Response: &teov20220901.DescribeFunctionReplicasResponseParams{}}, nil
	})

	ds := svteo.NewTeoFunctionReplicas121602DataSource().(*svteo.TeoFunctionReplicas121602DataSource)
	setTeoFunctionReplicas121602Client(ds, client)

	sch := teoFunctionReplicas121602Schema(t)
	raw := buildTeoFunctionReplicas121602RawValue("zone-12345678", "ef-empty", "", "", tftypes.NewValue(tftypes.List{ElementType: teoFunctionReplicas121602FilterType()}, nil))
	req := newTeoFunctionReplicas121602ReadRequest(sch, raw)
	resp := newTeoFunctionReplicas121602ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoFunctionReplicas121602DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.FunctionReplicas.IsNull())

	var items []svteo.TeoFunctionReplicas121602ReplicaModel
	resp.Diagnostics.Append(result.FunctionReplicas.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoFunctionReplicas121602_ReadApiError covers an API-level failure.
func TestTeoFunctionReplicas121602_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctionReplicas", func(request *teov20220901.DescribeFunctionReplicasRequest) (*teov20220901.DescribeFunctionReplicasResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoFunctionReplicas121602DataSource().(*svteo.TeoFunctionReplicas121602DataSource)
	setTeoFunctionReplicas121602Client(ds, client)

	sch := teoFunctionReplicas121602Schema(t)
	raw := buildTeoFunctionReplicas121602RawValue("zone-12345678", "ef-12345678", "", "", tftypes.NewValue(tftypes.List{ElementType: teoFunctionReplicas121602FilterType()}, nil))
	req := newTeoFunctionReplicas121602ReadRequest(sch, raw)
	resp := newTeoFunctionReplicas121602ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoFunctionReplicas121602Service_ReadAllPages verifies that the service
// layer loops through every page and returns the complete set.
func TestTeoFunctionReplicas121602Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeFunctionReplicas", func(request *teov20220901.DescribeFunctionReplicasRequest) (*teov20220901.DescribeFunctionReplicasResponse, error) {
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
			replicas := make([]*teov20220901.FunctionReplica, 0, 100)
			for i := 0; i < 100; i++ {
				replicas = append(replicas, &teov20220901.FunctionReplica{
					FunctionId:  teoFunctionReplicas121602Str("ef-12345678"),
					ReplicaName: teoFunctionReplicas121602Str(fmt.Sprintf("replica-page1-%d", i)),
				})
			}

			return &teov20220901.DescribeFunctionReplicasResponse{Response: &teov20220901.DescribeFunctionReplicasResponseParams{
				TotalCount:       teoFunctionReplicas121602Int64(101),
				FunctionReplicas: replicas,
				RequestId:        teoFunctionReplicas121602Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeFunctionReplicasResponse{Response: &teov20220901.DescribeFunctionReplicasResponseParams{
				TotalCount: teoFunctionReplicas121602Int64(101),
				FunctionReplicas: []*teov20220901.FunctionReplica{
					{
						FunctionId:  teoFunctionReplicas121602Str("ef-12345678"),
						ReplicaName: teoFunctionReplicas121602Str("replica-page2-0"),
					},
				},
				RequestId: teoFunctionReplicas121602Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeFunctionReplicasResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeFunctionReplicasRequest := teov20220901.NewDescribeFunctionReplicasRequest()
	describeFunctionReplicasRequest.ZoneId = teoFunctionReplicas121602Str("zone-12345678")
	describeFunctionReplicasRequest.FunctionId = teoFunctionReplicas121602Str("ef-12345678")

	replicas, err := service.DescribeTeoFunctionReplicas(context.Background(), describeFunctionReplicasRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(replicas) != 101 {
		t.Fatalf("expected 101 replicas across pages, got %d", len(replicas))
	}
	if replicas[0].ReplicaName == nil || *replicas[0].ReplicaName != "replica-page1-0" {
		t.Errorf("unexpected first replica name: %v", replicas[0].ReplicaName)
	}
	if replicas[100].ReplicaName == nil || *replicas[100].ReplicaName != "replica-page2-0" {
		t.Errorf("unexpected last replica name: %v", replicas[100].ReplicaName)
	}
}
