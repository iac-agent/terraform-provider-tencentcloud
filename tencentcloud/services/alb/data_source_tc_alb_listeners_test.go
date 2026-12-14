package alb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

func albListenersStr(s string) *string { return &s }

func albListenersBool(v bool) *bool { return &v }

func albListenersUint64(v uint64) *uint64 { return &v }

// albListenersSchema returns the framework data source schema used to build
// the raw config/state value.
func albListenersSchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbListenersDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albListenersXForwardedForConfigType mirrors the x_forwarded_for_config
// single nested attribute.
func albListenersXForwardedForConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"x_forwarded_for_alb_id_enabled":          tftypes.Bool,
			"x_forwarded_for_client_src_port_enabled": tftypes.Bool,
			"x_forwarded_for_host_enabled":            tftypes.Bool,
			"x_forwarded_for_mode":                    tftypes.String,
			"x_forwarded_for_port_enabled":            tftypes.Bool,
			"x_forwarded_for_proto_enabled":           tftypes.Bool,
			"x_tencent_client_idn_enabled":            tftypes.Bool,
			"x_tencent_client_sdn_enabled":            tftypes.Bool,
			"x_tencent_client_serial_enabled":         tftypes.Bool,
			"x_tencent_client_verify_enabled":         tftypes.Bool,
		},
	}
}

// albListenersTagType mirrors a tags element.
func albListenersTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// albListenersItemType mirrors a listeners element.
func albListenersItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"ca_enable":              tftypes.Bool,
			"create_time":            tftypes.String,
			"gzip_enabled":           tftypes.Bool,
			"http2_enable":           tftypes.Bool,
			"idle_timeout":           tftypes.Number,
			"listener_id":            tftypes.String,
			"listener_name":          tftypes.String,
			"listener_port":          tftypes.Number,
			"listener_protocol":      tftypes.String,
			"listener_status":        tftypes.String,
			"modify_time":            tftypes.String,
			"request_timeout":        tftypes.Number,
			"tags":                   tftypes.Set{ElementType: albListenersTagType()},
			"tls_security_policy_id": tftypes.String,
			"x_forwarded_for_config": albListenersXForwardedForConfigType(),
		},
	}
}

// albListenersFilterType mirrors a filters element.
func albListenersFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// albListenersRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func albListenersRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":               tftypes.String,
			"load_balancer_id": tftypes.String,
			"filters":          tftypes.List{ElementType: albListenersFilterType()},
			"listener_ids":     tftypes.List{ElementType: tftypes.String},
			"listeners":        tftypes.List{ElementType: albListenersItemType()},
		},
	}
}

// buildAlbListenersFilterRawValue builds one raw filters element.
func buildAlbListenersFilterRawValue(name string, values []string) tftypes.Value {
	valueList := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		valueList = append(valueList, tftypes.NewValue(tftypes.String, value))
	}

	return tftypes.NewValue(albListenersFilterType(), map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, name),
		"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, valueList),
	})
}

// buildAlbListenersRawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildAlbListenersRawValue(loadBalancerId string, filters []tftypes.Value, listenerIds []string) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: albListenersFilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: albListenersFilterType()}, filters)
	}

	listenerIdsValue := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	if listenerIds != nil {
		ids := make([]tftypes.Value, 0, len(listenerIds))
		for _, id := range listenerIds {
			ids = append(ids, tftypes.NewValue(tftypes.String, id))
		}
		listenerIdsValue = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, ids)
	}

	attrs := map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, nil),
		"load_balancer_id": tftypes.NewValue(tftypes.String, loadBalancerId),
		"filters":          filtersValue,
		"listener_ids":     listenerIdsValue,
		"listeners":        tftypes.NewValue(tftypes.List{ElementType: albListenersItemType()}, nil),
	}

	return tftypes.NewValue(albListenersRootType(), attrs)
}

// setAlbListenersClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setAlbListenersClient(d *svalb.AlbListenersDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbListenersReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbListenersReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// albListenersFullOutput builds a complete fake listener used by the happy
// path assertions.
func albListenersFullOutput() *albv20251030.ListenerOutput {
	return &albv20251030.ListenerOutput{
		CaEnable:            albListenersBool(true),
		CreateTime:          albListenersStr("2025-01-01T08:30:00+08:00"),
		GzipEnabled:         albListenersBool(true),
		Http2Enable:         albListenersBool(false),
		IdleTimeout:         albListenersUint64(15),
		ListenerId:          albListenersStr("lst-12345678"),
		ListenerName:        albListenersStr("tf-test-listener"),
		ListenerPort:        albListenersUint64(80),
		ListenerProtocol:    albListenersStr("HTTP"),
		ListenerStatus:      albListenersStr("Active"),
		ModifyTime:          albListenersStr("2025-01-02T08:30:00+08:00"),
		RequestTimeout:      albListenersUint64(60),
		TlsSecurityPolicyId: albListenersStr("sp-12345678"),
		Tags: []*albv20251030.TagInfo{
			{TagKey: albListenersStr("env"), TagValue: albListenersStr("tf-test")},
		},
		XForwardedForConfig: &albv20251030.XForwardedForConfig{
			XForwardedForAlbIdEnabled:         albListenersBool(true),
			XForwardedForClientSrcPortEnabled: albListenersBool(false),
			XForwardedForHostEnabled:          albListenersBool(true),
			XForwardedForMode:                 albListenersStr("append"),
			XForwardedForPortEnabled:          albListenersBool(true),
			XForwardedForProtoEnabled:         albListenersBool(true),
			XTencentClientIDNEnabled:          albListenersBool(false),
			XTencentClientSDNEnabled:          albListenersBool(false),
			XTencentClientSerialEnabled:       albListenersBool(false),
			XTencentClientVerifyEnabled:       albListenersBool(false),
		},
	}
}

// TestAlbListeners_MetadataAndSchema validates metadata and schema definition.
func TestAlbListeners_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbListenersDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_listeners", metaResp.TypeName)

	sch := albListenersSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["load_balancer_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["listener_ids"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["listeners"].(schema.ListNestedAttribute).Computed)

	listeners := attrs["listeners"].(schema.ListNestedAttribute)
	nested := listeners.NestedObject.Attributes
	assert.True(t, nested["listener_id"].(schema.StringAttribute).Computed)
	assert.True(t, nested["tags"].(schema.SetNestedAttribute).Computed)
	assert.True(t, nested["x_forwarded_for_config"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "max_results")
	assert.NotContains(t, attrs, "next_token")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbListeners_ReadBasic tests a successful read with one record, asserts
// every query input is passed to the API request and every leaf field is read
// back.
func TestAlbListeners_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeListeners", func(request *albv20251030.DescribeListenersRequest) (*albv20251030.DescribeListenersResponse, error) {
		if request.LoadBalancerId == nil || *request.LoadBalancerId != "alb-12345678" {
			t.Errorf("expected load balancer id to be passed to the API request, got %v", request.LoadBalancerId)
		}

		if len(request.ListenerIds) != 1 || request.ListenerIds[0] == nil || *request.ListenerIds[0] != "lst-12345678" {
			t.Errorf("expected listener ids to be passed to the API request, got %v", request.ListenerIds)
		}

		if len(request.Filters) != 1 || request.Filters[0].Name == nil || *request.Filters[0].Name != "Protocol" {
			t.Fatalf("expected filters to be passed to the API request, got %v", request.Filters)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "HTTP" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		return &albv20251030.DescribeListenersResponse{Response: &albv20251030.DescribeListenersResponseParams{
			Listeners:      []*albv20251030.ListenerOutput{albListenersFullOutput()},
			LoadBalancerId: albListenersStr("alb-12345678"),
			TotalCount:     albListenersUint64(1),
			RequestId:      albListenersStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbListenersDataSource().(*svalb.AlbListenersDataSource)
	setAlbListenersClient(ds, client)

	sch := albListenersSchema(t)
	raw := buildAlbListenersRawValue(
		"alb-12345678",
		[]tftypes.Value{buildAlbListenersFilterRawValue("Protocol", []string{"HTTP"})},
		[]string{"lst-12345678"},
	)
	req := newAlbListenersReadRequest(sch, raw)
	resp := newAlbListenersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbListenersDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "alb-12345678", result.LoadBalancerId.ValueString())

	assert.False(t, result.Listeners.IsNull())

	var items []svalb.AlbListenersItemModel
	resp.Diagnostics.Append(result.Listeners.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "lst-12345678", item.ListenerId.ValueString())
	assert.Equal(t, "tf-test-listener", item.ListenerName.ValueString())
	assert.Equal(t, int64(80), item.ListenerPort.ValueInt64())
	assert.Equal(t, "HTTP", item.ListenerProtocol.ValueString())
	assert.Equal(t, "Active", item.ListenerStatus.ValueString())
	assert.Equal(t, int64(15), item.IdleTimeout.ValueInt64())
	assert.Equal(t, int64(60), item.RequestTimeout.ValueInt64())
	assert.True(t, item.CaEnable.ValueBool())
	assert.True(t, item.GzipEnabled.ValueBool())
	assert.False(t, item.Http2Enable.ValueBool())
	assert.Equal(t, "2025-01-01T08:30:00+08:00", item.CreateTime.ValueString())
	assert.Equal(t, "2025-01-02T08:30:00+08:00", item.ModifyTime.ValueString())
	assert.Equal(t, "sp-12345678", item.TlsSecurityPolicyId.ValueString())

	assert.False(t, item.Tags.IsNull())

	var tags []svalb.AlbListenersTagModel
	resp.Diagnostics.Append(item.Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-test", tags[0].TagValue.ValueString())

	assert.False(t, item.XForwardedForConfig.IsNull())

	xForwardedForConfig := item.XForwardedForConfig.Attributes()
	assert.Equal(t, true, xForwardedForConfig["x_forwarded_for_alb_id_enabled"].(types.Bool).ValueBool())
	assert.Equal(t, false, xForwardedForConfig["x_forwarded_for_client_src_port_enabled"].(types.Bool).ValueBool())
	assert.Equal(t, true, xForwardedForConfig["x_forwarded_for_host_enabled"].(types.Bool).ValueBool())
	assert.Equal(t, "append", xForwardedForConfig["x_forwarded_for_mode"].(types.String).ValueString())
	assert.Equal(t, true, xForwardedForConfig["x_forwarded_for_port_enabled"].(types.Bool).ValueBool())
	assert.Equal(t, true, xForwardedForConfig["x_forwarded_for_proto_enabled"].(types.Bool).ValueBool())
	assert.Equal(t, false, xForwardedForConfig["x_tencent_client_verify_enabled"].(types.Bool).ValueBool())
}

// TestAlbListeners_ReadEmpty covers an empty result: a legitimate answer, not
// a failure — the data source must succeed with an empty list.
func TestAlbListeners_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeListeners", func(request *albv20251030.DescribeListenersRequest) (*albv20251030.DescribeListenersResponse, error) {
		return &albv20251030.DescribeListenersResponse{Response: &albv20251030.DescribeListenersResponseParams{}}, nil
	})

	ds := svalb.NewAlbListenersDataSource().(*svalb.AlbListenersDataSource)
	setAlbListenersClient(ds, client)

	sch := albListenersSchema(t)
	raw := buildAlbListenersRawValue("alb-empty01", nil, nil)
	req := newAlbListenersReadRequest(sch, raw)
	resp := newAlbListenersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbListenersDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Listeners.IsNull())

	var items []svalb.AlbListenersItemModel
	resp.Diagnostics.Append(result.Listeners.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbListeners_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestAlbListeners_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeListeners", func(request *albv20251030.DescribeListenersRequest) (*albv20251030.DescribeListenersResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbListenersDataSource().(*svalb.AlbListenersDataSource)
	setAlbListenersClient(ds, client)

	sch := albListenersSchema(t)
	raw := buildAlbListenersRawValue("alb-12345678", nil, nil)
	req := newAlbListenersReadRequest(sch, raw)
	resp := newAlbListenersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAlbListenersService_ReadAllPages verifies that the service layer follows
// NextToken through every page and returns the complete set (the total count
// stays internal).
func TestAlbListenersService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	callCount := 0
	patches.ApplyMethodFunc(albClient, "DescribeListeners", func(request *albv20251030.DescribeListenersRequest) (*albv20251030.DescribeListenersResponse, error) {
		callCount++

		switch callCount {
		case 1:
			if request.NextToken != nil && *request.NextToken != "" {
				t.Errorf("expected no next token on the first call, got %v", *request.NextToken)
			}

			return &albv20251030.DescribeListenersResponse{Response: &albv20251030.DescribeListenersResponseParams{
				Listeners: []*albv20251030.ListenerOutput{
					{ListenerId: albListenersStr("lst-page1-0")},
					{ListenerId: albListenersStr("lst-page1-1")},
				},
				NextToken:  albListenersStr("next-page-token"),
				TotalCount: albListenersUint64(3),
				RequestId:  albListenersStr("fake-request-id"),
			}}, nil
		case 2:
			if request.NextToken == nil || *request.NextToken != "next-page-token" {
				t.Errorf("expected the next token from page 1 on the second call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeListenersResponse{Response: &albv20251030.DescribeListenersResponseParams{
				Listeners: []*albv20251030.ListenerOutput{
					{ListenerId: albListenersStr("lst-page2-0")},
				},
				TotalCount: albListenersUint64(3),
				RequestId:  albListenersStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &albv20251030.DescribeListenersResponse{}, nil
		}
	})

	service := svalb.NewAlbService(client)
	describeListenersRequest := albv20251030.NewDescribeListenersRequest()
	describeListenersRequest.LoadBalancerId = albListenersStr("alb-12345678")

	listeners, err := service.DescribeListeners(context.Background(), describeListenersRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(listeners) != 3 {
		t.Fatalf("expected 3 listeners across pages, got %d", len(listeners))
	}

	if listeners[0].ListenerId == nil || *listeners[0].ListenerId != "lst-page1-0" {
		t.Errorf("unexpected first listener id: %v", listeners[0].ListenerId)
	}

	if listeners[2].ListenerId == nil || *listeners[2].ListenerId != "lst-page2-0" {
		t.Errorf("unexpected last listener id: %v", listeners[2].ListenerId)
	}
}
