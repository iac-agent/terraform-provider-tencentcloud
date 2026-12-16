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

// teoAccelerationDomains121603DnsVerificationType builds the tftypes.Object
// type for ownership_verification.dns_verification.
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
// type for ownership_verification.file_verification.
func teoAccelerationDomains121603FileVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"path":    tftypes.String,
			"content": tftypes.String,
		},
	}
}

// teoAccelerationDomains121603NsVerificationType builds the tftypes.Object type
// for ownership_verification.ns_verification.
func teoAccelerationDomains121603NsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name_servers": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoAccelerationDomains121603OwnershipVerificationType builds the tftypes
// object type for ownership_verification.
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
// type for a private_parameters element.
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

// teoAccelerationDomains121603CertificateInfoType builds the tftypes.Object
// type for a certificate info element.
func teoAccelerationDomains121603CertificateInfoType() tftypes.Object {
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
// the mutual TLS blocks.
func teoAccelerationDomains121603MutualTLSType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"switch":     tftypes.String,
			"cert_infos": tftypes.List{ElementType: teoAccelerationDomains121603CertificateInfoType()},
		},
	}
}

// teoAccelerationDomains121603OriginCertificateVerifyType builds the
// tftypes.Object type for upstream_certificate_verify.
func teoAccelerationDomains121603OriginCertificateVerifyType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"verification_mode": tftypes.String,
			"custom_ca_certs":   tftypes.List{ElementType: teoAccelerationDomains121603CertificateInfoType()},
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

// teoAccelerationDomains121603CertificateType builds the tftypes.Object type
// for certificate.
func teoAccelerationDomains121603CertificateType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"mode":               tftypes.String,
			"list":               tftypes.List{ElementType: teoAccelerationDomains121603CertificateInfoType()},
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

// teoAccelerationDomains121603DomainType builds the tftypes.Object type for an
// acceleration_domains element.
func teoAccelerationDomains121603DomainType() tftypes.Object {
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
			"acceleration_domains": tftypes.List{ElementType: teoAccelerationDomains121603DomainType()},
		},
	}
}

// buildTeoAccelerationDomains121603RawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildTeoAccelerationDomains121603RawValue(zoneId string, filters []tftypes.Value, order, direction, match *string) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, filters)
	}

	orderValue := tftypes.NewValue(tftypes.String, nil)
	if order != nil {
		orderValue = tftypes.NewValue(tftypes.String, *order)
	}

	directionValue := tftypes.NewValue(tftypes.String, nil)
	if direction != nil {
		directionValue = tftypes.NewValue(tftypes.String, *direction)
	}

	matchValue := tftypes.NewValue(tftypes.String, nil)
	if match != nil {
		matchValue = tftypes.NewValue(tftypes.String, *match)
	}

	attrs := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, nil),
		"zone_id":              tftypes.NewValue(tftypes.String, zoneId),
		"filters":              filtersValue,
		"order":                orderValue,
		"direction":            directionValue,
		"match":                matchValue,
		"acceleration_domains": tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603DomainType()}, nil),
	}

	return tftypes.NewValue(teoAccelerationDomains121603RootType(), attrs)
}

// teoAccelerationDomains121603FilterValue builds one filters element with the
// given name, values and fuzzy flag.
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

// setTeoAccelerationDomains121603Client injects a mock connectivity client
// into the data source instance via the Configure method.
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

// go test ./tencentcloud/services/teo/ -run "TestTeoAccelerationDomains121603" -v -count=1 -gcflags="all=-l"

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

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["direction"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["match"].(schema.StringAttribute).Optional)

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

	ownershipVerification := domainAttrs["ownership_verification"].(schema.SingleNestedAttribute)
	assert.True(t, ownershipVerification.Computed)
	ownershipAttrs := ownershipVerification.Attributes
	assert.True(t, ownershipAttrs["dns_verification"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, ownershipAttrs["file_verification"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, ownershipAttrs["ns_verification"].(schema.SingleNestedAttribute).Computed)

	originDetail := domainAttrs["origin_detail"].(schema.SingleNestedAttribute)
	assert.True(t, originDetail.Computed)
	originDetailAttrs := originDetail.Attributes
	assert.True(t, originDetailAttrs["origin_type"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["origin"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["backup_origin"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["origin_group_name"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["back_origin_group_name"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["private_access"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["private_parameters"].(schema.ListNestedAttribute).Computed)
	assert.True(t, originDetailAttrs["host_header"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["vodeo_sub_app_id"].(schema.Int64Attribute).Computed)
	assert.True(t, originDetailAttrs["vodeo_distribution_range"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["vodeo_bucket_id"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["vod_origin_scope"].(schema.StringAttribute).Computed)
	assert.True(t, originDetailAttrs["vod_bucket_id"].(schema.StringAttribute).Computed)

	certificate := domainAttrs["certificate"].(schema.SingleNestedAttribute)
	assert.True(t, certificate.Computed)
	certificateAttrs := certificate.Attributes
	assert.True(t, certificateAttrs["mode"].(schema.StringAttribute).Computed)
	assert.True(t, certificateAttrs["list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, certificateAttrs["client_cert_info"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, certificateAttrs["upstream_cert_info"].(schema.SingleNestedAttribute).Computed)

	complianceRestrictions := domainAttrs["compliance_restrictions"].(schema.ListNestedAttribute)
	assert.True(t, complianceRestrictions.Computed)
	assert.True(t, complianceRestrictions.NestedObject.Attributes["reason"].(schema.StringAttribute).Computed)
	assert.True(t, complianceRestrictions.NestedObject.Attributes["region"].(schema.StringAttribute).Computed)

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

		if request.Order == nil || *request.Order != "domain-name" {
			t.Errorf("expected order to be passed to the API request, got %v", request.Order)
		}

		if request.Direction == nil || *request.Direction != "asc" {
			t.Errorf("expected direction to be passed to the API request, got %v", request.Direction)
		}

		if request.Match == nil || *request.Match != "all" {
			t.Errorf("expected match to be passed to the API request, got %v", request.Match)
		}

		if len(request.Filters) != 1 || request.Filters[0].Name == nil || *request.Filters[0].Name != "domain-name" {
			t.Errorf("expected filters to be passed to the API request, got %v", request.Filters)
		}

		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			TotalCount: teoAccelerationDomains121603Int64(1),
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					ZoneId:               teoAccelerationDomains121603Str("zone-12345678"),
					DomainName:           teoAccelerationDomains121603Str("tf-example.example.com"),
					DomainStatus:         teoAccelerationDomains121603Str("online"),
					Cname:                teoAccelerationDomains121603Str("tf-example.example.com.eo.dnse0.com"),
					IPv6Status:           teoAccelerationDomains121603Str("follow"),
					IdentificationStatus: teoAccelerationDomains121603Str("finished"),
					OwnershipVerification: &teov20220901.OwnershipVerification{
						DnsVerification: &teov20220901.DnsVerification{
							Subdomain:   teoAccelerationDomains121603Str("_verify.tf-example.example.com"),
							RecordType:  teoAccelerationDomains121603Str("TXT"),
							RecordValue: teoAccelerationDomains121603Str("verify-value"),
						},
						FileVerification: &teov20220901.FileVerification{
							Path:    teoAccelerationDomains121603Str("/.well-known/teo-verification/verify.txt"),
							Content: teoAccelerationDomains121603Str("verify-content"),
						},
						NsVerification: &teov20220901.NsVerification{
							NameServers: []*string{teoAccelerationDomains121603Str("ns1.example.com")},
						},
					},
					OriginDetail: &teov20220901.OriginDetail{
						OriginType:             teoAccelerationDomains121603Str("IP_DOMAIN"),
						Origin:                 teoAccelerationDomains121603Str("1.2.3.4"),
						BackupOrigin:           teoAccelerationDomains121603Str("og-backup"),
						OriginGroupName:        teoAccelerationDomains121603Str("og-primary"),
						BackOriginGroupName:    teoAccelerationDomains121603Str("og-backup"),
						PrivateAccess:          teoAccelerationDomains121603Str("off"),
						PrivateParameters:      []*teov20220901.PrivateParameter{{Name: teoAccelerationDomains121603Str("AccessKeyId"), Value: teoAccelerationDomains121603Str("fake-access-id")}},
						HostHeader:             teoAccelerationDomains121603Str("origin.example.com"),
						VodeoSubAppId:          teoAccelerationDomains121603Int64(1001),
						VodeoDistributionRange: teoAccelerationDomains121603Str("All"),
						VodeoBucketId:          teoAccelerationDomains121603Str("bucket-12345"),
						VodOriginScope:         teoAccelerationDomains121603Str("all"),
						VodBucketId:            teoAccelerationDomains121603Str("vod-bucket-12345"),
					},
					OriginProtocol:  teoAccelerationDomains121603Str("FOLLOW"),
					HttpOriginPort:  teoAccelerationDomains121603Uint64(80),
					HttpsOriginPort: teoAccelerationDomains121603Uint64(443),
					Certificate: &teov20220901.AccelerationDomainCertificate{
						Mode: teoAccelerationDomains121603Str("sslcert"),
						List: []*teov20220901.CertificateInfo{
							{
								CertId:     teoAccelerationDomains121603Str("cert-12345"),
								Alias:      teoAccelerationDomains121603Str("tf-example-cert"),
								Type:       teoAccelerationDomains121603Str("upload"),
								ExpireTime: teoAccelerationDomains121603Str("2027-01-01T00:00:00+08:00"),
								DeployTime: teoAccelerationDomains121603Str("2026-01-01T00:00:00+08:00"),
								SignAlgo:   teoAccelerationDomains121603Str("RSA"),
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
								Switch: teoAccelerationDomains121603Str("on"),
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
					CreatedOn:  teoAccelerationDomains121603Str("2026-01-01T00:00:00+08:00"),
					ModifiedOn: teoAccelerationDomains121603Str("2026-01-02T00:00:00+08:00"),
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
	raw := buildTeoAccelerationDomains121603RawValue(
		"zone-12345678",
		[]tftypes.Value{teoAccelerationDomains121603FilterValue("domain-name", []string{"tf-example.example.com"}, false)},
		teoAccelerationDomains121603Str("domain-name"),
		teoAccelerationDomains121603Str("asc"),
		teoAccelerationDomains121603Str("all"),
	)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())
	assert.Equal(t, "domain-name", result.Order.ValueString())
	assert.Equal(t, "asc", result.Direction.ValueString())
	assert.Equal(t, "all", result.Match.ValueString())

	assert.False(t, result.AccelerationDomains.IsNull())

	var domains []svteo.TeoAccelerationDomains121603DomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &domains, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, domains, 1)

	domain := domains[0]
	assert.Equal(t, "zone-12345678", domain.ZoneId.ValueString())
	assert.Equal(t, "tf-example.example.com", domain.DomainName.ValueString())
	assert.Equal(t, "online", domain.DomainStatus.ValueString())
	assert.Equal(t, "tf-example.example.com.eo.dnse0.com", domain.Cname.ValueString())
	assert.Equal(t, "follow", domain.IPv6Status.ValueString())
	assert.Equal(t, "finished", domain.IdentificationStatus.ValueString())
	assert.Equal(t, "FOLLOW", domain.OriginProtocol.ValueString())
	assert.Equal(t, int64(80), domain.HttpOriginPort.ValueInt64())
	assert.Equal(t, int64(443), domain.HttpsOriginPort.ValueInt64())
	assert.Equal(t, "2026-01-01T00:00:00+08:00", domain.CreatedOn.ValueString())
	assert.Equal(t, "2026-01-02T00:00:00+08:00", domain.ModifiedOn.ValueString())

	var ownershipVerification svteo.TeoAccelerationDomains121603OwnershipVerificationModel
	resp.Diagnostics.Append(domain.OwnershipVerification.As(context.Background(), &ownershipVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var dnsVerification svteo.TeoAccelerationDomains121603DnsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.DnsVerification.As(context.Background(), &dnsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "_verify.tf-example.example.com", dnsVerification.Subdomain.ValueString())
	assert.Equal(t, "TXT", dnsVerification.RecordType.ValueString())
	assert.Equal(t, "verify-value", dnsVerification.RecordValue.ValueString())

	var fileVerification svteo.TeoAccelerationDomains121603FileVerificationModel
	resp.Diagnostics.Append(ownershipVerification.FileVerification.As(context.Background(), &fileVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "/.well-known/teo-verification/verify.txt", fileVerification.Path.ValueString())
	assert.Equal(t, "verify-content", fileVerification.Content.ValueString())

	var nsVerification svteo.TeoAccelerationDomains121603NsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.NsVerification.As(context.Background(), &nsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var nameServers []string
	resp.Diagnostics.Append(nsVerification.NameServers.ElementsAs(context.Background(), &nameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.example.com"}, nameServers)

	var originDetail svteo.TeoAccelerationDomains121603OriginDetailModel
	resp.Diagnostics.Append(domain.OriginDetail.As(context.Background(), &originDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "IP_DOMAIN", originDetail.OriginType.ValueString())
	assert.Equal(t, "1.2.3.4", originDetail.Origin.ValueString())
	assert.Equal(t, "og-backup", originDetail.BackupOrigin.ValueString())
	assert.Equal(t, "og-primary", originDetail.OriginGroupName.ValueString())
	assert.Equal(t, "og-backup", originDetail.BackOriginGroupName.ValueString())
	assert.Equal(t, "off", originDetail.PrivateAccess.ValueString())
	assert.Equal(t, "origin.example.com", originDetail.HostHeader.ValueString())
	assert.Equal(t, int64(1001), originDetail.VodeoSubAppId.ValueInt64())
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
	resp.Diagnostics.Append(domain.Certificate.As(context.Background(), &certificate, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "sslcert", certificate.Mode.ValueString())

	var certificateInfos []svteo.TeoAccelerationDomains121603CertificateInfoModel
	resp.Diagnostics.Append(certificate.List.ElementsAs(context.Background(), &certificateInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, certificateInfos, 1)
	assert.Equal(t, "cert-12345", certificateInfos[0].CertId.ValueString())
	assert.Equal(t, "tf-example-cert", certificateInfos[0].Alias.ValueString())
	assert.Equal(t, "upload", certificateInfos[0].Type.ValueString())
	assert.Equal(t, "2027-01-01T00:00:00+08:00", certificateInfos[0].ExpireTime.ValueString())
	assert.Equal(t, "2026-01-01T00:00:00+08:00", certificateInfos[0].DeployTime.ValueString())
	assert.Equal(t, "RSA", certificateInfos[0].SignAlgo.ValueString())
	assert.Equal(t, "deployed", certificateInfos[0].Status.ValueString())

	var clientCertInfo svteo.TeoAccelerationDomains121603MutualTLSModel
	resp.Diagnostics.Append(certificate.ClientCertInfo.As(context.Background(), &clientCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "on", clientCertInfo.Switch.ValueString())

	var clientCertInfos []svteo.TeoAccelerationDomains121603CertificateInfoModel
	resp.Diagnostics.Append(clientCertInfo.CertInfos.ElementsAs(context.Background(), &clientCertInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, clientCertInfos, 1)
	assert.Equal(t, "cert-client-12345", clientCertInfos[0].CertId.ValueString())

	var upstreamCertInfo svteo.TeoAccelerationDomains121603UpstreamCertInfoModel
	resp.Diagnostics.Append(certificate.UpstreamCertInfo.As(context.Background(), &upstreamCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var upstreamMutualTLS svteo.TeoAccelerationDomains121603MutualTLSModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamMutualTLS.As(context.Background(), &upstreamMutualTLS, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "on", upstreamMutualTLS.Switch.ValueString())

	var upstreamCertificateVerify svteo.TeoAccelerationDomains121603OriginCertificateVerifyModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamCertificateVerify.As(context.Background(), &upstreamCertificateVerify, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "custom_ca", upstreamCertificateVerify.VerificationMode.ValueString())

	var customCACerts []svteo.TeoAccelerationDomains121603CertificateInfoModel
	resp.Diagnostics.Append(upstreamCertificateVerify.CustomCACerts.ElementsAs(context.Background(), &customCACerts, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, customCACerts, 1)
	assert.Equal(t, "cert-ca-12345", customCACerts[0].CertId.ValueString())

	var complianceRestrictions []svteo.TeoAccelerationDomains121603ComplianceRestrictionModel
	resp.Diagnostics.Append(domain.ComplianceRestrictions.ElementsAs(context.Background(), &complianceRestrictions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, complianceRestrictions, 1)
	assert.Equal(t, "ICP_RECORD_REQUIRED", complianceRestrictions[0].Reason.ValueString())
	assert.Equal(t, "CN", complianceRestrictions[0].Region.ValueString())
}

// TestTeoAccelerationDomains121603_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestTeoAccelerationDomains121603_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		if request.Filters != nil {
			t.Errorf("expected no filter to be sent, got %v", request.Filters)
		}

		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", nil, nil, nil, nil)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AccelerationDomains.IsNull())

	var domains []svteo.TeoAccelerationDomains121603DomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &domains, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, domains, 0)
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
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", nil, nil, nil, nil)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoAccelerationDomains121603_ReadNilOptionalBlocks covers a domain whose
// optional nested blocks are all null: they must map to null objects instead of
// failing or panicking.
func TestTeoAccelerationDomains121603_ReadNilOptionalBlocks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			TotalCount: teoAccelerationDomains121603Int64(1),
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					ZoneId:       teoAccelerationDomains121603Str("zone-12345678"),
					DomainName:   teoAccelerationDomains121603Str("tf-example.example.com"),
					DomainStatus: teoAccelerationDomains121603Str("process"),
					Cname:        teoAccelerationDomains121603Str("tf-example.example.com.eo.dnse0.com"),
				},
			},
			RequestId: teoAccelerationDomains121603Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", nil, nil, nil, nil)
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var domains []svteo.TeoAccelerationDomains121603DomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &domains, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, domains, 1)

	assert.True(t, domains[0].OwnershipVerification.IsNull())
	assert.True(t, domains[0].OriginDetail.IsNull())
	assert.True(t, domains[0].Certificate.IsNull())
	assert.True(t, domains[0].IPv6Status.IsNull())
	assert.True(t, domains[0].IdentificationStatus.IsNull())
	assert.True(t, domains[0].OriginProtocol.IsNull())
	assert.True(t, domains[0].HttpOriginPort.IsNull())
	assert.True(t, domains[0].HttpsOriginPort.IsNull())
	assert.False(t, domains[0].ComplianceRestrictions.IsNull())

	var complianceRestrictions []svteo.TeoAccelerationDomains121603ComplianceRestrictionModel
	resp.Diagnostics.Append(domains[0].ComplianceRestrictions.ElementsAs(context.Background(), &complianceRestrictions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, complianceRestrictions, 0)
}

// TestTeoAccelerationDomains121603Service_ReadAllPages verifies that the
// service layer loops through every page and returns the complete set (the
// total count stays internal).
func TestTeoAccelerationDomains121603Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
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
		t.Errorf("unexpected first acceleration domain: %v", domains[0].DomainName)
	}

	if domains[100].DomainName == nil || *domains[100].DomainName != "page2-0.example.com" {
		t.Errorf("unexpected last acceleration domain: %v", domains[100].DomainName)
	}
}
