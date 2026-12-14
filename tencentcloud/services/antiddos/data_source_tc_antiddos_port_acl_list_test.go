package antiddos_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	antiddos "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20200309"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svantiddos "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
)

// AntiddosPortAclList test helpers.

func tdAntiddosPortAclListStr(s string) *string { return &s }

func tdAntiddosPortAclListUint64(v uint64) *uint64 { return &v }

// tdAntiddosPortAclListSchema returns the framework data source schema used to
// build the raw config/state value.
func tdAntiddosPortAclListSchema(t *testing.T) schema.Schema {
	d := svantiddos.NewAntiddosPortAclListDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tdAntiddosPortAclListAclConfigType mirrors the acl_config object type.
func tdAntiddosPortAclListAclConfigType() tftypes.Object {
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

// tdAntiddosPortAclListInstanceDetailType mirrors the instance_detail_list
// object type.
func tdAntiddosPortAclListInstanceDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"eip_list":    tftypes.List{ElementType: tftypes.String},
			"instance_id": tftypes.String,
		},
	}
}

// tdAntiddosPortAclListItemType mirrors the acl_list element type.
func tdAntiddosPortAclListItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"acl_config":           tftypes.List{ElementType: tdAntiddosPortAclListAclConfigType()},
			"instance_detail_list": tftypes.List{ElementType: tdAntiddosPortAclListInstanceDetailType()},
		},
	}
}

// tdAntiddosPortAclListRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func tdAntiddosPortAclListRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                 tftypes.String,
			"filter_instance_id": tftypes.String,
			"filter_ip":          tftypes.String,
			"acl_list":           tftypes.List{ElementType: tdAntiddosPortAclListItemType()},
		},
	}
}

// tdAntiddosPortAclListRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func tdAntiddosPortAclListRawValue(instanceId, ip string) tftypes.Value {
	var ipValue tftypes.Value
	if ip == "" {
		ipValue = tftypes.NewValue(tftypes.String, nil)
	} else {
		ipValue = tftypes.NewValue(tftypes.String, ip)
	}

	attrs := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, nil),
		"filter_instance_id": tftypes.NewValue(tftypes.String, instanceId),
		"filter_ip":          ipValue,
		"acl_list":           tftypes.NewValue(tftypes.List{ElementType: tdAntiddosPortAclListItemType()}, nil),
	}

	return tftypes.NewValue(tdAntiddosPortAclListRootType(), attrs)
}

// tdAntiddosPortAclListSetClient injects a mock connectivity client into the
// data source instance via the Configure method.
func tdAntiddosPortAclListSetClient(d *svantiddos.AntiddosPortAclListDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// tdAntiddosPortAclListReadRequest builds the ReadRequest of the data source.
func tdAntiddosPortAclListReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// tdAntiddosPortAclListReadResponse builds the ReadResponse of the data source.
func tdAntiddosPortAclListReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAntiddosPortAclList_MetadataAndSchema validates metadata and the schema
// definition.
func TestAntiddosPortAclList_MetadataAndSchema(t *testing.T) {
	d := svantiddos.NewAntiddosPortAclListDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_antiddos_port_acl_list", metaResp.TypeName)

	sch := tdAntiddosPortAclListSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["filter_instance_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["filter_ip"].(schema.StringAttribute).Optional)

	aclList, ok := attrs["acl_list"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, aclList.Computed)

	aclConfig, ok := aclList.NestedObject.Attributes["acl_config"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, aclConfig.Computed)
	assert.True(t, aclConfig.NestedObject.Attributes["forward_protocol"].(schema.StringAttribute).Computed)
	assert.True(t, aclConfig.NestedObject.Attributes["priority"].(schema.Int64Attribute).Computed)

	instanceDetailList, ok := aclList.NestedObject.Attributes["instance_detail_list"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, instanceDetailList.Computed)
	assert.True(t, instanceDetailList.NestedObject.Attributes["eip_list"].(schema.ListAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total")
	assert.NotContains(t, attrs, "total_count")
}

// TestAntiddosPortAclList_ReadBasic covers a successful read with one ACL
// policy and asserts every leaf field is read back.
func TestAntiddosPortAclList_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	antiddosClient := &antiddos.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosClient", antiddosClient)
	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddos.DescribeListPortAclListRequest) (*antiddos.DescribeListPortAclListResponse, error) {
		if request.FilterInstanceId == nil || *request.FilterInstanceId != "bgpip-0000011x" {
			t.Errorf("expected filter_instance_id to be passed to the API request, got %v", request.FilterInstanceId)
		}
		if request.FilterIp == nil || *request.FilterIp != "1.1.1.3" {
			t.Errorf("expected filter_ip to be passed to the API request, got %v", request.FilterIp)
		}

		return &antiddos.DescribeListPortAclListResponse{Response: &antiddos.DescribeListPortAclListResponseParams{
			Total: tdAntiddosPortAclListUint64(1),
			AclList: []*antiddos.AclConfigRelation{
				{
					AclConfig: &antiddos.AclConfig{
						ForwardProtocol: tdAntiddosPortAclListStr("tcp"),
						DPortStart:      tdAntiddosPortAclListUint64(80),
						DPortEnd:        tdAntiddosPortAclListUint64(80),
						SPortStart:      tdAntiddosPortAclListUint64(0),
						SPortEnd:        tdAntiddosPortAclListUint64(65535),
						Action:          tdAntiddosPortAclListStr("drop"),
						Priority:        tdAntiddosPortAclListUint64(1),
					},
					InstanceDetailList: []*antiddos.InstanceRelation{
						{
							EipList:    []*string{tdAntiddosPortAclListStr("1.1.1.1"), tdAntiddosPortAclListStr("1.1.1.2")},
							InstanceId: tdAntiddosPortAclListStr("bgpip-0000011x"),
						},
					},
				},
			},
			RequestId: tdAntiddosPortAclListStr("fake-request-id"),
		}}, nil
	})

	ds := svantiddos.NewAntiddosPortAclListDataSource().(*svantiddos.AntiddosPortAclListDataSource)
	tdAntiddosPortAclListSetClient(ds, client)

	sch := tdAntiddosPortAclListSchema(t)
	raw := tdAntiddosPortAclListRawValue("bgpip-0000011x", "1.1.1.3")
	req := tdAntiddosPortAclListReadRequest(sch, raw)
	resp := tdAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svantiddos.AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.AclList.IsNull())

	var items []svantiddos.AntiddosPortAclListItemModel
	resp.Diagnostics.Append(result.AclList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	var aclConfigs []svantiddos.AntiddosPortAclListAclConfigModel
	resp.Diagnostics.Append(items[0].AclConfig.ElementsAs(context.Background(), &aclConfigs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, aclConfigs, 1)
	assert.Equal(t, "tcp", aclConfigs[0].ForwardProtocol.ValueString())
	assert.Equal(t, int64(80), aclConfigs[0].DPortStart.ValueInt64())
	assert.Equal(t, int64(80), aclConfigs[0].DPortEnd.ValueInt64())
	assert.Equal(t, int64(0), aclConfigs[0].SPortStart.ValueInt64())
	assert.Equal(t, int64(65535), aclConfigs[0].SPortEnd.ValueInt64())
	assert.Equal(t, "drop", aclConfigs[0].Action.ValueString())
	assert.Equal(t, int64(1), aclConfigs[0].Priority.ValueInt64())

	var instanceDetails []svantiddos.AntiddosPortAclListInstanceDetailModel
	resp.Diagnostics.Append(items[0].InstanceDetailList.ElementsAs(context.Background(), &instanceDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, instanceDetails, 1)
	assert.Equal(t, "bgpip-0000011x", instanceDetails[0].InstanceId.ValueString())

	var eips []string
	resp.Diagnostics.Append(instanceDetails[0].EipList.ElementsAs(context.Background(), &eips, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"1.1.1.1", "1.1.1.2"}, eips)
}

// TestAntiddosPortAclList_ReadEmpty covers an empty result: a legitimate
// answer, not a failure.
func TestAntiddosPortAclList_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	antiddosClient := &antiddos.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosClient", antiddosClient)
	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddos.DescribeListPortAclListRequest) (*antiddos.DescribeListPortAclListResponse, error) {
		return &antiddos.DescribeListPortAclListResponse{Response: &antiddos.DescribeListPortAclListResponseParams{}}, nil
	})

	ds := svantiddos.NewAntiddosPortAclListDataSource().(*svantiddos.AntiddosPortAclListDataSource)
	tdAntiddosPortAclListSetClient(ds, client)

	sch := tdAntiddosPortAclListSchema(t)
	raw := tdAntiddosPortAclListRawValue("bgpip-0000011x", "")
	req := tdAntiddosPortAclListReadRequest(sch, raw)
	resp := tdAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svantiddos.AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AclList.IsNull())

	var items []svantiddos.AntiddosPortAclListItemModel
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
	antiddosClient := &antiddos.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosClient", antiddosClient)
	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddos.DescribeListPortAclListRequest) (*antiddos.DescribeListPortAclListResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svantiddos.NewAntiddosPortAclListDataSource().(*svantiddos.AntiddosPortAclListDataSource)
	tdAntiddosPortAclListSetClient(ds, client)

	sch := tdAntiddosPortAclListSchema(t)
	raw := tdAntiddosPortAclListRawValue("bgpip-0000011x", "")
	req := tdAntiddosPortAclListReadRequest(sch, raw)
	resp := tdAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAntiddosPortAclListService_ReadAllPages verifies that the service layer
// pages through the whole result set with the fixed page size.
func TestAntiddosPortAclListService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	antiddosClient := &antiddos.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosClient", antiddosClient)

	callCount := 0
	patches.ApplyMethodFunc(antiddosClient, "DescribeListPortAclList", func(request *antiddos.DescribeListPortAclListRequest) (*antiddos.DescribeListPortAclListResponse, error) {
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

			relations := make([]*antiddos.AclConfigRelation, 0, 100)
			for i := 0; i < 100; i++ {
				relations = append(relations, &antiddos.AclConfigRelation{
					AclConfig: &antiddos.AclConfig{
						ForwardProtocol: tdAntiddosPortAclListStr("tcp"),
						Priority:        tdAntiddosPortAclListUint64(uint64(i + 1)),
					},
				})
			}

			return &antiddos.DescribeListPortAclListResponse{Response: &antiddos.DescribeListPortAclListResponseParams{
				Total:     tdAntiddosPortAclListUint64(101),
				AclList:   relations,
				RequestId: tdAntiddosPortAclListStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &antiddos.DescribeListPortAclListResponse{Response: &antiddos.DescribeListPortAclListResponseParams{
				Total: tdAntiddosPortAclListUint64(101),
				AclList: []*antiddos.AclConfigRelation{
					{
						AclConfig: &antiddos.AclConfig{
							ForwardProtocol: tdAntiddosPortAclListStr("udp"),
							Priority:        tdAntiddosPortAclListUint64(101),
						},
					},
				},
				RequestId: tdAntiddosPortAclListStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &antiddos.DescribeListPortAclListResponse{}, nil
		}
	})

	service := svantiddos.NewAntiddosService(client)
	describeListPortAclListRequest := antiddos.NewDescribeListPortAclListRequest()
	describeListPortAclListRequest.FilterInstanceId = tdAntiddosPortAclListStr("bgpip-0000011x")

	relations, err := service.DescribePortAclList(context.Background(), describeListPortAclListRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(relations) != 101 {
		t.Fatalf("expected 101 ACL policies across pages, got %d", len(relations))
	}
	if relations[0].AclConfig.Priority == nil || *relations[0].AclConfig.Priority != 1 {
		t.Errorf("unexpected first ACL priority: %v", relations[0].AclConfig.Priority)
	}
	if relations[100].AclConfig.Priority == nil || *relations[100].AclConfig.Priority != 101 {
		t.Errorf("unexpected last ACL priority: %v", relations[100].AclConfig.Priority)
	}
}
