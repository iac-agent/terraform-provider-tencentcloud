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

func teoCustomErrorPages1214Str(s string) *string { return &s }

func teoCustomErrorPages1214Uint64(v uint64) *uint64 { return &v }

// teoCustomErrorPages1214Schema returns the framework data source schema used
// to build the raw config/state value.
func teoCustomErrorPages1214Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoCustomErrorPages1214DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoCustomErrorPages1214FilterType builds the tftypes.Object type for a
// filters element.
func teoCustomErrorPages1214FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoCustomErrorPages1214ReferenceType builds the tftypes.Object type for a
// references element.
func teoCustomErrorPages1214ReferenceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"business_id": tftypes.String,
		},
	}
}

// teoCustomErrorPages1214ErrorPageType builds the tftypes.Object type for an
// error_pages element.
func teoCustomErrorPages1214ErrorPageType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"page_id":      tftypes.String,
			"zone_id":      tftypes.String,
			"name":         tftypes.String,
			"content_type": tftypes.String,
			"description":  tftypes.String,
			"content":      tftypes.String,
			"references":   tftypes.List{ElementType: teoCustomErrorPages1214ReferenceType()},
		},
	}
}

// teoCustomErrorPages1214RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoCustomErrorPages1214RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"zone_id":     tftypes.String,
			"filters":     tftypes.List{ElementType: teoCustomErrorPages1214FilterType()},
			"error_pages": tftypes.List{ElementType: teoCustomErrorPages1214ErrorPageType()},
		},
	}
}

// buildTeoCustomErrorPages1214RawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildTeoCustomErrorPages1214RawValue(zoneId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"zone_id":     tftypes.NewValue(tftypes.String, zoneId),
		"filters":     tftypes.NewValue(tftypes.List{ElementType: teoCustomErrorPages1214FilterType()}, nil),
		"error_pages": tftypes.NewValue(tftypes.List{ElementType: teoCustomErrorPages1214ErrorPageType()}, nil),
	}

	return tftypes.NewValue(teoCustomErrorPages1214RootType(), attrs)
}

// setTeoCustomErrorPages1214Client injects a mock connectivity client into the
// data source instance via the Configure method.
func setTeoCustomErrorPages1214Client(d *svteo.TeoCustomErrorPages1214DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoCustomErrorPages1214ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoCustomErrorPages1214ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTeoCustomErrorPages1214_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoCustomErrorPages1214_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoCustomErrorPages1214DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_custom_error_pages_1214", metaResp.TypeName)

	sch := teoCustomErrorPages1214Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	errorPages := attrs["error_pages"].(schema.ListNestedAttribute)
	assert.True(t, errorPages.Computed)
	assert.True(t, errorPages.NestedObject.Attributes["page_id"].(schema.StringAttribute).Computed)
	assert.True(t, errorPages.NestedObject.Attributes["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, errorPages.NestedObject.Attributes["name"].(schema.StringAttribute).Computed)
	assert.True(t, errorPages.NestedObject.Attributes["content_type"].(schema.StringAttribute).Computed)
	assert.True(t, errorPages.NestedObject.Attributes["description"].(schema.StringAttribute).Computed)
	assert.True(t, errorPages.NestedObject.Attributes["content"].(schema.StringAttribute).Computed)

	references := errorPages.NestedObject.Attributes["references"].(schema.ListNestedAttribute)
	assert.True(t, references.Computed)
	assert.True(t, references.NestedObject.Attributes["business_id"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoCustomErrorPages1214_ReadBasic tests a successful read with one error
// page and asserts every leaf field is read back.
func TestTeoCustomErrorPages1214_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeCustomErrorPages", func(request *teov20220901.DescribeCustomErrorPagesRequest) (*teov20220901.DescribeCustomErrorPagesResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		return &teov20220901.DescribeCustomErrorPagesResponse{Response: &teov20220901.DescribeCustomErrorPagesResponseParams{
			TotalCount: teoCustomErrorPages1214Uint64(1),
			ErrorPages: []*teov20220901.CustomErrorPage{
				{
					PageId:      teoCustomErrorPages1214Str("page-12345"),
					ZoneId:      teoCustomErrorPages1214Str("zone-12345678"),
					Name:        teoCustomErrorPages1214Str("tf-test-page"),
					ContentType: teoCustomErrorPages1214Str("application/json"),
					Description: teoCustomErrorPages1214Str("tf-test-description"),
					Content:     teoCustomErrorPages1214Str("{\"title\": \"tf-test\"}"),
					References: []*teov20220901.ErrorPageReference{
						{
							BusinessId: teoCustomErrorPages1214Str("rule-12345"),
						},
					},
				},
			},
			RequestId: teoCustomErrorPages1214Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoCustomErrorPages1214DataSource().(*svteo.TeoCustomErrorPages1214DataSource)
	setTeoCustomErrorPages1214Client(ds, client)

	sch := teoCustomErrorPages1214Schema(t)
	raw := buildTeoCustomErrorPages1214RawValue("zone-12345678")
	req := newTeoCustomErrorPages1214ReadRequest(sch, raw)
	resp := newTeoCustomErrorPages1214ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoCustomErrorPages1214DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.ErrorPages.IsNull())

	var items []svteo.TeoCustomErrorPages1214ErrorPageModel
	resp.Diagnostics.Append(result.ErrorPages.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "page-12345", items[0].PageId.ValueString())
	assert.Equal(t, "zone-12345678", items[0].ZoneId.ValueString())
	assert.Equal(t, "tf-test-page", items[0].Name.ValueString())
	assert.Equal(t, "application/json", items[0].ContentType.ValueString())
	assert.Equal(t, "tf-test-description", items[0].Description.ValueString())
	assert.Equal(t, "{\"title\": \"tf-test\"}", items[0].Content.ValueString())

	var references []svteo.TeoCustomErrorPages1214ReferenceModel
	resp.Diagnostics.Append(items[0].References.ElementsAs(context.Background(), &references, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, references, 1)
	assert.Equal(t, "rule-12345", references[0].BusinessId.ValueString())
}

// TestTeoCustomErrorPages1214_ReadWithFilters tests that the filters query
// input is expanded into the SDK request.
func TestTeoCustomErrorPages1214_ReadWithFilters(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeCustomErrorPages", func(request *teov20220901.DescribeCustomErrorPagesRequest) (*teov20220901.DescribeCustomErrorPagesResponse, error) {
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter to be passed to the API request, got %d", len(request.Filters))
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "page-id" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "page-12345" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != true {
			t.Errorf("expected filter fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribeCustomErrorPagesResponse{Response: &teov20220901.DescribeCustomErrorPagesResponseParams{
			ErrorPages: []*teov20220901.CustomErrorPage{},
			RequestId:  teoCustomErrorPages1214Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoCustomErrorPages1214DataSource().(*svteo.TeoCustomErrorPages1214DataSource)
	setTeoCustomErrorPages1214Client(ds, client)

	sch := teoCustomErrorPages1214Schema(t)
	attrs := map[string]tftypes.Value{
		"id":      tftypes.NewValue(tftypes.String, nil),
		"zone_id": tftypes.NewValue(tftypes.String, "zone-12345678"),
		"filters": tftypes.NewValue(tftypes.List{ElementType: teoCustomErrorPages1214FilterType()}, []tftypes.Value{
			tftypes.NewValue(teoCustomErrorPages1214FilterType(), map[string]tftypes.Value{
				"name": tftypes.NewValue(tftypes.String, "page-id"),
				"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "page-12345"),
				}),
				"fuzzy": tftypes.NewValue(tftypes.Bool, true),
			}),
		}),
		"error_pages": tftypes.NewValue(tftypes.List{ElementType: teoCustomErrorPages1214ErrorPageType()}, nil),
	}
	raw := tftypes.NewValue(teoCustomErrorPages1214RootType(), attrs)
	req := newTeoCustomErrorPages1214ReadRequest(sch, raw)
	resp := newTeoCustomErrorPages1214ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoCustomErrorPages1214DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Id.IsNull())
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestTeoCustomErrorPages1214_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestTeoCustomErrorPages1214_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeCustomErrorPages", func(request *teov20220901.DescribeCustomErrorPagesRequest) (*teov20220901.DescribeCustomErrorPagesResponse, error) {
		return &teov20220901.DescribeCustomErrorPagesResponse{Response: &teov20220901.DescribeCustomErrorPagesResponseParams{}}, nil
	})

	ds := svteo.NewTeoCustomErrorPages1214DataSource().(*svteo.TeoCustomErrorPages1214DataSource)
	setTeoCustomErrorPages1214Client(ds, client)

	sch := teoCustomErrorPages1214Schema(t)
	raw := buildTeoCustomErrorPages1214RawValue("zone-12345678")
	req := newTeoCustomErrorPages1214ReadRequest(sch, raw)
	resp := newTeoCustomErrorPages1214ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoCustomErrorPages1214DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.ErrorPages.IsNull())

	var items []svteo.TeoCustomErrorPages1214ErrorPageModel
	resp.Diagnostics.Append(result.ErrorPages.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoCustomErrorPages1214_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestTeoCustomErrorPages1214_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeCustomErrorPages", func(request *teov20220901.DescribeCustomErrorPagesRequest) (*teov20220901.DescribeCustomErrorPagesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoCustomErrorPages1214DataSource().(*svteo.TeoCustomErrorPages1214DataSource)
	setTeoCustomErrorPages1214Client(ds, client)

	sch := teoCustomErrorPages1214Schema(t)
	raw := buildTeoCustomErrorPages1214RawValue("zone-12345678")
	req := newTeoCustomErrorPages1214ReadRequest(sch, raw)
	resp := newTeoCustomErrorPages1214ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoCustomErrorPages1214Service_ReadAllPages verifies that the service
// layer loops through every page with the fixed page size and returns the
// complete set (the total count stays internal).
func TestTeoCustomErrorPages1214Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeCustomErrorPages", func(request *teov20220901.DescribeCustomErrorPagesRequest) (*teov20220901.DescribeCustomErrorPagesResponse, error) {
		callCount++

		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}

		var offset uint64
		if request.Offset != nil {
			offset = *request.Offset
		}

		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}

			errorPages := make([]*teov20220901.CustomErrorPage, 0, 100)
			for i := 0; i < 100; i++ {
				errorPages = append(errorPages, &teov20220901.CustomErrorPage{
					PageId: teoCustomErrorPages1214Str(fmt.Sprintf("page-page1-%d", i)),
					Name:   teoCustomErrorPages1214Str("tf-test-page"),
				})
			}

			return &teov20220901.DescribeCustomErrorPagesResponse{Response: &teov20220901.DescribeCustomErrorPagesResponseParams{
				TotalCount: teoCustomErrorPages1214Uint64(101),
				ErrorPages: errorPages,
				RequestId:  teoCustomErrorPages1214Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeCustomErrorPagesResponse{Response: &teov20220901.DescribeCustomErrorPagesResponseParams{
				TotalCount: teoCustomErrorPages1214Uint64(101),
				ErrorPages: []*teov20220901.CustomErrorPage{
					{PageId: teoCustomErrorPages1214Str("page-page2-0"), Name: teoCustomErrorPages1214Str("tf-test-page")},
				},
				RequestId: teoCustomErrorPages1214Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeCustomErrorPagesResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeCustomErrorPagesRequest := teov20220901.NewDescribeCustomErrorPagesRequest()
	describeCustomErrorPagesRequest.ZoneId = teoCustomErrorPages1214Str("zone-12345678")

	errorPages, err := service.DescribeTeoCustomErrorPages(context.Background(), describeCustomErrorPagesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(errorPages) != 101 {
		t.Fatalf("expected 101 error pages across pages, got %d", len(errorPages))
	}
	if errorPages[0].PageId == nil || *errorPages[0].PageId != "page-page1-0" {
		t.Errorf("unexpected first error page id: %v", errorPages[0].PageId)
	}
	if errorPages[100].PageId == nil || *errorPages[100].PageId != "page-page2-0" {
		t.Errorf("unexpected last error page id: %v", errorPages[100].PageId)
	}
}
