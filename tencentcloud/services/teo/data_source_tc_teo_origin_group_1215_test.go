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

func teoOriginGroup1215Str(s string) *string { return &s }

func teoOriginGroup1215Uint64(v uint64) *uint64 { return &v }

func teoOriginGroup1215Bool(v bool) *bool { return &v }

// teoOriginGroup1215Schema returns the framework data source schema used to
// build the raw config/state value.
func teoOriginGroup1215Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoOriginGroup1215DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoOriginGroup1215PrivateParameterType builds the tftypes.Object type for a
// private_parameters element.
func teoOriginGroup1215PrivateParameterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.String,
		},
	}
}

// teoOriginGroup1215RecordType builds the tftypes.Object type for a records
// element.
func teoOriginGroup1215RecordType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"record":             tftypes.String,
			"type":               tftypes.String,
			"record_id":          tftypes.String,
			"weight":             tftypes.Number,
			"private":            tftypes.Bool,
			"private_parameters": tftypes.List{ElementType: teoOriginGroup1215PrivateParameterType()},
		},
	}
}

// teoOriginGroup1215ReferenceType builds the tftypes.Object type for a
// references element.
func teoOriginGroup1215ReferenceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance_type":   tftypes.String,
			"instance_id":     tftypes.String,
			"instance_name":   tftypes.String,
			"zone_id":         tftypes.String,
			"zone_name":       tftypes.String,
			"alias_zone_name": tftypes.String,
		},
	}
}

// teoOriginGroup1215FilterType builds the tftypes.Object type for a filters
// element.
func teoOriginGroup1215FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoOriginGroup1215OriginGroupType builds the tftypes.Object type for an
// origin_groups element.
func teoOriginGroup1215OriginGroupType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"group_id":    tftypes.String,
			"name":        tftypes.String,
			"type":        tftypes.String,
			"records":     tftypes.List{ElementType: teoOriginGroup1215RecordType()},
			"references":  tftypes.List{ElementType: teoOriginGroup1215ReferenceType()},
			"create_time": tftypes.String,
			"update_time": tftypes.String,
			"host_header": tftypes.String,
		},
	}
}

// teoOriginGroup1215RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoOriginGroup1215RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"zone_id":       tftypes.String,
			"filters":       tftypes.List{ElementType: teoOriginGroup1215FilterType()},
			"origin_groups": tftypes.List{ElementType: teoOriginGroup1215OriginGroupType()},
		},
	}
}

// buildTeoOriginGroup1215RawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildTeoOriginGroup1215RawValue(zoneId string, filters tftypes.Value) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, nil),
		"zone_id":       tftypes.NewValue(tftypes.String, zoneId),
		"filters":       filters,
		"origin_groups": tftypes.NewValue(tftypes.List{ElementType: teoOriginGroup1215OriginGroupType()}, nil),
	}

	return tftypes.NewValue(teoOriginGroup1215RootType(), attrs)
}

// teoOriginGroup1215NullFilters returns the unset list value for filters.
func teoOriginGroup1215NullFilters() tftypes.Value {
	return tftypes.NewValue(tftypes.List{ElementType: teoOriginGroup1215FilterType()}, nil)
}

// setTeoOriginGroup1215Client injects a mock connectivity client into the data
// source instance via the Configure method.
func setTeoOriginGroup1215Client(d *svteo.TeoOriginGroup1215DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoOriginGroup1215ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoOriginGroup1215ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

func teoOriginGroup1215FakeOriginGroup() *teov20220901.OriginGroup {
	return &teov20220901.OriginGroup{
		GroupId: teoOriginGroup1215Str("origin-12345"),
		Name:    teoOriginGroup1215Str("tf-example-origin-group"),
		Type:    teoOriginGroup1215Str("GENERAL"),
		Records: []*teov20220901.OriginRecord{
			{
				Record:   teoOriginGroup1215Str("8.8.8.8"),
				Type:     teoOriginGroup1215Str("IP_DOMAIN"),
				RecordId: teoOriginGroup1215Str("record-12345"),
				Weight:   teoOriginGroup1215Uint64(50),
				Private:  teoOriginGroup1215Bool(true),
				PrivateParameters: []*teov20220901.PrivateParameter{
					{
						Name:  teoOriginGroup1215Str("AccessKeyId"),
						Value: teoOriginGroup1215Str("fake-access-key-id"),
					},
				},
			},
		},
		References: []*teov20220901.OriginGroupReference{
			{
				InstanceType:  teoOriginGroup1215Str("acceleration-domain"),
				InstanceId:    teoOriginGroup1215Str("domain-12345"),
				InstanceName:  teoOriginGroup1215Str("www.example.com"),
				ZoneId:        teoOriginGroup1215Str("zone-12345"),
				ZoneName:      teoOriginGroup1215Str("example.com"),
				AliasZoneName: teoOriginGroup1215Str("example-alias.com"),
			},
		},
		CreateTime: teoOriginGroup1215Str("2024-01-01 00:00:00"),
		UpdateTime: teoOriginGroup1215Str("2024-01-02 00:00:00"),
		HostHeader: teoOriginGroup1215Str("www.example.com"),
	}
}

// TestTeoOriginGroup1215_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoOriginGroup1215_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoOriginGroup1215DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_origin_group_1215", metaResp.TypeName)

	sch := teoOriginGroup1215Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["origin_groups"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoOriginGroup1215_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestTeoOriginGroup1215_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeOriginGroup", func(request *teov20220901.DescribeOriginGroupRequest) (*teov20220901.DescribeOriginGroupResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}
		if len(request.Filters) != 1 || request.Filters[0].Name == nil || *request.Filters[0].Name != "origin-group-name" {
			t.Errorf("expected filters to be passed to the API request, got %v", request.Filters)
		}
		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "tf-example" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}
		if request.Filters[0].Fuzzy == nil || !*request.Filters[0].Fuzzy {
			t.Errorf("expected filter fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribeOriginGroupResponse{Response: &teov20220901.DescribeOriginGroupResponseParams{
			OriginGroups: []*teov20220901.OriginGroup{teoOriginGroup1215FakeOriginGroup()},
			TotalCount:   teoOriginGroup1215Uint64(1),
			RequestId:    teoOriginGroup1215Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoOriginGroup1215DataSource().(*svteo.TeoOriginGroup1215DataSource)
	setTeoOriginGroup1215Client(ds, client)

	sch := teoOriginGroup1215Schema(t)
	filters := tftypes.NewValue(tftypes.List{ElementType: teoOriginGroup1215FilterType()}, []tftypes.Value{
		tftypes.NewValue(teoOriginGroup1215FilterType(), map[string]tftypes.Value{
			"name":   tftypes.NewValue(tftypes.String, "origin-group-name"),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-example")}),
			"fuzzy":  tftypes.NewValue(tftypes.Bool, true),
		}),
	})
	raw := buildTeoOriginGroup1215RawValue("zone-12345", filters)
	req := newTeoOriginGroup1215ReadRequest(sch, raw)
	resp := newTeoOriginGroup1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoOriginGroup1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.Equal(t, "zone-12345", result.ZoneId.ValueString())
	assert.False(t, result.OriginGroups.IsNull())

	var groups []svteo.TeoOriginGroup1215OriginGroupModel
	resp.Diagnostics.Append(result.OriginGroups.ElementsAs(context.Background(), &groups, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, groups, 1)

	assert.Equal(t, "origin-12345", groups[0].GroupId.ValueString())
	assert.Equal(t, "tf-example-origin-group", groups[0].Name.ValueString())
	assert.Equal(t, "GENERAL", groups[0].Type.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", groups[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", groups[0].UpdateTime.ValueString())
	assert.Equal(t, "www.example.com", groups[0].HostHeader.ValueString())

	var records []svteo.TeoOriginGroup1215RecordModel
	resp.Diagnostics.Append(groups[0].Records.ElementsAs(context.Background(), &records, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, records, 1)

	assert.Equal(t, "8.8.8.8", records[0].Record.ValueString())
	assert.Equal(t, "IP_DOMAIN", records[0].Type.ValueString())
	assert.Equal(t, "record-12345", records[0].RecordId.ValueString())
	assert.Equal(t, int64(50), records[0].Weight.ValueInt64())
	assert.True(t, records[0].Private.ValueBool())

	var parameters []svteo.TeoOriginGroup1215PrivateParameterModel
	resp.Diagnostics.Append(records[0].PrivateParameters.ElementsAs(context.Background(), &parameters, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, parameters, 1)
	assert.Equal(t, "AccessKeyId", parameters[0].Name.ValueString())
	assert.Equal(t, "fake-access-key-id", parameters[0].Value.ValueString())

	var references []svteo.TeoOriginGroup1215ReferenceModel
	resp.Diagnostics.Append(groups[0].References.ElementsAs(context.Background(), &references, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, references, 1)

	assert.Equal(t, "acceleration-domain", references[0].InstanceType.ValueString())
	assert.Equal(t, "domain-12345", references[0].InstanceId.ValueString())
	assert.Equal(t, "www.example.com", references[0].InstanceName.ValueString())
	assert.Equal(t, "zone-12345", references[0].ZoneId.ValueString())
	assert.Equal(t, "example.com", references[0].ZoneName.ValueString())
	assert.Equal(t, "example-alias.com", references[0].AliasZoneName.ValueString())
}

// TestTeoOriginGroup1215_ReadEmpty covers an empty result: a legitimate
// answer, not a failure - the data source must succeed with an empty list.
func TestTeoOriginGroup1215_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeOriginGroup", func(request *teov20220901.DescribeOriginGroupRequest) (*teov20220901.DescribeOriginGroupResponse, error) {
		return &teov20220901.DescribeOriginGroupResponse{Response: &teov20220901.DescribeOriginGroupResponseParams{
			RequestId: teoOriginGroup1215Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoOriginGroup1215DataSource().(*svteo.TeoOriginGroup1215DataSource)
	setTeoOriginGroup1215Client(ds, client)

	sch := teoOriginGroup1215Schema(t)
	raw := buildTeoOriginGroup1215RawValue("zone-12345", teoOriginGroup1215NullFilters())
	req := newTeoOriginGroup1215ReadRequest(sch, raw)
	resp := newTeoOriginGroup1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoOriginGroup1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.OriginGroups.IsNull())

	var groups []svteo.TeoOriginGroup1215OriginGroupModel
	resp.Diagnostics.Append(result.OriginGroups.ElementsAs(context.Background(), &groups, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, groups, 0)
}

// TestTeoOriginGroup1215_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTeoOriginGroup1215_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeOriginGroup", func(request *teov20220901.DescribeOriginGroupRequest) (*teov20220901.DescribeOriginGroupResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoOriginGroup1215DataSource().(*svteo.TeoOriginGroup1215DataSource)
	setTeoOriginGroup1215Client(ds, client)

	sch := teoOriginGroup1215Schema(t)
	raw := buildTeoOriginGroup1215RawValue("zone-12345", teoOriginGroup1215NullFilters())
	req := newTeoOriginGroup1215ReadRequest(sch, raw)
	resp := newTeoOriginGroup1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoOriginGroup1215Service_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// set (the total count stays internal).
func TestTeoOriginGroup1215Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeOriginGroup", func(request *teov20220901.DescribeOriginGroupRequest) (*teov20220901.DescribeOriginGroupResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 100.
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
			originGroups := make([]*teov20220901.OriginGroup, 0, 100)
			for i := 0; i < 100; i++ {
				originGroups = append(originGroups, &teov20220901.OriginGroup{
					GroupId: teoOriginGroup1215Str(fmt.Sprintf("origin-page1-%d", i)),
					Name:    teoOriginGroup1215Str("tf-example"),
				})
			}

			return &teov20220901.DescribeOriginGroupResponse{Response: &teov20220901.DescribeOriginGroupResponseParams{
				OriginGroups: originGroups,
				TotalCount:   teoOriginGroup1215Uint64(101),
				RequestId:    teoOriginGroup1215Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeOriginGroupResponse{Response: &teov20220901.DescribeOriginGroupResponseParams{
				OriginGroups: []*teov20220901.OriginGroup{
					{
						GroupId: teoOriginGroup1215Str("origin-page2-0"),
						Name:    teoOriginGroup1215Str("tf-example"),
					},
				},
				TotalCount: teoOriginGroup1215Uint64(101),
				RequestId:  teoOriginGroup1215Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeOriginGroupResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeOriginGroupRequest := teov20220901.NewDescribeOriginGroupRequest()
	describeOriginGroupRequest.ZoneId = teoOriginGroup1215Str("zone-12345")

	originGroups, err := service.DescribeTeoOriginGroup1215(context.Background(), describeOriginGroupRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(originGroups) != 101 {
		t.Fatalf("expected 101 origin groups across pages, got %d", len(originGroups))
	}
	if originGroups[0].GroupId == nil || *originGroups[0].GroupId != "origin-page1-0" {
		t.Errorf("unexpected first origin group id: %v", originGroups[0].GroupId)
	}
	if originGroups[100].GroupId == nil || *originGroups[100].GroupId != "origin-page2-0" {
		t.Errorf("unexpected last origin group id: %v", originGroups[100].GroupId)
	}
}
