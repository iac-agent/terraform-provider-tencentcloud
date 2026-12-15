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

func teoMultiPathGateways1215Str(s string) *string { return &s }
func teoMultiPathGateways1215Int64(v int64) *int64 { return &v }

// teoMultiPathGateways1215Schema returns the framework data source schema used
// to build the raw config/state value.
func teoMultiPathGateways1215Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoMultiPathGateways1215DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoMultiPathGateways1215FilterType builds the tftypes.Object type for a
// filters element.
func teoMultiPathGateways1215FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoMultiPathGateways1215LineType builds the tftypes.Object type for a lines
// element.
func teoMultiPathGateways1215LineType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"line_id":      tftypes.String,
			"line_type":    tftypes.String,
			"line_address": tftypes.String,
			"proxy_id":     tftypes.String,
			"rule_id":      tftypes.String,
		},
	}
}

// teoMultiPathGateways1215GatewayType builds the tftypes.Object type for a
// gateways element.
func teoMultiPathGateways1215GatewayType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"gateway_id":   tftypes.String,
			"gateway_name": tftypes.String,
			"gateway_type": tftypes.String,
			"gateway_port": tftypes.Number,
			"status":       tftypes.String,
			"gateway_ip":   tftypes.String,
			"region_id":    tftypes.String,
			"lines":        tftypes.List{ElementType: teoMultiPathGateways1215LineType()},
			"need_confirm": tftypes.String,
		},
	}
}

// teoMultiPathGateways1215RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoMultiPathGateways1215RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":       tftypes.String,
			"zone_id":  tftypes.String,
			"filters":  tftypes.List{ElementType: teoMultiPathGateways1215FilterType()},
			"gateways": tftypes.List{ElementType: teoMultiPathGateways1215GatewayType()},
		},
	}
}

// buildTeoMultiPathGateways1215RawValue builds the raw config value with the
// given zone_id; every other attribute is unset (nil).
func buildTeoMultiPathGateways1215RawValue(zoneId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, nil),
		"zone_id":  tftypes.NewValue(tftypes.String, zoneId),
		"filters":  tftypes.NewValue(tftypes.List{ElementType: teoMultiPathGateways1215FilterType()}, nil),
		"gateways": tftypes.NewValue(tftypes.List{ElementType: teoMultiPathGateways1215GatewayType()}, nil),
	}

	return tftypes.NewValue(teoMultiPathGateways1215RootType(), attrs)
}

// setTeoMultiPathGateways1215Client injects a mock connectivity client into the
// data source instance via the Configure method.
func setTeoMultiPathGateways1215Client(d *svteo.TeoMultiPathGateways1215DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoMultiPathGateways1215ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoMultiPathGateways1215ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTeoMultiPathGateways1215_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoMultiPathGateways1215_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoMultiPathGateways1215DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_multi_path_gateways_1215", metaResp.TypeName)

	sch := teoMultiPathGateways1215Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["gateways"].(schema.ListNestedAttribute).Computed)

	filtersAttrs := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filtersAttrs["name"].(schema.StringAttribute).Required)
	assert.True(t, filtersAttrs["values"].(schema.ListAttribute).Required)

	gatewaysAttrs := attrs["gateways"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, gatewaysAttrs["gateway_id"].(schema.StringAttribute).Computed)
	assert.True(t, gatewaysAttrs["gateway_port"].(schema.Int64Attribute).Computed)
	assert.True(t, gatewaysAttrs["lines"].(schema.ListNestedAttribute).Computed)

	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoMultiPathGateways1215_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestTeoMultiPathGateways1215_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeMultiPathGateways", func(request *teov20220901.DescribeMultiPathGatewaysRequest) (*teov20220901.DescribeMultiPathGatewaysResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345" {
			t.Errorf("expected zone_id to be passed to the API request")
		}
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100, got %v", request.Limit)
		}

		return &teov20220901.DescribeMultiPathGatewaysResponse{Response: &teov20220901.DescribeMultiPathGatewaysResponseParams{
			Gateways: []*teov20220901.MultiPathGateway{
				{
					GatewayId:   teoMultiPathGateways1215Str("gateway-12345"),
					GatewayName: teoMultiPathGateways1215Str("tf-test"),
					GatewayType: teoMultiPathGateways1215Str("cloud"),
					GatewayPort: teoMultiPathGateways1215Int64(8443),
					Status:      teoMultiPathGateways1215Str("online"),
					GatewayIP:   teoMultiPathGateways1215Str("1.2.3.4"),
					RegionId:    teoMultiPathGateways1215Str("ap-guangzhou"),
					Lines: []*teov20220901.MultiPathGatewayLine{
						{
							LineId:      teoMultiPathGateways1215Str("line-0"),
							LineType:    teoMultiPathGateways1215Str("direct"),
							LineAddress: teoMultiPathGateways1215Str("1.2.3.4:8443"),
							ProxyId:     teoMultiPathGateways1215Str("proxy-12345"),
							RuleId:      teoMultiPathGateways1215Str("rule-12345"),
						},
					},
					NeedConfirm: teoMultiPathGateways1215Str("false"),
				},
			},
			TotalCount: teoMultiPathGateways1215Int64(1),
			RequestId:  teoMultiPathGateways1215Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoMultiPathGateways1215DataSource().(*svteo.TeoMultiPathGateways1215DataSource)
	setTeoMultiPathGateways1215Client(ds, client)

	sch := teoMultiPathGateways1215Schema(t)
	raw := buildTeoMultiPathGateways1215RawValue("zone-12345")
	req := newTeoMultiPathGateways1215ReadRequest(sch, raw)
	resp := newTeoMultiPathGateways1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoMultiPathGateways1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Gateways.IsNull())

	var items []svteo.TeoMultiPathGateways1215GatewayModel
	resp.Diagnostics.Append(result.Gateways.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "gateway-12345", items[0].GatewayId.ValueString())
	assert.Equal(t, "tf-test", items[0].GatewayName.ValueString())
	assert.Equal(t, "cloud", items[0].GatewayType.ValueString())
	assert.Equal(t, int64(8443), items[0].GatewayPort.ValueInt64())
	assert.Equal(t, "online", items[0].Status.ValueString())
	assert.Equal(t, "1.2.3.4", items[0].GatewayIP.ValueString())
	assert.Equal(t, "ap-guangzhou", items[0].RegionId.ValueString())
	assert.Equal(t, "false", items[0].NeedConfirm.ValueString())

	var lines []svteo.TeoMultiPathGateways1215LineModel
	resp.Diagnostics.Append(items[0].Lines.ElementsAs(context.Background(), &lines, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, lines, 1)
	assert.Equal(t, "line-0", lines[0].LineId.ValueString())
	assert.Equal(t, "direct", lines[0].LineType.ValueString())
	assert.Equal(t, "1.2.3.4:8443", lines[0].LineAddress.ValueString())
	assert.Equal(t, "proxy-12345", lines[0].ProxyId.ValueString())
	assert.Equal(t, "rule-12345", lines[0].RuleId.ValueString())
}

// TestTeoMultiPathGateways1215_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestTeoMultiPathGateways1215_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeMultiPathGateways", func(request *teov20220901.DescribeMultiPathGatewaysRequest) (*teov20220901.DescribeMultiPathGatewaysResponse, error) {
		return &teov20220901.DescribeMultiPathGatewaysResponse{Response: &teov20220901.DescribeMultiPathGatewaysResponseParams{}}, nil
	})

	ds := svteo.NewTeoMultiPathGateways1215DataSource().(*svteo.TeoMultiPathGateways1215DataSource)
	setTeoMultiPathGateways1215Client(ds, client)

	sch := teoMultiPathGateways1215Schema(t)
	raw := buildTeoMultiPathGateways1215RawValue("zone-12345")
	req := newTeoMultiPathGateways1215ReadRequest(sch, raw)
	resp := newTeoMultiPathGateways1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoMultiPathGateways1215DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Gateways.IsNull())

	var items []svteo.TeoMultiPathGateways1215GatewayModel
	resp.Diagnostics.Append(result.Gateways.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoMultiPathGateways1215_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestTeoMultiPathGateways1215_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeMultiPathGateways", func(request *teov20220901.DescribeMultiPathGatewaysRequest) (*teov20220901.DescribeMultiPathGatewaysResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoMultiPathGateways1215DataSource().(*svteo.TeoMultiPathGateways1215DataSource)
	setTeoMultiPathGateways1215Client(ds, client)

	sch := teoMultiPathGateways1215Schema(t)
	raw := buildTeoMultiPathGateways1215RawValue("zone-12345")
	req := newTeoMultiPathGateways1215ReadRequest(sch, raw)
	resp := newTeoMultiPathGateways1215ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoMultiPathGateways1215Service_ReadAllPages verifies that the service
// layer loops through every page with the fixed page size and returns the
// complete set.
func TestTeoMultiPathGateways1215Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeMultiPathGateways", func(request *teov20220901.DescribeMultiPathGatewaysRequest) (*teov20220901.DescribeMultiPathGatewaysResponse, error) {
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
			gateways := make([]*teov20220901.MultiPathGateway, 0, 100)
			for i := 0; i < 100; i++ {
				gateways = append(gateways, &teov20220901.MultiPathGateway{
					GatewayId: teoMultiPathGateways1215Str(fmt.Sprintf("gateway-page1-%d", i)),
					Status:    teoMultiPathGateways1215Str("online"),
				})
			}

			return &teov20220901.DescribeMultiPathGatewaysResponse{Response: &teov20220901.DescribeMultiPathGatewaysResponseParams{
				TotalCount: teoMultiPathGateways1215Int64(101),
				Gateways:   gateways,
				RequestId:  teoMultiPathGateways1215Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeMultiPathGatewaysResponse{Response: &teov20220901.DescribeMultiPathGatewaysResponseParams{
				TotalCount: teoMultiPathGateways1215Int64(101),
				Gateways: []*teov20220901.MultiPathGateway{
					{GatewayId: teoMultiPathGateways1215Str("gateway-page2-0"), Status: teoMultiPathGateways1215Str("online")},
				},
				RequestId: teoMultiPathGateways1215Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeMultiPathGatewaysResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeMultiPathGatewaysRequest := teov20220901.NewDescribeMultiPathGatewaysRequest()
	describeMultiPathGatewaysRequest.ZoneId = teoMultiPathGateways1215Str("zone-12345")

	gateways, err := service.DescribeTeoMultiPathGateways(context.Background(), describeMultiPathGatewaysRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(gateways) != 101 {
		t.Fatalf("expected 101 gateways across pages, got %d", len(gateways))
	}
	if gateways[0].GatewayId == nil || *gateways[0].GatewayId != "gateway-page1-0" {
		t.Errorf("unexpected first gateway id: %v", gateways[0].GatewayId)
	}
	if gateways[100].GatewayId == nil || *gateways[100].GatewayId != "gateway-page2-0" {
		t.Errorf("unexpected last gateway id: %v", gateways[100].GatewayId)
	}
}
