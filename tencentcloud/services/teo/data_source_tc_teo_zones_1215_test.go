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

func teoZones1215Str(s string) *string { return &s }

func teoZones1215Bool(b bool) *bool { return &b }

func teoZones1215Int64(v int64) *int64 { return &v }

// teoZones1215Schema returns the framework data source schema used to build
// the raw config/state value.
func teoZones1215Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoZones1215DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoZones1215FilterType builds the tftypes.Object type for a filters element.
func teoZones1215FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoZones1215TagType builds the tftypes.Object type for a tags element.
func teoZones1215TagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// teoZones1215SvType builds the tftypes.Object type for an sv element.
func teoZones1215SvType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"key":   tftypes.String,
			"value": tftypes.String,
		},
	}
}

// teoZones1215ResourceType builds the tftypes.Object type for a resources
// element.
func teoZones1215ResourceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":              tftypes.String,
			"pay_mode":        tftypes.Number,
			"create_time":     tftypes.String,
			"enable_time":     tftypes.String,
			"expire_time":     tftypes.String,
			"status":          tftypes.String,
			"sv":              tftypes.List{ElementType: teoZones1215SvType()},
			"auto_renew_flag": tftypes.Number,
			"plan_id":         tftypes.String,
			"area":            tftypes.String,
		},
	}
}

// teoZones1215ZoneType builds the tftypes.Object type for a zones element.
func teoZones1215ZoneType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":               tftypes.String,
			"zone_name":             tftypes.String,
			"original_name_servers": tftypes.List{ElementType: tftypes.String},
			"name_servers":          tftypes.List{ElementType: tftypes.String},
			"status":                tftypes.String,
			"type":                  tftypes.String,
			"paused":                tftypes.Bool,
			"cname_speed_up":        tftypes.String,
			"cname_status":          tftypes.String,
			"tags":                  tftypes.List{ElementType: teoZones1215TagType()},
			"resources":             tftypes.List{ElementType: teoZones1215ResourceType()},
			"created_on":            tftypes.String,
			"modified_on":           tftypes.String,
			"area":                  tftypes.String,
		},
	}
}

// teoZones1215RootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func teoZones1215RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":      tftypes.String,
			"filters": tftypes.List{ElementType: teoZones1215FilterType()},
			"zones":   tftypes.List{ElementType: teoZones1215ZoneType()},
		},
	}
}

// buildTeoZones1215RawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildTeoZones1215RawValue(filters []tftypes.Value) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoZones1215FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoZones1215FilterType()}, filters)
	}

	attrs := map[string]tftypes.Value{
		"id":      tftypes.NewValue(tftypes.String, nil),
		"filters": filtersValue,
		"zones":   tftypes.NewValue(tftypes.List{ElementType: teoZones1215ZoneType()}, nil),
	}

	return tftypes.NewValue(teoZones1215RootType(), attrs)
}

// teoZones1215FilterValue builds one filters element with the given name and
// values, mirroring the schema of the filter object.
func teoZones1215FilterValue(name string, values []string) tftypes.Value {
	valueElements := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		valueElements = append(valueElements, tftypes.NewValue(tftypes.String, value))
	}

	return tftypes.NewValue(teoZones1215FilterType(), map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, name),
		"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, valueElements),
		"fuzzy":  tftypes.NewValue(tftypes.Bool, false),
	})
}

// setTeoZones1215Client injects a mock connectivity client into the data
// source instance via the Configure method.
func setTeoZones1215Client(d *svteo.TeoZones1215DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoZones1215ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoZones1215ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoZones1215" -v -count=1 -gcflags="all=-l"

// TestTeoZones1215_MetadataAndSchema validates metadata and schema definition.
func TestTeoZones1215_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoZones1215DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_zones_1215", metaResp.TypeName)

	sch := teoZones1215Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	zones := attrs["zones"].(schema.ListNestedAttribute)
	assert.True(t, zones.Computed)
	assert.True(t, zones.NestedObject.Attributes["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["zone_name"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["original_name_servers"].(schema.ListAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["name_servers"].(schema.ListAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["status"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["type"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["paused"].(schema.BoolAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["cname_speed_up"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["cname_status"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["tags"].(schema.ListNestedAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["resources"].(schema.ListNestedAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["created_on"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["modified_on"].(schema.StringAttribute).Computed)
	assert.True(t, zones.NestedObject.Attributes["area"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoZones1215_ReadBasic tests a successful read with one zone and asserts
// every leaf field is read back.
func TestTeoZones1215_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
		if len(request.Filters) != 1 {
			t.Fatalf("expected one filter to be passed to the API request, got %v", request.Filters)
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "name" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "zone-12345.example.com" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != false {
			t.Errorf("expected filter fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{
			TotalCount: teoZones1215Int64(1),
			Zones: []*teov20220901.Zone{
				{
					ZoneId:              teoZones1215Str("zone-12345"),
					ZoneName:            teoZones1215Str("zone-12345.example.com"),
					OriginalNameServers: []*string{teoZones1215Str("ns1.example.com")},
					NameServers:         []*string{teoZones1215Str("ns1.tencentcloud.com")},
					Status:              teoZones1215Str("active"),
					Type:                teoZones1215Str("full"),
					Paused:              teoZones1215Bool(false),
					CnameSpeedUp:        teoZones1215Str("enabled"),
					CnameStatus:         teoZones1215Str("finished"),
					Tags: []*teov20220901.Tag{
						{
							TagKey:   teoZones1215Str("env"),
							TagValue: teoZones1215Str("test"),
						},
					},
					Resources: []*teov20220901.Resource{
						{
							Id:         teoZones1215Str("resource-12345"),
							PayMode:    teoZones1215Int64(0),
							CreateTime: teoZones1215Str("2024-01-01 00:00:00"),
							EnableTime: teoZones1215Str("2024-01-01 00:00:00"),
							ExpireTime: teoZones1215Str("2025-01-01 00:00:00"),
							Status:     teoZones1215Str("normal"),
							Sv: []*teov20220901.Sv{
								{
									Key:   teoZones1215Str("zone"),
									Value: teoZones1215Str("1"),
								},
							},
							AutoRenewFlag: teoZones1215Int64(1),
							PlanId:        teoZones1215Str("plan-12345"),
							Area:          teoZones1215Str("mainland"),
						},
					},
					CreatedOn:  teoZones1215Str("2024-01-01 00:00:00"),
					ModifiedOn: teoZones1215Str("2024-01-02 00:00:00"),
					Area:       teoZones1215Str("global"),
				},
			},
			RequestId: teoZones1215Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoZones1215DataSource().(*svteo.TeoZones1215DataSource)
	setTeoZones1215Client(ds, client)

	sch := teoZones1215Schema(t)
	raw := buildTeoZones1215RawValue([]tftypes.Value{teoZones1215FilterValue("name", []string{"zone-12345.example.com"})})
	req := newTeoZones1215ReadRequest(sch, raw)
	resp := newTeoZones1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoZones1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Zones.IsNull())

	var items []svteo.TeoZones1215ZoneModel
	resp.Diagnostics.Append(result.Zones.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	// Assert every leaf field.
	assert.Equal(t, "zone-12345", items[0].ZoneId.ValueString())
	assert.Equal(t, "zone-12345.example.com", items[0].ZoneName.ValueString())
	assert.Equal(t, "active", items[0].Status.ValueString())
	assert.Equal(t, "full", items[0].Type.ValueString())
	assert.False(t, items[0].Paused.ValueBool())
	assert.Equal(t, "enabled", items[0].CnameSpeedUp.ValueString())
	assert.Equal(t, "finished", items[0].CnameStatus.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreatedOn.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].ModifiedOn.ValueString())
	assert.Equal(t, "global", items[0].Area.ValueString())

	var nameServers []string
	resp.Diagnostics.Append(items[0].OriginalNameServers.ElementsAs(context.Background(), &nameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.example.com"}, nameServers)

	var nameServersAdded []string
	resp.Diagnostics.Append(items[0].NameServers.ElementsAs(context.Background(), &nameServersAdded, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.tencentcloud.com"}, nameServersAdded)

	var tags []svteo.TeoZones1215TagModel
	resp.Diagnostics.Append(items[0].Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "test", tags[0].TagValue.ValueString())

	var resources []svteo.TeoZones1215ResourceModel
	resp.Diagnostics.Append(items[0].Resources.ElementsAs(context.Background(), &resources, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, resources, 1)
	assert.Equal(t, "resource-12345", resources[0].Id.ValueString())
	assert.Equal(t, int64(0), resources[0].PayMode.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", resources[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", resources[0].EnableTime.ValueString())
	assert.Equal(t, "2025-01-01 00:00:00", resources[0].ExpireTime.ValueString())
	assert.Equal(t, "normal", resources[0].Status.ValueString())
	assert.Equal(t, int64(1), resources[0].AutoRenewFlag.ValueInt64())
	assert.Equal(t, "plan-12345", resources[0].PlanId.ValueString())
	assert.Equal(t, "mainland", resources[0].Area.ValueString())

	var svs []svteo.TeoZones1215SvModel
	resp.Diagnostics.Append(resources[0].Sv.ElementsAs(context.Background(), &svs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, svs, 1)
	assert.Equal(t, "zone", svs[0].Key.ValueString())
	assert.Equal(t, "1", svs[0].Value.ValueString())
}

// TestTeoZones1215_ReadEmpty covers an empty result: a legitimate answer, not a
// failure — the data source must succeed with an empty list.
func TestTeoZones1215_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
		return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{}}, nil
	})

	ds := svteo.NewTeoZones1215DataSource().(*svteo.TeoZones1215DataSource)
	setTeoZones1215Client(ds, client)

	sch := teoZones1215Schema(t)
	raw := buildTeoZones1215RawValue(nil)
	req := newTeoZones1215ReadRequest(sch, raw)
	resp := newTeoZones1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoZones1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Zones.IsNull())

	var items []svteo.TeoZones1215ZoneModel
	resp.Diagnostics.Append(result.Zones.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoZones1215_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTeoZones1215_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoZones1215DataSource().(*svteo.TeoZones1215DataSource)
	setTeoZones1215Client(ds, client)

	sch := teoZones1215Schema(t)
	raw := buildTeoZones1215RawValue(nil)
	req := newTeoZones1215ReadRequest(sch, raw)
	resp := newTeoZones1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoZones1215Service_ReadAllPages verifies that the service layer loops
// through every page with the fixed page size and returns the complete set
// (the total count stays internal).
func TestTeoZones1215Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 100.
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
			zones := make([]*teov20220901.Zone, 0, 100)
			for i := 0; i < 100; i++ {
				zones = append(zones, &teov20220901.Zone{
					ZoneId:   teoZones1215Str(fmt.Sprintf("zone-page1-%d", i)),
					ZoneName: teoZones1215Str(fmt.Sprintf("page1-%d.example.com", i)),
				})
			}

			return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{
				TotalCount: teoZones1215Int64(101),
				Zones:      zones,
				RequestId:  teoZones1215Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{
				TotalCount: teoZones1215Int64(101),
				Zones: []*teov20220901.Zone{
					{ZoneId: teoZones1215Str("zone-page2-0"), ZoneName: teoZones1215Str("page2-0.example.com")},
				},
				RequestId: teoZones1215Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeZonesResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeZonesRequest := teov20220901.NewDescribeZonesRequest()

	zones, err := service.DescribeTeoZones(context.Background(), describeZonesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(zones) != 101 {
		t.Fatalf("expected 101 zones across pages, got %d", len(zones))
	}
	if zones[0].ZoneId == nil || *zones[0].ZoneId != "zone-page1-0" {
		t.Errorf("unexpected first zone id: %v", zones[0].ZoneId)
	}
	if zones[100].ZoneId == nil || *zones[100].ZoneId != "zone-page2-0" {
		t.Errorf("unexpected last zone id: %v", zones[100].ZoneId)
	}
}
