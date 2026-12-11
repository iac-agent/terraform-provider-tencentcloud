package alb_test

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

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

func albLoadBalancersStr(s string) *string { return &s }
func albLoadBalancersBool(v bool) *bool    { return &v }

// albLoadBalancersSchema returns the framework data source schema used to
// build the raw config/state value.
func albLoadBalancersSchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbLoadBalancersDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albLoadBalancersRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func albLoadBalancersRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":             tftypes.String,
			"filters":        tftypes.List{ElementType: albLoadBalancersFilterType()},
			"load_balancers": tftypes.List{ElementType: albLoadBalancersItemType()},
		},
	}
}

// albLoadBalancersFilterType builds the tftypes.Object type for a filters
// element.
func albLoadBalancersFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// albLoadBalancersDeletionProtectionType builds the tftypes.Object type for
// the deletion_protection object.
func albLoadBalancersDeletionProtectionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"deletion_protection_enabled": tftypes.Bool,
			"reason":                      tftypes.String,
		},
	}
}

// albLoadBalancersBillingConfigType builds the tftypes.Object type for the
// load_balancer_billing_config object.
func albLoadBalancersBillingConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"charge_type":          tftypes.String,
			"bandwidth_package_id": tftypes.String,
		},
	}
}

// albLoadBalancersOperationLocksItemType builds the tftypes.Object type for a
// load_balancer_operation_locks element.
func albLoadBalancersOperationLocksItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"lock_reason": tftypes.String,
			"lock_type":   tftypes.String,
		},
	}
}

// albLoadBalancersModificationProtectionType builds the tftypes.Object type
// for the modification_protection object.
func albLoadBalancersModificationProtectionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"modification_protection_enabled": tftypes.Bool,
			"operator_uin":                    tftypes.String,
			"reason":                          tftypes.String,
		},
	}
}

// albLoadBalancersTagType builds the tftypes.Object type for a tags element.
func albLoadBalancersTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// albLoadBalancersItemType builds the tftypes.Object type for a
// load_balancers element.
func albLoadBalancersItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"address_ip_version":            tftypes.String,
			"address_type":                  tftypes.String,
			"create_time":                   tftypes.String,
			"deletion_protection":           albLoadBalancersDeletionProtectionType(),
			"domain":                        tftypes.String,
			"load_balancer_billing_config":  albLoadBalancersBillingConfigType(),
			"load_balancer_id":              tftypes.String,
			"load_balancer_name":            tftypes.String,
			"load_balancer_operation_locks": tftypes.List{ElementType: albLoadBalancersOperationLocksItemType()},
			"load_balancer_status":          tftypes.String,
			"modification_protection":       albLoadBalancersModificationProtectionType(),
			"tags":                          tftypes.List{ElementType: albLoadBalancersTagType()},
			"vpc_id":                        tftypes.String,
		},
	}
}

// buildAlbLoadBalancersRawValue builds the raw config value with the given
// query filter; every other attribute is unset (nil).
func buildAlbLoadBalancersRawValue(filterName string) tftypes.Value {
	var filters tftypes.Value
	if filterName == "" {
		filters = tftypes.NewValue(tftypes.List{ElementType: albLoadBalancersFilterType()}, nil)
	} else {
		filter := tftypes.NewValue(albLoadBalancersFilterType(), map[string]tftypes.Value{
			"name":   tftypes.NewValue(tftypes.String, filterName),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "alb-fake1")}),
		})
		filters = tftypes.NewValue(tftypes.List{ElementType: albLoadBalancersFilterType()}, []tftypes.Value{filter})
	}

	attrs := map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, nil),
		"filters":        filters,
		"load_balancers": tftypes.NewValue(tftypes.List{ElementType: albLoadBalancersItemType()}, nil),
	}

	return tftypes.NewValue(albLoadBalancersRootType(), attrs)
}

// setAlbLoadBalancersClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setAlbLoadBalancersClient(d *svalb.AlbLoadBalancersDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbLoadBalancersReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbLoadBalancersReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// fakeAlbLoadBalancersResponse returns a one-item stub response with all leaf
// fields and nested objects populated with obviously fake values.
func fakeAlbLoadBalancersResponse() *albv20251030.DescribeLoadBalancersResponse {
	return &albv20251030.DescribeLoadBalancersResponse{Response: &albv20251030.DescribeLoadBalancersResponseParams{
		LoadBalancers: []*albv20251030.LoadBalancer{
			{
				AddressIpVersion: albLoadBalancersStr("IPv4"),
				AddressType:      albLoadBalancersStr("Internet"),
				CreateTime:       albLoadBalancersStr("2025-01-01T08:30:00+08:00"),
				DeletionProtection: &albv20251030.DeletionProtectionConfig{
					DeletionProtectionEnabled: albLoadBalancersBool(true),
					Reason:                    albLoadBalancersStr("prevent deletion"),
				},
				Domain: albLoadBalancersStr("alb-fake.example.com"),
				LoadBalancerBillingConfig: &albv20251030.LoadBalancerBillingConfig{
					ChargeType:         albLoadBalancersStr("POSTPAID_BY_HOUR"),
					BandwidthPackageId: albLoadBalancersStr("bwp-fake1"),
				},
				LoadBalancerId:   albLoadBalancersStr("alb-fake1"),
				LoadBalancerName: albLoadBalancersStr("tf-test-alb"),
				LoadBalancerOperationLocks: []*albv20251030.LoadBalancerOperationLocksItem{
					{LockReason: albLoadBalancersStr("arrears"), LockType: albLoadBalancersStr("FinancialLocked")},
				},
				LoadBalancerStatus: albLoadBalancersStr("Active"),
				ModificationProtection: &albv20251030.ModificationProtectionInfo{
					ModificationProtectionEnabled: albLoadBalancersBool(false),
					OperatorUin:                   albLoadBalancersStr("1234567890"),
					Reason:                        albLoadBalancersStr("production"),
				},
				Tags: []*albv20251030.TagInfo{
					{TagKey: albLoadBalancersStr("env"), TagValue: albLoadBalancersStr("prod")},
				},
				VpcId: albLoadBalancersStr("vpc-fake1"),
			},
		},
		RequestId: albLoadBalancersStr("fake-request-id"),
	}}
}

// TestAlbLoadBalancers_MetadataAndSchema validates metadata and schema
// definition.
func TestAlbLoadBalancers_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbLoadBalancersDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_load_balancers", metaResp.TypeName)

	sch := albLoadBalancersSchema(t)
	attrs := sch.Attributes

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	filterAttrs := filters.NestedObject.Attributes
	assert.True(t, filterAttrs["name"].(schema.StringAttribute).Required)
	assert.True(t, filterAttrs["values"].(schema.ListAttribute).Required)

	lbs := attrs["load_balancers"].(schema.ListNestedAttribute)
	assert.True(t, lbs.Computed)
	assert.Len(t, lbs.NestedObject.Attributes, 13)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "max_results")
	assert.NotContains(t, attrs, "next_token")
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbLoadBalancers_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestAlbLoadBalancers_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancers", func(request *albv20251030.DescribeLoadBalancersRequest) (*albv20251030.DescribeLoadBalancersResponse, error) {
		if len(request.Filters) != 1 || request.Filters[0].Name == nil || *request.Filters[0].Name != "LoadBalancerName" {
			t.Errorf("expected LoadBalancerName filter to be passed to the API request")
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "alb-fake1" {
			t.Errorf("expected filter value to be passed to the API request")
		}

		return fakeAlbLoadBalancersResponse(), nil
	})

	ds := svalb.NewAlbLoadBalancersDataSource().(*svalb.AlbLoadBalancersDataSource)
	setAlbLoadBalancersClient(ds, client)

	sch := albLoadBalancersSchema(t)
	raw := buildAlbLoadBalancersRawValue("LoadBalancerName")
	req := newAlbLoadBalancersReadRequest(sch, raw)
	resp := newAlbLoadBalancersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbLoadBalancersDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.LoadBalancers.IsNull())

	var items []svalb.AlbLoadBalancersItemModel
	resp.Diagnostics.Append(result.LoadBalancers.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "IPv4", item.AddressIpVersion.ValueString())
	assert.Equal(t, "Internet", item.AddressType.ValueString())
	assert.Equal(t, "2025-01-01T08:30:00+08:00", item.CreateTime.ValueString())
	assert.Equal(t, "alb-fake.example.com", item.Domain.ValueString())
	assert.Equal(t, "alb-fake1", item.LoadBalancerId.ValueString())
	assert.Equal(t, "tf-test-alb", item.LoadBalancerName.ValueString())
	assert.Equal(t, "Active", item.LoadBalancerStatus.ValueString())
	assert.Equal(t, "vpc-fake1", item.VpcId.ValueString())

	var deletionProtection svalb.AlbLoadBalancersDeletionProtectionModel
	resp.Diagnostics.Append(item.DeletionProtection.As(context.Background(), &deletionProtection, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, deletionProtection.DeletionProtectionEnabled.ValueBool())
	assert.Equal(t, "prevent deletion", deletionProtection.Reason.ValueString())

	var billing svalb.AlbLoadBalancersBillingConfigModel
	resp.Diagnostics.Append(item.LoadBalancerBillingConfig.As(context.Background(), &billing, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "POSTPAID_BY_HOUR", billing.ChargeType.ValueString())
	assert.Equal(t, "bwp-fake1", billing.BandwidthPackageId.ValueString())

	var protection svalb.AlbLoadBalancersModificationProtectionModel
	resp.Diagnostics.Append(item.ModificationProtection.As(context.Background(), &protection, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.False(t, protection.ModificationProtectionEnabled.ValueBool())
	assert.Equal(t, "1234567890", protection.OperatorUin.ValueString())
	assert.Equal(t, "production", protection.Reason.ValueString())

	var locks []svalb.AlbLoadBalancersOperationLocksItemModel
	resp.Diagnostics.Append(item.LoadBalancerOperationLocks.ElementsAs(context.Background(), &locks, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, locks, 1)
	assert.Equal(t, "arrears", locks[0].LockReason.ValueString())
	assert.Equal(t, "FinancialLocked", locks[0].LockType.ValueString())

	var tags []svalb.AlbLoadBalancersTagModel
	resp.Diagnostics.Append(item.Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "prod", tags[0].TagValue.ValueString())
}

// TestAlbLoadBalancers_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestAlbLoadBalancers_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancers", func(request *albv20251030.DescribeLoadBalancersRequest) (*albv20251030.DescribeLoadBalancersResponse, error) {
		return &albv20251030.DescribeLoadBalancersResponse{Response: &albv20251030.DescribeLoadBalancersResponseParams{}}, nil
	})

	ds := svalb.NewAlbLoadBalancersDataSource().(*svalb.AlbLoadBalancersDataSource)
	setAlbLoadBalancersClient(ds, client)

	sch := albLoadBalancersSchema(t)
	raw := buildAlbLoadBalancersRawValue("")
	req := newAlbLoadBalancersReadRequest(sch, raw)
	resp := newAlbLoadBalancersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbLoadBalancersDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.False(t, result.LoadBalancers.IsNull())

	var items []svalb.AlbLoadBalancersItemModel
	resp.Diagnostics.Append(result.LoadBalancers.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbLoadBalancers_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestAlbLoadBalancers_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancers", func(request *albv20251030.DescribeLoadBalancersRequest) (*albv20251030.DescribeLoadBalancersResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbLoadBalancersDataSource().(*svalb.AlbLoadBalancersDataSource)
	setAlbLoadBalancersClient(ds, client)

	sch := albLoadBalancersSchema(t)
	raw := buildAlbLoadBalancersRawValue("")
	req := newAlbLoadBalancersReadRequest(sch, raw)
	resp := newAlbLoadBalancersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAlbLoadBalancersService_ReadAllPages verifies that the service layer
// loops through every page with the NextToken returned by the API and returns
// the complete set (the total count stays internal).
func TestAlbLoadBalancersService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	callCount := 0
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancers", func(request *albv20251030.DescribeLoadBalancersRequest) (*albv20251030.DescribeLoadBalancersResponse, error) {
		callCount++
		switch callCount {
		case 1:
			if request.NextToken != nil {
				t.Errorf("expected nil NextToken on first call, got %v", *request.NextToken)
			}

			return &albv20251030.DescribeLoadBalancersResponse{Response: &albv20251030.DescribeLoadBalancersResponseParams{
				LoadBalancers: []*albv20251030.LoadBalancer{
					{LoadBalancerId: albLoadBalancersStr("alb-page1-0")},
					{LoadBalancerId: albLoadBalancersStr("alb-page1-1")},
				},
				NextToken: albLoadBalancersStr("token-page2"),
				RequestId: albLoadBalancersStr("fake-request-id"),
			}}, nil
		case 2:
			if request.NextToken == nil || *request.NextToken != "token-page2" {
				t.Errorf("expected NextToken token-page2 on second call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeLoadBalancersResponse{Response: &albv20251030.DescribeLoadBalancersResponseParams{
				LoadBalancers: []*albv20251030.LoadBalancer{
					{LoadBalancerId: albLoadBalancersStr("alb-page2-0")},
				},
				NextToken: albLoadBalancersStr(""),
				RequestId: albLoadBalancersStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &albv20251030.DescribeLoadBalancersResponse{}, nil
		}
	})

	service := svalb.NewAlbService(client)
	describeLoadBalancersRequest := albv20251030.NewDescribeLoadBalancersRequest()

	loadBalancers, err := service.DescribeLoadBalancers(context.Background(), describeLoadBalancersRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(loadBalancers) != 3 {
		t.Fatalf("expected 3 load balancers across pages, got %d", len(loadBalancers))
	}
	if loadBalancers[0].LoadBalancerId == nil || *loadBalancers[0].LoadBalancerId != "alb-page1-0" {
		t.Errorf("unexpected first load balancer id: %v", loadBalancers[0].LoadBalancerId)
	}
	if loadBalancers[2].LoadBalancerId == nil || *loadBalancers[2].LoadBalancerId != "alb-page2-0" {
		t.Errorf("unexpected last load balancer id: %v", loadBalancers[2].LoadBalancerId)
	}
}
