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

func albSecurityPolicyCapabilitiesStr(s string) *string { return &s }

func albSecurityPolicyCapabilitiesSchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbSecurityPolicyCapabilitiesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albSecurityPolicyCapabilitiesRootType builds the tftypes.Object type for
// the data source root, mirroring every schema attribute.
func albSecurityPolicyCapabilitiesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                           tftypes.String,
			"security_policy_capabilities": tftypes.List{ElementType: albSecurityPolicyCapabilitiesItemType()},
		},
	}
}

// albSecurityPolicyCapabilitiesItemType builds the tftypes.Object type for a
// security_policy_capabilities element.
func albSecurityPolicyCapabilitiesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tls_version": tftypes.String,
			"ciphers":     tftypes.List{ElementType: tftypes.String},
		},
	}
}

// buildAlbSecurityPolicyCapabilitiesRawValue builds the raw config value;
// the API takes no query inputs, so every attribute is unset (nil).
func buildAlbSecurityPolicyCapabilitiesRawValue() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                           tftypes.NewValue(tftypes.String, nil),
		"security_policy_capabilities": tftypes.NewValue(tftypes.List{ElementType: albSecurityPolicyCapabilitiesItemType()}, nil),
	}

	return tftypes.NewValue(albSecurityPolicyCapabilitiesRootType(), attrs)
}

// setAlbSecurityPolicyCapabilitiesClient injects a mock connectivity client
// into the data source instance via the Configure method.
func setAlbSecurityPolicyCapabilitiesClient(d *svalb.AlbSecurityPolicyCapabilitiesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbSecurityPolicyCapabilitiesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbSecurityPolicyCapabilitiesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbSecurityPolicyCapabilities_MetadataAndSchema validates metadata and
// schema definition.
func TestAlbSecurityPolicyCapabilities_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbSecurityPolicyCapabilitiesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_security_policy_capabilities", metaResp.TypeName)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["security_policy_capabilities"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbSecurityPolicyCapabilities_ReadBasic tests a successful read with
// records and asserts every leaf field is read back.
func TestAlbSecurityPolicyCapabilities_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicyCapabilities", func(request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (*albv20251030.DescribeSecurityPolicyCapabilitiesResponse, error) {
		return &albv20251030.DescribeSecurityPolicyCapabilitiesResponse{Response: &albv20251030.DescribeSecurityPolicyCapabilitiesResponseParams{
			SecurityPolicyCapabilities: []*albv20251030.SecurityPolicyCapability{
				{
					TLSVersion: albSecurityPolicyCapabilitiesStr("TLSv1.2"),
					Ciphers:    []*string{albSecurityPolicyCapabilitiesStr("ECDHE-RSA-AES128-GCM-SHA256"), albSecurityPolicyCapabilitiesStr("ECDHE-RSA-AES256-GCM-SHA384")},
				},
				{
					TLSVersion: albSecurityPolicyCapabilitiesStr("TLSv1.3"),
					Ciphers:    []*string{albSecurityPolicyCapabilitiesStr("TLS_AES_128_GCM_SHA256")},
				},
			},
			RequestId: albSecurityPolicyCapabilitiesStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbSecurityPolicyCapabilitiesDataSource().(*svalb.AlbSecurityPolicyCapabilitiesDataSource)
	setAlbSecurityPolicyCapabilitiesClient(ds, client)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	raw := buildAlbSecurityPolicyCapabilitiesRawValue()
	req := newAlbSecurityPolicyCapabilitiesReadRequest(sch, raw)
	resp := newAlbSecurityPolicyCapabilitiesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbSecurityPolicyCapabilitiesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.SecurityPolicyCapabilities.IsNull())

	var items []svalb.AlbSecurityPolicyCapabilitiesItemModel
	resp.Diagnostics.Append(result.SecurityPolicyCapabilities.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 2)

	assert.Equal(t, "TLSv1.2", items[0].TLSVersion.ValueString())
	assert.False(t, items[0].Ciphers.IsNull())

	var ciphers []string
	resp.Diagnostics.Append(items[0].Ciphers.ElementsAs(context.Background(), &ciphers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ECDHE-RSA-AES128-GCM-SHA256", "ECDHE-RSA-AES256-GCM-SHA384"}, ciphers)

	assert.Equal(t, "TLSv1.3", items[1].TLSVersion.ValueString())
	assert.Equal(t, "TLS_AES_128_GCM_SHA256", func() string {
		var c []string
		resp.Diagnostics.Append(items[1].Ciphers.ElementsAs(context.Background(), &c, false)...)
		if len(c) != 1 {
			return ""
		}
		return c[0]
	}())
}

// TestAlbSecurityPolicyCapabilities_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestAlbSecurityPolicyCapabilities_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicyCapabilities", func(request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (*albv20251030.DescribeSecurityPolicyCapabilitiesResponse, error) {
		return &albv20251030.DescribeSecurityPolicyCapabilitiesResponse{Response: &albv20251030.DescribeSecurityPolicyCapabilitiesResponseParams{}}, nil
	})

	ds := svalb.NewAlbSecurityPolicyCapabilitiesDataSource().(*svalb.AlbSecurityPolicyCapabilitiesDataSource)
	setAlbSecurityPolicyCapabilitiesClient(ds, client)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	raw := buildAlbSecurityPolicyCapabilitiesRawValue()
	req := newAlbSecurityPolicyCapabilitiesReadRequest(sch, raw)
	resp := newAlbSecurityPolicyCapabilitiesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbSecurityPolicyCapabilitiesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.SecurityPolicyCapabilities.IsNull())

	var items []svalb.AlbSecurityPolicyCapabilitiesItemModel
	resp.Diagnostics.Append(result.SecurityPolicyCapabilities.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbSecurityPolicyCapabilities_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestAlbSecurityPolicyCapabilities_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicyCapabilities", func(request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (*albv20251030.DescribeSecurityPolicyCapabilitiesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbSecurityPolicyCapabilitiesDataSource().(*svalb.AlbSecurityPolicyCapabilitiesDataSource)
	setAlbSecurityPolicyCapabilitiesClient(ds, client)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	raw := buildAlbSecurityPolicyCapabilitiesRawValue()
	req := newAlbSecurityPolicyCapabilitiesReadRequest(sch, raw)
	resp := newAlbSecurityPolicyCapabilitiesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
