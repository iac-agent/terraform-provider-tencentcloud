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

func teoIpGroupReferences1207Str(s string) *string { return &s }
func teoIpGroupReferences1207Int64(v int64) *int64 { return &v }

// teoIpGroupReferences1207Schema returns the framework data source schema used
// to build the raw config/state value.
func teoIpGroupReferences1207Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoIpGroupReferences1207DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoIpGroupReferences1207RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoIpGroupReferences1207RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"zone_id":    tftypes.String,
			"group_id":   tftypes.Number,
			"references": tftypes.List{ElementType: teoIpGroupReferences1207ItemType()},
		},
	}
}

// teoIpGroupReferences1207ItemType builds the tftypes.Object type for a
// references element.
func teoIpGroupReferences1207ItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":         tftypes.String,
			"entity_type":     tftypes.String,
			"entity_id":       tftypes.String,
			"entity_name":     tftypes.String,
			"sub_entity_type": tftypes.String,
			"sub_entity_id":   tftypes.String,
			"sub_entity_name": tftypes.String,
		},
	}
}

// buildTeoIpGroupReferences1207RawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildTeoIpGroupReferences1207RawValue(zoneId string, groupId int64) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"zone_id":    tftypes.NewValue(tftypes.String, zoneId),
		"group_id":   tftypes.NewValue(tftypes.Number, groupId),
		"references": tftypes.NewValue(tftypes.List{ElementType: teoIpGroupReferences1207ItemType()}, nil),
	}

	return tftypes.NewValue(teoIpGroupReferences1207RootType(), attrs)
}

// setTeoIpGroupReferences1207Client injects a mock connectivity client into the
// data source instance via the Configure method.
func setTeoIpGroupReferences1207Client(d *svteo.TeoIpGroupReferences1207DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoIpGroupReferences1207ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoIpGroupReferences1207ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTeoIpGroupReferences1207_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoIpGroupReferences1207_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoIpGroupReferences1207DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_ip_group_references_1207", metaResp.TypeName)

	sch := teoIpGroupReferences1207Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["group_id"].(schema.Int64Attribute).Required)
	assert.True(t, attrs["references"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoIpGroupReferences1207_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestTeoIpGroupReferences1207_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeIPGroupReferences", func(request *teov20220901.DescribeIPGroupReferencesRequest) (*teov20220901.DescribeIPGroupReferencesResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}
		if request.GroupId == nil || *request.GroupId != 38300 {
			t.Errorf("expected group id to be passed to the API request, got %v", request.GroupId)
		}

		return &teov20220901.DescribeIPGroupReferencesResponse{Response: &teov20220901.DescribeIPGroupReferencesResponseParams{
			References: []*teov20220901.IPGroupReference{
				{
					ZoneId:        teoIpGroupReferences1207Str("zone-12345"),
					EntityType:    teoIpGroupReferences1207Str("WebSec.HostPolicy"),
					EntityId:      teoIpGroupReferences1207Str("tf-example.com"),
					EntityName:    teoIpGroupReferences1207Str("tf-example"),
					SubEntityType: teoIpGroupReferences1207Str("WebSec.BasicAccessRule"),
					SubEntityId:   teoIpGroupReferences1207Str("rule-12345"),
					SubEntityName: teoIpGroupReferences1207Str("tf-example-rule"),
				},
			},
			TotalCount: teoIpGroupReferences1207Int64(1),
			RequestId:  teoIpGroupReferences1207Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoIpGroupReferences1207DataSource().(*svteo.TeoIpGroupReferences1207DataSource)
	setTeoIpGroupReferences1207Client(ds, client)

	sch := teoIpGroupReferences1207Schema(t)
	raw := buildTeoIpGroupReferences1207RawValue("zone-12345", 38300)
	req := newTeoIpGroupReferences1207ReadRequest(sch, raw)
	resp := newTeoIpGroupReferences1207ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoIpGroupReferences1207DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.Equal(t, "zone-12345", result.ZoneId.ValueString())
	assert.Equal(t, int64(38300), result.GroupId.ValueInt64())

	assert.False(t, result.References.IsNull())

	var items []svteo.TeoIpGroupReferences1207ItemModel
	resp.Diagnostics.Append(result.References.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "zone-12345", items[0].ZoneId.ValueString())
	assert.Equal(t, "WebSec.HostPolicy", items[0].EntityType.ValueString())
	assert.Equal(t, "tf-example.com", items[0].EntityId.ValueString())
	assert.Equal(t, "tf-example", items[0].EntityName.ValueString())
	assert.Equal(t, "WebSec.BasicAccessRule", items[0].SubEntityType.ValueString())
	assert.Equal(t, "rule-12345", items[0].SubEntityId.ValueString())
	assert.Equal(t, "tf-example-rule", items[0].SubEntityName.ValueString())
}

// TestTeoIpGroupReferences1207_ReadEmpty covers an empty result: a legitimate
// answer, not a failure - the data source must succeed with an empty list.
func TestTeoIpGroupReferences1207_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeIPGroupReferences", func(request *teov20220901.DescribeIPGroupReferencesRequest) (*teov20220901.DescribeIPGroupReferencesResponse, error) {
		return &teov20220901.DescribeIPGroupReferencesResponse{Response: &teov20220901.DescribeIPGroupReferencesResponseParams{
			RequestId: teoIpGroupReferences1207Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoIpGroupReferences1207DataSource().(*svteo.TeoIpGroupReferences1207DataSource)
	setTeoIpGroupReferences1207Client(ds, client)

	sch := teoIpGroupReferences1207Schema(t)
	raw := buildTeoIpGroupReferences1207RawValue("zone-12345", 38300)
	req := newTeoIpGroupReferences1207ReadRequest(sch, raw)
	resp := newTeoIpGroupReferences1207ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoIpGroupReferences1207DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.References.IsNull())

	var items []svteo.TeoIpGroupReferences1207ItemModel
	resp.Diagnostics.Append(result.References.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoIpGroupReferences1207_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestTeoIpGroupReferences1207_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeIPGroupReferences", func(request *teov20220901.DescribeIPGroupReferencesRequest) (*teov20220901.DescribeIPGroupReferencesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoIpGroupReferences1207DataSource().(*svteo.TeoIpGroupReferences1207DataSource)
	setTeoIpGroupReferences1207Client(ds, client)

	sch := teoIpGroupReferences1207Schema(t)
	raw := buildTeoIpGroupReferences1207RawValue("zone-12345", 38300)
	req := newTeoIpGroupReferences1207ReadRequest(sch, raw)
	resp := newTeoIpGroupReferences1207ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoIpGroupReferences1207Service_ReadAllPages verifies that the service
// layer loops through every page with the fixed page size and returns the
// complete set (the total count stays internal).
func TestTeoIpGroupReferences1207Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeIPGroupReferences", func(request *teov20220901.DescribeIPGroupReferencesRequest) (*teov20220901.DescribeIPGroupReferencesResponse, error) {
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
			references := make([]*teov20220901.IPGroupReference, 0, 200)
			for i := 0; i < 200; i++ {
				references = append(references, &teov20220901.IPGroupReference{
					ZoneId:     teoIpGroupReferences1207Str("zone-12345"),
					EntityType: teoIpGroupReferences1207Str("WebSec.ZonePolicy"),
					EntityId:   teoIpGroupReferences1207Str(fmt.Sprintf("zone-page1-%d", i)),
				})
			}

			return &teov20220901.DescribeIPGroupReferencesResponse{Response: &teov20220901.DescribeIPGroupReferencesResponseParams{
				References: references,
				TotalCount: teoIpGroupReferences1207Int64(201),
				RequestId:  teoIpGroupReferences1207Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 200 {
				t.Errorf("expected offset 200 on second call, got %d", offset)
			}

			return &teov20220901.DescribeIPGroupReferencesResponse{Response: &teov20220901.DescribeIPGroupReferencesResponseParams{
				References: []*teov20220901.IPGroupReference{
					{
						ZoneId:     teoIpGroupReferences1207Str("zone-12345"),
						EntityType: teoIpGroupReferences1207Str("WebSec.HostPolicy"),
						EntityId:   teoIpGroupReferences1207Str("zone-page2-0"),
					},
				},
				TotalCount: teoIpGroupReferences1207Int64(201),
				RequestId:  teoIpGroupReferences1207Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeIPGroupReferencesResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeIpGroupReferencesRequest := teov20220901.NewDescribeIPGroupReferencesRequest()
	describeIpGroupReferencesRequest.ZoneId = teoIpGroupReferences1207Str("zone-12345")
	describeIpGroupReferencesRequest.GroupId = teoIpGroupReferences1207Int64(38300)

	references, err := service.DescribeTeoIpGroupReferences1207(context.Background(), describeIpGroupReferencesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(references) != 201 {
		t.Fatalf("expected 201 references across pages, got %d", len(references))
	}
	if references[0].EntityId == nil || *references[0].EntityId != "zone-page1-0" {
		t.Errorf("unexpected first reference entity id: %v", references[0].EntityId)
	}
	if references[200].EntityId == nil || *references[200].EntityId != "zone-page2-0" {
		t.Errorf("unexpected last reference entity id: %v", references[200].EntityId)
	}
}
