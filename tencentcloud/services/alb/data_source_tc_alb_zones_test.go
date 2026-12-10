package alb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

func albZonesStr(s string) *string { return &s }

// albZonesSchema returns the framework data source schema used to build the
// raw config/state value.
func albZonesSchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbZonesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albZonesRootType builds the tftypes.Object type for the data source root,
// mirroring every schema attribute.
func albZonesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"zone_status": tftypes.String,
			"zones":       tftypes.List{ElementType: albZonesItemType()},
		},
	}
}

// albZonesItemType builds the tftypes.Object type for a zones element.
func albZonesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"local_name":  tftypes.String,
			"zone_id":     tftypes.String,
			"zone_status": tftypes.String,
		},
	}
}

// buildAlbZonesRawValue builds the raw config value with no query input set.
func buildAlbZonesRawValue() tftypes.Value {
	return buildAlbZonesRawValueWithZoneStatus(nil)
}

// buildAlbZonesRawValueWithZoneStatus builds the raw config value with the
// optional zone_status filter set to the given value (nil keeps it unset).
func buildAlbZonesRawValueWithZoneStatus(zoneStatus *string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"zone_status": tftypes.NewValue(tftypes.String, zoneStatus),
		"zones":       tftypes.NewValue(tftypes.List{ElementType: albZonesItemType()}, nil),
	}

	return tftypes.NewValue(albZonesRootType(), attrs)
}

// setAlbZonesClient injects a mock connectivity client into the data source
// instance via the Configure method.
func setAlbZonesClient(d *svalb.AlbZonesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbZonesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbZonesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbZones_MetadataAndSchema validates metadata and schema definition.
func TestAlbZones_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbZonesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_zones", metaResp.TypeName)

	sch := albZonesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zones"].(schema.ListNestedAttribute).Computed)

	// zone_status is an optional query input used to filter the result.
	zoneStatusAttr, ok := attrs["zone_status"].(schema.StringAttribute)
	assert.True(t, ok, "zone_status must be a string attribute")
	assert.True(t, zoneStatusAttr.Optional)
	assert.False(t, zoneStatusAttr.Computed)
	assert.False(t, zoneStatusAttr.Required)

	nested := attrs["zones"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, nested["local_name"].(schema.StringAttribute).Computed)
	assert.True(t, nested["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, nested["zone_status"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbZones_ReadBasic tests a successful read with one record and asserts
// every leaf field is read back.
func TestAlbZones_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeZones", func(request *albv20251030.DescribeZonesRequest) (*albv20251030.DescribeZonesResponse, error) {
		return &albv20251030.DescribeZonesResponse{Response: &albv20251030.DescribeZonesResponseParams{
			Zones: []*albv20251030.Zone{
				{
					LocalName:  albZonesStr("Guangzhou Zone 3"),
					ZoneId:     albZonesStr("ap-guangzhou-3"),
					ZoneStatus: albZonesStr("available"),
				},
			},
			RequestId: albZonesStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbZonesDataSource().(*svalb.AlbZonesDataSource)
	setAlbZonesClient(ds, client)

	sch := albZonesSchema(t)
	raw := buildAlbZonesRawValue()
	req := newAlbZonesReadRequest(sch, raw)
	resp := newAlbZonesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbZonesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Zones.IsNull())

	var items []svalb.AlbZonesItemModel
	resp.Diagnostics.Append(result.Zones.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "Guangzhou Zone 3", items[0].LocalName.ValueString())
	assert.Equal(t, "ap-guangzhou-3", items[0].ZoneId.ValueString())
	assert.Equal(t, "available", items[0].ZoneStatus.ValueString())
}

// TestAlbZones_ReadEmpty covers an empty result: a legitimate answer, not a
// failure — the data source must succeed with an empty list.
func TestAlbZones_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeZones", func(request *albv20251030.DescribeZonesRequest) (*albv20251030.DescribeZonesResponse, error) {
		return &albv20251030.DescribeZonesResponse{Response: &albv20251030.DescribeZonesResponseParams{}}, nil
	})

	ds := svalb.NewAlbZonesDataSource().(*svalb.AlbZonesDataSource)
	setAlbZonesClient(ds, client)

	sch := albZonesSchema(t)
	raw := buildAlbZonesRawValue()
	req := newAlbZonesReadRequest(sch, raw)
	resp := newAlbZonesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbZonesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Zones.IsNull())

	var items []svalb.AlbZonesItemModel
	resp.Diagnostics.Append(result.Zones.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbZones_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestAlbZones_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeZones", func(request *albv20251030.DescribeZonesRequest) (*albv20251030.DescribeZonesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbZonesDataSource().(*svalb.AlbZonesDataSource)
	setAlbZonesClient(ds, client)

	sch := albZonesSchema(t)
	raw := buildAlbZonesRawValue()
	req := newAlbZonesReadRequest(sch, raw)
	resp := newAlbZonesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// albZonesMixedResponse builds a DescribeZonesResponse with two zones in
// different statuses plus one zone whose status is not returned.
func albZonesMixedResponse() *albv20251030.DescribeZonesResponse {
	return &albv20251030.DescribeZonesResponse{Response: &albv20251030.DescribeZonesResponseParams{
		Zones: []*albv20251030.Zone{
			{
				LocalName:  albZonesStr("Guangzhou Zone 3"),
				ZoneId:     albZonesStr("ap-guangzhou-3"),
				ZoneStatus: albZonesStr("available"),
			},
			{
				LocalName:  albZonesStr("Guangzhou Zone 4"),
				ZoneId:     albZonesStr("ap-guangzhou-4"),
				ZoneStatus: albZonesStr("sold_out"),
			},
			{
				LocalName: albZonesStr("Guangzhou Zone 5"),
				ZoneId:    albZonesStr("ap-guangzhou-5"),
			},
		},
		RequestId: albZonesStr("fake-request-id"),
	}}
}

// readAlbZonesWithZoneStatus runs Read with the optional zone_status filter and
// returns the resulting zone items.
func readAlbZonesWithZoneStatus(t *testing.T, zoneStatus *string) []svalb.AlbZonesItemModel {
	t.Helper()

	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeZones", func(request *albv20251030.DescribeZonesRequest) (*albv20251030.DescribeZonesResponse, error) {
		return albZonesMixedResponse(), nil
	})

	ds := svalb.NewAlbZonesDataSource().(*svalb.AlbZonesDataSource)
	setAlbZonesClient(ds, client)

	sch := albZonesSchema(t)
	raw := buildAlbZonesRawValueWithZoneStatus(zoneStatus)
	req := newAlbZonesReadRequest(sch, raw)
	resp := newAlbZonesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbZonesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Zones.IsNull())

	var items []svalb.AlbZonesItemModel
	resp.Diagnostics.Append(result.Zones.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())

	return items
}

// TestAlbZones_ReadZoneStatusFilter covers the optional zone_status filter: only
// zones whose status matches (case-insensitively) are returned.
func TestAlbZones_ReadZoneStatusFilter(t *testing.T) {
	items := readAlbZonesWithZoneStatus(t, albZonesStr("available"))

	assert.Len(t, items, 1)
	assert.Equal(t, "ap-guangzhou-3", items[0].ZoneId.ValueString())
	assert.Equal(t, "available", items[0].ZoneStatus.ValueString())
}

// TestAlbZones_ReadZoneStatusFilterIgnoresCase covers the case-insensitive
// comparison of the zone_status filter.
func TestAlbZones_ReadZoneStatusFilterIgnoresCase(t *testing.T) {
	items := readAlbZonesWithZoneStatus(t, albZonesStr("Sold_Out"))

	assert.Len(t, items, 1)
	assert.Equal(t, "ap-guangzhou-4", items[0].ZoneId.ValueString())
}

// TestAlbZones_ReadZoneStatusFilterNoMatch covers a filter that matches no
// zone: the read succeeds with an empty list.
func TestAlbZones_ReadZoneStatusFilterNoMatch(t *testing.T) {
	items := readAlbZonesWithZoneStatus(t, albZonesStr("unavailable"))

	assert.Len(t, items, 0)
}

// TestAlbZones_ReadZoneStatusUnset covers the default behaviour: without the
// filter every zone is returned, including one without a status.
func TestAlbZones_ReadZoneStatusUnset(t *testing.T) {
	items := readAlbZonesWithZoneStatus(t, nil)

	assert.Len(t, items, 3)
}
