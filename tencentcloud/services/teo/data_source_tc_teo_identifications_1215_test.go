package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func teoIdentifications1215Str(s string) *string { return &s }

// teoIdentifications1215Schema returns the framework data source schema used
// to build the raw config/state value.
func teoIdentifications1215Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoIdentifications1215DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoIdentifications1215FilterType builds the tftypes.Object type for a
// filters element.
func teoIdentifications1215FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoIdentifications1215AscriptionType builds the tftypes.Object type for an
// ascription object.
func teoIdentifications1215AscriptionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"subdomain":    tftypes.String,
			"record_type":  tftypes.String,
			"record_value": tftypes.String,
		},
	}
}

// teoIdentifications1215FileAscriptionType builds the tftypes.Object type for
// a file_ascription object.
func teoIdentifications1215FileAscriptionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"identify_path":    tftypes.String,
			"identify_content": tftypes.String,
		},
	}
}

// teoIdentifications1215IdentificationType builds the tftypes.Object type for
// an identifications element.
func teoIdentifications1215IdentificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_name":             tftypes.String,
			"domain":                tftypes.String,
			"status":                tftypes.String,
			"ascription":            teoIdentifications1215AscriptionType(),
			"original_name_servers": tftypes.List{ElementType: tftypes.String},
			"file_ascription":       teoIdentifications1215FileAscriptionType(),
		},
	}
}

// teoIdentifications1215RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoIdentifications1215RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":              tftypes.String,
			"filters":         tftypes.List{ElementType: teoIdentifications1215FilterType()},
			"identifications": tftypes.List{ElementType: teoIdentifications1215IdentificationType()},
		},
	}
}

// teoIdentifications1215FiltersValue builds the filters query input value.
func teoIdentifications1215FiltersValue(zoneName string) tftypes.Value {
	return tftypes.NewValue(tftypes.List{ElementType: teoIdentifications1215FilterType()}, []tftypes.Value{
		tftypes.NewValue(teoIdentifications1215FilterType(), map[string]tftypes.Value{
			"name": tftypes.NewValue(tftypes.String, "zone-name"),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, zoneName),
			}),
		}),
	})
}

// buildTeoIdentifications1215RawValue builds the raw config value with the
// given filters; every other attribute is unset (nil).
func buildTeoIdentifications1215RawValue(filters tftypes.Value) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, nil),
		"filters":         filters,
		"identifications": tftypes.NewValue(tftypes.List{ElementType: teoIdentifications1215IdentificationType()}, nil),
	}

	return tftypes.NewValue(teoIdentifications1215RootType(), attrs)
}

// setTeoIdentifications1215Client injects a mock connectivity client into the
// data source instance via the Configure method.
func setTeoIdentifications1215Client(d *svteo.TeoIdentifications1215DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoIdentifications1215ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoIdentifications1215ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoIdentifications1215" -v -count=1 -gcflags="all=-l"

// TestTeoIdentifications1215_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoIdentifications1215_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoIdentifications1215DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_identifications_1215", metaResp.TypeName)

	sch := teoIdentifications1215Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Required)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)

	identifications := attrs["identifications"].(schema.ListNestedAttribute)
	assert.True(t, identifications.Computed)
	assert.True(t, identifications.NestedObject.Attributes["zone_name"].(schema.StringAttribute).Computed)
	assert.True(t, identifications.NestedObject.Attributes["domain"].(schema.StringAttribute).Computed)
	assert.True(t, identifications.NestedObject.Attributes["status"].(schema.StringAttribute).Computed)
	assert.True(t, identifications.NestedObject.Attributes["original_name_servers"].(schema.ListAttribute).Computed)

	ascription := identifications.NestedObject.Attributes["ascription"].(schema.SingleNestedAttribute)
	assert.True(t, ascription.Computed)
	assert.True(t, ascription.Attributes["subdomain"].(schema.StringAttribute).Computed)
	assert.True(t, ascription.Attributes["record_type"].(schema.StringAttribute).Computed)
	assert.True(t, ascription.Attributes["record_value"].(schema.StringAttribute).Computed)

	fileAscription := identifications.NestedObject.Attributes["file_ascription"].(schema.SingleNestedAttribute)
	assert.True(t, fileAscription.Computed)
	assert.True(t, fileAscription.Attributes["identify_path"].(schema.StringAttribute).Computed)
	assert.True(t, fileAscription.Attributes["identify_content"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoIdentifications1215_ReadBasic tests a successful read with one
// identification and asserts every leaf field is read back.
func TestTeoIdentifications1215_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeIdentifications", func(request *teov20220901.DescribeIdentificationsRequest) (*teov20220901.DescribeIdentificationsResponse, error) {
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter to be passed to the API request, got %d", len(request.Filters))
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "zone-name" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "example.com" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		return &teov20220901.DescribeIdentificationsResponse{Response: &teov20220901.DescribeIdentificationsResponseParams{
			TotalCount: func(v int64) *int64 { return &v }(1),
			Identifications: []*teov20220901.Identification{
				{
					ZoneName: teoIdentifications1215Str("example.com"),
					Domain:   teoIdentifications1215Str("a.example.com"),
					Status:   teoIdentifications1215Str("pending"),
					OriginalNameServers: []*string{
						teoIdentifications1215Str("ns1.example.com"),
						teoIdentifications1215Str("ns2.example.com"),
					},
					Ascription: &teov20220901.AscriptionInfo{
						Subdomain:   teoIdentifications1215Str("edgeonereclaim"),
						RecordType:  teoIdentifications1215Str("TXT"),
						RecordValue: teoIdentifications1215Str("reclaim-value"),
					},
					FileAscription: &teov20220901.FileAscriptionInfo{
						IdentifyPath:    teoIdentifications1215Str("/.well-known/teo-verification"),
						IdentifyContent: teoIdentifications1215Str("verify-content"),
					},
				},
			},
			RequestId: teoIdentifications1215Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoIdentifications1215DataSource().(*svteo.TeoIdentifications1215DataSource)
	setTeoIdentifications1215Client(ds, client)

	sch := teoIdentifications1215Schema(t)
	raw := buildTeoIdentifications1215RawValue(teoIdentifications1215FiltersValue("example.com"))
	req := newTeoIdentifications1215ReadRequest(sch, raw)
	resp := newTeoIdentifications1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoIdentifications1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Identifications.IsNull())

	var items []svteo.TeoIdentifications1215IdentificationModel
	resp.Diagnostics.Append(result.Identifications.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "example.com", items[0].ZoneName.ValueString())
	assert.Equal(t, "a.example.com", items[0].Domain.ValueString())
	assert.Equal(t, "pending", items[0].Status.ValueString())

	var servers []string
	resp.Diagnostics.Append(items[0].OriginalNameServers.ElementsAs(context.Background(), &servers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.example.com", "ns2.example.com"}, servers)

	var ascription svteo.TeoIdentifications1215AscriptionModel
	resp.Diagnostics.Append(items[0].Ascription.As(context.Background(), &ascription, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "edgeonereclaim", ascription.Subdomain.ValueString())
	assert.Equal(t, "TXT", ascription.RecordType.ValueString())
	assert.Equal(t, "reclaim-value", ascription.RecordValue.ValueString())

	var fileAscription svteo.TeoIdentifications1215FileAscriptionModel
	resp.Diagnostics.Append(items[0].FileAscription.As(context.Background(), &fileAscription, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "/.well-known/teo-verification", fileAscription.IdentifyPath.ValueString())
	assert.Equal(t, "verify-content", fileAscription.IdentifyContent.ValueString())
}

// TestTeoIdentifications1215_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestTeoIdentifications1215_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeIdentifications", func(request *teov20220901.DescribeIdentificationsRequest) (*teov20220901.DescribeIdentificationsResponse, error) {
		return &teov20220901.DescribeIdentificationsResponse{Response: &teov20220901.DescribeIdentificationsResponseParams{}}, nil
	})

	ds := svteo.NewTeoIdentifications1215DataSource().(*svteo.TeoIdentifications1215DataSource)
	setTeoIdentifications1215Client(ds, client)

	sch := teoIdentifications1215Schema(t)
	raw := buildTeoIdentifications1215RawValue(teoIdentifications1215FiltersValue("example.com"))
	req := newTeoIdentifications1215ReadRequest(sch, raw)
	resp := newTeoIdentifications1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoIdentifications1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Identifications.IsNull())

	var items []svteo.TeoIdentifications1215IdentificationModel
	resp.Diagnostics.Append(result.Identifications.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoIdentifications1215_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestTeoIdentifications1215_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeIdentifications", func(request *teov20220901.DescribeIdentificationsRequest) (*teov20220901.DescribeIdentificationsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoIdentifications1215DataSource().(*svteo.TeoIdentifications1215DataSource)
	setTeoIdentifications1215Client(ds, client)

	sch := teoIdentifications1215Schema(t)
	raw := buildTeoIdentifications1215RawValue(teoIdentifications1215FiltersValue("example.com"))
	req := newTeoIdentifications1215ReadRequest(sch, raw)
	resp := newTeoIdentifications1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoIdentifications1215Service_ReadAllPages verifies that the service
// layer loops through every page and returns the complete set (the total count
// stays internal).
func TestTeoIdentifications1215Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeIdentifications", func(request *teov20220901.DescribeIdentificationsRequest) (*teov20220901.DescribeIdentificationsResponse, error) {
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

			identifications := make([]*teov20220901.Identification, 0, 100)
			for i := 0; i < 100; i++ {
				identifications = append(identifications, &teov20220901.Identification{
					ZoneName: teoIdentifications1215Str(fmt.Sprintf("zone-page1-%d.com", i)),
					Status:   teoIdentifications1215Str("pending"),
				})
			}

			return &teov20220901.DescribeIdentificationsResponse{Response: &teov20220901.DescribeIdentificationsResponseParams{
				TotalCount:      func(v int64) *int64 { return &v }(101),
				Identifications: identifications,
				RequestId:       teoIdentifications1215Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeIdentificationsResponse{Response: &teov20220901.DescribeIdentificationsResponseParams{
				TotalCount: func(v int64) *int64 { return &v }(101),
				Identifications: []*teov20220901.Identification{
					{ZoneName: teoIdentifications1215Str("zone-page2-0.com"), Status: teoIdentifications1215Str("finished")},
				},
				RequestId: teoIdentifications1215Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeIdentificationsResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeIdentificationsRequest := teov20220901.NewDescribeIdentificationsRequest()

	identifications, err := service.DescribeTeoIdentifications(context.Background(), describeIdentificationsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(identifications) != 101 {
		t.Fatalf("expected 101 identifications across pages, got %d", len(identifications))
	}

	if identifications[0].ZoneName == nil || *identifications[0].ZoneName != "zone-page1-0.com" {
		t.Errorf("unexpected first zone name: %v", identifications[0].ZoneName)
	}

	if identifications[100].ZoneName == nil || *identifications[100].ZoneName != "zone-page2-0.com" {
		t.Errorf("unexpected last zone name: %v", identifications[100].ZoneName)
	}
}
