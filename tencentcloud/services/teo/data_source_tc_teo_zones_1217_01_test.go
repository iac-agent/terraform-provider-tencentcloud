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

func teoZones121701Str(s string) *string { return &s }

func teoZones121701Int64(v int64) *int64 { return &v }

func teoZones121701Bool(b bool) *bool { return &b }

// teoZones121701Schema returns the framework data source schema used to build
// the raw config/state value.
func teoZones121701Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoZones121701DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoZones121701FilterType builds the tftypes.Object type for a filters element.
func teoZones121701FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoZones121701TagType builds the tftypes.Object type for a tags element.
func teoZones121701TagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// teoZones121701SvType builds the tftypes.Object type for a sv element.
func teoZones121701SvType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"key":              tftypes.String,
			"value":            tftypes.String,
			"pack":             tftypes.String,
			"instance_id":      tftypes.String,
			"protection_specs": tftypes.String,
		},
	}
}

// teoZones121701ResourceType builds the tftypes.Object type for a resources
// element.
func teoZones121701ResourceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":              tftypes.String,
			"pay_mode":        tftypes.Number,
			"create_time":     tftypes.String,
			"enable_time":     tftypes.String,
			"expire_time":     tftypes.String,
			"status":          tftypes.String,
			"sv":              tftypes.List{ElementType: teoZones121701SvType()},
			"auto_renew_flag": tftypes.Number,
			"plan_id":         tftypes.String,
			"area":            tftypes.String,
			"group":           tftypes.String,
			"zone_number":     tftypes.Number,
			"type":            tftypes.String,
		},
	}
}

// teoZones121701DnsVerificationType builds the tftypes.Object type for
// dns_verification.
func teoZones121701DnsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"subdomain":    tftypes.String,
			"record_type":  tftypes.String,
			"record_value": tftypes.String,
		},
	}
}

// teoZones121701FileVerificationType builds the tftypes.Object type for
// file_verification.
func teoZones121701FileVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"path":    tftypes.String,
			"content": tftypes.String,
		},
	}
}

// teoZones121701NsVerificationType builds the tftypes.Object type for
// ns_verification.
func teoZones121701NsVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name_servers": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoZones121701OwnershipVerificationType builds the tftypes.Object type for
// ownership_verification.
func teoZones121701OwnershipVerificationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"dns_verification":  teoZones121701DnsVerificationType(),
			"file_verification": teoZones121701FileVerificationType(),
			"ns_verification":   teoZones121701NsVerificationType(),
		},
	}
}

// teoZones121701VanityNameServersType builds the tftypes.Object type for
// vanity_name_servers.
func teoZones121701VanityNameServersType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"switch":  tftypes.String,
			"servers": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoZones121701VanityNameServersIpType builds the tftypes.Object type for a
// vanity_name_servers_ips element.
func teoZones121701VanityNameServersIpType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name": tftypes.String,
			"ipv4": tftypes.String,
		},
	}
}

// teoZones121701NSDetailType builds the tftypes.Object type for ns_detail.
func teoZones121701NSDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"cname_speed_up":          tftypes.String,
			"is_fake":                 tftypes.Number,
			"ownership_verification":  teoZones121701OwnershipVerificationType(),
			"original_name_servers":   tftypes.List{ElementType: tftypes.String},
			"name_servers":            tftypes.List{ElementType: tftypes.String},
			"vanity_name_servers":     teoZones121701VanityNameServersType(),
			"vanity_name_servers_ips": tftypes.List{ElementType: teoZones121701VanityNameServersIpType()},
		},
	}
}

// teoZones121701CNAMEDetailType builds the tftypes.Object type for
// cname_detail.
func teoZones121701CNAMEDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"is_fake":                tftypes.Number,
			"ownership_verification": teoZones121701OwnershipVerificationType(),
		},
	}
}

// teoZones121701DNSPodDetailType builds the tftypes.Object type for
// dnspod_detail.
func teoZones121701DNSPodDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"is_fake": tftypes.Number,
		},
	}
}

// teoZones121701WorkModeInfoType builds the tftypes.Object type for a
// work_mode_infos element.
func teoZones121701WorkModeInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"config_group_type": tftypes.String,
			"work_mode":         tftypes.String,
		},
	}
}

// teoZones121701ZoneType builds the tftypes.Object type for a zones element.
func teoZones121701ZoneType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":                 tftypes.String,
			"zone_name":               tftypes.String,
			"alias_zone_name":         tftypes.String,
			"area":                    tftypes.String,
			"type":                    tftypes.String,
			"tags":                    tftypes.List{ElementType: teoZones121701TagType()},
			"resources":               tftypes.List{ElementType: teoZones121701ResourceType()},
			"ns_detail":               teoZones121701NSDetailType(),
			"cname_detail":            teoZones121701CNAMEDetailType(),
			"dnspod_detail":           teoZones121701DNSPodDetailType(),
			"created_on":              tftypes.String,
			"modified_on":             tftypes.String,
			"status":                  tftypes.String,
			"cname_status":            tftypes.String,
			"active_status":           tftypes.String,
			"lock_status":             tftypes.String,
			"paused":                  tftypes.Bool,
			"is_fake":                 tftypes.Number,
			"cname_speed_up":          tftypes.String,
			"ownership_verification":  teoZones121701OwnershipVerificationType(),
			"original_name_servers":   tftypes.List{ElementType: tftypes.String},
			"name_servers":            tftypes.List{ElementType: tftypes.String},
			"vanity_name_servers":     teoZones121701VanityNameServersType(),
			"vanity_name_servers_ips": tftypes.List{ElementType: teoZones121701VanityNameServersIpType()},
			"work_mode_infos":         tftypes.List{ElementType: teoZones121701WorkModeInfoType()},
		},
	}
}

// teoZones121701RootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func teoZones121701RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":        tftypes.String,
			"filters":   tftypes.List{ElementType: teoZones121701FilterType()},
			"order":     tftypes.String,
			"direction": tftypes.String,
			"zones":     tftypes.List{ElementType: teoZones121701ZoneType()},
		},
	}
}

// buildTeoZones121701RawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildTeoZones121701RawValue(withFilters bool, order, direction string) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoZones121701FilterType()}, nil)
	if withFilters {
		filter := tftypes.NewValue(teoZones121701FilterType(), map[string]tftypes.Value{
			"name": tftypes.NewValue(tftypes.String, "zone-name"),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, "example.com"),
			}),
			"fuzzy": tftypes.NewValue(tftypes.Bool, false),
		})
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoZones121701FilterType()}, []tftypes.Value{filter})
	}

	attrs := map[string]tftypes.Value{
		"id":        tftypes.NewValue(tftypes.String, nil),
		"filters":   filtersValue,
		"order":     tftypes.NewValue(tftypes.String, order),
		"direction": tftypes.NewValue(tftypes.String, direction),
		"zones":     tftypes.NewValue(tftypes.List{ElementType: teoZones121701ZoneType()}, nil),
	}

	return tftypes.NewValue(teoZones121701RootType(), attrs)
}

// buildTeoZones121701RawValueNoFilters builds the raw config value with no
// filters at all.
func buildTeoZones121701RawValueNoFilters() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":        tftypes.NewValue(tftypes.String, nil),
		"filters":   tftypes.NewValue(tftypes.List{ElementType: teoZones121701FilterType()}, nil),
		"order":     tftypes.NewValue(tftypes.String, nil),
		"direction": tftypes.NewValue(tftypes.String, nil),
		"zones":     tftypes.NewValue(tftypes.List{ElementType: teoZones121701ZoneType()}, nil),
	}

	return tftypes.NewValue(teoZones121701RootType(), attrs)
}

// setTeoZones121701Client injects a mock connectivity client into the data
// source instance via the Configure method.
func setTeoZones121701Client(d *svteo.TeoZones121701DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoZones121701ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoZones121701ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoZones121701" -v -count=1 -gcflags="all=-l"

// TestTeoZones121701_MetadataAndSchema validates metadata and schema
// definition.
func TestTeoZones121701_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoZones121701DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_zones_1217_01", metaResp.TypeName)

	sch := teoZones121701Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["direction"].(schema.StringAttribute).Optional)

	zones := attrs["zones"].(schema.ListNestedAttribute)
	assert.True(t, zones.Computed)
	zoneAttrs := zones.NestedObject.Attributes
	assert.True(t, zoneAttrs["zone_id"].(schema.StringAttribute).Computed)
	assert.True(t, zoneAttrs["zone_name"].(schema.StringAttribute).Computed)
	assert.True(t, zoneAttrs["paused"].(schema.BoolAttribute).Computed)

	resources := zoneAttrs["resources"].(schema.ListNestedAttribute)
	assert.True(t, resources.Computed)
	assert.True(t, resources.NestedObject.Attributes["pay_mode"].(schema.Int64Attribute).Computed)

	nsDetail := zoneAttrs["ns_detail"].(schema.SingleNestedAttribute)
	assert.True(t, nsDetail.Computed)
	assert.True(t, nsDetail.Attributes["is_fake"].(schema.Int64Attribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoZones121701_ReadBasic tests a successful read with one zone and
// asserts every leaf field is read back.
func TestTeoZones121701_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
		if len(request.Filters) != 1 || request.Filters[0] == nil || request.Filters[0].Name == nil || *request.Filters[0].Name != "zone-name" {
			t.Errorf("expected filters to be passed to the API request, got %v", request.Filters)
		}
		if request.Filters[0].Values == nil || len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "example.com" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}
		if request.Order == nil || *request.Order != "zone-name" {
			t.Errorf("expected order to be passed to the API request, got %v", request.Order)
		}
		if request.Direction == nil || *request.Direction != "asc" {
			t.Errorf("expected direction to be passed to the API request, got %v", request.Direction)
		}

		return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{
			TotalCount: teoZones121701Int64(1),
			Zones: []*teov20220901.Zone{
				{
					ZoneId:        teoZones121701Str("zone-12345"),
					ZoneName:      teoZones121701Str("example.com"),
					AliasZoneName: teoZones121701Str("zone-example"),
					Area:          teoZones121701Str("overseas"),
					Type:          teoZones121701Str("full"),
					Tags: []*teov20220901.Tag{
						{
							TagKey:   teoZones121701Str("business"),
							TagValue: teoZones121701Str("video"),
						},
					},
					Resources: []*teov20220901.Resource{
						{
							Id:            teoZones121701Str("edgeone-12345"),
							PayMode:       teoZones121701Int64(0),
							CreateTime:    teoZones121701Str("2024-08-03T12:00:00+08:00"),
							EnableTime:    teoZones121701Str("2024-08-03T12:00:00+08:00"),
							ExpireTime:    teoZones121701Str("2024-09-03T12:00:00+08:00"),
							Status:        teoZones121701Str("normal"),
							AutoRenewFlag: teoZones121701Int64(1),
							PlanId:        teoZones121701Str("edgeone-plan-12345"),
							Area:          teoZones121701Str("mainland"),
							Group:         teoZones121701Str("value-added"),
							ZoneNumber:    teoZones121701Int64(1),
							Type:          teoZones121701Str("vodeo"),
							Sv: []*teov20220901.Sv{
								{
									Key:             teoZones121701Str("sv_zone"),
									Value:           teoZones121701Str("1"),
									Pack:            teoZones121701Str("zone"),
									InstanceId:      teoZones121701Str("sid-12345"),
									ProtectionSpecs: teoZones121701Str("cm_30G"),
								},
							},
						},
					},
					NSDetail: &teov20220901.NSDetail{
						CnameSpeedUp:        teoZones121701Str("enabled"),
						IsFake:              teoZones121701Int64(0),
						OriginalNameServers: []*string{teoZones121701Str("ns1.example.com.")},
						NameServers:         []*string{teoZones121701Str("ns1.teodns.com.")},
						VanityNameServers: &teov20220901.VanityNameServers{
							Switch:  teoZones121701Str("on"),
							Servers: []*string{teoZones121701Str("ns1.custom.com")},
						},
						VanityNameServersIps: []*teov20220901.VanityNameServersIps{
							{
								Name: teoZones121701Str("ns1.custom.com"),
								IPv4: teoZones121701Str("1.1.1.1"),
							},
						},
						OwnershipVerification: &teov20220901.OwnershipVerification{
							DnsVerification: &teov20220901.DnsVerification{
								Subdomain:   teoZones121701Str("edgeonereclaim"),
								RecordType:  teoZones121701Str("TXT"),
								RecordValue: teoZones121701Str("reclaim-12345"),
							},
							FileVerification: &teov20220901.FileVerification{
								Path:    teoZones121701Str("/.well-known/teo-verification/12345.txt"),
								Content: teoZones121701Str("verify-content"),
							},
							NsVerification: &teov20220901.NsVerification{
								NameServers: []*string{teoZones121701Str("ns1.qeodns.com.")},
							},
						},
					},
					CNAMEDetail: &teov20220901.CNAMEDetail{
						IsFake: teoZones121701Int64(1),
					},
					DNSPodDetail: &teov20220901.DNSPodDetail{
						IsFake: teoZones121701Int64(0),
					},
					CreatedOn:           teoZones121701Str("2025-03-14T07:32:51Z"),
					ModifiedOn:          teoZones121701Str("2025-03-15T07:32:51Z"),
					Status:              teoZones121701Str("active"),
					CnameStatus:         teoZones121701Str("finished"),
					ActiveStatus:        teoZones121701Str("active"),
					LockStatus:          teoZones121701Str("enable"),
					Paused:              teoZones121701Bool(false),
					IsFake:              teoZones121701Int64(1),
					CnameSpeedUp:        teoZones121701Str("enabled"),
					OriginalNameServers: []*string{teoZones121701Str("ns1.old.com.")},
					NameServers:         []*string{teoZones121701Str("ns1.new.com.")},
					VanityNameServers: &teov20220901.VanityNameServers{
						Switch:  teoZones121701Str("off"),
						Servers: []*string{teoZones121701Str("ns2.custom.com")},
					},
					VanityNameServersIps: []*teov20220901.VanityNameServersIps{
						{
							Name: teoZones121701Str("ns2.custom.com"),
							IPv4: teoZones121701Str("2.2.2.2"),
						},
					},
					WorkModeInfos: []*teov20220901.ConfigGroupWorkModeInfo{
						{
							ConfigGroupType: teoZones121701Str("l7_acceleration"),
							WorkMode:        teoZones121701Str("immediate_effect"),
						},
					},
				},
			},
			RequestId: teoZones121701Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoZones121701DataSource().(*svteo.TeoZones121701DataSource)
	setTeoZones121701Client(ds, client)

	sch := teoZones121701Schema(t)
	raw := buildTeoZones121701RawValue(true, "zone-name", "asc")
	req := newTeoZones121701ReadRequest(sch, raw)
	resp := newTeoZones121701ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoZones121701DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-name", result.Order.ValueString())
	assert.Equal(t, "asc", result.Direction.ValueString())

	assert.False(t, result.Zones.IsNull())

	var items []svteo.TeoZones121701ZoneModel
	resp.Diagnostics.Append(result.Zones.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	zone := items[0]
	assert.Equal(t, "zone-12345", zone.ZoneId.ValueString())
	assert.Equal(t, "example.com", zone.ZoneName.ValueString())
	assert.Equal(t, "zone-example", zone.AliasZoneName.ValueString())
	assert.Equal(t, "overseas", zone.Area.ValueString())
	assert.Equal(t, "full", zone.Type.ValueString())
	assert.Equal(t, "2025-03-14T07:32:51Z", zone.CreatedOn.ValueString())
	assert.Equal(t, "2025-03-15T07:32:51Z", zone.ModifiedOn.ValueString())
	assert.Equal(t, "active", zone.Status.ValueString())
	assert.Equal(t, "finished", zone.CnameStatus.ValueString())
	assert.Equal(t, "active", zone.ActiveStatus.ValueString())
	assert.Equal(t, "enable", zone.LockStatus.ValueString())
	assert.False(t, zone.Paused.ValueBool())
	assert.Equal(t, int64(1), zone.IsFake.ValueInt64())
	assert.Equal(t, "enabled", zone.CnameSpeedUp.ValueString())

	var originalNameServers []string
	resp.Diagnostics.Append(zone.OriginalNameServers.ElementsAs(context.Background(), &originalNameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.old.com."}, originalNameServers)

	var nameServers []string
	resp.Diagnostics.Append(zone.NameServers.ElementsAs(context.Background(), &nameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.new.com."}, nameServers)

	var tags []svteo.TeoZones121701TagModel
	resp.Diagnostics.Append(zone.Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "business", tags[0].TagKey.ValueString())
	assert.Equal(t, "video", tags[0].TagValue.ValueString())

	var resources []svteo.TeoZones121701ResourceModel
	resp.Diagnostics.Append(zone.Resources.ElementsAs(context.Background(), &resources, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, resources, 1)
	assert.Equal(t, "edgeone-12345", resources[0].Id.ValueString())
	assert.Equal(t, int64(0), resources[0].PayMode.ValueInt64())
	assert.Equal(t, "normal", resources[0].Status.ValueString())
	assert.Equal(t, int64(1), resources[0].AutoRenewFlag.ValueInt64())
	assert.Equal(t, "value-added", resources[0].Group.ValueString())
	assert.Equal(t, int64(1), resources[0].ZoneNumber.ValueInt64())

	var svs []svteo.TeoZones121701SvModel
	resp.Diagnostics.Append(resources[0].Sv.ElementsAs(context.Background(), &svs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, svs, 1)
	assert.Equal(t, "sv_zone", svs[0].Key.ValueString())
	assert.Equal(t, "zone", svs[0].Pack.ValueString())
	assert.Equal(t, "sid-12345", svs[0].InstanceId.ValueString())
	assert.Equal(t, "cm_30G", svs[0].ProtectionSpecs.ValueString())

	var nsDetail svteo.TeoZones121701NSDetailModel
	resp.Diagnostics.Append(zone.NSDetail.As(context.Background(), &nsDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "enabled", nsDetail.CnameSpeedUp.ValueString())
	assert.Equal(t, int64(0), nsDetail.IsFake.ValueInt64())

	var nsNameServers []string
	resp.Diagnostics.Append(nsDetail.NameServers.ElementsAs(context.Background(), &nsNameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.teodns.com."}, nsNameServers)

	var nsVanityServers svteo.TeoZones121701VanityNameServersModel
	resp.Diagnostics.Append(nsDetail.VanityNameServers.As(context.Background(), &nsVanityServers, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "on", nsVanityServers.Switch.ValueString())

	var vanityNameServersIps []svteo.TeoZones121701VanityNameServersIpsModel
	resp.Diagnostics.Append(nsDetail.VanityNameServersIps.ElementsAs(context.Background(), &vanityNameServersIps, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, vanityNameServersIps, 1)
	assert.Equal(t, "ns1.custom.com", vanityNameServersIps[0].Name.ValueString())
	assert.Equal(t, "1.1.1.1", vanityNameServersIps[0].IPv4.ValueString())

	var ownershipVerification svteo.TeoZones121701OwnershipVerificationModel
	resp.Diagnostics.Append(nsDetail.OwnershipVerification.As(context.Background(), &ownershipVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var dnsVerification svteo.TeoZones121701DnsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.DnsVerification.As(context.Background(), &dnsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "edgeonereclaim", dnsVerification.Subdomain.ValueString())
	assert.Equal(t, "TXT", dnsVerification.RecordType.ValueString())
	assert.Equal(t, "reclaim-12345", dnsVerification.RecordValue.ValueString())

	var fileVerification svteo.TeoZones121701FileVerificationModel
	resp.Diagnostics.Append(ownershipVerification.FileVerification.As(context.Background(), &fileVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "/.well-known/teo-verification/12345.txt", fileVerification.Path.ValueString())
	assert.Equal(t, "verify-content", fileVerification.Content.ValueString())

	var nsVerification svteo.TeoZones121701NsVerificationModel
	resp.Diagnostics.Append(ownershipVerification.NsVerification.As(context.Background(), &nsVerification, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	var nsVerificationNameServers []string
	resp.Diagnostics.Append(nsVerification.NameServers.ElementsAs(context.Background(), &nsVerificationNameServers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"ns1.qeodns.com."}, nsVerificationNameServers)

	var cnameDetail svteo.TeoZones121701CNAMEDetailModel
	resp.Diagnostics.Append(zone.CNAMEDetail.As(context.Background(), &cnameDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(1), cnameDetail.IsFake.ValueInt64())

	var dnspodDetail svteo.TeoZones121701DNSPodDetailModel
	resp.Diagnostics.Append(zone.DNSPodDetail.As(context.Background(), &dnspodDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(0), dnspodDetail.IsFake.ValueInt64())

	var workModeInfos []svteo.TeoZones121701WorkModeInfoModel
	resp.Diagnostics.Append(zone.WorkModeInfos.ElementsAs(context.Background(), &workModeInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, workModeInfos, 1)
	assert.Equal(t, "l7_acceleration", workModeInfos[0].ConfigGroupType.ValueString())
	assert.Equal(t, "immediate_effect", workModeInfos[0].WorkMode.ValueString())
}

// TestTeoZones121701_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestTeoZones121701_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
		if request.Filters != nil {
			t.Errorf("expected no filter to be sent, got %v", request.Filters)
		}
		if request.Order != nil {
			t.Errorf("expected no order to be sent, got %v", request.Order)
		}
		if request.Direction != nil {
			t.Errorf("expected no direction to be sent, got %v", request.Direction)
		}

		return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{}}, nil
	})

	ds := svteo.NewTeoZones121701DataSource().(*svteo.TeoZones121701DataSource)
	setTeoZones121701Client(ds, client)

	sch := teoZones121701Schema(t)
	raw := buildTeoZones121701RawValueNoFilters()
	req := newTeoZones121701ReadRequest(sch, raw)
	resp := newTeoZones121701ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoZones121701DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Zones.IsNull())

	var items []svteo.TeoZones121701ZoneModel
	resp.Diagnostics.Append(result.Zones.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoZones121701_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTeoZones121701_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoZones121701DataSource().(*svteo.TeoZones121701DataSource)
	setTeoZones121701Client(ds, client)

	sch := teoZones121701Schema(t)
	raw := buildTeoZones121701RawValueNoFilters()
	req := newTeoZones121701ReadRequest(sch, raw)
	resp := newTeoZones121701ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoZones121701Service_ReadAllPages verifies that the service layer loops
// through every page and returns the complete set (the total count stays
// internal).
func TestTeoZones121701Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeZones", func(request *teov20220901.DescribeZonesRequest) (*teov20220901.DescribeZonesResponse, error) {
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
			zones := make([]*teov20220901.Zone, 0, 100)
			for i := 0; i < 100; i++ {
				zones = append(zones, &teov20220901.Zone{
					ZoneId:   teoZones121701Str(fmt.Sprintf("zone-page1-%d", i)),
					ZoneName: teoZones121701Str(fmt.Sprintf("page1-%d.example.com", i)),
				})
			}

			return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{
				TotalCount: teoZones121701Int64(101),
				Zones:      zones,
				RequestId:  teoZones121701Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeZonesResponse{Response: &teov20220901.DescribeZonesResponseParams{
				TotalCount: teoZones121701Int64(101),
				Zones: []*teov20220901.Zone{
					{
						ZoneId:   teoZones121701Str("zone-page2-0"),
						ZoneName: teoZones121701Str("page2-0.example.com"),
					},
				},
				RequestId: teoZones121701Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeZonesResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeZonesRequest := teov20220901.NewDescribeZonesRequest()
	describeZonesRequest.Order = teoZones121701Str("zone-name")

	zones, err := service.DescribeTeoZones(context.Background(), describeZonesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(zones) != 101 {
		t.Fatalf("expected 101 zones across pages, got %d", len(zones))
	}
	if zones[0].ZoneId == nil || *zones[0].ZoneId != "zone-page1-0" {
		t.Errorf("unexpected first zone id: %v", zones[0].ZoneId)
	}
	if zones[100].ZoneId == nil || *zones[100].ZoneId != "zone-page2-0" {
		t.Errorf("unexpected last zone id: %v", zones[100].ZoneId)
	}
}
