package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func teoFunctions121501Str(s string) *string { return &s }

func teoFunctions121501Int64(v int64) *int64 { return &v }

// teoFunctions121501Schema returns the framework data source schema used to
// build the raw config/state value.
func teoFunctions121501Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoFunctions121501DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoFunctions121501FilterType builds the tftypes.Object type for a filters
// element.
func teoFunctions121501FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoFunctions121501RestrictionType builds the tftypes.Object type for a
// domain_compliance_restrictions element.
func teoFunctions121501RestrictionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"reason": tftypes.String,
			"region": tftypes.String,
		},
	}
}

// teoFunctions121501FunctionType builds the tftypes.Object type for a
// functions element.
func teoFunctions121501FunctionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"function_id":                    tftypes.String,
			"zone_id":                        tftypes.String,
			"name":                           tftypes.String,
			"remark":                         tftypes.String,
			"content":                        tftypes.String,
			"domain":                         tftypes.String,
			"domain_compliance_restrictions": tftypes.List{ElementType: teoFunctions121501RestrictionType()},
			"create_time":                    tftypes.String,
			"update_time":                    tftypes.String,
		},
	}
}

// teoFunctions121501RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoFunctions121501RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":           tftypes.String,
			"zone_id":      tftypes.String,
			"function_ids": tftypes.List{ElementType: tftypes.String},
			"filters":      tftypes.List{ElementType: teoFunctions121501FilterType()},
			"functions":    tftypes.List{ElementType: teoFunctions121501FunctionType()},
		},
	}
}

// buildTeoFunctions121501RawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildTeoFunctions121501RawValue(zoneId string, functionIds []string, filters []map[string]interface{}) tftypes.Value {
	functionIdsValue := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	if functionIds != nil {
		values := make([]tftypes.Value, 0, len(functionIds))
		for _, functionId := range functionIds {
			values = append(values, tftypes.NewValue(tftypes.String, functionId))
		}

		functionIdsValue = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, values)
	}

	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoFunctions121501FilterType()}, nil)
	if filters != nil {
		values := make([]tftypes.Value, 0, len(filters))
		for _, filter := range filters {
			filterValues := make([]tftypes.Value, 0)
			if rawValues, ok := filter["values"].([]string); ok {
				for _, rawValue := range rawValues {
					filterValues = append(filterValues, tftypes.NewValue(tftypes.String, rawValue))
				}
			}

			values = append(values, tftypes.NewValue(teoFunctions121501FilterType(), map[string]tftypes.Value{
				"name":   tftypes.NewValue(tftypes.String, filter["name"]),
				"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, filterValues),
			}))
		}

		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoFunctions121501FilterType()}, values)
	}

	attrs := map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, nil),
		"zone_id":      tftypes.NewValue(tftypes.String, zoneId),
		"function_ids": functionIdsValue,
		"filters":      filtersValue,
		"functions":    tftypes.NewValue(tftypes.List{ElementType: teoFunctions121501FunctionType()}, nil),
	}

	return tftypes.NewValue(teoFunctions121501RootType(), attrs)
}

// setTeoFunctions121501Client injects a mock connectivity client into the data
// source instance via the Configure method.
func setTeoFunctions121501Client(d *svteo.TeoFunctions121501DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoFunctions121501ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoFunctions121501ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctions121501" -v -count=1 -gcflags="all=-l"

// TestTeoFunctions121501_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoFunctions121501_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoFunctions121501DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_functions_1215_01", metaResp.TypeName)

	sch := teoFunctions121501Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)

	functionIds := attrs["function_ids"].(schema.ListAttribute)
	assert.True(t, functionIds.Optional)
	assert.Equal(t, types.StringType, functionIds.ElementType)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	values := filters.NestedObject.Attributes["values"].(schema.ListAttribute)
	assert.True(t, values.Required)
	assert.Equal(t, types.StringType, values.ElementType)

	functions := attrs["functions"].(schema.ListNestedAttribute)
	assert.True(t, functions.Computed)
	functionAttrs := functions.NestedObject.Attributes
	assert.True(t, functionAttrs["function_id"].(schema.StringAttribute).Computed)
	assert.True(t, functionAttrs["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, functionAttrs["name"].(schema.StringAttribute).Computed)
	assert.True(t, functionAttrs["remark"].(schema.StringAttribute).Computed)
	assert.True(t, functionAttrs["content"].(schema.StringAttribute).Computed)
	assert.True(t, functionAttrs["domain"].(schema.StringAttribute).Computed)
	assert.True(t, functionAttrs["create_time"].(schema.StringAttribute).Computed)
	assert.True(t, functionAttrs["update_time"].(schema.StringAttribute).Computed)

	restrictions := functionAttrs["domain_compliance_restrictions"].(schema.ListNestedAttribute)
	assert.True(t, restrictions.Computed)
	assert.True(t, restrictions.NestedObject.Attributes["reason"].(schema.StringAttribute).Computed)
	assert.True(t, restrictions.NestedObject.Attributes["region"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoFunctions121501_ReadBasic tests a successful read with one function
// and asserts every leaf field is read back.
func TestTeoFunctions121501_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if len(request.FunctionIds) != 1 || request.FunctionIds[0] == nil || *request.FunctionIds[0] != "ef-12345" {
			t.Errorf("expected function ids to be passed to the API request, got %v", request.FunctionIds)
		}

		if len(request.Filters) != 1 || request.Filters[0] == nil {
			t.Fatalf("expected filters to be passed to the API request, got %v", request.Filters)
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "name" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "tf-test" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			TotalCount: teoFunctions121501Int64(1),
			Functions: []*teov20220901.Function{
				{
					FunctionId: teoFunctions121501Str("ef-12345"),
					ZoneId:     teoFunctions121501Str("zone-12345678"),
					Name:       teoFunctions121501Str("tf-test"),
					Remark:     teoFunctions121501Str("tf-example-remark"),
					Content:    teoFunctions121501Str("addEventListener('fetch', () => {})"),
					Domain:     teoFunctions121501Str("tf-test.edgeone.app"),
					DomainComplianceRestrictions: []*teov20220901.ComplianceRestriction{
						{
							Reason: teoFunctions121501Str("ICP_RECORD_REQUIRED"),
							Region: teoFunctions121501Str("CN"),
						},
					},
					CreateTime: teoFunctions121501Str("2024-01-01T00:00:00Z"),
					UpdateTime: teoFunctions121501Str("2024-01-02T00:00:00Z"),
				},
			},
			RequestId: teoFunctions121501Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoFunctions121501DataSource().(*svteo.TeoFunctions121501DataSource)
	setTeoFunctions121501Client(ds, client)

	sch := teoFunctions121501Schema(t)
	raw := buildTeoFunctions121501RawValue("zone-12345678", []string{"ef-12345"}, []map[string]interface{}{
		{"name": "name", "values": []string{"tf-test"}},
	})
	req := newTeoFunctions121501ReadRequest(sch, raw)
	resp := newTeoFunctions121501ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoFunctions121501DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())

	assert.False(t, result.Functions.IsNull())

	var items []svteo.TeoFunctions121501FunctionModel
	resp.Diagnostics.Append(result.Functions.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "ef-12345", items[0].FunctionId.ValueString())
	assert.Equal(t, "zone-12345678", items[0].ZoneId.ValueString())
	assert.Equal(t, "tf-test", items[0].Name.ValueString())
	assert.Equal(t, "tf-example-remark", items[0].Remark.ValueString())
	assert.Equal(t, "addEventListener('fetch', () => {})", items[0].Content.ValueString())
	assert.Equal(t, "tf-test.edgeone.app", items[0].Domain.ValueString())
	assert.Equal(t, "2024-01-01T00:00:00Z", items[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-02T00:00:00Z", items[0].UpdateTime.ValueString())

	var restrictions []svteo.TeoFunctions121501ComplianceRestrictionModel
	resp.Diagnostics.Append(items[0].DomainComplianceRestrictions.ElementsAs(context.Background(), &restrictions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, restrictions, 1)
	assert.Equal(t, "ICP_RECORD_REQUIRED", restrictions[0].Reason.ValueString())
	assert.Equal(t, "CN", restrictions[0].Region.ValueString())
}

// TestTeoFunctions121501_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestTeoFunctions121501_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		if request.FunctionIds != nil {
			t.Errorf("expected no function id filter to be sent, got %v", request.FunctionIds)
		}

		if request.Filters != nil {
			t.Errorf("expected no filters to be sent, got %v", request.Filters)
		}

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{}}, nil
	})

	ds := svteo.NewTeoFunctions121501DataSource().(*svteo.TeoFunctions121501DataSource)
	setTeoFunctions121501Client(ds, client)

	sch := teoFunctions121501Schema(t)
	raw := buildTeoFunctions121501RawValue("zone-12345678", nil, nil)
	req := newTeoFunctions121501ReadRequest(sch, raw)
	resp := newTeoFunctions121501ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoFunctions121501DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Functions.IsNull())

	var items []svteo.TeoFunctions121501FunctionModel
	resp.Diagnostics.Append(result.Functions.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoFunctions121501_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTeoFunctions121501_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoFunctions121501DataSource().(*svteo.TeoFunctions121501DataSource)
	setTeoFunctions121501Client(ds, client)

	sch := teoFunctions121501Schema(t)
	raw := buildTeoFunctions121501RawValue("zone-12345678", nil, nil)
	req := newTeoFunctions121501ReadRequest(sch, raw)
	resp := newTeoFunctions121501ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoFunctions121501Service_ReadAllPages verifies that the service layer
// loops through every page and returns the complete set (the total count stays
// internal).
func TestTeoFunctions121501Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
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

			functions := make([]*teov20220901.Function, 0, 100)
			for i := 0; i < 100; i++ {
				functions = append(functions, &teov20220901.Function{
					FunctionId: teoFunctions121501Str(fmt.Sprintf("ef-page1-%d", i)),
				})
			}

			return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
				TotalCount: teoFunctions121501Int64(101),
				Functions:  functions,
				RequestId:  teoFunctions121501Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
				TotalCount: teoFunctions121501Int64(101),
				Functions: []*teov20220901.Function{
					{FunctionId: teoFunctions121501Str("ef-page2-0")},
				},
				RequestId: teoFunctions121501Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeFunctionsResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = teoFunctions121501Str("zone-12345678")

	functions, err := service.DescribeTeoFunctions(context.Background(), describeFunctionsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(functions) != 101 {
		t.Fatalf("expected 101 functions across pages, got %d", len(functions))
	}

	if functions[0].FunctionId == nil || *functions[0].FunctionId != "ef-page1-0" {
		t.Errorf("unexpected first function id: %v", functions[0].FunctionId)
	}

	if functions[100].FunctionId == nil || *functions[100].FunctionId != "ef-page2-0" {
		t.Errorf("unexpected last function id: %v", functions[100].FunctionId)
	}
}
