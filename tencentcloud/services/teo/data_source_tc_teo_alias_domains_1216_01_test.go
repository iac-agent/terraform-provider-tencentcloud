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

func teoAliasDomains121601Str(s string) *string { return &s }

func teoAliasDomains121601Int64(v int64) *int64 { return &v }

// teoAliasDomains121601Schema returns the framework data source schema used to
// build the raw config/state value.
func teoAliasDomains121601Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoAliasDomains121601DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoAliasDomains121601FilterType builds the tftypes.Object type for a filters
// element.
func teoAliasDomains121601FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoAliasDomains121601AliasDomainType builds the tftypes.Object type for an
// alias_domains element.
func teoAliasDomains121601AliasDomainType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"alias_name":  tftypes.String,
			"zone_id":     tftypes.String,
			"target_name": tftypes.String,
			"status":      tftypes.String,
			"forbid_mode": tftypes.Number,
			"created_on":  tftypes.String,
			"modified_on": tftypes.String,
		},
	}
}

// teoAliasDomains121601RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoAliasDomains121601RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"zone_id":       tftypes.String,
			"filters":       tftypes.List{ElementType: teoAliasDomains121601FilterType()},
			"alias_domains": tftypes.List{ElementType: teoAliasDomains121601AliasDomainType()},
		},
	}
}

// buildTeoAliasDomains121601RawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildTeoAliasDomains121601RawValue(zoneId string, filters []tftypes.Value) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoAliasDomains121601FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoAliasDomains121601FilterType()}, filters)
	}

	attrs := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, nil),
		"zone_id":       tftypes.NewValue(tftypes.String, zoneId),
		"filters":       filtersValue,
		"alias_domains": tftypes.NewValue(tftypes.List{ElementType: teoAliasDomains121601AliasDomainType()}, nil),
	}

	return tftypes.NewValue(teoAliasDomains121601RootType(), attrs)
}

// setTeoAliasDomains121601Client injects a mock connectivity client into the
// data source instance via the Configure method.
func setTeoAliasDomains121601Client(d *svteo.TeoAliasDomains121601DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoAliasDomains121601ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoAliasDomains121601ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoAliasDomains121601" -v -count=1 -gcflags="all=-l"

// TestTeoAliasDomains121601_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoAliasDomains121601_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoAliasDomains121601DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_alias_domains_1216_01", metaResp.TypeName)

	sch := teoAliasDomains121601Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.Equal(t, types.StringType, filters.NestedObject.Attributes["values"].(schema.ListAttribute).ElementType)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	aliasDomains := attrs["alias_domains"].(schema.ListNestedAttribute)
	assert.True(t, aliasDomains.Computed)
	assert.True(t, aliasDomains.NestedObject.Attributes["alias_name"].(schema.StringAttribute).Computed)
	assert.True(t, aliasDomains.NestedObject.Attributes["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, aliasDomains.NestedObject.Attributes["target_name"].(schema.StringAttribute).Computed)
	assert.True(t, aliasDomains.NestedObject.Attributes["status"].(schema.StringAttribute).Computed)
	assert.True(t, aliasDomains.NestedObject.Attributes["forbid_mode"].(schema.Int64Attribute).Computed)
	assert.True(t, aliasDomains.NestedObject.Attributes["created_on"].(schema.StringAttribute).Computed)
	assert.True(t, aliasDomains.NestedObject.Attributes["modified_on"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoAliasDomains121601_ReadBasic tests a successful read with one alias
// domain and asserts every leaf field is read back.
func TestTeoAliasDomains121601_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAliasDomains", func(request *teov20220901.DescribeAliasDomainsRequest) (*teov20220901.DescribeAliasDomainsResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if len(request.Filters) != 1 || request.Filters[0] == nil {
			t.Fatalf("expected one filter to be passed to the API request, got %v", request.Filters)
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "alias-name" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "alias.example.com" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		if request.Filters[0].Fuzzy == nil || !*request.Filters[0].Fuzzy {
			t.Errorf("expected fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribeAliasDomainsResponse{Response: &teov20220901.DescribeAliasDomainsResponseParams{
			TotalCount: teoAliasDomains121601Int64(1),
			AliasDomains: []*teov20220901.AliasDomain{
				{
					AliasName:  teoAliasDomains121601Str("alias.example.com"),
					ZoneId:     teoAliasDomains121601Str("zone-12345678"),
					TargetName: teoAliasDomains121601Str("target.example.com"),
					Status:     teoAliasDomains121601Str("active"),
					ForbidMode: teoAliasDomains121601Int64(0),
					CreatedOn:  teoAliasDomains121601Str("2024-01-01 00:00:00"),
					ModifiedOn: teoAliasDomains121601Str("2024-01-02 00:00:00"),
				},
			},
			RequestId: teoAliasDomains121601Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoAliasDomains121601DataSource().(*svteo.TeoAliasDomains121601DataSource)
	setTeoAliasDomains121601Client(ds, client)

	sch := teoAliasDomains121601Schema(t)
	filter := tftypes.NewValue(teoAliasDomains121601FilterType(), map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, "alias-name"),
		"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "alias.example.com")}),
		"fuzzy":  tftypes.NewValue(tftypes.Bool, true),
	})
	raw := buildTeoAliasDomains121601RawValue("zone-12345678", []tftypes.Value{filter})
	req := newTeoAliasDomains121601ReadRequest(sch, raw)
	resp := newTeoAliasDomains121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAliasDomains121601DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())

	assert.False(t, result.AliasDomains.IsNull())

	var items []svteo.TeoAliasDomains121601AliasDomainModel
	resp.Diagnostics.Append(result.AliasDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "alias.example.com", items[0].AliasName.ValueString())
	assert.Equal(t, "zone-12345678", items[0].ZoneId.ValueString())
	assert.Equal(t, "target.example.com", items[0].TargetName.ValueString())
	assert.Equal(t, "active", items[0].Status.ValueString())
	assert.Equal(t, int64(0), items[0].ForbidMode.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreatedOn.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].ModifiedOn.ValueString())
}

// TestTeoAliasDomains121601_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestTeoAliasDomains121601_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAliasDomains", func(request *teov20220901.DescribeAliasDomainsRequest) (*teov20220901.DescribeAliasDomainsResponse, error) {
		if request.Filters != nil {
			t.Errorf("expected no filters to be sent, got %v", request.Filters)
		}

		return &teov20220901.DescribeAliasDomainsResponse{Response: &teov20220901.DescribeAliasDomainsResponseParams{}}, nil
	})

	ds := svteo.NewTeoAliasDomains121601DataSource().(*svteo.TeoAliasDomains121601DataSource)
	setTeoAliasDomains121601Client(ds, client)

	sch := teoAliasDomains121601Schema(t)
	raw := buildTeoAliasDomains121601RawValue("zone-12345678", nil)
	req := newTeoAliasDomains121601ReadRequest(sch, raw)
	resp := newTeoAliasDomains121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAliasDomains121601DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AliasDomains.IsNull())

	var items []svteo.TeoAliasDomains121601AliasDomainModel
	resp.Diagnostics.Append(result.AliasDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoAliasDomains121601_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTeoAliasDomains121601_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAliasDomains", func(request *teov20220901.DescribeAliasDomainsRequest) (*teov20220901.DescribeAliasDomainsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoAliasDomains121601DataSource().(*svteo.TeoAliasDomains121601DataSource)
	setTeoAliasDomains121601Client(ds, client)

	sch := teoAliasDomains121601Schema(t)
	raw := buildTeoAliasDomains121601RawValue("zone-12345678", nil)
	req := newTeoAliasDomains121601ReadRequest(sch, raw)
	resp := newTeoAliasDomains121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoAliasDomains121601Service_ReadAllPages verifies that the service layer
// loops through every page and returns the complete set (the total count stays
// internal).
func TestTeoAliasDomains121601Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeAliasDomains", func(request *teov20220901.DescribeAliasDomainsRequest) (*teov20220901.DescribeAliasDomainsResponse, error) {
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

			aliasDomains := make([]*teov20220901.AliasDomain, 0, 100)
			for i := 0; i < 100; i++ {
				aliasDomains = append(aliasDomains, &teov20220901.AliasDomain{
					AliasName: teoAliasDomains121601Str(fmt.Sprintf("alias-page1-%d.example.com", i)),
					Status:    teoAliasDomains121601Str("active"),
				})
			}

			return &teov20220901.DescribeAliasDomainsResponse{Response: &teov20220901.DescribeAliasDomainsResponseParams{
				TotalCount:   teoAliasDomains121601Int64(101),
				AliasDomains: aliasDomains,
				RequestId:    teoAliasDomains121601Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeAliasDomainsResponse{Response: &teov20220901.DescribeAliasDomainsResponseParams{
				TotalCount: teoAliasDomains121601Int64(101),
				AliasDomains: []*teov20220901.AliasDomain{
					{AliasName: teoAliasDomains121601Str("alias-page2-0.example.com"), Status: teoAliasDomains121601Str("pending")},
				},
				RequestId: teoAliasDomains121601Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeAliasDomainsResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeAliasDomainsRequest := teov20220901.NewDescribeAliasDomainsRequest()
	describeAliasDomainsRequest.ZoneId = teoAliasDomains121601Str("zone-12345678")

	aliasDomains, err := service.DescribeTeoAliasDomains(context.Background(), describeAliasDomainsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(aliasDomains) != 101 {
		t.Fatalf("expected 101 alias domains across pages, got %d", len(aliasDomains))
	}

	if aliasDomains[0].AliasName == nil || *aliasDomains[0].AliasName != "alias-page1-0.example.com" {
		t.Errorf("unexpected first alias domain name: %v", aliasDomains[0].AliasName)
	}

	if aliasDomains[100].AliasName == nil || *aliasDomains[100].AliasName != "alias-page2-0.example.com" {
		t.Errorf("unexpected last alias domain name: %v", aliasDomains[100].AliasName)
	}
}
