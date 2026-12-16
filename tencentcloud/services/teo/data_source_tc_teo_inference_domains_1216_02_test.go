package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func teoInferenceDomains121602Str(s string) *string { return &s }

func teoInferenceDomains121602Int64(v int64) *int64 { return &v }

// teoInferenceDomains121602Schema returns the framework data source schema used
// to build the raw config/state value.
func teoInferenceDomains121602Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoInferenceDomains121602DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoInferenceDomains121602DnsVerificationType builds the tftypes.Object type
// for a dns_verification element.
func teoInferenceDomains121602DnsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"subdomain":    tftypes.String,
			"record_type":  tftypes.String,
			"record_value": tftypes.String,
		},
	}
}

// teoInferenceDomains121602FileVerificationType builds the tftypes.Object type
// for a file_verification element.
func teoInferenceDomains121602FileVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"path":    tftypes.String,
			"content": tftypes.String,
		},
	}
}

// teoInferenceDomains121602NsVerificationType builds the tftypes.Object type
// for a ns_verification element.
func teoInferenceDomains121602NsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name_servers": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoInferenceDomains121602OwnershipVerificationType builds the tftypes.Object
// type for an ownership_verification element.
func teoInferenceDomains121602OwnershipVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"dns_verification":  teoInferenceDomains121602DnsVerificationType(),
			"file_verification": teoInferenceDomains121602FileVerificationType(),
			"ns_verification":   teoInferenceDomains121602NsVerificationType(),
		},
	}
}

// teoInferenceDomains121602HostCertInfoType builds the tftypes.Object type for
// a host_cert_info element.
func teoInferenceDomains121602HostCertInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"cert_id":     tftypes.String,
			"alias":       tftypes.String,
			"type":        tftypes.String,
			"expire_time": tftypes.String,
			"deploy_time": tftypes.String,
			"sign_algo":   tftypes.String,
			"status":      tftypes.String,
		},
	}
}

// teoInferenceDomains121602CertificateType builds the tftypes.Object type for a
// certificate element.
func teoInferenceDomains121602CertificateType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"host":           tftypes.String,
			"mode":           tftypes.String,
			"host_cert_info": tftypes.List{ElementType: teoInferenceDomains121602HostCertInfoType()},
			"apply_type":     tftypes.String,
		},
	}
}

// teoInferenceDomains121602DomainType builds the tftypes.Object type for a
// domains element.
func teoInferenceDomains121602DomainType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"domain":                 tftypes.String,
			"status":                 tftypes.String,
			"auth_switch":            tftypes.String,
			"cname":                  tftypes.String,
			"ownership_verification": teoInferenceDomains121602OwnershipVerificationType(),
			"certificate":            teoInferenceDomains121602CertificateType(),
			"create_time":            tftypes.String,
			"update_time":            tftypes.String,
		},
	}
}

// teoInferenceDomains121602RootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func teoInferenceDomains121602RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"zone_id":    tftypes.String,
			"service_id": tftypes.String,
			"sort_by":    tftypes.String,
			"sort_order": tftypes.String,
			"domains":    tftypes.List{ElementType: teoInferenceDomains121602DomainType()},
		},
	}
}

// buildTeoInferenceDomains121602RawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildTeoInferenceDomains121602RawValue(zoneId, serviceId string, sortBy, sortOrder *string) tftypes.Value {
	sortByValue := tftypes.NewValue(tftypes.String, nil)
	if sortBy != nil {
		sortByValue = tftypes.NewValue(tftypes.String, *sortBy)
	}

	sortOrderValue := tftypes.NewValue(tftypes.String, nil)
	if sortOrder != nil {
		sortOrderValue = tftypes.NewValue(tftypes.String, *sortOrder)
	}

	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"zone_id":    tftypes.NewValue(tftypes.String, zoneId),
		"service_id": tftypes.NewValue(tftypes.String, serviceId),
		"sort_by":    sortByValue,
		"sort_order": sortOrderValue,
		"domains":    tftypes.NewValue(tftypes.List{ElementType: teoInferenceDomains121602DomainType()}, nil),
	}

	return tftypes.NewValue(teoInferenceDomains121602RootType(), attrs)
}

// setTeoInferenceDomains121602Client injects a mock connectivity client into
// the data source instance via the Configure method.
func setTeoInferenceDomains121602Client(d *svteo.TeoInferenceDomains121602DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoInferenceDomains121602ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoInferenceDomains121602ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test -p 2 ./tencentcloud/services/teo/ -run "TestTeoInferenceDomains121602" -v -count=1 -gcflags="all=-l"

// TestTeoInferenceDomains121602_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoInferenceDomains121602_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoInferenceDomains121602DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_inference_domains_1216_02", metaResp.TypeName)

	sch := teoInferenceDomains121602Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["service_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["sort_by"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["sort_order"].(schema.StringAttribute).Optional)

	domains := attrs["domains"].(schema.ListNestedAttribute)
	assert.True(t, domains.Computed)

	domainAttrs := domains.NestedObject.Attributes
	for _, name := range []string{"domain", "status", "auth_switch", "cname", "create_time", "update_time"} {
		assert.True(t, domainAttrs[name].(schema.StringAttribute).Computed)
	}

	ownershipVerification := domainAttrs["ownership_verification"].(schema.SingleNestedAttribute)
	assert.True(t, ownershipVerification.Computed)

	dnsVerification := ownershipVerification.Attributes["dns_verification"].(schema.SingleNestedAttribute)
	assert.True(t, dnsVerification.Computed)
	assert.True(t, dnsVerification.Attributes["subdomain"].(schema.StringAttribute).Computed)
	assert.True(t, dnsVerification.Attributes["record_type"].(schema.StringAttribute).Computed)
	assert.True(t, dnsVerification.Attributes["record_value"].(schema.StringAttribute).Computed)

	fileVerification := ownershipVerification.Attributes["file_verification"].(schema.SingleNestedAttribute)
	assert.True(t, fileVerification.Computed)
	assert.True(t, fileVerification.Attributes["path"].(schema.StringAttribute).Computed)
	assert.True(t, fileVerification.Attributes["content"].(schema.StringAttribute).Computed)

	nsVerification := ownershipVerification.Attributes["ns_verification"].(schema.SingleNestedAttribute)
	assert.True(t, nsVerification.Computed)
	nameServers := nsVerification.Attributes["name_servers"].(schema.ListAttribute)
	assert.True(t, nameServers.Computed)
	assert.Equal(t, types.StringType, nameServers.ElementType)

	certificate := domainAttrs["certificate"].(schema.SingleNestedAttribute)
	assert.True(t, certificate.Computed)
	assert.True(t, certificate.Attributes["host"].(schema.StringAttribute).Computed)
	assert.True(t, certificate.Attributes["mode"].(schema.StringAttribute).Computed)
	assert.True(t, certificate.Attributes["apply_type"].(schema.StringAttribute).Computed)

	hostCertInfo := certificate.Attributes["host_cert_info"].(schema.ListNestedAttribute)
	assert.True(t, hostCertInfo.Computed)
	for _, name := range []string{"cert_id", "alias", "type", "expire_time", "deploy_time", "sign_algo", "status"} {
		assert.True(t, hostCertInfo.NestedObject.Attributes[name].(schema.StringAttribute).Computed)
	}

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoInferenceDomains121602_ReadBasic tests a successful read with one
// inference domain and asserts every leaf field is read back.
func TestTeoInferenceDomains121602_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceDomains", func(request *teov20220901.DescribeInferenceDomainsRequest) (*teov20220901.DescribeInferenceDomainsResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if request.ServiceId == nil || *request.ServiceId != "service-12345" {
			t.Errorf("expected service id to be passed to the API request, got %v", request.ServiceId)
		}

		if request.SortBy == nil || *request.SortBy != "CreateTime" {
			t.Errorf("expected sort by to be passed to the API request, got %v", request.SortBy)
		}

		if request.SortOrder == nil || *request.SortOrder != "Asc" {
			t.Errorf("expected sort order to be passed to the API request, got %v", request.SortOrder)
		}

		return &teov20220901.DescribeInferenceDomainsResponse{Response: &teov20220901.DescribeInferenceDomainsResponseParams{
			TotalCount: teoInferenceDomains121602Int64(1),
			Domains: []*teov20220901.InferenceDomain{
				{
					Domain:     teoInferenceDomains121602Str("inference.example.com"),
					Status:     teoInferenceDomains121602Str("Online"),
					AuthSwitch: teoInferenceDomains121602Str("On"),
					Cname:      teoInferenceDomains121602Str("inference.example.com.cdn.example.com"),
					OwnershipVerification: &teov20220901.OwnershipVerification{
						DnsVerification: &teov20220901.DnsVerification{
							Subdomain:   teoInferenceDomains121602Str("_verification"),
							RecordType:  teoInferenceDomains121602Str("TXT"),
							RecordValue: teoInferenceDomains121602Str("verification-value"),
						},
						FileVerification: &teov20220901.FileVerification{
							Path:    teoInferenceDomains121602Str("/.well-known/teo-verification/example.txt"),
							Content: teoInferenceDomains121602Str("verification-content"),
						},
						NsVerification: &teov20220901.NsVerification{
							NameServers: []*string{
								teoInferenceDomains121602Str("ns1.example.com"),
								teoInferenceDomains121602Str("ns2.example.com"),
							},
						},
					},
					Certificate: &teov20220901.HostsCertificate{
						Host: teoInferenceDomains121602Str("inference.example.com"),
						Mode: teoInferenceDomains121602Str("eofreecert"),
						HostCertInfo: []*teov20220901.HostCertInfo{
							{
								CertId:     teoInferenceDomains121602Str("cert-12345"),
								Alias:      teoInferenceDomains121602Str("tf-example-cert"),
								Type:       teoInferenceDomains121602Str("managed"),
								ExpireTime: teoInferenceDomains121602Str("2026-01-01 00:00:00"),
								DeployTime: teoInferenceDomains121602Str("2025-01-01 00:00:00"),
								SignAlgo:   teoInferenceDomains121602Str("SHA256"),
								Status:     teoInferenceDomains121602Str("deployed"),
							},
						},
						ApplyType: teoInferenceDomains121602Str("apply"),
					},
					CreateTime: teoInferenceDomains121602Str("2025-01-01 00:00:00"),
					UpdateTime: teoInferenceDomains121602Str("2025-01-02 00:00:00"),
				},
			},
			RequestId: teoInferenceDomains121602Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoInferenceDomains121602DataSource().(*svteo.TeoInferenceDomains121602DataSource)
	setTeoInferenceDomains121602Client(ds, client)

	sch := teoInferenceDomains121602Schema(t)
	raw := buildTeoInferenceDomains121602RawValue("zone-12345678", "service-12345", teoInferenceDomains121602Str("CreateTime"), teoInferenceDomains121602Str("Asc"))
	req := newTeoInferenceDomains121602ReadRequest(sch, raw)
	resp := newTeoInferenceDomains121602ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoInferenceDomains121602DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())
	assert.Equal(t, "service-12345", result.ServiceId.ValueString())

	assert.False(t, result.Domains.IsNull())

	var items []svteo.TeoInferenceDomains121602DomainModel
	resp.Diagnostics.Append(result.Domains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "inference.example.com", items[0].Domain.ValueString())
	assert.Equal(t, "Online", items[0].Status.ValueString())
	assert.Equal(t, "On", items[0].AuthSwitch.ValueString())
	assert.Equal(t, "inference.example.com.cdn.example.com", items[0].Cname.ValueString())
	assert.Equal(t, "2025-01-01 00:00:00", items[0].CreateTime.ValueString())
	assert.Equal(t, "2025-01-02 00:00:00", items[0].UpdateTime.ValueString())

	var ownershipVerification svteo.TeoInferenceDomains121602OwnershipVerificationModel
	resp.Diagnostics.Append(items[0].OwnershipVerification.As(context.Background(), &ownershipVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var dnsVerification svteo.TeoInferenceDomains121602DnsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.DnsVerification.As(context.Background(), &dnsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "_verification", dnsVerification.Subdomain.ValueString())
	assert.Equal(t, "TXT", dnsVerification.RecordType.ValueString())
	assert.Equal(t, "verification-value", dnsVerification.RecordValue.ValueString())

	var fileVerification svteo.TeoInferenceDomains121602FileVerificationModel
	resp.Diagnostics.Append(ownershipVerification.FileVerification.As(context.Background(), &fileVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "/.well-known/teo-verification/example.txt", fileVerification.Path.ValueString())
	assert.Equal(t, "verification-content", fileVerification.Content.ValueString())

	var nsVerification svteo.TeoInferenceDomains121602NsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.NsVerification.As(context.Background(), &nsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var nameServers []string
	resp.Diagnostics.Append(nsVerification.NameServers.ElementsAs(context.Background(), &nameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.example.com", "ns2.example.com"}, nameServers)

	var certificate svteo.TeoInferenceDomains121602CertificateModel
	resp.Diagnostics.Append(items[0].Certificate.As(context.Background(), &certificate, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "inference.example.com", certificate.Host.ValueString())
	assert.Equal(t, "eofreecert", certificate.Mode.ValueString())
	assert.Equal(t, "apply", certificate.ApplyType.ValueString())

	var hostCertInfos []svteo.TeoInferenceDomains121602HostCertInfoModel
	resp.Diagnostics.Append(certificate.HostCertInfo.ElementsAs(context.Background(), &hostCertInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, hostCertInfos, 1)
	assert.Equal(t, "cert-12345", hostCertInfos[0].CertId.ValueString())
	assert.Equal(t, "tf-example-cert", hostCertInfos[0].Alias.ValueString())
	assert.Equal(t, "managed", hostCertInfos[0].Type.ValueString())
	assert.Equal(t, "2026-01-01 00:00:00", hostCertInfos[0].ExpireTime.ValueString())
	assert.Equal(t, "2025-01-01 00:00:00", hostCertInfos[0].DeployTime.ValueString())
	assert.Equal(t, "SHA256", hostCertInfos[0].SignAlgo.ValueString())
	assert.Equal(t, "deployed", hostCertInfos[0].Status.ValueString())
}

// TestTeoInferenceDomains121602_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestTeoInferenceDomains121602_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceDomains", func(request *teov20220901.DescribeInferenceDomainsRequest) (*teov20220901.DescribeInferenceDomainsResponse, error) {
		if request.SortBy != nil {
			t.Errorf("expected no sort by to be sent, got %v", request.SortBy)
		}

		if request.SortOrder != nil {
			t.Errorf("expected no sort order to be sent, got %v", request.SortOrder)
		}

		return &teov20220901.DescribeInferenceDomainsResponse{Response: &teov20220901.DescribeInferenceDomainsResponseParams{}}, nil
	})

	ds := svteo.NewTeoInferenceDomains121602DataSource().(*svteo.TeoInferenceDomains121602DataSource)
	setTeoInferenceDomains121602Client(ds, client)

	sch := teoInferenceDomains121602Schema(t)
	raw := buildTeoInferenceDomains121602RawValue("zone-12345678", "service-12345", nil, nil)
	req := newTeoInferenceDomains121602ReadRequest(sch, raw)
	resp := newTeoInferenceDomains121602ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoInferenceDomains121602DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Domains.IsNull())

	var items []svteo.TeoInferenceDomains121602DomainModel
	resp.Diagnostics.Append(result.Domains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoInferenceDomains121602_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestTeoInferenceDomains121602_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceDomains", func(request *teov20220901.DescribeInferenceDomainsRequest) (*teov20220901.DescribeInferenceDomainsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoInferenceDomains121602DataSource().(*svteo.TeoInferenceDomains121602DataSource)
	setTeoInferenceDomains121602Client(ds, client)

	sch := teoInferenceDomains121602Schema(t)
	raw := buildTeoInferenceDomains121602RawValue("zone-12345678", "service-12345", nil, nil)
	req := newTeoInferenceDomains121602ReadRequest(sch, raw)
	resp := newTeoInferenceDomains121602ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoInferenceDomains121602Service_ReadAllPages verifies that the service
// layer loops through every page and returns the complete set (the total count
// stays internal).
func TestTeoInferenceDomains121602Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceDomains", func(request *teov20220901.DescribeInferenceDomainsRequest) (*teov20220901.DescribeInferenceDomainsResponse, error) {
		callCount++

		if request.Limit == nil || *request.Limit != 200 {
			t.Errorf("expected Limit 200 on call %d, got %v", callCount, request.Limit)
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

			domains := make([]*teov20220901.InferenceDomain, 0, 200)
			for i := 0; i < 200; i++ {
				domains = append(domains, &teov20220901.InferenceDomain{
					Domain: teoInferenceDomains121602Str(fmt.Sprintf("page1-%d.example.com", i)),
					Status: teoInferenceDomains121602Str("Online"),
				})
			}

			return &teov20220901.DescribeInferenceDomainsResponse{Response: &teov20220901.DescribeInferenceDomainsResponseParams{
				TotalCount: teoInferenceDomains121602Int64(201),
				Domains:    domains,
				RequestId:  teoInferenceDomains121602Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 200 {
				t.Errorf("expected offset 200 on second call, got %d", offset)
			}

			return &teov20220901.DescribeInferenceDomainsResponse{Response: &teov20220901.DescribeInferenceDomainsResponseParams{
				TotalCount: teoInferenceDomains121602Int64(201),
				Domains: []*teov20220901.InferenceDomain{
					{Domain: teoInferenceDomains121602Str("page2-0.example.com"), Status: teoInferenceDomains121602Str("Process")},
				},
				RequestId: teoInferenceDomains121602Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeInferenceDomainsResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeInferenceDomainsRequest := teov20220901.NewDescribeInferenceDomainsRequest()
	describeInferenceDomainsRequest.ZoneId = teoInferenceDomains121602Str("zone-12345678")
	describeInferenceDomainsRequest.ServiceId = teoInferenceDomains121602Str("service-12345")

	domains, err := service.DescribeTeoInferenceDomains(context.Background(), describeInferenceDomainsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(domains) != 201 {
		t.Fatalf("expected 201 inference domains across pages, got %d", len(domains))
	}

	if domains[0].Domain == nil || *domains[0].Domain != "page1-0.example.com" {
		t.Errorf("unexpected first inference domain: %v", domains[0].Domain)
	}

	if domains[200].Domain == nil || *domains[200].Domain != "page2-0.example.com" {
		t.Errorf("unexpected last inference domain: %v", domains[200].Domain)
	}
}
