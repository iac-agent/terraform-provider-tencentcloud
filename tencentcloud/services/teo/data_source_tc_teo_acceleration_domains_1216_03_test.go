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

func teoAccelerationDomains121603Uint64(v uint64) *uint64 { return &v }

func teoAccelerationDomains121603Int64(v int64) *int64 { return &v }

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

func teoAccelerationDomains121603FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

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

func teoAccelerationDomains121603DnsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"subdomain":    tftypes.String,
			"record_type":  tftypes.String,
			"record_value": tftypes.String,
		},
	}
}

func teoAccelerationDomains121603FileVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"path":    tftypes.String,
			"content": tftypes.String,
		},
	}
}

func teoAccelerationDomains121603NsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name_servers": tftypes.List{ElementType: tftypes.String},
		},
	}
}

func teoAccelerationDomains121603OwnershipVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"dns_verification":  teoAccelerationDomains121603DnsVerificationType(),
			"file_verification": teoAccelerationDomains121603FileVerificationType(),
			"ns_verification":   teoAccelerationDomains121603NsVerificationType(),
		},
	}
}

func teoAccelerationDomains121603PrivateParameterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.String,
		},
	}
}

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

func teoAccelerationDomains121603MutualTLSType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"switch":     tftypes.String,
			"cert_infos": tftypes.List{ElementType: teoAccelerationDomains121603CertificateInfoType()},
		},
	}
}

func teoAccelerationDomains121603OriginCertificateVerifyType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"verification_mode": tftypes.String,
			"custom_ca_certs":   tftypes.List{ElementType: teoAccelerationDomains121603CertificateInfoType()},
		},
	}
}

func teoAccelerationDomains121603UpstreamCertInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"upstream_mutual_tls":         teoAccelerationDomains121603MutualTLSType(),
			"upstream_certificate_verify": teoAccelerationDomains121603OriginCertificateVerifyType(),
		},
	}
}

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

func teoAccelerationDomains121603ComplianceRestrictionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"reason": tftypes.String,
			"region": tftypes.String,
		},
	}
}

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
// the given query inputs; empty strings are treated as unset (null).
func buildTeoAccelerationDomains121603RawValue(zoneId string, filters []tftypes.Value, order, direction, match string) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, filters)
	}

	stringValue := func(v string) tftypes.Value {
		if v == "" {
			return tftypes.NewValue(tftypes.String, nil)
		}

		return tftypes.NewValue(tftypes.String, v)
	}

	attrs := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, nil),
		"zone_id":              tftypes.NewValue(tftypes.String, zoneId),
		"filters":              filtersValue,
		"order":                stringValue(order),
		"direction":            stringValue(direction),
		"match":                stringValue(match),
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

// TestTeoAccelerationDomains121603_ReadBasic tests a successful read with one
// domain and asserts every leaf field is read back.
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

		certificateInfo := &teov20220901.CertificateInfo{
			CertId:     teoAccelerationDomains121603Str("cert-12345"),
			Alias:      teoAccelerationDomains121603Str("tf-example-cert"),
			Type:       teoAccelerationDomains121603Str("upload"),
			ExpireTime: teoAccelerationDomains121603Str("2025-01-01T00:00:00+08:00"),
			DeployTime: teoAccelerationDomains121603Str("2024-01-01T00:00:00+08:00"),
			SignAlgo:   teoAccelerationDomains121603Str("RSA"),
			Status:     teoAccelerationDomains121603Str("deployed"),
		}

		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			TotalCount: teoAccelerationDomains121603Int64(1),
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					ZoneId:               teoAccelerationDomains121603Str("zone-12345678"),
					DomainName:           teoAccelerationDomains121603Str("www.example.com"),
					DomainStatus:         teoAccelerationDomains121603Str("online"),
					Cname:                teoAccelerationDomains121603Str("www.example.com.eo.dnse1.com"),
					IPv6Status:           teoAccelerationDomains121603Str("follow"),
					IdentificationStatus: teoAccelerationDomains121603Str("finished"),
					OwnershipVerification: &teov20220901.OwnershipVerification{
						DnsVerification: &teov20220901.DnsVerification{
							Subdomain:   teoAccelerationDomains121603Str("_verify"),
							RecordType:  teoAccelerationDomains121603Str("TXT"),
							RecordValue: teoAccelerationDomains121603Str("verify-value"),
						},
						FileVerification: &teov20220901.FileVerification{
							Path:    teoAccelerationDomains121603Str("/.well-known/teo-verification/abc.txt"),
							Content: teoAccelerationDomains121603Str("verify-content"),
						},
						NsVerification: &teov20220901.NsVerification{
							NameServers: []*string{
								teoAccelerationDomains121603Str("ns1.example.com"),
								teoAccelerationDomains121603Str("ns2.example.com"),
							},
						},
					},
					OriginDetail: &teov20220901.OriginDetail{
						OriginType:          teoAccelerationDomains121603Str("IP_DOMAIN"),
						Origin:              teoAccelerationDomains121603Str("origin.example.com"),
						BackupOrigin:        teoAccelerationDomains121603Str("backup.example.com"),
						OriginGroupName:     teoAccelerationDomains121603Str("origin-group"),
						BackOriginGroupName: teoAccelerationDomains121603Str("backup-origin-group"),
						PrivateAccess:       teoAccelerationDomains121603Str("off"),
						PrivateParameters: []*teov20220901.PrivateParameter{
							{
								Name:  teoAccelerationDomains121603Str("AccessKeyId"),
								Value: teoAccelerationDomains121603Str("fake-access-key-id"),
							},
						},
						HostHeader:             teoAccelerationDomains121603Str("origin.example.com"),
						VodeoSubAppId:          teoAccelerationDomains121603Int64(1001),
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
						List: []*teov20220901.CertificateInfo{certificateInfo},
						ClientCertInfo: &teov20220901.MutualTLS{
							Switch:    teoAccelerationDomains121603Str("on"),
							CertInfos: []*teov20220901.CertificateInfo{certificateInfo},
						},
						UpstreamCertInfo: &teov20220901.UpstreamCertInfo{
							UpstreamMutualTLS: &teov20220901.MutualTLS{
								Switch:    teoAccelerationDomains121603Str("off"),
								CertInfos: []*teov20220901.CertificateInfo{certificateInfo},
							},
							UpstreamCertificateVerify: &teov20220901.OriginCertificateVerify{
								VerificationMode: teoAccelerationDomains121603Str("custom_ca"),
								CustomCACerts:    []*teov20220901.CertificateInfo{certificateInfo},
							},
						},
					},
					CreatedOn:  teoAccelerationDomains121603Str("2024-01-01T00:00:00+08:00"),
					ModifiedOn: teoAccelerationDomains121603Str("2024-01-02T00:00:00+08:00"),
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
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", []tftypes.Value{
		teoAccelerationDomains121603FilterValue("domain-name", []string{"www.example.com"}, true),
	}, "created_on", "desc", "any")
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoAccelerationDomains121603DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())
	assert.Equal(t, "created_on", result.Order.ValueString())
	assert.Equal(t, "desc", result.Direction.ValueString())
	assert.Equal(t, "any", result.Match.ValueString())

	var items []svteo.TeoAccelerationDomains121603AccelerationDomainModel
	resp.Diagnostics.Append(result.AccelerationDomains.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "zone-12345678", items[0].ZoneId.ValueString())
	assert.Equal(t, "www.example.com", items[0].DomainName.ValueString())
	assert.Equal(t, "online", items[0].DomainStatus.ValueString())
	assert.Equal(t, "www.example.com.eo.dnse1.com", items[0].Cname.ValueString())
	assert.Equal(t, "follow", items[0].Ipv6Status.ValueString())
	assert.Equal(t, "finished", items[0].IdentificationStatus.ValueString())
	assert.Equal(t, "HTTPS", items[0].OriginProtocol.ValueString())
	assert.Equal(t, int64(80), items[0].HttpOriginPort.ValueInt64())
	assert.Equal(t, int64(443), items[0].HttpsOriginPort.ValueInt64())
	assert.Equal(t, "2024-01-01T00:00:00+08:00", items[0].CreatedOn.ValueString())
	assert.Equal(t, "2024-01-02T00:00:00+08:00", items[0].ModifiedOn.ValueString())

	var ownershipVerification svteo.TeoAccelerationDomains121603OwnershipVerificationModel
	resp.Diagnostics.Append(items[0].OwnershipVerification.As(context.Background(), &ownershipVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var dnsVerification svteo.TeoAccelerationDomains121603DnsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.DnsVerification.As(context.Background(), &dnsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "_verify", dnsVerification.Subdomain.ValueString())
	assert.Equal(t, "TXT", dnsVerification.RecordType.ValueString())
	assert.Equal(t, "verify-value", dnsVerification.RecordValue.ValueString())

	var fileVerification svteo.TeoAccelerationDomains121603FileVerificationModel
	resp.Diagnostics.Append(ownershipVerification.FileVerification.As(context.Background(), &fileVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "/.well-known/teo-verification/abc.txt", fileVerification.Path.ValueString())
	assert.Equal(t, "verify-content", fileVerification.Content.ValueString())

	var nsVerification svteo.TeoAccelerationDomains121603NsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.NsVerification.As(context.Background(), &nsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	var nameServers []string
	resp.Diagnostics.Append(nsVerification.NameServers.ElementsAs(context.Background(), &nameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.example.com", "ns2.example.com"}, nameServers)

	var originDetail svteo.TeoAccelerationDomains121603OriginDetailModel
	resp.Diagnostics.Append(items[0].OriginDetail.As(context.Background(), &originDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "IP_DOMAIN", originDetail.OriginType.ValueString())
	assert.Equal(t, "origin.example.com", originDetail.Origin.ValueString())
	assert.Equal(t, "backup.example.com", originDetail.BackupOrigin.ValueString())
	assert.Equal(t, "origin-group", originDetail.OriginGroupName.ValueString())
	assert.Equal(t, "backup-origin-group", originDetail.BackOriginGroupName.ValueString())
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
	assert.Equal(t, "fake-access-key-id", privateParameters[0].Value.ValueString())

	var certificate svteo.TeoAccelerationDomains121603CertificateModel
	resp.Diagnostics.Append(items[0].Certificate.As(context.Background(), &certificate, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "sslcert", certificate.Mode.ValueString())

	var certificateList []svteo.TeoAccelerationDomains121603CertificateInfoModel
	resp.Diagnostics.Append(certificate.List.ElementsAs(context.Background(), &certificateList, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, certificateList, 1)
	assert.Equal(t, "cert-12345", certificateList[0].CertId.ValueString())
	assert.Equal(t, "tf-example-cert", certificateList[0].Alias.ValueString())
	assert.Equal(t, "upload", certificateList[0].Type.ValueString())
	assert.Equal(t, "2025-01-01T00:00:00+08:00", certificateList[0].ExpireTime.ValueString())
	assert.Equal(t, "2024-01-01T00:00:00+08:00", certificateList[0].DeployTime.ValueString())
	assert.Equal(t, "RSA", certificateList[0].SignAlgo.ValueString())
	assert.Equal(t, "deployed", certificateList[0].Status.ValueString())

	var clientCertInfo svteo.TeoAccelerationDomains121603MutualTLSModel
	resp.Diagnostics.Append(certificate.ClientCertInfo.As(context.Background(), &clientCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "on", clientCertInfo.Switch.ValueString())
	var clientCertInfos []svteo.TeoAccelerationDomains121603CertificateInfoModel
	resp.Diagnostics.Append(clientCertInfo.CertInfos.ElementsAs(context.Background(), &clientCertInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, clientCertInfos, 1)
	assert.Equal(t, "cert-12345", clientCertInfos[0].CertId.ValueString())

	var upstreamCertInfo svteo.TeoAccelerationDomains121603UpstreamCertInfoModel
	resp.Diagnostics.Append(certificate.UpstreamCertInfo.As(context.Background(), &upstreamCertInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var upstreamMutualTLS svteo.TeoAccelerationDomains121603MutualTLSModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamMutualTLS.As(context.Background(), &upstreamMutualTLS, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "off", upstreamMutualTLS.Switch.ValueString())

	var upstreamCertificateVerify svteo.TeoAccelerationDomains121603OriginCertificateVerifyModel
	resp.Diagnostics.Append(upstreamCertInfo.UpstreamCertificateVerify.As(context.Background(), &upstreamCertificateVerify, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "custom_ca", upstreamCertificateVerify.VerificationMode.ValueString())
	var customCACerts []svteo.TeoAccelerationDomains121603CertificateInfoModel
	resp.Diagnostics.Append(upstreamCertificateVerify.CustomCACerts.ElementsAs(context.Background(), &customCACerts, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, customCACerts, 1)
	assert.Equal(t, "cert-12345", customCACerts[0].CertId.ValueString())

	var complianceRestrictions []svteo.TeoAccelerationDomains121603ComplianceRestrictionModel
	resp.Diagnostics.Append(items[0].ComplianceRestrictions.ElementsAs(context.Background(), &complianceRestrictions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, complianceRestrictions, 1)
	assert.Equal(t, "ICP_RECORD_REQUIRED", complianceRestrictions[0].Reason.ValueString())
	assert.Equal(t, "CN", complianceRestrictions[0].Region.ValueString())
}

// TestTeoAccelerationDomains121603_ReadEmpty covers an empty result: a
// legitimate answer, not a failure.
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

		if request.Order != nil || request.Direction != nil || request.Match != nil {
			t.Errorf("expected no order/direction/match to be sent, got %v/%v/%v", request.Order, request.Direction, request.Match)
		}

		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", nil, "", "", "")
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

// TestTeoAccelerationDomains121603_ReadApiError covers an API-level failure:
// the error must surface through diagnostics.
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
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", nil, "", "", "")
	req := newTeoAccelerationDomains121603ReadRequest(sch, raw)
	resp := newTeoAccelerationDomains121603ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoAccelerationDomains121603_ReadNilOptionalBlocks asserts that a domain
// without the optional nested blocks is read back with null objects instead of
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
					ZoneId:     teoAccelerationDomains121603Str("zone-12345678"),
					DomainName: teoAccelerationDomains121603Str("www.example.com"),
				},
			},
		}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345678", nil, "", "", "")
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
	assert.True(t, items[0].HttpOriginPort.IsNull())
	assert.True(t, items[0].HttpsOriginPort.IsNull())
	assert.False(t, items[0].ComplianceRestrictions.IsNull())
}

// TestTeoAccelerationDomains121603Service_ReadAllPages verifies that the
// service layer loops through every page and returns the complete set.
func TestTeoAccelerationDomains121603Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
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

			domains := make([]*teov20220901.AccelerationDomain, 0, 200)
			for i := 0; i < 200; i++ {
				domains = append(domains, &teov20220901.AccelerationDomain{
					DomainName: teoAccelerationDomains121603Str(fmt.Sprintf("page1-%d.example.com", i)),
				})
			}

			return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
				TotalCount:          teoAccelerationDomains121603Int64(201),
				AccelerationDomains: domains,
				RequestId:           teoAccelerationDomains121603Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 200 {
				t.Errorf("expected offset 200 on second call, got %d", offset)
			}

			return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
				TotalCount: teoAccelerationDomains121603Int64(201),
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

	if len(domains) != 201 {
		t.Fatalf("expected 201 domains across pages, got %d", len(domains))
	}

	if domains[0].DomainName == nil || *domains[0].DomainName != "page1-0.example.com" {
		t.Errorf("unexpected first domain name: %v", domains[0].DomainName)
	}

	if domains[200].DomainName == nil || *domains[200].DomainName != "page2-0.example.com" {
		t.Errorf("unexpected last domain name: %v", domains[200].DomainName)
	}
}
