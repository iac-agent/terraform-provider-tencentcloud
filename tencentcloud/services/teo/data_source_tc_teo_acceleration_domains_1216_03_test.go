package teo_test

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

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func teoAccelerationDomains121603Str(s string) *string    { return &s }
func teoAccelerationDomains121603Int64(v int64) *int64    { return &v }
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

func teoAccelerationDomains121603FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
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

func teoAccelerationDomains121603MutualTlsType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"switch":     tftypes.String,
			"cert_infos": tftypes.List{ElementType: teoAccelerationDomains121603CertInfoType()},
		},
	}
}

func teoAccelerationDomains121603OriginCertificateVerifyType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"verification_mode": tftypes.String,
			"custom_ca_certs":   tftypes.List{ElementType: teoAccelerationDomains121603CertInfoType()},
		},
	}
}

func teoAccelerationDomains121603UpstreamCertInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"upstream_mutual_tls":         teoAccelerationDomains121603MutualTlsType(),
			"upstream_certificate_verify": teoAccelerationDomains121603OriginCertificateVerifyType(),
		},
	}
}

func teoAccelerationDomains121603CertificateType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"mode":               tftypes.String,
			"list":               tftypes.List{ElementType: teoAccelerationDomains121603CertInfoType()},
			"client_cert_info":   teoAccelerationDomains121603MutualTlsType(),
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

// buildTeoAccelerationDomains121603RawValue builds the raw config value; every
// output attribute is unset (nil).
func buildTeoAccelerationDomains121603RawValue(zoneId string, withFilters bool) tftypes.Value {
	var filters tftypes.Value
	if withFilters {
		filterValue := tftypes.NewValue(teoAccelerationDomains121603FilterType(), map[string]tftypes.Value{
			"name": tftypes.NewValue(tftypes.String, "domain-name"),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, "example.com"),
			}),
			"fuzzy": tftypes.NewValue(tftypes.Bool, true),
		})
		filters = tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, []tftypes.Value{filterValue})
	} else {
		filters = tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603FilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, nil),
		"zone_id":              tftypes.NewValue(tftypes.String, zoneId),
		"filters":              filters,
		"order":                tftypes.NewValue(tftypes.String, "created_on"),
		"direction":            tftypes.NewValue(tftypes.String, "desc"),
		"match":                tftypes.NewValue(tftypes.String, "any"),
		"acceleration_domains": tftypes.NewValue(tftypes.List{ElementType: teoAccelerationDomains121603AccelerationDomainType()}, nil),
	}

	return tftypes.NewValue(teoAccelerationDomains121603RootType(), attrs)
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
	assert.True(t, domains.NestedObject.Attributes["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["origin_detail"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, domains.NestedObject.Attributes["certificate"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoAccelerationDomains121603_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestTeoAccelerationDomains121603_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeAccelerationDomains", func(request *teov20220901.DescribeAccelerationDomainsRequest) (*teov20220901.DescribeAccelerationDomainsResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345" {
			t.Errorf("expected zone_id to be passed to the API request")
		}
		if request.Order == nil || *request.Order != "created_on" {
			t.Errorf("expected order to be passed to the API request")
		}
		if request.Direction == nil || *request.Direction != "desc" {
			t.Errorf("expected direction to be passed to the API request")
		}
		if request.Match == nil || *request.Match != "any" {
			t.Errorf("expected match to be passed to the API request")
		}
		if len(request.Filters) != 1 || request.Filters[0].Name == nil || *request.Filters[0].Name != "domain-name" {
			t.Errorf("expected one domain-name filter to be passed to the API request")
		} else if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "example.com" {
			t.Errorf("expected filter values to be passed to the API request")
		} else if request.Filters[0].Fuzzy == nil || !*request.Filters[0].Fuzzy {
			t.Errorf("expected fuzzy to be passed to the API request")
		}

		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{
			TotalCount: teoAccelerationDomains121603Int64(1),
			AccelerationDomains: []*teov20220901.AccelerationDomain{
				{
					ZoneId:               teoAccelerationDomains121603Str("zone-12345"),
					DomainName:           teoAccelerationDomains121603Str("www.example.com"),
					DomainStatus:         teoAccelerationDomains121603Str("online"),
					Cname:                teoAccelerationDomains121603Str("www.example.com.eo.dnse1.com"),
					IPv6Status:           teoAccelerationDomains121603Str("follow"),
					IdentificationStatus: teoAccelerationDomains121603Str("finished"),
					OwnershipVerification: &teov20220901.OwnershipVerification{
						DnsVerification: &teov20220901.DnsVerification{
							Subdomain:   teoAccelerationDomains121603Str("_acme"),
							RecordType:  teoAccelerationDomains121603Str("TXT"),
							RecordValue: teoAccelerationDomains121603Str("record-value"),
						},
						FileVerification: &teov20220901.FileVerification{
							Path:    teoAccelerationDomains121603Str("/.well-known/verification.txt"),
							Content: teoAccelerationDomains121603Str("file-content"),
						},
						NsVerification: &teov20220901.NsVerification{
							NameServers: []*string{teoAccelerationDomains121603Str("ns1.example.com")},
						},
					},
					OriginDetail: &teov20220901.OriginDetail{
						OriginType:             teoAccelerationDomains121603Str("IP_DOMAIN"),
						Origin:                 teoAccelerationDomains121603Str("1.2.3.4"),
						BackupOrigin:           teoAccelerationDomains121603Str("og-backup"),
						OriginGroupName:        teoAccelerationDomains121603Str("og-main"),
						BackOriginGroupName:    teoAccelerationDomains121603Str("og-backup"),
						PrivateAccess:          teoAccelerationDomains121603Str("off"),
						PrivateParameters:      []*teov20220901.PrivateParameter{{Name: teoAccelerationDomains121603Str("AccessKeyId"), Value: teoAccelerationDomains121603Str("secret-value")}},
						HostHeader:             teoAccelerationDomains121603Str("origin.example.com"),
						VodeoSubAppId:          teoAccelerationDomains121603Int64(1001),
						VodeoDistributionRange: teoAccelerationDomains121603Str("All"),
						VodeoBucketId:          teoAccelerationDomains121603Str("bucket-123"),
						VodOriginScope:         teoAccelerationDomains121603Str("all"),
						VodBucketId:            teoAccelerationDomains121603Str("vod-bucket-123"),
					},
					OriginProtocol:  teoAccelerationDomains121603Str("HTTPS"),
					HttpOriginPort:  teoAccelerationDomains121603Uint64(80),
					HttpsOriginPort: teoAccelerationDomains121603Uint64(443),
					Certificate: &teov20220901.AccelerationDomainCertificate{
						Mode: teoAccelerationDomains121603Str("sslcert"),
						List: []*teov20220901.CertificateInfo{
							{
								CertId:     teoAccelerationDomains121603Str("cert-12345"),
								Alias:      teoAccelerationDomains121603Str("alias-1"),
								Type:       teoAccelerationDomains121603Str("upload"),
								ExpireTime: teoAccelerationDomains121603Str("2026-01-01 00:00:00"),
								DeployTime: teoAccelerationDomains121603Str("2024-01-01 00:00:00"),
								SignAlgo:   teoAccelerationDomains121603Str("sha256"),
								Status:     teoAccelerationDomains121603Str("deployed"),
							},
						},
						ClientCertInfo: &teov20220901.MutualTLS{
							Switch: teoAccelerationDomains121603Str("on"),
							CertInfos: []*teov20220901.CertificateInfo{
								{CertId: teoAccelerationDomains121603Str("client-cert-12345")},
							},
						},
						UpstreamCertInfo: &teov20220901.UpstreamCertInfo{
							UpstreamMutualTLS: &teov20220901.MutualTLS{
								Switch: teoAccelerationDomains121603Str("on"),
								CertInfos: []*teov20220901.CertificateInfo{
									{CertId: teoAccelerationDomains121603Str("upstream-cert-12345")},
								},
							},
							UpstreamCertificateVerify: &teov20220901.OriginCertificateVerify{
								VerificationMode: teoAccelerationDomains121603Str("custom_ca"),
								CustomCACerts: []*teov20220901.CertificateInfo{
									{CertId: teoAccelerationDomains121603Str("ca-cert-12345")},
								},
							},
						},
					},
					CreatedOn:  teoAccelerationDomains121603Str("2024-01-01 00:00:00"),
					ModifiedOn: teoAccelerationDomains121603Str("2024-02-01 00:00:00"),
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
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345", true)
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

	item := items[0]
	assert.Equal(t, "zone-12345", item.ZoneId.ValueString())
	assert.Equal(t, "www.example.com", item.DomainName.ValueString())
	assert.Equal(t, "online", item.DomainStatus.ValueString())
	assert.Equal(t, "www.example.com.eo.dnse1.com", item.Cname.ValueString())
	assert.Equal(t, "follow", item.IPv6Status.ValueString())
	assert.Equal(t, "finished", item.IdentificationStatus.ValueString())
	assert.Equal(t, "HTTPS", item.OriginProtocol.ValueString())
	assert.Equal(t, int64(80), item.HttpOriginPort.ValueInt64())
	assert.Equal(t, int64(443), item.HttpsOriginPort.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", item.CreatedOn.ValueString())
	assert.Equal(t, "2024-02-01 00:00:00", item.ModifiedOn.ValueString())

	ownership := item.OwnershipVerification.Attributes()
	assert.Equal(t, "TXT", ownership["dns_verification"].(types.Object).Attributes()["record_type"].(types.String).ValueString())
	assert.Equal(t, "record-value", ownership["dns_verification"].(types.Object).Attributes()["record_value"].(types.String).ValueString())
	assert.Equal(t, "/.well-known/verification.txt", ownership["file_verification"].(types.Object).Attributes()["path"].(types.String).ValueString())
	assert.Equal(t, "file-content", ownership["file_verification"].(types.Object).Attributes()["content"].(types.String).ValueString())
	assert.False(t, ownership["ns_verification"].(types.Object).Attributes()["name_servers"].(types.List).IsNull())

	originDetail := item.OriginDetail.Attributes()
	assert.Equal(t, "IP_DOMAIN", originDetail["origin_type"].(types.String).ValueString())
	assert.Equal(t, "1.2.3.4", originDetail["origin"].(types.String).ValueString())
	assert.Equal(t, "origin.example.com", originDetail["host_header"].(types.String).ValueString())
	assert.Equal(t, int64(1001), originDetail["vodeo_sub_app_id"].(types.Int64).ValueInt64())
	assert.Equal(t, "vod-bucket-123", originDetail["vod_bucket_id"].(types.String).ValueString())
	assert.False(t, originDetail["private_parameters"].(types.List).IsNull())

	certificate := item.Certificate.Attributes()
	assert.Equal(t, "sslcert", certificate["mode"].(types.String).ValueString())
	assert.False(t, certificate["list"].(types.List).IsNull())
	assert.False(t, certificate["client_cert_info"].(types.Object).IsNull())
	assert.False(t, certificate["upstream_cert_info"].(types.Object).IsNull())

	assert.False(t, item.ComplianceRestrictions.IsNull())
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
		return &teov20220901.DescribeAccelerationDomainsResponse{Response: &teov20220901.DescribeAccelerationDomainsResponseParams{}}, nil
	})

	ds := svteo.NewTeoAccelerationDomains121603DataSource().(*svteo.TeoAccelerationDomains121603DataSource)
	setTeoAccelerationDomains121603Client(ds, client)

	sch := teoAccelerationDomains121603Schema(t)
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345", false)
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
	raw := buildTeoAccelerationDomains121603RawValue("zone-12345", false)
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
					DomainName:   teoAccelerationDomains121603Str(fmt.Sprintf("page1-%d.example.com", i)),
					DomainStatus: teoAccelerationDomains121603Str("online"),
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
					{DomainName: teoAccelerationDomains121603Str("page2-0.example.com"), DomainStatus: teoAccelerationDomains121603Str("process")},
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
	describeAccelerationDomainsRequest.ZoneId = teoAccelerationDomains121603Str("zone-12345")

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
		t.Errorf("unexpected first domain name: %v", domains[0].DomainName)
	}
	if domains[100].DomainName == nil || *domains[100].DomainName != "page2-0.example.com" {
		t.Errorf("unexpected last domain name: %v", domains[100].DomainName)
	}
}
