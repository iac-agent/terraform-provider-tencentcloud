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

func albQuotaStr(s string) *string { return &s }

func albQuotaUint64(v uint64) *uint64 { return &v }

func albQuotaInt64(v int64) *int64 { return &v }

func albQuotaSchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbQuotaDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albQuotaRootType builds the tftypes.Object type for the data source root,
// mirroring every schema attribute.
func albQuotaRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":             tftypes.String,
			"quota_types":    tftypes.List{ElementType: tftypes.String},
			"display_fields": tftypes.List{ElementType: tftypes.String},
			"resource_ids":   tftypes.List{ElementType: tftypes.String},
			"quotas":         tftypes.List{ElementType: albQuotaItemType()},
		},
	}
}

// albQuotaItemType builds the tftypes.Object type for a quotas element.
func albQuotaItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"quota_type":  tftypes.String,
			"limit":       tftypes.Number,
			"used":        tftypes.Number,
			"available":   tftypes.Number,
			"resource_id": tftypes.String,
		},
	}
}

func albQuotaStringList(values []string) tftypes.Value {
	listType := tftypes.List{ElementType: tftypes.String}
	if values == nil {
		return tftypes.NewValue(listType, nil)
	}

	elems := make([]tftypes.Value, 0, len(values))
	for _, v := range values {
		elems = append(elems, tftypes.NewValue(tftypes.String, v))
	}

	return tftypes.NewValue(listType, elems)
}

// buildAlbQuotaRawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildAlbQuotaRawValue(quotaTypes, displayFields, resourceIds []string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, nil),
		"quota_types":    albQuotaStringList(quotaTypes),
		"display_fields": albQuotaStringList(displayFields),
		"resource_ids":   albQuotaStringList(resourceIds),
		"quotas":         tftypes.NewValue(tftypes.List{ElementType: albQuotaItemType()}, nil),
	}

	return tftypes.NewValue(albQuotaRootType(), attrs)
}

// setAlbQuotaClient injects a mock connectivity client into the data source
// instance via the Configure method.
func setAlbQuotaClient(d *svalb.AlbQuotaDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbQuotaReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbQuotaReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbQuota_MetadataAndSchema validates metadata and schema definition.
func TestAlbQuota_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbQuotaDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_quota", metaResp.TypeName)

	sch := albQuotaSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["quota_types"].(schema.ListAttribute).Required)
	assert.True(t, attrs["display_fields"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["resource_ids"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["quotas"].(schema.ListNestedAttribute).Computed)

	quotaAttrs := attrs["quotas"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, quotaAttrs["quota_type"].(schema.StringAttribute).Computed)
	assert.True(t, quotaAttrs["limit"].(schema.Int64Attribute).Computed)
	assert.True(t, quotaAttrs["used"].(schema.Int64Attribute).Computed)
	assert.True(t, quotaAttrs["available"].(schema.Int64Attribute).Computed)
	assert.True(t, quotaAttrs["resource_id"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbQuota_ReadBasic tests a successful read with one record and asserts
// the request inputs and every leaf field is read back.
func TestAlbQuota_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeQuota", func(request *albv20251030.DescribeQuotaRequest) (*albv20251030.DescribeQuotaResponse, error) {
		if len(request.QuotaTypes) != 1 || request.QuotaTypes[0] == nil || *request.QuotaTypes[0] != "alb_quota_loadbalancers_num" {
			t.Errorf("expected quota types to be passed to the API request, got %v", request.QuotaTypes)
		}
		if len(request.DisplayFields) != 2 || request.DisplayFields[0] == nil || *request.DisplayFields[0] != "used" || request.DisplayFields[1] == nil || *request.DisplayFields[1] != "available" {
			t.Errorf("expected display fields to be passed to the API request, got %v", request.DisplayFields)
		}
		if len(request.ResourceIds) != 1 || request.ResourceIds[0] == nil || *request.ResourceIds[0] != "alb-12345" {
			t.Errorf("expected resource ids to be passed to the API request, got %v", request.ResourceIds)
		}

		return &albv20251030.DescribeQuotaResponse{Response: &albv20251030.DescribeQuotaResponseParams{
			Quotas: []*albv20251030.QuotaInfo{
				{
					QuotaType:  albQuotaStr("alb_quota_loadbalancers_num"),
					Limit:      albQuotaUint64(20),
					Used:       albQuotaUint64(3),
					Available:  albQuotaInt64(17),
					ResourceId: albQuotaStr("alb-12345"),
				},
			},
			RequestId: albQuotaStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbQuotaDataSource().(*svalb.AlbQuotaDataSource)
	setAlbQuotaClient(ds, client)

	sch := albQuotaSchema(t)
	raw := buildAlbQuotaRawValue([]string{"alb_quota_loadbalancers_num"}, []string{"used", "available"}, []string{"alb-12345"})
	req := newAlbQuotaReadRequest(sch, raw)
	resp := newAlbQuotaReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbQuotaDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Quotas.IsNull())

	var items []svalb.AlbQuotaInfoItemModel
	resp.Diagnostics.Append(result.Quotas.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "alb_quota_loadbalancers_num", items[0].QuotaType.ValueString())
	assert.Equal(t, int64(20), items[0].Limit.ValueInt64())
	assert.Equal(t, int64(3), items[0].Used.ValueInt64())
	assert.Equal(t, int64(17), items[0].Available.ValueInt64())
	assert.Equal(t, "alb-12345", items[0].ResourceId.ValueString())
}

// TestAlbQuota_ReadEmpty covers an empty result: a legitimate answer, not a
// failure — the data source must succeed with an empty list.
func TestAlbQuota_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeQuota", func(request *albv20251030.DescribeQuotaRequest) (*albv20251030.DescribeQuotaResponse, error) {
		return &albv20251030.DescribeQuotaResponse{Response: &albv20251030.DescribeQuotaResponseParams{}}, nil
	})

	ds := svalb.NewAlbQuotaDataSource().(*svalb.AlbQuotaDataSource)
	setAlbQuotaClient(ds, client)

	sch := albQuotaSchema(t)
	raw := buildAlbQuotaRawValue([]string{"alb_quota_loadbalancers_num"}, nil, nil)
	req := newAlbQuotaReadRequest(sch, raw)
	resp := newAlbQuotaReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbQuotaDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Quotas.IsNull())

	var items []svalb.AlbQuotaInfoItemModel
	resp.Diagnostics.Append(result.Quotas.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbQuota_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestAlbQuota_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeQuota", func(request *albv20251030.DescribeQuotaRequest) (*albv20251030.DescribeQuotaResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbQuotaDataSource().(*svalb.AlbQuotaDataSource)
	setAlbQuotaClient(ds, client)

	sch := albQuotaSchema(t)
	raw := buildAlbQuotaRawValue([]string{"alb_quota_loadbalancers_num"}, nil, nil)
	req := newAlbQuotaReadRequest(sch, raw)
	resp := newAlbQuotaReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
