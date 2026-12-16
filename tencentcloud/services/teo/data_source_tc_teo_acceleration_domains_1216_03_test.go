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

func teoAccelerationDomains121603Str(s string) *string { return &s }

func teoAccelerationDomains121603Int64(v int64) *int64 { return &v }

func teoAccelerationDomains121603Uint64(v uint64) *uint64 { return &v }

// teoAccelerationDomains121603Schema returns the framework data source schema
// used to build the raw config/state value.
func teoAccelerationDomains121603Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoAccelerationDomains121603DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoAccelerationDomains121603FilterType builds the tftypes.Object type for a
// filters element.
func teoAccelerationDomains121603FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoAccelerationDomains121603DnsVerificationType builds the tftypes.Object type
// for dns_verification.
func teoAccelerationDomains121603DnsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"subdomain":    tftypes.String,
			"record_type":  tftypes.String,
			"record_value": tftypes.String,
		},
	}
}

// teoAccelerationDomains121603FileVerificationType builds the tftypes.Object
// type for file_verification.
func teoAccelerationDomains121603FileVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"path":    tftypes.String,
			"content": tftypes.String,
		},
	}
}

// teoAccelerationDomains121603NsVerificationType builds the tftypes.Object type
// for ns_verification.
func teoAccelerationDomains121603NsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name_servers": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoAccelerationDomains121603OwnershipVerificationType builds the
// tftypes.Object type for ownership_verification.
func teoAccelerationDomains121603OwnershipVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"dns_verification":  teoAccelerationDomains121603DnsVerificationType(),
			"file_verification": teoAccelerationDomains121603FileVerificationType(),
			"ns_verification":   teoAccelerationDomains121603NsVerificationType(),
		},
	}
}

// teoAccelerationDomains121603PrivateParameterType builds the tftypes.Object
// type for private_parameters.
func teoAccelerationDomains121603PrivateParameterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.String,
		},
	}
}

// teoAccelerationDomains121603OriginDetailType builds the tftypes.Object type
// for origin_detail.
func teoAccelerationDomains121603OriginDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"origin_type":              tftypes.String,
			"origin":                   tftypes.String,
			"backup_origin":            tftypes.String,
			"origin_group_name":        tftypes.String,
			"back_origin_group_name":   tftypes.String,
			"private_access":           tftypes.String,
			"private_parameters":       tftypes.List{ElementType: teoAccelerationDomains121603PrivateParameterType()},
			"host_header":              tftypes.String,
			"vodeo_sub_app_id":         tftypes.Number,
			"vodeo_distribution_range": tftypes.String,
			"vodeo_bucket_id":          tftypes.String,
			"vod_origin_scope":         tftypes.String,
			"vod_bucket_id":            tftypes.String,
		},
	}
}

// teoAccelerationDomains121603CertInfoType builds the tftypes.Object type for a
// certificate info element.
func teoAccelerationDomains121603CertInfoType() tftypes.Object {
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

// teoAccelerationDomains121603MutualTLSType builds the tftypes.Object type for
// client_cert_info / upstream_mutual_tls.
func teoAccelerationDomains121603MutualTLSType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"switch":     tftypes.String,
			"cert_infos": tftypes.List{ElementType: teoAccelerationDomains121603CertInfoType()},
		},
	}
}

// teoAccelerationDomains121603OriginCertificateVerifyType builds the
// tftypes.Object type for upstream_certificate_verify.
func teoAccelerationDomains121603OriginCertificateVerifyType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"verification_mode": tftypes.String,
			"custom_ca_certs":   tftypes.List{ElementType: teoAccelerationDomains121603CertInfoType()},
		},
	}
}

// teoAccelerationDomains121603UpstreamCertInfoType builds the tftypes.Object
// type for upstream_cert_info.
func teoAccelerationDomains121603UpstreamCertInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"upstream_mutual_tls":         teoAccelerationDomains121603MutualTLSType(),
			"upstream_certificate_verify": teoAccelerationDomains121603OriginCertificateVerifyType(),
		},
	}
}

// teoAccelerationDomains121603CertificateType builds the tftypes.Object type for
// certificate.
func teoAccelerationDomains121603CertificateType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"mode":               tftypes.String,
			"list":               tftypes.List{ElementType: teoAccelerationDomains121603CertInfoType()},
			"client_cert_info":   teoAccelerationDomains121603MutualTLSType(),
			"upstream_cert_info": teoAccelerationDomains121603UpstreamCertInfoType(),
		},
	}
}

// teoAccelerationDomains121603ComplianceRestrictionType builds the
// tftypes.Object type for a compliance_restrictions element.
func teoAccelerationDomains121603ComplianceRestrictionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"reason": tftypes.String,
			"region": tftypes.String,
		},
	}
}

// teoAccelerationDomains121603AccelerationDomainType builds the tftypes.Object
// type for an acceleration_domains element.
func teoAccelerationDomains121603AccelerationDomainType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":                 tftypes.String,
			"domain_name":             tftypes.String,
			"domain_status":           tftypes.String,
			"cname":                   tftypes.String,
			"ipv6_status":             tftypes.String,
			"identification_status":   tftypes.String,
			"ownership_verification":  teoAccelerationDomains121603OwnershipVerificationType(),
			"origin_detail":           teoAccelerationDomains121603OriginDetailType(),
			"origin_protocol":         tftypes.String,
			"http_origin_port":        tftypes.Number,
			"https_origin_port":       tftypes.Number,
			"certificate":             teoAccelerationDomains121603CertificateType(),
			"created_on":              tftypes.String,
			"modified_on":             tftypes.String,
			"compliance_restrictions": tftypes.List{ElementType: teoAccelerationDomains121603ComplianceRestrictionType()},
		},
	}
}

// teoAccelerationDomains121603RootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func teoAccelerationDomains121603RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                   tftypes.String,
			"zone_id":              tftypes.String,
			"filters":              tftypes.List{ElementType: teoAccelerationDomains121603FilterType()},
			"order":                tftypes.String,
			"direction":            tftypes.String,
			"match":                tftypes.String,
			"acceleration_domains": tftypes.List{ElementType: teoAccelerationDomains121603AccelerationDomainType()},
		},
	}
}

// buildTeoAccelerationDomains121603RawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildTeoAccelerationDomains121603RawValue(zoneId, order, direction, match string, filters []tftypes.Value) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, filters)
	}

	orderValue := tftypes.NewValue(tftypes.String, nil)
	if order != "" {
		orderValue = tftypes.NewValue(tftypes.String, order)
	}

	directionValue := tftypes.NewValue(tftypes.String, nil)
	if direction != "" {
		directionValue = tftypes.NewValue(tftypes.String, direction)
	}

	matchValue := tftypes.NewValue(tftypes.String, nil)
	if match != "" {
		matchValue = tftypes.NewValue(tftypes.String, match)
	}

	attrs := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, nil),
		"zone_id":              tftypes.NewValue(tftypes.String, zoneId),
		"filters":              filtersValue,
		"order":                orderValue,
		"direction":            directionValue,
		"match":                matchValue,
		"acceleration_domains": tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603AccelerationDomainType()}, nil),
	}

	return tftypes.NewValue(teoAccelerationDomains121603RootType(), attrs)
}

// teoAccelerationDomains121603FilterValue builds one filters element.
func teoAccelerationDomains121603FilterValue(name string, values []string, fuzzy bool) tftypes.Value {
	valueElements := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		valueElements = append(valueElements, tftypes.NewValue(tftypes.String, value))
	}

	return tftypes.NewValue(teoAccelerationDomains121603FilterType(), map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, name),
		"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, valueElements),
		"fuzzy":  tftypes.NewValue(tftypes.Bool, fuzzy),
	})
}

// setTeoAccelerationDomains121603Client injects a mock connectivity client into
// the data source instance via the Configure method.
func setTeoAccelerationDomains121603Client(d *svteo.TeoAccelerationDomains121603DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoAccelerationDomains121603ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoAccelerationDomains121603ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test -p 2 ./tencentcloud/services/teo/ -run "TestTeoAccelerationDomains121603" -v -count=1 -gcflags="all=-l"

// TestTeoAccelerationDomains121603_MetadataAndSchema validates metadata and
// schema definition.
func TestTeoAccelerationDomains121603_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoAccelerationDomains121603DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_acceleration_domains_1216_03", metaResp.TypeName)

	sch := teoAccelerationDomains121603Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["direction"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["match"].(schema.StringAttribute).Optional)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	domains := attrs["acceleration_domains"].(schema.ListNestedAttribute)
	assert.True(t, domains.Computed)
	domainAttrs := domains.NestedObject.Attributes
	assert.True(t, domainAttrs["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["domain_name"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["domain_status"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["cname"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["ipv6_status"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["identification_status"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["origin_protocol"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["http_origin_port"].(schema.Int64Attribute).Computed)
	assert.True(t, domainAttrs["https_origin_port"].(schema.Int64Attribute).Computed)
	assert.True(t, domainAttrs["created_on"].(schema.StringAttribute).Computed)
	assert.True(t, domainAttrs["modified_on"].(schema.StringAttribute).Computed)

	ownership := domainAttrs["ownership_verification"].(schema.SingleNestedAttribute)
	assert.True(t, ownership.Computed)
	assert.True(t, ownership.Attributes["dns_verification"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, ownership.Attributes["file_verification"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, ownership.Attributes["ns_verification"].(schema.SingleNestedAttribute).Computed)

	originDetail := domainAttrs["origin_detail"].(schema.SingleNestedAttribute)
	assert.True(t, originDetail.Computed)
	assert.True(t, originDetail.Attributes["origin_type"].(schema.StringAttribute).Computed)
	assert.True(t, originDetail.Attributes["origin"].(schema.StringAttribute).Computed)
	assert.True(t, originDetail.Attributes["private_parameters"].(schema.ListNestedAttribute).Computed)

	certificate := domainAttrs["certificate"].(schema.SingleNestedAttribute)
	assert.True(t, certificate.Computed)
	assert.True(t, certificate.Attributes["list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, certificate.Attributes["client_cert_info"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, certificate.Attributes["upstream_cert_info"].(schema.SingleNestedAttribute).Computed)

	assert.True(t, domainAttrs["compliance_restrictions"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoAccelerationDomains121603_ReadBasic tests a successful read with one
// acceleration domain and asserts every leaf field is read back.
func TestTeoAccelerationDomains121603_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			TotalCount: teoAccelerationDomains121603Int64(1),
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					ZoneId:               teoAccelerationDomains121603Str("zone-12345678"),
					DomainName:           teoAccelerationDomains121603Str("www.example.com"),
					DomainStatus:         teoAccelerationDomains121603Str("online"),
					Cname:                teoAccelerationDomains121603Str("www.example.com.cdn.dnsv1.com"),
					IPv6Status:           teoAccelerationDomains121603Str("follow"),
					IdentificationStatus: teoAccelerationDomains121603Str("finished"),
					OwnershipVerification: &teov20220901.OwnershipVerification{
						DnsVerification: &teov20220901.DnsVerification{
							Subdomain:   teoAccelerationDomains121603Str("_acme-challenge"),
							RecordType:  teoAccelerationDomains121603Str("TXT"),
							RecordValue: teoAccelerationDomains121603Str("record-value"),
						},
						FileVerification: &teov20220901.FileVerification{
							Path:    teoAccelerationDomains121603Str("/.well-known/teo-verification/abc.txt"),
							Content: teoAccelerationDomains121603Str("file-content"),
						},
						NsVerification: &teov20220901.NsVerification{
							NameServers: []*string{teoAccelerationDomains121603Str("ns1.example.com"), teoAccelerationDomains121603Str("ns2.example.com")},
						},
					},
					OriginDetail: &teov20220901.OriginDetail{
						OriginType:          teoAccelerationDomains121603Str("IP_DOMAIN"),
						Origin:              teoAccelerationDomains121603Str("1.1.1.1"),
						BackupOrigin:        teoAccelerationDomains121603Str("og-backup"),
						OriginGroupName:     teoAccelerationDomains121603Str("origin-group"),
						BackOriginGroupName: teoAccelerationDomains121603Str("back-origin-group"),
						PrivateAccess:       teoAccelerationDomains121603Str("off"),
						PrivateParameters: []*teov20220901.PrivateParameter{
							{
								Name:  teoAccelerationDomains121603Str("AccessKeyId"),
								Value: teoAccelerationDomains121603Str("fake-access-id"),
							},
						},
						HostHeader:             teoAccelerationDomains121603Str("origin.example.com"),
						VodeoSubAppId:          teoAccelerationDomains121603Int64(12345),
						VodeoDistributionRange: teoAccelerationDomains121603Str("All"),
						VodeoBucketId:          teoAccelerationDomains121603Str("bucket-12345"),
						VodOriginScope:         teoAccelerationDomains121603Str("all"),
						VodBucketId:            teoAccelerationDomains121603Str("vod-bucket-12345"),
					},
					OriginProtocol:  teoAccelerationDomains121603Str("HTTPS"),
					HttpOriginPort:  teoAccelerationDomains121603Uint64(80),
					HttpsOriginPort: teoAccelerationDomains121603Uint64(443),
					Certificate: &teov20220901.AccelerationDomainCertificate{
						Mode: teoAccelerationDomains121603Str("sslcert"),
						List: []*teov20220901.CertificateInfo{
							{
								CertId:     teoAccelerationDomains121603Str("cert-12345"),
								Alias:      teoAccelerationDomains121603Str("example-cert"),
								Type:       teoAccelerationDomains121603Str("upload"),
								ExpireTime: teoAccelerationDomains121603Str("2025-01-01 00:00:00"),
								DeployTime: teoAccelerationDomains121603Str("2024-01-01 00:00:00"),
								SignAlgo:   teoAccelerationDomains121603Str("SHA256"),
								Status:     teoAccelerationDomains121603Str("deployed"),
							},
						},
						ClientCertInfo: &teov20220901.MutualTLS{
							Switch: teoAccelerationDomains121603Str("on"),
							CertInfos: []*teov20220901.CertificateInfo{
								{
									CertId: teoAccelerationDomains121603Str("cert-client-12345"),
									Status: teoAccelerationDomains121603Str("deployed"),
								},
							},
						},
						UpstreamCertInfo: &teov20220901.UpstreamCertInfo{
							UpstreamMutualTLS: &teov20220901.MutualTLS{
								Switch: teoAccelerationDomains121603Str("off"),
								CertInfos: []*teov20220901.CertificateInfo{
									{
										CertId: teoAccelerationDomains121603Str("cert-upstream-12345"),
										Status: teoAccelerationDomains121603Str("deployed"),
									},
								},
							},
							UpstreamCertificateVerify: &teov20220901.OriginCertificateVerify{
								VerificationMode: teoAccelerationDomains121603Str("custom_ca"),
								CustomCACerts: []*teov20220901.CertificateInfo{
									{
										CertId: teoAccelerationDomains121603Str("cert-ca-12345"),
										Status: teoAccelerationDomains121603Str("deployed"),
									},
								},
							},
						},
					},
					CreatedOn:  teoAccelerationDomains121603Str("2024-01-01 00:00:00"),
					ModifiedOn: teoAccelerationDomains121603Str("2024-01-02 00:00:00"),
					ComplianceRestrictions: []*teov20220901.ComplianceRestriction{
						{
							Reason: teoAccelerationDomains121603Str("ICP_RECORD_REQUIRED"),
							Region: teoAccelerationDomains121603Str("CN"),
						},
					},
				},
			},
			RequestId: teoAccelerationDomains121603Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", "", "", "", nil)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.AccelerationDomains.IsNull())

	var items []svteo.TeoAccelerationDomains121603AccelerationDomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "zone-12345678", items[0].ZoneId.ValueString())
	assert.Equal(t, "www.example.com", items[0].DomainName.ValueString())
	assert.Equal(t, "online", items[0].DomainStatus.ValueString())
	assert.Equal(t, "www.example.com.cdn.dnsv1.com", items[0].Cname.ValueString())
	assert.Equal(t, "follow", items[0].IPv6Status.ValueString())
	assert.Equal(t, "finished", items[0].IdentificationStatus.ValueString())
	assert.Equal(t, "HTTPS", items[0].OriginProtocol.ValueString())
	assert.Equal(t, int64(80), items[0].HttpOriginPort.ValueInt64())
	assert.Equal(t, int64(443), items[0].HttpsOriginPort.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreatedOn.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].ModifiedOn.ValueString())

	var ownership svteo.TeoAccelerationDomains121603OwnershipVerificationModel
	resp.Diagnostics.Append(items[0].OwnershipVerification.As(context.Background(), &ownership, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var dns svteo.TeoAccelerationDomains121603DnsVerificationModel
	resp.Diagnostics.Append(ownership.DnsVerification.As(context.Background(), &dns, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "_acme-challenge", dns.Subdomain.ValueString())
	assert.Equal(t, "TXT", dns.RecordType.ValueString())
	assert.Equal(t, "record-value", dns.RecordValue.ValueString())

	var file svteo.TeoAccelerationDomains121603FileVerificationModel
	resp.Diagnostics.Append(ownership.FileVerification.As(context.Background(), &file, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "/.well-known/teo-verification/abc.txt", file.Path.ValueString())
	assert.Equal(t, "file-content", file.Content.ValueString())

	var ns svteo.TeoAccelerationDomains121603NsVerificationModel
	resp.Diagnostics.Append(ownership.NsVerification.As(context.Background(), &ns, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	var nameServers []string
	resp.Diagnostics.Append(ns.NameServers.ElementsAs(context.Background(), &nameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.example.com", "ns2.example.com"}, nameServers)

	var originDetail svteo.TeoAccelerationDomains121603OriginDetailModel
	resp.Diagnostics.Append(items[0].OriginDetail.As(context.Background(), &originDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "IP_DOMAIN", originDetail.OriginType.ValueString())
	assert.Equal(t, "1.1.1.1", originDetail.Origin.ValueString())
	assert.Equal(t, "og-backup", originDetail.BackupOrigin.ValueString())
	assert.Equal(t, "origin-group", originDetail.OriginGroupName.ValueString())
	assert.Equal(t, "back-origin-group", originDetail.BackOriginGroupName.ValueString())
	assert.Equal(t, "off", originDetail.PrivateAccess.ValueString())
	assert.Equal(t, "origin.example.com", originDetail.HostHeader.ValueString())
	assert.Equal(t, int64(12345), originDetail.VodeoSubAppId.ValueInt64())
	assert.Equal(t, "All", originDetail.VodeoDistributionRange.ValueString())
	assert.Equal(t, "bucket-12345", originDetail.VodeoBucketId.ValueString())
	assert.Equal(t, "all", originDetail.VodOriginScope.ValueString())
	assert.Equal(t, "vod-bucket-12345", originDetail.VodBucketId.ValueString())

	var privateParameters []svteo.TeoAccelerationDomains121603PrivateParameterModel
	resp.Diagnostics.Append(originDetail.PrivateParameters.ElementsAs(context.Background(), &privateParameters, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, privateParameters, 1)
	assert.Equal(t, "AccessKeyId", privateParameters[0].Name.ValueString())
	assert.Equal(t, "fake-access-id", privateParameters[0].Value.ValueString())

	var certificate svteo.TeoAccelerationDomains121603CertificateModel
	resp.Diagnostics.Append(items[0].Certificate.As(context.Background(), &certificate, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "sslcert", certificate.Mode.ValueString())

	var certList []svteo.TeoAccelerationDomains121603CertInfoModel
	resp.Diagnostics.Append(certificate.List.ElementsAs(context.Background(), &certList, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, certList, 1)
	assert.Equal(t, "cert-12345", certList[0].CertId.ValueString())
	assert.Equal(t, "example-cert", certList[0].Alias.ValueString())
	assert.Equal(t, "upload", certList[0].Type.ValueString())
	assert.Equal(t, "2025-01-01 00:00:00", certList[0].ExpireTime.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", certList[0].DeployTime.ValueString())
	assert.Equal(t, "SHA256", certList[0].SignAlgo.ValueString())
	assert.Equal(t, "deployed", certList[0].Status.ValueString())

	var clientCertInfo svteo.TeoAccelerationDomains121603MutualTLSModel
	resp.Diagnostics.Append(certificate.ClientCertInfo.As(context.Background(), &clientCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "on", clientCertInfo.Switch.ValueString())
	var clientCertInfos []svteo.TeoAccelerationDomains121603CertInfoModel
	resp.Diagnostics.Append(clientCertInfo.CertInfos.ElementsAs(context.Background(), &clientCertInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, clientCertInfos, 1)
	assert.Equal(t, "cert-client-12345", clientCertInfos[0].CertId.ValueString())

	var upstreamCertInfo svteo.TeoAccelerationDomains121603UpstreamCertInfoModel
	resp.Diagnostics.Append(certificate.UpstreamCertInfo.As(context.Background(), &upstreamCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var upstreamMutualTLS svteo.TeoAccelerationDomains121603MutualTLSModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamMutualTls.As(context.Background(), &upstreamMutualTLS, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "off", upstreamMutualTLS.Switch.ValueString())
	var upstreamMutualTLSCerts []svteo.TeoAccelerationDomains121603CertInfoModel
	resp.Diagnostics.Append(upstreamMutualTLS.CertInfos.ElementsAs(context.Background(), &upstreamMutualTLSCerts, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, upstreamMutualTLSCerts, 1)
	assert.Equal(t, "cert-upstream-12345", upstreamMutualTLSCerts[0].CertId.ValueString())

	var upstreamVerify svteo.TeoAccelerationDomains121603OriginCertificateVerifyModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamCertificateVerify.As(context.Background(), &upstreamVerify, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "custom_ca", upstreamVerify.VerificationMode.ValueString())
	var customCaCerts []svteo.TeoAccelerationDomains121603CertInfoModel
	resp.Diagnostics.Append(upstreamVerify.CustomCaCerts.ElementsAs(context.Background(), &customCaCerts, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, customCaCerts, 1)
	assert.Equal(t, "cert-ca-12345", customCaCerts[0].CertId.ValueString())

	var restrictions []svteo.TeoAccelerationDomains121603ComplianceRestrictionModel
	resp.Diagnostics.Append(items[0].ComplianceRestrictions.ElementsAs(context.Background(), &restrictions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, restrictions, 1)
	assert.Equal(t, "ICP_RECORD_REQUIRED", restrictions[0].Reason.ValueString())
	assert.Equal(t, "CN", restrictions[0].Region.ValueString())
}

// TestTeoAccelerationDomains121603_ReadWithFilters tests that every query input
// is expanded into the SDK request.
func TestTeoAccelerationDomains121603_ReadWithFilters(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter to be passed to the API request, got %d", len(request.Filters))
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "domain-name" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "www.example.com" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != true {
			t.Errorf("expected filter fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		if request.Order == nil || *request.Order != "created_on" {
			t.Errorf("expected order to be passed to the API request, got %v", request.Order)
		}

		if request.Direction == nil || *request.Direction != "desc" {
			t.Errorf("expected direction to be passed to the API request, got %v", request.Direction)
		}

		if request.Match == nil || *request.Match != "any" {
			t.Errorf("expected match to be passed to the API request, got %v", request.Match)
		}

		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			AccelerationDomains: []*teov20220901.AccelerationDomain{},
			RequestId:           teoAccelerationDomains121603Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", "created_on", "desc", "any", []tftypes.Value{
		teoAccelerationDomains121603FilterValue("domain-name", []string{"www.example.com"}, true),
	})
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Id.IsNull())
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestTeoAccelerationDomains121603_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an empty
// list.
func TestTeoAccelerationDomains121603_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", "", "", "", nil)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AccelerationDomains.IsNull())

	var items []svteo.TeoAccelerationDomains121603AccelerationDomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoAccelerationDomains121603_ReadNilOptionalBlocks asserts that domains
// without the optional nested blocks are read back as null objects instead of
// failing.
func TestTeoAccelerationDomains121603_ReadNilOptionalBlocks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					DomainName: teoAccelerationDomains121603Str("www.example.com"),
				},
			},
		}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", "", "", "", nil)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svteo.TeoAccelerationDomains121603AccelerationDomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.True(t, items[0].OwnershipVerification.IsNull())
	assert.True(t, items[0].OriginDetail.IsNull())
	assert.True(t, items[0].Certificate.IsNull())
	assert.True(t, items[0].IPv6Status.IsNull())
	assert.False(t, items[0].ComplianceRestrictions.IsNull())
}

// TestTeoAccelerationDomains121603_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestTeoAccelerationDomains121603_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", "", "", "", nil)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoAccelerationDomains121603Service_ReadAllPages verifies that the
// service layer loops through every page with the fixed page size and returns
// the complete set (the total count stays internal).
func TestTeoAccelerationDomains121603Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		callCount++
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}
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

			domains := make([]*teov20220901.AccelerationDomain, 0, 100)
			for i := 0; i < 100; i++ {
				domains = append(domains, &teov20220901.AccelerationDomain{
					DomainName: teoAccelerationDomains121603Str(fmt.Sprintf("page1-%d.example.com", i)),
				})
			}

			return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
				TotalCount:          teoAccelerationDomains121603Int64(101),
				AccelerationDomains: domains,
				RequestId:           teoAccelerationDomains121603Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
				TotalCount: teoAccelerationDomains121603Int64(101),
				AccelerationDomains: []*teov20220901.AccelerationDomain{
					{DomainName: teoAccelerationDomains121603Str("page2-0.example.com")},
				},
				RequestId: teoAccelerationDomains121603Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeAccelerationDomainsResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeAccelerationDomainsRequest := teov20220901.NewDescribeAccelerationDomainsRequest()
	describeAccelerationDomainsRequest.ZoneId = teoAccelerationDomains121603Str("zone-12345678")

	domains, err := service.DescribeTeoAccelerationDomains(context.Background(), describeAccelerationDomainsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(domains) != 101 {
		t.Fatalf("expected 101 acceleration domains across pages, got %d", len(domains))
	}
	if domains[0].DomainName == nil || *domains[0].DomainName != "page1-0.example.com" {
		t.Errorf("unexpected first acceleration domain name: %v", domains[0].DomainName)
	}
	if domains[100].DomainName == nil || *domains[100].DomainName != "page2-0.example.com" {
		t.Errorf("unexpected last acceleration domain name: %v", domains[100].DomainName)
	}
}
