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
	svantiddos "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
)

func antiddosPortAclListStr(s string) *string    { return &s }
func antiddosPortAclListUint64(v uint64) *uint64 { return &v }

// antiddosPortAclListSchema returns the framework data source schema used to
// build the raw config/state value.
func antiddosPortAclListSchema(t *testing.T) schema.Schema {
	d := svantiddos.NewAntiddosPortAclListDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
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

// antiddosPortAclListAclConfigType builds the tftypes.Object type for an
// acl_list[].acl_config element.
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

// antiddosPortAclListInstanceDetailType builds the tftypes.Object type for an
// acl_list[].instance_detail_list element.
func antiddosPortAclListInstanceDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"eip_list":    tftypes.Set{ElementType: tftypes.String},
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

// buildAntiddosPortAclListRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildAntiddosPortAclListRawValue(instanceId, ip string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, nil),
		"filter_instance_id": tftypes.NewValue(tftypes.String, instanceId),
		"filter_ip":          tftypes.NewValue(tftypes.String, ip),
		"acl_list":           tftypes.NewValue(tftypes.List{ElementType: antiddosPortAclListItemType()}, nil),
	}

	return tftypes.NewValue(antiddosPortAclListRootType(), attrs)
}

// setAntiddosPortAclListClient injects a mock connectivity client into the
// data source instance via the Configure method.
func setAntiddosPortAclListClient(d *svantiddos.AntiddosPortAclListDataSource, client *connectivity.TencentCloudClient) {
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

// TestAntiddosPortAclList_MetadataAndSchema validates metadata and schema
// definition.
func TestAntiddosPortAclList_MetadataAndSchema(t *testing.T) {
	d := svantiddos.NewAntiddosPortAclListDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_antiddos_port_acl_list", metaResp.TypeName)

	sch := antiddosPortAclListSchema(t)
	attrs := sch.Attributes

	instanceId := attrs["filter_instance_id"].(schema.StringAttribute)
	assert.True(t, instanceId.Required)
	filterIp := attrs["filter_ip"].(schema.StringAttribute)
	assert.True(t, filterIp.Optional)

	aclList := attrs["acl_list"].(schema.ListNestedAttribute)
	assert.True(t, aclList.Computed)

	itemAttrs := aclList.NestedObject.Attributes
	aclConfig := itemAttrs["acl_config"].(schema.SingleNestedAttribute)
	assert.True(t, aclConfig.Computed)
	assert.Len(t, aclConfig.Attributes, 7)
	assert.True(t, aclConfig.Attributes["forward_protocol"].(schema.StringAttribute).Computed)
	assert.True(t, aclConfig.Attributes["priority"].(schema.Int64Attribute).Computed)

	instanceDetailList := itemAttrs["instance_detail_list"].(schema.ListNestedAttribute)
	assert.True(t, instanceDetailList.Computed)
	assert.True(t, instanceDetailList.NestedObject.Attributes["eip_list"].(schema.SetAttribute).Computed)
	assert.True(t, instanceDetailList.NestedObject.Attributes["instance_id"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total")
	assert.NotContains(t, attrs, "total_count")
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
		if request.FilterInstanceId == nil || *request.FilterInstanceId != "bgpip-00000001" {
			t.Errorf("expected filter instance id to be passed to the API request")
		}
		if request.FilterIp == nil || *request.FilterIp != "1.1.1.1" {
			t.Errorf("expected filter ip to be passed to the API request")
		}

		return &antiddosv20200309.DescribeListPortAclListResponse{Response: &antiddosv20200309.DescribeListPortAclListResponseParams{
			Total: antiddosPortAclListUint64(1),
			AclList: []*antiddosv20200309.AclConfigRelation{
				{
					AclConfig: &antiddosv20200309.AclConfig{
						ForwardProtocol: antiddosPortAclListStr("tcp"),
						DPortStart:      antiddosPortAclListUint64(0),
						DPortEnd:        antiddosPortAclListUint64(65535),
						SPortStart:      antiddosPortAclListUint64(0),
						SPortEnd:        antiddosPortAclListUint64(65535),
						Action:          antiddosPortAclListStr("drop"),
						Priority:        antiddosPortAclListUint64(10),
					},
					InstanceDetailList: []*antiddosv20200309.InstanceRelation{
						{
							EipList:    []*string{antiddosPortAclListStr("1.1.1.1")},
							InstanceId: antiddosPortAclListStr("bgpip-00000001"),
						},
					},
				},
			},
			RequestId: antiddosPortAclListStr("fake-request-id"),
		}}, nil
	})

	ds := svantiddos.NewAntiddosPortAclListDataSource().(*svantiddos.AntiddosPortAclListDataSource)
	setAntiddosPortAclListClient(ds, client)

	sch := antiddosPortAclListSchema(t)
	raw := buildAntiddosPortAclListRawValue("bgpip-00000001", "1.1.1.1")
	req := newAntiddosPortAclListReadRequest(sch, raw)
	resp := newAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svantiddos.AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.AclList.IsNull())

	var items []svantiddos.AntiddosPortAclListAclListItemModel
	resp.Diagnostics.Append(result.AclList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	var aclConfig svantiddos.AntiddosPortAclListAclConfigModel
	resp.Diagnostics.Append(items[0].AclConfig.As(context.Background(), &aclConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "tcp", aclConfig.ForwardProtocol.ValueString())
	assert.Equal(t, int64(0), aclConfig.DPortStart.ValueInt64())
	assert.Equal(t, int64(65535), aclConfig.DPortEnd.ValueInt64())
	assert.Equal(t, int64(0), aclConfig.SPortStart.ValueInt64())
	assert.Equal(t, int64(65535), aclConfig.SPortEnd.ValueInt64())
	assert.Equal(t, "drop", aclConfig.Action.ValueString())
	assert.Equal(t, int64(10), aclConfig.Priority.ValueInt64())

	var details []svantiddos.AntiddosPortAclListInstanceDetailModel
	resp.Diagnostics.Append(items[0].InstanceDetailList.ElementsAs(context.Background(), &details, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, details, 1)
	assert.Equal(t, "bgpip-00000001", details[0].InstanceId.ValueString())

	eips := make([]string, 0, 1)
	resp.Diagnostics.Append(details[0].EipList.ElementsAs(context.Background(), &eips, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"1.1.1.1"}, eips)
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
		return &antiddosv20200309.DescribeListPortAclListResponse{Response: &antiddosv20200309.DescribeListPortAclListResponseParams{}}, nil
	})

	ds := svantiddos.NewAntiddosPortAclListDataSource().(*svantiddos.AntiddosPortAclListDataSource)
	setAntiddosPortAclListClient(ds, client)

	sch := antiddosPortAclListSchema(t)
	raw := buildAntiddosPortAclListRawValue("bgpip-00000001", "1.1.1.1")
	req := newAntiddosPortAclListReadRequest(sch, raw)
	resp := newAntiddosPortAclListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svantiddos.AntiddosPortAclListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AclList.IsNull())

	var items []svantiddos.AntiddosPortAclListAclListItemModel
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

	ds := svantiddos.NewAntiddosPortAclListDataSource().(*svantiddos.AntiddosPortAclListDataSource)
	setAntiddosPortAclListClient(ds, client)

	sch := antiddosPortAclListSchema(t)
	raw := buildAntiddosPortAclListRawValue("bgpip-00000001", "1.1.1.1")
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
			items := make([]*antiddosv20200309.AclConfigRelation, 0, 100)
			for i := 0; i < 100; i++ {
				items = append(items, &antiddosv20200309.AclConfigRelation{
					AclConfig: &antiddosv20200309.AclConfig{
						Action: antiddosPortAclListStr(fmt.Sprintf("page1-%d", i)),
					},
				})
			}

			return &antiddosv20200309.DescribeListPortAclListResponse{Response: &antiddosv20200309.DescribeListPortAclListResponseParams{
				Total:     antiddosPortAclListUint64(101),
				AclList:   items,
				RequestId: antiddosPortAclListStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &antiddosv20200309.DescribeListPortAclListResponse{Response: &antiddosv20200309.DescribeListPortAclListResponseParams{
				Total: antiddosPortAclListUint64(101),
				AclList: []*antiddosv20200309.AclConfigRelation{
					{
						AclConfig: &antiddosv20200309.AclConfig{
							Action: antiddosPortAclListStr("page2-0"),
						},
					},
				},
				RequestId: antiddosPortAclListStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &antiddosv20200309.DescribeListPortAclListResponse{}, nil
		}
	})

	service := svantiddos.NewAntiddosService(client)
	describeListPortAclListRequest := antiddosv20200309.NewDescribeListPortAclListRequest()
	describeListPortAclListRequest.FilterInstanceId = antiddosPortAclListStr("bgpip-00000001")

	aclList, err := service.DescribeAntiddosPortAclList(context.Background(), describeListPortAclListRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(aclList) != 101 {
		t.Fatalf("expected 101 port ACL policies across pages, got %d", len(aclList))
	}
	if aclList[0].AclConfig == nil || aclList[0].AclConfig.Action == nil || *aclList[0].AclConfig.Action != "page1-0" {
		t.Errorf("unexpected first policy action: %v", aclList[0].AclConfig)
	}
	if aclList[100].AclConfig == nil || aclList[100].AclConfig.Action == nil || *aclList[100].AclConfig.Action != "page2-0" {
		t.Errorf("unexpected last policy action: %v", aclList[100].AclConfig)
	}
}
