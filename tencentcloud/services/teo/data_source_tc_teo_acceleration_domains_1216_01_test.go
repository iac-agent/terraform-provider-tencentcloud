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

func teoAccelerationDomains121601Str(s string) *string { return &s }

func teoAccelerationDomains121601Uint64(v uint64) *uint64 { return &v }

func teoAccelerationDomains121601Int64(v int64) *int64 { return &v }

// teoAccelerationDomains121601Schema returns the framework data source schema
// used to build the raw config/state value.
func teoAccelerationDomains121601Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoAccelerationDomains121601DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoAccelerationDomains121601FilterType builds the tftypes.Object type for a
// filters element.
func teoAccelerationDomains121601FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoAccelerationDomains121601DnsVerificationType builds the tftypes.Object
// type for dns_verification.
func teoAccelerationDomains121601DnsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"subdomain":    tftypes.String,
			"record_type":  tftypes.String,
			"record_value": tftypes.String,
		},
	}
}

// teoAccelerationDomains121601FileVerificationType builds the tftypes.Object
// type for file_verification.
func teoAccelerationDomains121601FileVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"path":    tftypes.String,
			"content": tftypes.String,
		},
	}
}

// teoAccelerationDomains121601NsVerificationType builds the tftypes.Object
// type for ns_verification.
func teoAccelerationDomains121601NsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name_servers": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoAccelerationDomains121601OwnershipVerificationType builds the
// tftypes.Object type for ownership_verification.
func teoAccelerationDomains121601OwnershipVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"dns_verification":  teoAccelerationDomains121601DnsVerificationType(),
			"file_verification": teoAccelerationDomains121601FileVerificationType(),
			"ns_verification":   teoAccelerationDomains121601NsVerificationType(),
		},
	}
}

// teoAccelerationDomains121601PrivateParameterType builds the tftypes.Object
// type for a private_parameters element.
func teoAccelerationDomains121601PrivateParameterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.String,
		},
	}
}

// teoAccelerationDomains121601OriginDetailType builds the tftypes.Object type
// for origin_detail.
func teoAccelerationDomains121601OriginDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"origin_type":              tftypes.String,
			"origin":                   tftypes.String,
			"backup_origin":            tftypes.String,
			"origin_group_name":        tftypes.String,
			"back_origin_group_name":   tftypes.String,
			"private_access":           tftypes.String,
			"private_parameters":       tftypes.List{ElementType: teoAccelerationDomains121601PrivateParameterType()},
			"host_header":              tftypes.String,
			"vodeo_sub_app_id":         tftypes.Number,
			"vodeo_distribution_range": tftypes.String,
			"vodeo_bucket_id":          tftypes.String,
			"vod_origin_scope":         tftypes.String,
			"vod_bucket_id":            tftypes.String,
		},
	}
}

// teoAccelerationDomains121601CertificateInfoType builds the tftypes.Object
// type for a certificate info element.
func teoAccelerationDomains121601CertificateInfoType() tftypes.Object {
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

// teoAccelerationDomains121601MutualTLSType builds the tftypes.Object type for
// client_cert_info and upstream_mutual_tls.
func teoAccelerationDomains121601MutualTLSType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"switch":     tftypes.String,
			"cert_infos": tftypes.List{ElementType: teoAccelerationDomains121601CertificateInfoType()},
		},
	}
}

// teoAccelerationDomains121601OriginCertificateVerifyType builds the
// tftypes.Object type for upstream_certificate_verify.
func teoAccelerationDomains121601OriginCertificateVerifyType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"verification_mode": tftypes.String,
			"custom_ca_certs":   tftypes.List{ElementType: teoAccelerationDomains121601CertificateInfoType()},
		},
	}
}

// teoAccelerationDomains121601UpstreamCertInfoType builds the tftypes.Object
// type for upstream_cert_info.
func teoAccelerationDomains121601UpstreamCertInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"upstream_mutual_tls":         teoAccelerationDomains121601MutualTLSType(),
			"upstream_certificate_verify": teoAccelerationDomains121601OriginCertificateVerifyType(),
		},
	}
}

// teoAccelerationDomains121601CertificateType builds the tftypes.Object type
// for certificate.
func teoAccelerationDomains121601CertificateType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"mode":               tftypes.String,
			"list":               tftypes.List{ElementType: teoAccelerationDomains121601CertificateInfoType()},
			"client_cert_info":   teoAccelerationDomains121601MutualTLSType(),
			"upstream_cert_info": teoAccelerationDomains121601UpstreamCertInfoType(),
		},
	}
}

// teoAccelerationDomains121601ComplianceRestrictionType builds the
// tftypes.Object type for a compliance_restrictions element.
func teoAccelerationDomains121601ComplianceRestrictionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"reason": tftypes.String,
			"region": tftypes.String,
		},
	}
}

// teoAccelerationDomains121601DomainType builds the tftypes.Object type for an
// acceleration_domains element.
func teoAccelerationDomains121601DomainType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":                 tftypes.String,
			"domain_name":             tftypes.String,
			"domain_status":           tftypes.String,
			"cname":                   tftypes.String,
			"ipv6_status":             tftypes.String,
			"identification_status":   tftypes.String,
			"ownership_verification":  teoAccelerationDomains121601OwnershipVerificationType(),
			"origin_detail":           teoAccelerationDomains121601OriginDetailType(),
			"origin_protocol":         tftypes.String,
			"http_origin_port":        tftypes.Number,
			"https_origin_port":       tftypes.Number,
			"certificate":             teoAccelerationDomains121601CertificateType(),
			"created_on":              tftypes.String,
			"modified_on":             tftypes.String,
			"compliance_restrictions": tftypes.List{ElementType: teoAccelerationDomains121601ComplianceRestrictionType()},
		},
	}
}

// teoAccelerationDomains121601RootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func teoAccelerationDomains121601RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                   tftypes.String,
			"zone_id":              tftypes.String,
			"filters":              tftypes.List{ElementType: teoAccelerationDomains121601FilterType()},
			"order":                tftypes.String,
			"direction":            tftypes.String,
			"match":                tftypes.String,
			"acceleration_domains": tftypes.List{ElementType: teoAccelerationDomains121601DomainType()},
		},
	}
}

// buildTeoAccelerationDomains121601RawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildTeoAccelerationDomains121601RawValue(zoneId string, filters []tftypes.Value, order, direction, match *string) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121601FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121601FilterType()}, filters)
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
		"acceleration_domains": tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121601DomainType()}, nil),
	}

	return tftypes.NewValue(teoAccelerationDomains121601RootType(), attrs)
}

// teoAccelerationDomains121601FilterValue builds one filters element with the
// given name and values, mirroring the schema of the filter object.
func teoAccelerationDomains121601FilterValue(name string, values []string, fuzzy bool) tftypes.Value {
	valueElements := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		valueElements = append(valueElements, tftypes.NewValue(tftypes.String, value))
	}

	return tftypes.NewValue(teoAccelerationDomains121601FilterType(), map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, name),
		"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, valueElements),
		"fuzzy":  tftypes.NewValue(tftypes.Bool, fuzzy),
	})
}

// setTeoAccelerationDomains121601Client injects a mock connectivity client
// into the data source instance via the Configure method.
func setTeoAccelerationDomains121601Client(d *svteo.TeoAccelerationDomains121601DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoAccelerationDomains121601ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoAccelerationDomains121601ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTeoAccelerationDomains121601_MetadataAndSchema validates metadata and
// schema definition.
func TestTeoAccelerationDomains121601_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoAccelerationDomains121601DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_acceleration_domains_1216_01", metaResp.TypeName)

	sch := teoAccelerationDomains121601Schema(t)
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
	assert.True(t, domains.NestedObject.Attributes["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["domain_name"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["domain_status"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["cname"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["ipv6_status"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["identification_status"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["ownership_verification"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["origin_detail"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["origin_protocol"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["http_origin_port"].(schema.Int64Attribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["https_origin_port"].(schema.Int64Attribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["certificate"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["created_on"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["modified_on"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["compliance_restrictions"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoAccelerationDomains121601_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestTeoAccelerationDomains121601_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if len(request.Filters) != 1 {
			t.Fatalf("expected one filter to be passed to the API request, got %v", request.Filters)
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
			TotalCount: teoAccelerationDomains121601Int64(1),
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					ZoneId:               teoAccelerationDomains121601Str("zone-12345678"),
					DomainName:           teoAccelerationDomains121601Str("www.example.com"),
					DomainStatus:         teoAccelerationDomains121601Str("online"),
					Cname:                teoAccelerationDomains121601Str("www.example.com.eo.dnse1.com"),
					IPv6Status:           teoAccelerationDomains121601Str("follow"),
					IdentificationStatus: teoAccelerationDomains121601Str("finished"),
					OwnershipVerification: &teov20220901.OwnershipVerification{
						DnsVerification: &teov20220901.DnsVerification{
							Subdomain:   teoAccelerationDomains121601Str("_verification"),
							RecordType:  teoAccelerationDomains121601Str("TXT"),
							RecordValue: teoAccelerationDomains121601Str("verify-token"),
						},
						FileVerification: &teov20220901.FileVerification{
							Path:    teoAccelerationDomains121601Str("/.well-known/teo-verification/abc.txt"),
							Content: teoAccelerationDomains121601Str("verify-content"),
						},
						NsVerification: &teov20220901.NsVerification{
							NameServers: []*string{
								teoAccelerationDomains121601Str("ns1.example.com"),
								teoAccelerationDomains121601Str("ns2.example.com"),
							},
						},
					},
					OriginDetail: &teov20220901.OriginDetail{
						OriginType:          teoAccelerationDomains121601Str("IP_DOMAIN"),
						Origin:              teoAccelerationDomains121601Str("192.0.2.1"),
						BackupOrigin:        teoAccelerationDomains121601Str("192.0.2.2"),
						OriginGroupName:     teoAccelerationDomains121601Str("primary-group"),
						BackOriginGroupName: teoAccelerationDomains121601Str("backup-group"),
						PrivateAccess:       teoAccelerationDomains121601Str("off"),
						PrivateParameters: []*teov20220901.PrivateParameter{
							{
								Name:  teoAccelerationDomains121601Str("AccessKeyId"),
								Value: teoAccelerationDomains121601Str("fake-access-key-id"),
							},
						},
						HostHeader:             teoAccelerationDomains121601Str("origin.example.com"),
						VodeoSubAppId:          teoAccelerationDomains121601Int64(1234),
						VodeoDistributionRange: teoAccelerationDomains121601Str("All"),
						VodeoBucketId:          teoAccelerationDomains121601Str("bucket-1234"),
						VodOriginScope:         teoAccelerationDomains121601Str("all"),
						VodBucketId:            teoAccelerationDomains121601Str("vod-bucket-1234"),
					},
					OriginProtocol:  teoAccelerationDomains121601Str("HTTPS"),
					HttpOriginPort:  teoAccelerationDomains121601Uint64(80),
					HttpsOriginPort: teoAccelerationDomains121601Uint64(443),
					Certificate: &teov20220901.AccelerationDomainCertificate{
						Mode: teoAccelerationDomains121601Str("sslcert"),
						List: []*teov20220901.CertificateInfo{
							{
								CertId:     teoAccelerationDomains121601Str("cert-12345"),
								Alias:      teoAccelerationDomains121601Str("tf-example-cert"),
								Type:       teoAccelerationDomains121601Str("upload"),
								ExpireTime: teoAccelerationDomains121601Str("2025-01-01 00:00:00"),
								DeployTime: teoAccelerationDomains121601Str("2024-01-01 00:00:00"),
								SignAlgo:   teoAccelerationDomains121601Str("RSA"),
								Status:     teoAccelerationDomains121601Str("deployed"),
							},
						},
						ClientCertInfo: &teov20220901.MutualTLS{
							Switch: teoAccelerationDomains121601Str("on"),
							CertInfos: []*teov20220901.CertificateInfo{
								{
									CertId: teoAccelerationDomains121601Str("cert-client-12345"),
									Alias:  teoAccelerationDomains121601Str("client-cert"),
									Status: teoAccelerationDomains121601Str("deployed"),
								},
							},
						},
						UpstreamCertInfo: &teov20220901.UpstreamCertInfo{
							UpstreamMutualTLS: &teov20220901.MutualTLS{
								Switch: teoAccelerationDomains121601Str("off"),
								CertInfos: []*teov20220901.CertificateInfo{
									{
										CertId: teoAccelerationDomains121601Str("cert-upstream-12345"),
										Alias:  teoAccelerationDomains121601Str("upstream-cert"),
										Status: teoAccelerationDomains121601Str("deployed"),
									},
								},
							},
							UpstreamCertificateVerify: &teov20220901.OriginCertificateVerify{
								VerificationMode: teoAccelerationDomains121601Str("custom_ca"),
								CustomCACerts: []*teov20220901.CertificateInfo{
									{
										CertId: teoAccelerationDomains121601Str("cert-ca-12345"),
										Alias:  teoAccelerationDomains121601Str("ca-cert"),
										Status: teoAccelerationDomains121601Str("deployed"),
									},
								},
							},
						},
					},
					CreatedOn:  teoAccelerationDomains121601Str("2024-01-01 00:00:00"),
					ModifiedOn: teoAccelerationDomains121601Str("2024-01-02 00:00:00"),
					ComplianceRestrictions: []*teov20220901.ComplianceRestriction{
						{
							Reason: teoAccelerationDomains121601Str("ICP_RECORD_REQUIRED"),
							Region: teoAccelerationDomains121601Str("CN"),
						},
					},
				},
			},
			RequestId: teoAccelerationDomains121601Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121601DataSource().(*svteo.TeoAccelerationDomains121601DataSource)
	setTeoAccelerationDomains121601Client(ds, client)

	order := "created_on"
	direction := "desc"
	match := "any"
	sch := teoAccelerationDomains121601Schema(t)
	raw := buildTeoAccelerationDomains121601RawValue("zone-12345678", []tftypes.Value{
		teoAccelerationDomains121601FilterValue("domain-name", []string{"www.example.com"}, true),
	}, &order, &direction, &match)
	req := newTeoAccelerationDomains121601ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121601DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())

	assert.False(t, result.AccelerationDomains.IsNull())

	var items []svteo.TeoAccelerationDomains121601AccelerationDomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "zone-12345678", items[0].ZoneId.ValueString())
	assert.Equal(t, "www.example.com", items[0].DomainName.ValueString())
	assert.Equal(t, "online", items[0].DomainStatus.ValueString())
	assert.Equal(t, "www.example.com.eo.dnse1.com", items[0].Cname.ValueString())
	assert.Equal(t, "follow", items[0].IPv6Status.ValueString())
	assert.Equal(t, "finished", items[0].IdentificationStatus.ValueString())
	assert.Equal(t, "HTTPS", items[0].OriginProtocol.ValueString())
	assert.Equal(t, int64(80), items[0].HttpOriginPort.ValueInt64())
	assert.Equal(t, int64(443), items[0].HttpsOriginPort.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreatedOn.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].ModifiedOn.ValueString())

	var ownershipVerification svteo.TeoAccelerationDomains121601OwnershipVerificationModel
	resp.Diagnostics.Append(items[0].OwnershipVerification.As(context.Background(), &ownershipVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var dnsVerification svteo.TeoAccelerationDomains121601DnsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.DnsVerification.As(context.Background(), &dnsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "_verification", dnsVerification.Subdomain.ValueString())
	assert.Equal(t, "TXT", dnsVerification.RecordType.ValueString())
	assert.Equal(t, "verify-token", dnsVerification.RecordValue.ValueString())

	var fileVerification svteo.TeoAccelerationDomains121601FileVerificationModel
	resp.Diagnostics.Append(ownershipVerification.FileVerification.As(context.Background(), &fileVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "/.well-known/teo-verification/abc.txt", fileVerification.Path.ValueString())
	assert.Equal(t, "verify-content", fileVerification.Content.ValueString())

	var nsVerification svteo.TeoAccelerationDomains121601NsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.NsVerification.As(context.Background(), &nsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var nameServers []string
	resp.Diagnostics.Append(nsVerification.NameServers.ElementsAs(context.Background(), &nameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.example.com", "ns2.example.com"}, nameServers)

	var originDetail svteo.TeoAccelerationDomains121601OriginDetailModel
	resp.Diagnostics.Append(items[0].OriginDetail.As(context.Background(), &originDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "IP_DOMAIN", originDetail.OriginType.ValueString())
	assert.Equal(t, "192.0.2.1", originDetail.Origin.ValueString())
	assert.Equal(t, "192.0.2.2", originDetail.BackupOrigin.ValueString())
	assert.Equal(t, "primary-group", originDetail.OriginGroupName.ValueString())
	assert.Equal(t, "backup-group", originDetail.BackOriginGroupName.ValueString())
	assert.Equal(t, "off", originDetail.PrivateAccess.ValueString())
	assert.Equal(t, "origin.example.com", originDetail.HostHeader.ValueString())
	assert.Equal(t, int64(1234), originDetail.VodeoSubAppId.ValueInt64())
	assert.Equal(t, "All", originDetail.VodeoDistributionRange.ValueString())
	assert.Equal(t, "bucket-1234", originDetail.VodeoBucketId.ValueString())
	assert.Equal(t, "all", originDetail.VodOriginScope.ValueString())
	assert.Equal(t, "vod-bucket-1234", originDetail.VodBucketId.ValueString())

	var privateParameters []svteo.TeoAccelerationDomains121601PrivateParameterModel
	resp.Diagnostics.Append(originDetail.PrivateParameters.ElementsAs(context.Background(), &privateParameters, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, privateParameters, 1)
	assert.Equal(t, "AccessKeyId", privateParameters[0].Name.ValueString())
	assert.Equal(t, "fake-access-key-id", privateParameters[0].Value.ValueString())

	var certificate svteo.TeoAccelerationDomains121601CertificateModel
	resp.Diagnostics.Append(items[0].Certificate.As(context.Background(), &certificate, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "sslcert", certificate.Mode.ValueString())

	var certificates []svteo.TeoAccelerationDomains121601CertificateInfoModel
	resp.Diagnostics.Append(certificate.List.ElementsAs(context.Background(), &certificates, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, certificates, 1)
	assert.Equal(t, "cert-12345", certificates[0].CertId.ValueString())
	assert.Equal(t, "tf-example-cert", certificates[0].Alias.ValueString())
	assert.Equal(t, "upload", certificates[0].Type.ValueString())
	assert.Equal(t, "2025-01-01 00:00:00", certificates[0].ExpireTime.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", certificates[0].DeployTime.ValueString())
	assert.Equal(t, "RSA", certificates[0].SignAlgo.ValueString())
	assert.Equal(t, "deployed", certificates[0].Status.ValueString())

	var clientCertInfo svteo.TeoAccelerationDomains121601MutualTLSModel
	resp.Diagnostics.Append(certificate.ClientCertInfo.As(context.Background(), &clientCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "on", clientCertInfo.Switch.ValueString())

	var clientCertInfos []svteo.TeoAccelerationDomains121601CertificateInfoModel
	resp.Diagnostics.Append(clientCertInfo.CertInfos.ElementsAs(context.Background(), &clientCertInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, clientCertInfos, 1)
	assert.Equal(t, "cert-client-12345", clientCertInfos[0].CertId.ValueString())
	assert.Equal(t, "client-cert", clientCertInfos[0].Alias.ValueString())
	assert.Equal(t, "deployed", clientCertInfos[0].Status.ValueString())

	var upstreamCertInfo svteo.TeoAccelerationDomains121601UpstreamCertInfoModel
	resp.Diagnostics.Append(certificate.UpstreamCertInfo.As(context.Background(), &upstreamCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var upstreamMutualTLS svteo.TeoAccelerationDomains121601MutualTLSModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamMutualTLS.As(context.Background(), &upstreamMutualTLS, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "off", upstreamMutualTLS.Switch.ValueString())

	var upstreamCertInfos []svteo.TeoAccelerationDomains121601CertificateInfoModel
	resp.Diagnostics.Append(upstreamMutualTLS.CertInfos.ElementsAs(context.Background(), &upstreamCertInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, upstreamCertInfos, 1)
	assert.Equal(t, "cert-upstream-12345", upstreamCertInfos[0].CertId.ValueString())

	var upstreamCertificateVerify svteo.TeoAccelerationDomains121601OriginCertificateVerifyModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamCertificateVerify.As(context.Background(), &upstreamCertificateVerify, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "custom_ca", upstreamCertificateVerify.VerificationMode.ValueString())

	var customCACerts []svteo.TeoAccelerationDomains121601CertificateInfoModel
	resp.Diagnostics.Append(upstreamCertificateVerify.CustomCACerts.ElementsAs(context.Background(), &customCACerts, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, customCACerts, 1)
	assert.Equal(t, "cert-ca-12345", customCACerts[0].CertId.ValueString())

	var complianceRestrictions []svteo.TeoAccelerationDomains121601ComplianceRestrictionModel
	resp.Diagnostics.Append(items[0].ComplianceRestrictions.ElementsAs(context.Background(), &complianceRestrictions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, complianceRestrictions, 1)
	assert.Equal(t, "ICP_RECORD_REQUIRED", complianceRestrictions[0].Reason.ValueString())
	assert.Equal(t, "CN", complianceRestrictions[0].Region.ValueString())
}

// TestTeoAccelerationDomains121601_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an empty
// list.
func TestTeoAccelerationDomains121601_ReadEmpty(t *testing.T) {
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

	ds := svteo.NewTeoAccelerationDomains121601DataSource().(*svteo.TeoAccelerationDomains121601DataSource)
	setTeoAccelerationDomains121601Client(ds, client)

	sch := teoAccelerationDomains121601Schema(t)
	raw := buildTeoAccelerationDomains121601RawValue("zone-12345678", nil, nil, nil, nil)
	req := newTeoAccelerationDomains121601ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121601DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AccelerationDomains.IsNull())

	var items []svteo.TeoAccelerationDomains121601AccelerationDomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoAccelerationDomains121601_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestTeoAccelerationDomains121601_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoAccelerationDomains121601DataSource().(*svteo.TeoAccelerationDomains121601DataSource)
	setTeoAccelerationDomains121601Client(ds, client)

	sch := teoAccelerationDomains121601Schema(t)
	raw := buildTeoAccelerationDomains121601RawValue("zone-12345678", nil, nil, nil, nil)
	req := newTeoAccelerationDomains121601ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoAccelerationDomains121601_ReadNilOptionalBlocks asserts that a domain
// without the optional nested blocks is read back as null objects instead of
// failing.
func TestTeoAccelerationDomains121601_ReadNilOptionalBlocks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					ZoneId:     teoAccelerationDomains121601Str("zone-12345678"),
					DomainName: teoAccelerationDomains121601Str("www.example.com"),
				},
			},
		}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121601DataSource().(*svteo.TeoAccelerationDomains121601DataSource)
	setTeoAccelerationDomains121601Client(ds, client)

	sch := teoAccelerationDomains121601Schema(t)
	raw := buildTeoAccelerationDomains121601RawValue("zone-12345678", nil, nil, nil, nil)
	req := newTeoAccelerationDomains121601ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121601DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svteo.TeoAccelerationDomains121601AccelerationDomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.True(t, items[0].OwnershipVerification.IsNull())
	assert.True(t, items[0].OriginDetail.IsNull())
	assert.True(t, items[0].Certificate.IsNull())
	assert.True(t, items[0].HttpOriginPort.IsNull())
	assert.True(t, items[0].HttpsOriginPort.IsNull())
}

// TestTeoAccelerationDomains121601Service_ReadAllPages verifies that the
// service layer loops through every page with the fixed page size and returns
// the complete set (the total count stays internal).
func TestTeoAccelerationDomains121601Service_ReadAllPages(t *testing.T) {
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
					ZoneId:     teoAccelerationDomains121601Str("zone-12345678"),
					DomainName: teoAccelerationDomains121601Str(fmt.Sprintf("domain-page1-%d.example.com", i)),
				})
			}

			return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
				TotalCount:          teoAccelerationDomains121601Int64(101),
				AccelerationDomains: domains,
				RequestId:           teoAccelerationDomains121601Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
				TotalCount: teoAccelerationDomains121601Int64(101),
				AccelerationDomains: []*teov20220901.AccelerationDomain{
					{
						ZoneId:     teoAccelerationDomains121601Str("zone-12345678"),
						DomainName: teoAccelerationDomains121601Str("domain-page2-0.example.com"),
					},
				},
				RequestId: teoAccelerationDomains121601Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeAccelerationDomainsResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeAccelerationDomainsRequest := teov20220901.NewDescribeAccelerationDomainsRequest()
	describeAccelerationDomainsRequest.ZoneId = teoAccelerationDomains121601Str("zone-12345678")

	domains, err := service.DescribeTeoAccelerationDomains(context.Background(), describeAccelerationDomainsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(domains) != 101 {
		t.Fatalf("expected 101 domains across pages, got %d", len(domains))
	}

	if domains[0].DomainName == nil || *domains[0].DomainName != "domain-page1-0.example.com" {
		t.Errorf("unexpected first domain name: %v", domains[0].DomainName)
	}

	if domains[100].DomainName == nil || *domains[100].DomainName != "domain-page2-0.example.com" {
		t.Errorf("unexpected last domain name: %v", domains[100].DomainName)
	}
}
