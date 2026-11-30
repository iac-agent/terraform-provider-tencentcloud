package tdmysql_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	tdmysqlv20211122 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tdmysql/v20211122"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svctdmysql "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tdmysql"
)

func tdmysqlFlowTypesStr(s string) *string { return &s }

// tdmysqlFlowTypesSchema returns the framework data source schema used to
// build the raw config/state value.
func tdmysqlFlowTypesSchema(t *testing.T) schema.Schema {
	d := svctdmysql.NewTdmysqlFlowTypesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tdmysqlFlowTypesRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func tdmysqlFlowTypesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"flow_types": tftypes.List{ElementType: tdmysqlFlowTypesItemType()},
		},
	}
}

// tdmysqlFlowTypesItemType builds the tftypes.Object type for a flow_types
// element.
func tdmysqlFlowTypesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"flow_name": tftypes.String,
			"flow_desc": tftypes.String,
		},
	}
}

// buildTdmysqlFlowTypesRawValue builds the raw config value; the data source
// has no query inputs, so every attribute is unset (nil).
func buildTdmysqlFlowTypesRawValue() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"flow_types": tftypes.NewValue(tftypes.List{ElementType: tdmysqlFlowTypesItemType()}, nil),
	}

	return tftypes.NewValue(tdmysqlFlowTypesRootType(), attrs)
}

// setTdmysqlFlowTypesClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setTdmysqlFlowTypesClient(d *svctdmysql.TdmysqlFlowTypesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTdmysqlFlowTypesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTdmysqlFlowTypesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTdmysqlFlowTypes_MetadataAndSchema validates metadata and schema
// definition.
func TestTdmysqlFlowTypes_MetadataAndSchema(t *testing.T) {
	d := svctdmysql.NewTdmysqlFlowTypesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tdmysql_flow_types", metaResp.TypeName)

	sch := tdmysqlFlowTypesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["flow_types"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTdmysqlFlowTypes_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestTdmysqlFlowTypes_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tdmysqlClient := &tdmysqlv20211122.Client{}
	patches.ApplyMethodReturn(client, "UseTdmysqlV20211122Client", tdmysqlClient)
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeFlowTypes", func(request *tdmysqlv20211122.DescribeFlowTypesRequest) (*tdmysqlv20211122.DescribeFlowTypesResponse, error) {
		return &tdmysqlv20211122.DescribeFlowTypesResponse{Response: &tdmysqlv20211122.DescribeFlowTypesResponseParams{
			FlowTypes: []*tdmysqlv20211122.FlowType{
				{
					FlowName: tdmysqlFlowTypesStr("FlowBatchCloneUsers"),
					FlowDesc: tdmysqlFlowTypesStr("批量克隆用户"),
				},
			},
			RequestId: tdmysqlFlowTypesStr("fake-request-id"),
		}}, nil
	})

	ds := svctdmysql.NewTdmysqlFlowTypesDataSource().(*svctdmysql.TdmysqlFlowTypesDataSource)
	setTdmysqlFlowTypesClient(ds, client)

	sch := tdmysqlFlowTypesSchema(t)
	raw := buildTdmysqlFlowTypesRawValue()
	req := newTdmysqlFlowTypesReadRequest(sch, raw)
	resp := newTdmysqlFlowTypesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svctdmysql.TdmysqlFlowTypesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.FlowTypes.IsNull())

	var items []svctdmysql.TdmysqlFlowTypesItemModel
	resp.Diagnostics.Append(result.FlowTypes.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "FlowBatchCloneUsers", items[0].FlowName.ValueString())
	assert.Equal(t, "批量克隆用户", items[0].FlowDesc.ValueString())
}

// TestTdmysqlFlowTypes_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestTdmysqlFlowTypes_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tdmysqlClient := &tdmysqlv20211122.Client{}
	patches.ApplyMethodReturn(client, "UseTdmysqlV20211122Client", tdmysqlClient)
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeFlowTypes", func(request *tdmysqlv20211122.DescribeFlowTypesRequest) (*tdmysqlv20211122.DescribeFlowTypesResponse, error) {
		return &tdmysqlv20211122.DescribeFlowTypesResponse{Response: &tdmysqlv20211122.DescribeFlowTypesResponseParams{}}, nil
	})

	ds := svctdmysql.NewTdmysqlFlowTypesDataSource().(*svctdmysql.TdmysqlFlowTypesDataSource)
	setTdmysqlFlowTypesClient(ds, client)

	sch := tdmysqlFlowTypesSchema(t)
	raw := buildTdmysqlFlowTypesRawValue()
	req := newTdmysqlFlowTypesReadRequest(sch, raw)
	resp := newTdmysqlFlowTypesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svctdmysql.TdmysqlFlowTypesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.FlowTypes.IsNull())

	var items []svctdmysql.TdmysqlFlowTypesItemModel
	resp.Diagnostics.Append(result.FlowTypes.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTdmysqlFlowTypes_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty
// state.
func TestTdmysqlFlowTypes_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tdmysqlClient := &tdmysqlv20211122.Client{}
	patches.ApplyMethodReturn(client, "UseTdmysqlV20211122Client", tdmysqlClient)
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeFlowTypes", func(request *tdmysqlv20211122.DescribeFlowTypesRequest) (*tdmysqlv20211122.DescribeFlowTypesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svctdmysql.NewTdmysqlFlowTypesDataSource().(*svctdmysql.TdmysqlFlowTypesDataSource)
	setTdmysqlFlowTypesClient(ds, client)

	sch := tdmysqlFlowTypesSchema(t)
	raw := buildTdmysqlFlowTypesRawValue()
	req := newTdmysqlFlowTypesReadRequest(sch, raw)
	resp := newTdmysqlFlowTypesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
