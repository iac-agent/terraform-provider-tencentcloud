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

func teoFunctions1215Str(s string) *string { return &s }

func teoFunctions1215Int64(v int64) *int64 { return &v }

// teoFunctions1215Schema returns the framework data source schema used to
// build the raw config/state value.
func teoFunctions1215Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoFunctions1215DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoFunctions1215FilterType builds the tftypes.Object type for a filters
// element.
func teoFunctions1215FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoFunctions1215ComplianceRestrictionType builds the tftypes.Object type
// for a domain_compliance_restrictions element.
func teoFunctions1215ComplianceRestrictionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"reason": tftypes.String,
			"region": tftypes.String,
		},
	}
}

// teoFunctions1215FunctionType builds the tftypes.Object type for a functions
// element.
func teoFunctions1215FunctionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"function_id":                    tftypes.String,
			"zone_id":                        tftypes.String,
			"name":                           tftypes.String,
			"remark":                         tftypes.String,
			"content":                        tftypes.String,
			"domain":                         tftypes.String,
			"domain_compliance_restrictions": tftypes.List{ElementType: teoFunctions1215ComplianceRestrictionType()},
			"create_time":                    tftypes.String,
			"update_time":                    tftypes.String,
		},
	}
}

// teoFunctions1215RootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func teoFunctions1215RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":           tftypes.String,
			"zone_id":      tftypes.String,
			"function_ids": tftypes.List{ElementType: tftypes.String},
			"filters":      tftypes.List{ElementType: teoFunctions1215FilterType()},
			"functions":    tftypes.List{ElementType: teoFunctions1215FunctionType()},
		},
	}
}

// buildTeoFunctions1215RawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildTeoFunctions1215RawValue(zoneId string, functionIds []string, filterName string, filterValues []string) tftypes.Value {
	functionIdsValue := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	if functionIds != nil {
		values := make([]tftypes.Value, 0, len(functionIds))
		for _, id := range functionIds {
			values = append(values, tftypes.NewValue(tftypes.String, id))
		}

		functionIdsValue = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, values)
	}

	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoFunctions1215FilterType()}, nil)
	if filterName != "" {
		valuesList := make([]tftypes.Value, 0, len(filterValues))
		for _, v := range filterValues {
			valuesList = append(valuesList, tftypes.NewValue(tftypes.String, v))
		}

		filterValue := tftypes.NewValue(teoFunctions1215FilterType(), map[string]tftypes.Value{
			"name":   tftypes.NewValue(tftypes.String, filterName),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, valuesList),
		})
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoFunctions1215FilterType()}, []tftypes.Value{filterValue})
	}

	attrs := map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, nil),
		"zone_id":      tftypes.NewValue(tftypes.String, zoneId),
		"function_ids": functionIdsValue,
		"filters":      filtersValue,
		"functions":    tftypes.NewValue(tftypes.List{ElementType: teoFunctions1215FunctionType()}, nil),
	}

	return tftypes.NewValue(teoFunctions1215RootType(), attrs)
}

// setTeoFunctions1215Client injects a mock connectivity client into the data
// source instance via the Configure method.
func setTeoFunctions1215Client(d *svteo.TeoFunctions1215DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoFunctions1215ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoFunctions1215ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctions1215" -v -count=1 -gcflags="all=-l"

// TestTeoFunctions1215_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoFunctions1215_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoFunctions1215DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_functions_1215", metaResp.TypeName)

	sch := teoFunctions1215Schema(t)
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
	assert.True(t, functions.NestedObject.Attributes["function_id"].(schema.StringAttribute).Computed)
	assert.True(t, functions.NestedObject.Attributes["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, functions.NestedObject.Attributes["name"].(schema.StringAttribute).Computed)
	assert.True(t, functions.NestedObject.Attributes["remark"].(schema.StringAttribute).Computed)
	assert.True(t, functions.NestedObject.Attributes["content"].(schema.StringAttribute).Computed)
	assert.True(t, functions.NestedObject.Attributes["domain"].(schema.StringAttribute).Computed)
	assert.True(t, functions.NestedObject.Attributes["create_time"].(schema.StringAttribute).Computed)
	assert.True(t, functions.NestedObject.Attributes["update_time"].(schema.StringAttribute).Computed)

	restrictions := functions.NestedObject.Attributes["domain_compliance_restrictions"].(schema.ListNestedAttribute)
	assert.True(t, restrictions.Computed)
	assert.True(t, restrictions.NestedObject.Attributes["reason"].(schema.StringAttribute).Computed)
	assert.True(t, restrictions.NestedObject.Attributes["region"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoFunctions1215_ReadBasic tests a successful read with one function
// and asserts every leaf field is read back.
func TestTeoFunctions1215_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-293e7s5jne1" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if len(request.FunctionIds) != 1 || request.FunctionIds[0] == nil || *request.FunctionIds[0] != "ef-jjhvk7ec" {
			t.Errorf("expected function ids to be passed to the API request, got %v", request.FunctionIds)
		}

		if len(request.Filters) != 1 || request.Filters[0] == nil {
			t.Errorf("expected filters to be passed to the API request, got %v", request.Filters)
		} else {
			if request.Filters[0].Name == nil || *request.Filters[0].Name != "name" {
				t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
			}
			if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "example-function" {
				t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
			}
		}

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			TotalCount: teoFunctions1215Int64(1),
			Functions: []*teov20220901.Function{
				{
					FunctionId: teoFunctions1215Str("ef-jjhvk7ec"),
					ZoneId:     teoFunctions1215Str("zone-293e7s5jne1"),
					Name:       teoFunctions1215Str("example-function"),
					Remark:     teoFunctions1215Str("tf-example-remark"),
					Content:    teoFunctions1215Str("console.log('hello');"),
					Domain:     teoFunctions1215Str("example.eo-edgefunctions.com"),
					DomainComplianceRestrictions: []*teov20220901.ComplianceRestriction{
						{
							Reason: teoFunctions1215Str("GOVERNMENT_ORDER"),
							Region: teoFunctions1215Str("CN"),
						},
					},
					CreateTime: teoFunctions1215Str("2024-01-01T00:00:00Z"),
					UpdateTime: teoFunctions1215Str("2024-01-02T00:00:00Z"),
				},
			},
			RequestId: teoFunctions1215Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoFunctions1215DataSource().(*svteo.TeoFunctions1215DataSource)
	setTeoFunctions1215Client(ds, client)

	sch := teoFunctions1215Schema(t)
	raw := buildTeoFunctions1215RawValue("zone-293e7s5jne1", []string{"ef-jjhvk7ec"}, "name", []string{"example-function"})
	req := newTeoFunctions1215ReadRequest(sch, raw)
	resp := newTeoFunctions1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoFunctions1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-293e7s5jne1", result.ZoneId.ValueString())

	assert.False(t, result.Functions.IsNull())

	var items []svteo.TeoFunctions1215FunctionModel
	resp.Diagnostics.Append(result.Functions.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "ef-jjhvk7ec", items[0].FunctionId.ValueString())
	assert.Equal(t, "zone-293e7s5jne1", items[0].ZoneId.ValueString())
	assert.Equal(t, "example-function", items[0].Name.ValueString())
	assert.Equal(t, "tf-example-remark", items[0].Remark.ValueString())
	assert.Equal(t, "console.log('hello');", items[0].Content.ValueString())
	assert.Equal(t, "example.eo-edgefunctions.com", items[0].Domain.ValueString())
	assert.Equal(t, "2024-01-01T00:00:00Z", items[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-02T00:00:00Z", items[0].UpdateTime.ValueString())

	var restrictions []svteo.TeoFunctions1215ComplianceRestrictionModel
	resp.Diagnostics.Append(items[0].DomainComplianceRestrictions.ElementsAs(context.Background(), &restrictions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, restrictions, 1)
	assert.Equal(t, "GOVERNMENT_ORDER", restrictions[0].Reason.ValueString())
	assert.Equal(t, "CN", restrictions[0].Region.ValueString())
}

// TestTeoFunctions1215_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestTeoFunctions1215_ReadEmpty(t *testing.T) {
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

	ds := svteo.NewTeoFunctions1215DataSource().(*svteo.TeoFunctions1215DataSource)
	setTeoFunctions1215Client(ds, client)

	sch := teoFunctions1215Schema(t)
	raw := buildTeoFunctions1215RawValue("zone-293e7s5jne1", nil, "", nil)
	req := newTeoFunctions1215ReadRequest(sch, raw)
	resp := newTeoFunctions1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoFunctions1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Functions.IsNull())

	var items []svteo.TeoFunctions1215FunctionModel
	resp.Diagnostics.Append(result.Functions.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoFunctions1215_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTeoFunctions1215_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoFunctions1215DataSource().(*svteo.TeoFunctions1215DataSource)
	setTeoFunctions1215Client(ds, client)

	sch := teoFunctions1215Schema(t)
	raw := buildTeoFunctions1215RawValue("zone-293e7s5jne1", nil, "", nil)
	req := newTeoFunctions1215ReadRequest(sch, raw)
	resp := newTeoFunctions1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoFunctions1215Service_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// set (the total count stays internal).
func TestTeoFunctions1215Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 200.
		if request.Limit == nil || *request.Limit != 200 {
			t.Errorf("expected Limit 200 on call %d, got %v", callCount, request.Limit)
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
			functions := make([]*teov20220901.Function, 0, 200)
			for i := 0; i < 200; i++ {
				functions = append(functions, &teov20220901.Function{
					FunctionId: teoFunctions1215Str(fmt.Sprintf("ef-page1-%d", i)),
				})
			}

			return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
				TotalCount: teoFunctions1215Int64(201),
				Functions:  functions,
				RequestId:  teoFunctions1215Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 200 {
				t.Errorf("expected offset 200 on second call, got %d", offset)
			}

			return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
				TotalCount: teoFunctions1215Int64(201),
				Functions: []*teov20220901.Function{
					{FunctionId: teoFunctions1215Str("ef-page2-0")},
				},
				RequestId: teoFunctions1215Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeFunctionsResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeFunctionsRequest := teov20220901.NewDescribeFunctionsRequest()
	describeFunctionsRequest.ZoneId = teoFunctions1215Str("zone-293e7s5jne1")

	functions, err := service.DescribeTeoFunctions(context.Background(), describeFunctionsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(functions) != 201 {
		t.Fatalf("expected 201 functions across pages, got %d", len(functions))
	}
	if functions[0].FunctionId == nil || *functions[0].FunctionId != "ef-page1-0" {
		t.Errorf("unexpected first function id: %v", functions[0].FunctionId)
	}
	if functions[200].FunctionId == nil || *functions[200].FunctionId != "ef-page2-0" {
		t.Errorf("unexpected last function id: %v", functions[200].FunctionId)
	}
}
