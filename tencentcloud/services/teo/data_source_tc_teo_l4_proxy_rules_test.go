package teo_test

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
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func teoL4ProxyRulesStr(s string) *string { return &s }

func teoL4ProxyRulesUint64(v uint64) *uint64 { return &v }

// teoL4ProxyRulesSchema returns the framework data source schema used to build
// the raw config/state value.
func teoL4ProxyRulesSchema(t *testing.T) schema.Schema {
	d := svteo.NewTeoL4ProxyRulesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoL4ProxyRulesFilterType builds the tftypes.Object type for a filters
// element.
func teoL4ProxyRulesFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoL4ProxyRulesRemoteAuthType builds the tftypes.Object type for a
// remote_auth attribute.
func teoL4ProxyRulesRemoteAuthType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"switch":                 tftypes.String,
			"address":                tftypes.String,
			"server_faulty_behavior": tftypes.String,
		},
	}
}

// teoL4ProxyRulesRuleType builds the tftypes.Object type for a l4_proxy_rules
// element.
func teoL4ProxyRulesRuleType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"rule_id":                     tftypes.String,
			"protocol":                    tftypes.String,
			"port_range":                  tftypes.List{ElementType: tftypes.String},
			"origin_type":                 tftypes.String,
			"origin_value":                tftypes.List{ElementType: tftypes.String},
			"origin_port_range":           tftypes.String,
			"client_ip_pass_through_mode": tftypes.String,
			"session_persist":             tftypes.String,
			"session_persist_time":        tftypes.Number,
			"rule_tag":                    tftypes.String,
			"status":                      tftypes.String,
			"bu_id":                       tftypes.String,
			"remote_auth":                 teoL4ProxyRulesRemoteAuthType(),
		},
	}
}

// teoL4ProxyRulesRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func teoL4ProxyRulesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":             tftypes.String,
			"zone_id":        tftypes.String,
			"proxy_id":       tftypes.String,
			"filters":        tftypes.List{ElementType: teoL4ProxyRulesFilterType()},
			"l4_proxy_rules": tftypes.List{ElementType: teoL4ProxyRulesRuleType()},
		},
	}
}

// buildTeoL4ProxyRulesRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildTeoL4ProxyRulesRawValue(zoneId, proxyId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, nil),
		"zone_id":        tftypes.NewValue(tftypes.String, zoneId),
		"proxy_id":       tftypes.NewValue(tftypes.String, proxyId),
		"filters":        tftypes.NewValue(tftypes.List{ElementType: teoL4ProxyRulesFilterType()}, nil),
		"l4_proxy_rules": tftypes.NewValue(tftypes.List{ElementType: teoL4ProxyRulesRuleType()}, nil),
	}

	return tftypes.NewValue(teoL4ProxyRulesRootType(), attrs)
}

// setTeoL4ProxyRulesClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setTeoL4ProxyRulesClient(d *svteo.TeoL4ProxyRulesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoL4ProxyRulesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoL4ProxyRulesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTeoL4ProxyRules_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoL4ProxyRules_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoL4ProxyRulesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_l4_proxy_rules", metaResp.TypeName)

	sch := teoL4ProxyRulesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["proxy_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["l4_proxy_rules"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	filterAttrs := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterAttrs["name"].(schema.StringAttribute).Required)
	assert.True(t, filterAttrs["values"].(schema.ListAttribute).Required)

	ruleAttrs := attrs["l4_proxy_rules"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, ruleAttrs["rule_id"].(schema.StringAttribute).Computed)
	assert.True(t, ruleAttrs["port_range"].(schema.ListAttribute).Computed)
	assert.True(t, ruleAttrs["origin_value"].(schema.ListAttribute).Computed)
	assert.True(t, ruleAttrs["session_persist_time"].(schema.Int64Attribute).Computed)
	assert.True(t, ruleAttrs["bu_id"].(schema.StringAttribute).Computed)
	remoteAuth := ruleAttrs["remote_auth"].(schema.SingleNestedAttribute)
	assert.True(t, remoteAuth.Computed)
	assert.True(t, remoteAuth.Attributes["switch"].(schema.StringAttribute).Computed)
	assert.True(t, remoteAuth.Attributes["address"].(schema.StringAttribute).Computed)
	assert.True(t, remoteAuth.Attributes["server_faulty_behavior"].(schema.StringAttribute).Computed)

	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoL4ProxyRules_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestTeoL4ProxyRules_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL4ProxyRules", func(request *teov20220901.DescribeL4ProxyRulesRequest) (*teov20220901.DescribeL4ProxyRulesResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if request.ProxyId == nil || *request.ProxyId != "proxy-12345" {
			t.Errorf("expected proxy id to be passed to the API request, got %v", request.ProxyId)
		}

		return &teov20220901.DescribeL4ProxyRulesResponse{Response: &teov20220901.DescribeL4ProxyRulesResponseParams{
			TotalCount: teoL4ProxyRulesUint64(1),
			L4ProxyRules: []*teov20220901.L4ProxyRule{
				{
					RuleId:                  teoL4ProxyRulesStr("rule-12345"),
					Protocol:                teoL4ProxyRulesStr("TCP"),
					PortRange:               []*string{teoL4ProxyRulesStr("80"), teoL4ProxyRulesStr("81-85")},
					OriginType:              teoL4ProxyRulesStr("IP_DOMAIN"),
					OriginValue:             []*string{teoL4ProxyRulesStr("8.8.8.8")},
					OriginPortRange:         teoL4ProxyRulesStr("90-100"),
					ClientIPPassThroughMode: teoL4ProxyRulesStr("OFF"),
					SessionPersist:          teoL4ProxyRulesStr("off"),
					SessionPersistTime:      teoL4ProxyRulesUint64(3600),
					RuleTag:                 teoL4ProxyRulesStr("tf-test"),
					Status:                  teoL4ProxyRulesStr("online"),
					BuId:                    teoL4ProxyRulesStr("bu-12345"),
					RemoteAuth: &teov20220901.L4ProxyRemoteAuth{
						Switch:               teoL4ProxyRulesStr("on"),
						Address:              teoL4ProxyRulesStr("example.auth.com:8888"),
						ServerFaultyBehavior: teoL4ProxyRulesStr("reject"),
					},
				},
			},
			RequestId: teoL4ProxyRulesStr("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoL4ProxyRulesDataSource().(*svteo.TeoL4ProxyRulesDataSource)
	setTeoL4ProxyRulesClient(ds, client)

	sch := teoL4ProxyRulesSchema(t)
	raw := buildTeoL4ProxyRulesRawValue("zone-12345", "proxy-12345")
	req := newTeoL4ProxyRulesReadRequest(sch, raw)
	resp := newTeoL4ProxyRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoL4ProxyRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.L4ProxyRules.IsNull())

	var items []svteo.TeoL4ProxyRulesRuleModel
	resp.Diagnostics.Append(result.L4ProxyRules.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "rule-12345", items[0].RuleId.ValueString())
	assert.Equal(t, "TCP", items[0].Protocol.ValueString())
	assert.Equal(t, "IP_DOMAIN", items[0].OriginType.ValueString())
	assert.Equal(t, "90-100", items[0].OriginPortRange.ValueString())
	assert.Equal(t, "OFF", items[0].ClientIPPassThroughMode.ValueString())
	assert.Equal(t, "off", items[0].SessionPersist.ValueString())
	assert.Equal(t, int64(3600), items[0].SessionPersistTime.ValueInt64())
	assert.Equal(t, "tf-test", items[0].RuleTag.ValueString())
	assert.Equal(t, "online", items[0].Status.ValueString())
	assert.Equal(t, "bu-12345", items[0].BuId.ValueString())

	var portRange []string
	resp.Diagnostics.Append(items[0].PortRange.ElementsAs(context.Background(), &portRange, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"80", "81-85"}, portRange)

	var originValue []string
	resp.Diagnostics.Append(items[0].OriginValue.ElementsAs(context.Background(), &originValue, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"8.8.8.8"}, originValue)

	assert.False(t, items[0].RemoteAuth.IsNull())
	var remoteAuth svteo.TeoL4ProxyRulesRemoteAuthModel
	resp.Diagnostics.Append(items[0].RemoteAuth.As(context.Background(), &remoteAuth, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "on", remoteAuth.Switch.ValueString())
	assert.Equal(t, "example.auth.com:8888", remoteAuth.Address.ValueString())
	assert.Equal(t, "reject", remoteAuth.ServerFaultyBehavior.ValueString())
}

// TestTeoL4ProxyRules_ReadWithFilters covers the optional filters input: every
// filter field must be passed through to the API request.
func TestTeoL4ProxyRules_ReadWithFilters(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL4ProxyRules", func(request *teov20220901.DescribeL4ProxyRulesRequest) (*teov20220901.DescribeL4ProxyRulesResponse, error) {
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter to be passed to the API request, got %d", len(request.Filters))
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "rule-id" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "rule-12345" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		return &teov20220901.DescribeL4ProxyRulesResponse{Response: &teov20220901.DescribeL4ProxyRulesResponseParams{
			L4ProxyRules: []*teov20220901.L4ProxyRule{},
			RequestId:    teoL4ProxyRulesStr("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoL4ProxyRulesDataSource().(*svteo.TeoL4ProxyRulesDataSource)
	setTeoL4ProxyRulesClient(ds, client)

	sch := teoL4ProxyRulesSchema(t)
	attrs := map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, nil),
		"zone_id":  tftypes.NewValue(tftypes.String, "zone-12345"),
		"proxy_id": tftypes.NewValue(tftypes.String, "proxy-12345"),
		"filters": tftypes.NewValue(tftypes.List{ElementType: teoL4ProxyRulesFilterType()}, []tftypes.Value{
			tftypes.NewValue(teoL4ProxyRulesFilterType(), map[string]tftypes.Value{
				"name": tftypes.NewValue(tftypes.String, "rule-id"),
				"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "rule-12345"),
				}),
			}),
		}),
		"l4_proxy_rules": tftypes.NewValue(tftypes.List{ElementType: teoL4ProxyRulesRuleType()}, nil),
	}
	raw := tftypes.NewValue(teoL4ProxyRulesRootType(), attrs)
	req := newTeoL4ProxyRulesReadRequest(sch, raw)
	resp := newTeoL4ProxyRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoL4ProxyRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Id.IsNull())
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestTeoL4ProxyRules_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list. It also
// covers a rule whose remote_auth is absent (null object).
func TestTeoL4ProxyRules_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL4ProxyRules", func(request *teov20220901.DescribeL4ProxyRulesRequest) (*teov20220901.DescribeL4ProxyRulesResponse, error) {
		return &teov20220901.DescribeL4ProxyRulesResponse{Response: &teov20220901.DescribeL4ProxyRulesResponseParams{}}, nil
	})

	ds := svteo.NewTeoL4ProxyRulesDataSource().(*svteo.TeoL4ProxyRulesDataSource)
	setTeoL4ProxyRulesClient(ds, client)

	sch := teoL4ProxyRulesSchema(t)
	raw := buildTeoL4ProxyRulesRawValue("zone-12345", "proxy-12345")
	req := newTeoL4ProxyRulesReadRequest(sch, raw)
	resp := newTeoL4ProxyRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoL4ProxyRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.L4ProxyRules.IsNull())

	var items []svteo.TeoL4ProxyRulesRuleModel
	resp.Diagnostics.Append(result.L4ProxyRules.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoL4ProxyRules_ReadRuleWithoutRemoteAuth covers a rule returned with a
// nil remote_auth object and absent list fields.
func TestTeoL4ProxyRules_ReadRuleWithoutRemoteAuth(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL4ProxyRules", func(request *teov20220901.DescribeL4ProxyRulesRequest) (*teov20220901.DescribeL4ProxyRulesResponse, error) {
		return &teov20220901.DescribeL4ProxyRulesResponse{Response: &teov20220901.DescribeL4ProxyRulesResponseParams{
			L4ProxyRules: []*teov20220901.L4ProxyRule{
				{
					RuleId:     teoL4ProxyRulesStr("rule-12345"),
					RemoteAuth: nil,
				},
			},
			RequestId: teoL4ProxyRulesStr("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoL4ProxyRulesDataSource().(*svteo.TeoL4ProxyRulesDataSource)
	setTeoL4ProxyRulesClient(ds, client)

	sch := teoL4ProxyRulesSchema(t)
	raw := buildTeoL4ProxyRulesRawValue("zone-12345", "proxy-12345")
	req := newTeoL4ProxyRulesReadRequest(sch, raw)
	resp := newTeoL4ProxyRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoL4ProxyRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svteo.TeoL4ProxyRulesRuleModel
	resp.Diagnostics.Append(result.L4ProxyRules.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "rule-12345", items[0].RuleId.ValueString())
	assert.True(t, items[0].RemoteAuth.IsNull())
	assert.True(t, items[0].PortRange.IsNull())
	assert.True(t, items[0].OriginValue.IsNull())
	assert.True(t, items[0].SessionPersistTime.IsNull())
}

// TestTeoL4ProxyRules_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTeoL4ProxyRules_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL4ProxyRules", func(request *teov20220901.DescribeL4ProxyRulesRequest) (*teov20220901.DescribeL4ProxyRulesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoL4ProxyRulesDataSource().(*svteo.TeoL4ProxyRulesDataSource)
	setTeoL4ProxyRulesClient(ds, client)

	sch := teoL4ProxyRulesSchema(t)
	raw := buildTeoL4ProxyRulesRawValue("zone-12345", "proxy-12345")
	req := newTeoL4ProxyRulesReadRequest(sch, raw)
	resp := newTeoL4ProxyRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoL4ProxyRulesService_ReadAllPages verifies that the service layer loops
// through every page with the fixed page size and returns the complete set
// (the total count stays internal).
func TestTeoL4ProxyRulesService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeL4ProxyRules", func(request *teov20220901.DescribeL4ProxyRulesRequest) (*teov20220901.DescribeL4ProxyRulesResponse, error) {
		callCount++

		if request.Limit == nil || *request.Limit != 1000 {
			t.Errorf("expected Limit 1000 on call %d, got %v", callCount, request.Limit)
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

			rules := make([]*teov20220901.L4ProxyRule, 0, 1000)
			for i := 0; i < 1000; i++ {
				rules = append(rules, &teov20220901.L4ProxyRule{
					RuleId: teoL4ProxyRulesStr(fmt.Sprintf("rule-page1-%d", i)),
					Status: teoL4ProxyRulesStr("online"),
				})
			}

			return &teov20220901.DescribeL4ProxyRulesResponse{Response: &teov20220901.DescribeL4ProxyRulesResponseParams{
				TotalCount:   teoL4ProxyRulesUint64(1001),
				L4ProxyRules: rules,
				RequestId:    teoL4ProxyRulesStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 1000 {
				t.Errorf("expected offset 1000 on second call, got %d", offset)
			}

			return &teov20220901.DescribeL4ProxyRulesResponse{Response: &teov20220901.DescribeL4ProxyRulesResponseParams{
				TotalCount: teoL4ProxyRulesUint64(1001),
				L4ProxyRules: []*teov20220901.L4ProxyRule{
					{RuleId: teoL4ProxyRulesStr("rule-page2-0"), Status: teoL4ProxyRulesStr("offline")},
				},
				RequestId: teoL4ProxyRulesStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeL4ProxyRulesResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeL4ProxyRulesRequest := teov20220901.NewDescribeL4ProxyRulesRequest()
	describeL4ProxyRulesRequest.ZoneId = teoL4ProxyRulesStr("zone-12345")
	describeL4ProxyRulesRequest.ProxyId = teoL4ProxyRulesStr("proxy-12345")

	rules, err := service.DescribeTeoL4ProxyRules(context.Background(), describeL4ProxyRulesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(rules) != 1001 {
		t.Fatalf("expected 1001 rules across pages, got %d", len(rules))
	}

	if rules[0].RuleId == nil || *rules[0].RuleId != "rule-page1-0" {
		t.Errorf("unexpected first rule id: %v", rules[0].RuleId)
	}

	if rules[1000].RuleId == nil || *rules[1000].RuleId != "rule-page2-0" {
		t.Errorf("unexpected last rule id: %v", rules[1000].RuleId)
	}
}
