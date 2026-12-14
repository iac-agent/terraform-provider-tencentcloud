package antiddos_test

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
	antiddosv20200309 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20200309"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcantiddos "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
)

func antiddosPortAclListStr(s string) *string { return &s }

func antiddosPortAclListUint64(v uint64) *uint64 { return &v }

// antiddosPortAclListSchema returns the framework data source schema used to
// build the raw config/state value.
func antiddosPortAclListSchema(t *testing.T) schema.Schema {
	d := svcantiddos.NewAntiddosPortAclListDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// antiddosPortAclListAclConfigType builds the tftypes.Object type for
// acl_list[].acl_config.
func antiddosPortAclListAclConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"forward_protocol": tftypes.String,
			"d_port_start":     tftypes.Number,
			"d_port_end":       tftypes.Number,
			"s_port_start":     tftypes.Number,
			"s_port_end":       tftypes.Number,
			"action":           tftypes.String,
			"priority":         tftypes.Number,
		},
	}
}

// antiddosPortAclListInstanceDetailType builds the tftypes.Object type for
// acl_list[].instance_detail_list elements.
func antiddosPortAclListInstanceDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"eip_list":    tftypes.List{ElementType: tftypes.String},
			"instance_id": tftypes.String,
		},
	}
}

// antiddosPortAclListItemType builds the tftypes.Object type for an acl_list
// element.
func antiddosPortAclListItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"acl_config":           antiddosPortAclListAclConfigType(),
			"instance_detail_list": tftypes.List{ElementType: antiddosPortAclListInstanceDetailType()},
		},
	}
}

// antiddosPortAclListRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func antiddosPortAclListRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                 tftypes.String,
			"filter_instance_id": tftypes.String,
			"filter_ip":          tftypes.String,
			"acl_list":           tftypes.List{ElementType: antiddosPortAclListItemType()},
		},
	}
}

// buildAntiddosPortAclListRawValue builds the raw config value with the given
// query inputs; every computed attribute is unset (nil).
func buildAntiddosPortAclListRawValue(filterInstanceId string, filterIp *string) tftypes.Value {
	filterIpValue := tftypes.NewValue(tftypes.String, nil)
	if filterIp != nil {
		filterIpValue = tftypes.NewValue(tftypes.String, *filterIp)
	}

	attrs := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, nil),
		"filter_instance_id": tftypes.NewValue(tftypes.String, filterInstanceId),
		"filter_ip":          filterIpValue,
		"acl_list":           tftypes.NewValue(tftypes.List{ElementType: antiddosPortAclListItemType()}, nil),
	}

	return tftypes.NewValue(antiddosPortAclListRootType(), attrs)
}

// setAntiddosPortAclListClient injects a mock connectivity client into the
// data source instance via the Configure method.
func setAntiddosPortAclListClient(d *svcantiddos.AntiddosPortAclListDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAntiddosPortAclListReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAntiddosPortAclListReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/antiddos/ -run "TestAntiddosPortAclList" -v -count=1 -gcflags="all=-l"

// TestAntiddosPortAclList_MetadataAndSchema validates metadata and schema
// definition.
func TestAntiddosPortAclList_MetadataAndSchema(t *testing.T) {
	d := svcantiddos.NewAntiddosPortAclListDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_antiddos_port_acl_list", metaResp.TypeName)

	sch := antiddosPortAclListSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["filter_instance_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["filter_ip"].(schema.StringAttribute).Optional)

	aclList := attrs["acl_list"].(schema.ListNestedAttribute)
	assert.True(t, aclList.Computed)

	aclConfig := aclList.NestedObject.Attributes["acl_config"].(schema.SingleNestedAttribute)
	assert.True(t, aclConfig.Computed)
	assert.True(t, aclConfig.Attributes["forward_protocol"].(schema.StringAttribute).Computed)
	assert.True(t, aclConfig.Attributes["d_port_start"].(schema.Int64Attribute).Computed)
	assert.True(t, aclConfig.Attributes["d_port_end"].(schema.Int64Attribute).Computed)
	assert.True(t, aclConfig.Attributes["s_port_start"].(schema.Int64Attribute).Computed)
	assert.True(t, aclConfig.Attributes["s_port_end"].(schema.Int64Attribute).Computed)
	assert.True(t, aclConfig.Attributes["action"].(schema.StringAttribute).Computed)
	assert.True(t, aclConfig.Attributes["priority"].(schema.Int64Attribute).Computed)

	instanceDetailList := aclList.NestedObject.Attributes["instance_detail_list"].(schema.ListNestedAttribute)
	assert.True(t, instanceDetailList.Computed)
	assert.True(t, instanceDetailList.NestedObject.Attributes["eip_list"].(schema.ListAttribute).Computed)
	assert.True(t, instanceDetailList.NestedObject.Attributes["instance_id"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total")
}

// TestAntiddosPortAclList_ReadBasic tests a successful read with one record
// and asserts every leaf field is read back.
func TestAntiddosPortAclList_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	antiddosClient := &antiddosv20200309.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20200309Client", antiddosClient)

	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddosv20200309.DescribeListPortAclListRequest) (*antiddosv20200309.DescribeListPortAclListResponse, error) {
		if request.FilterInstanceId == nil || *request.FilterInstanceId != "bgpip-0000011x" {
			t.Errorf("expected filter_instance_id to be passed to the API request")
		}
		if request.FilterIp == nil || *request.FilterIp != "117.175.94.230" {
			t.Errorf("expected filter_ip to be passed to the API request")
		}

		resp := antiddosv20200309.NewDescribeListPortAclListResponse()
		resp.Response = &antiddosv20200309.DescribeListPortAclListResponseParams{
			Total: antiddosPortAclListUint64(1),
			AclList: []*antiddosv20200309.AclConfigRelation{
				{
					AclConfig: &antiddosv20200309.AclConfig{
						ForwardProtocol: antiddosPortAclListStr("tcp"),
						DPortStart:      antiddosPortAclListUint64(80),
						DPortEnd:        antiddosPortAclListUint64(90),
						SPortStart:      antiddosPortAclListUint64(1000),
						SPortEnd:        antiddosPortAclListUint64(2000),
						Action:          antiddosPortAclListStr("drop"),
						Priority:        antiddosPortAclListUint64(10),
					},
					InstanceDetailList: []*antiddosv20200309.InstanceRelation{
						{
							InstanceId: antiddosPortAclListStr("bgpip-0000011x"),
							EipList:    []*string{antiddosPortAclListStr("117.175.94.230")},
						},
					},
				},
			},
			RequestId: antiddosPortAclListStr("fake-request-id"),
		}
		return resp, nil
	})

	ds := svcantiddos.NewAntiddosPortAclListDataSource().(*svcantiddos.AntiddosPortAclListDataSource)
	setAntiddosPortAclListClient(ds, client)

	sch := antiddosPortAclListSchema(t)
	raw := buildAntiddosPortAclListRawValue("bgpip-0000011x", antiddosPortAclListStr("117.175.94.230"))
	req := newAntiddosPortAclListReadRequest(sch, raw)
	resp := newAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcantiddos.AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "bgpip-0000011x", result.FilterInstanceId.ValueString())
	assert.Equal(t, "117.175.94.230", result.FilterIp.ValueString())
	assert.False(t, result.AclList.IsNull())

	var items []svcantiddos.AntiddosPortAclListItemModel
	resp.Diagnostics.Append(result.AclList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	var aclConfig svcantiddos.AntiddosPortAclListAclConfigModel
	resp.Diagnostics.Append(items[0].AclConfig.As(context.Background(), &aclConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "tcp", aclConfig.ForwardProtocol.ValueString())
	assert.Equal(t, int64(80), aclConfig.DPortStart.ValueInt64())
	assert.Equal(t, int64(90), aclConfig.DPortEnd.ValueInt64())
	assert.Equal(t, int64(1000), aclConfig.SPortStart.ValueInt64())
	assert.Equal(t, int64(2000), aclConfig.SPortEnd.ValueInt64())
	assert.Equal(t, "drop", aclConfig.Action.ValueString())
	assert.Equal(t, int64(10), aclConfig.Priority.ValueInt64())

	var instanceDetails []svcantiddos.AntiddosPortAclListInstanceDetailModel
	resp.Diagnostics.Append(items[0].InstanceDetailList.ElementsAs(context.Background(), &instanceDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, instanceDetails, 1)
	assert.Equal(t, "bgpip-0000011x", instanceDetails[0].InstanceId.ValueString())

	var eipList []string
	resp.Diagnostics.Append(instanceDetails[0].EipList.ElementsAs(context.Background(), &eipList, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"117.175.94.230"}, eipList)
}

// TestAntiddosPortAclList_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestAntiddosPortAclList_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	antiddosClient := &antiddosv20200309.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20200309Client", antiddosClient)
	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddosv20200309.DescribeListPortAclListRequest) (*antiddosv20200309.DescribeListPortAclListResponse, error) {
		resp := antiddosv20200309.NewDescribeListPortAclListResponse()
		resp.Response = &antiddosv20200309.DescribeListPortAclListResponseParams{
			Total: antiddosPortAclListUint64(0),
		}
		return resp, nil
	})

	ds := svcantiddos.NewAntiddosPortAclListDataSource().(*svcantiddos.AntiddosPortAclListDataSource)
	setAntiddosPortAclListClient(ds, client)

	sch := antiddosPortAclListSchema(t)
	raw := buildAntiddosPortAclListRawValue("bgpip-0000011x", nil)
	req := newAntiddosPortAclListReadRequest(sch, raw)
	resp := newAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcantiddos.AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AclList.IsNull())

	var items []svcantiddos.AntiddosPortAclListItemModel
	resp.Diagnostics.Append(result.AclList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAntiddosPortAclList_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestAntiddosPortAclList_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	antiddosClient := &antiddosv20200309.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20200309Client", antiddosClient)
	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddosv20200309.DescribeListPortAclListRequest) (*antiddosv20200309.DescribeListPortAclListResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcantiddos.NewAntiddosPortAclListDataSource().(*svcantiddos.AntiddosPortAclListDataSource)
	setAntiddosPortAclListClient(ds, client)

	sch := antiddosPortAclListSchema(t)
	raw := buildAntiddosPortAclListRawValue("bgpip-0000011x", nil)
	req := newAntiddosPortAclListReadRequest(sch, raw)
	resp := newAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAntiddosPortAclListService_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// set (the total count stays internal).
func TestAntiddosPortAclListService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	antiddosClient := &antiddosv20200309.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20200309Client", antiddosClient)

	callCount := 0
	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddosv20200309.DescribeListPortAclListRequest) (*antiddosv20200309.DescribeListPortAclListResponse, error) {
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
			aclList := make([]*antiddosv20200309.AclConfigRelation, 0, 100)
			for i := 0; i < 100; i++ {
				aclList = append(aclList, &antiddosv20200309.AclConfigRelation{
					AclConfig: &antiddosv20200309.AclConfig{
						ForwardProtocol: antiddosPortAclListStr("tcp"),
						Action:          antiddosPortAclListStr("drop"),
					},
				})
			}

			resp := antiddosv20200309.NewDescribeListPortAclListResponse()
			resp.Response = &antiddosv20200309.DescribeListPortAclListResponseParams{
				Total:     antiddosPortAclListUint64(101),
				AclList:   aclList,
				RequestId: antiddosPortAclListStr("fake-request-id"),
			}
			return resp, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			resp := antiddosv20200309.NewDescribeListPortAclListResponse()
			resp.Response = &antiddosv20200309.DescribeListPortAclListResponseParams{
				Total: antiddosPortAclListUint64(101),
				AclList: []*antiddosv20200309.AclConfigRelation{
					{
						AclConfig: &antiddosv20200309.AclConfig{
							ForwardProtocol: antiddosPortAclListStr("udp"),
							Action:          antiddosPortAclListStr("transmit"),
						},
					},
				},
				RequestId: antiddosPortAclListStr("fake-request-id"),
			}
			return resp, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)
			return antiddosv20200309.NewDescribeListPortAclListResponse(), nil
		}
	})

	service := svcantiddos.NewAntiddosService(client)
	describeListPortAclListRequest := antiddosv20200309.NewDescribeListPortAclListRequest()
	describeListPortAclListRequest.FilterInstanceId = antiddosPortAclListStr("bgpip-0000011x")

	aclList, err := service.DescribeAntiddosPortAclListByFilter(context.Background(), describeListPortAclListRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(aclList) != 101 {
		t.Fatalf("expected 101 port ACL relations across pages, got %d", len(aclList))
	}
	if aclList[100].AclConfig == nil || aclList[100].AclConfig.ForwardProtocol == nil || *aclList[100].AclConfig.ForwardProtocol != "udp" {
		t.Errorf("unexpected last port ACL relation: %v", aclList[100])
	}
}
