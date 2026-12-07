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

func albTargetGroupsStr(s string) *string { return &s }
func albTargetGroupsBool(v bool) *bool    { return &v }
func albTargetGroupsInt64(v int64) *int64 { return &v }
func albTargetGroupsUint64(v uint64) *uint64 {
	return &v
}

func albTargetGroupsSchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbTargetGroupsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albTargetGroupsRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func albTargetGroupsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":               tftypes.String,
			"filters":          tftypes.List{ElementType: albTargetGroupsFilterType()},
			"target_group_ids": tftypes.List{ElementType: tftypes.String},
			"target_groups":    tftypes.List{ElementType: albTargetGroupsItemType()},
		},
	}
}

// albTargetGroupsFilterType builds the tftypes.Object type for a filters
// element.
func albTargetGroupsFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// albTargetGroupsHealthCheckConfigType builds the tftypes.Object type for the
// health_check_config attribute.
func albTargetGroupsHealthCheckConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"health_check_enabled":             tftypes.Bool,
			"health_check_codes":               tftypes.List{ElementType: tftypes.String},
			"health_check_healthy_threshold":   tftypes.Number,
			"health_check_host":                tftypes.String,
			"health_check_http_version":        tftypes.String,
			"health_check_interval":            tftypes.Number,
			"health_check_method":              tftypes.String,
			"health_check_path":                tftypes.String,
			"health_check_port":                tftypes.Number,
			"health_check_protocol":            tftypes.String,
			"health_check_timeout":             tftypes.Number,
			"health_check_unhealthy_threshold": tftypes.Number,
		},
	}
}

// albTargetGroupsStickySessionConfigType builds the tftypes.Object type for
// the sticky_session_config attribute.
func albTargetGroupsStickySessionConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"sticky_session_enabled": tftypes.Bool,
			"cookie":                 tftypes.String,
			"cookie_timeout":         tftypes.Number,
			"sticky_session_type":    tftypes.String,
		},
	}
}

// albTargetGroupsTagType builds the tftypes.Object type for a tags element.
func albTargetGroupsTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// albTargetGroupsItemType builds the tftypes.Object type for a target_groups
// element.
func albTargetGroupsItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"create_time":                  tftypes.String,
			"health_check_config":          albTargetGroupsHealthCheckConfigType(),
			"keepalive_enabled":            tftypes.Bool,
			"protocol":                     tftypes.String,
			"related_load_balancers_count": tftypes.Number,
			"scheduler_algorithm":          tftypes.String,
			"sticky_session_config":        albTargetGroupsStickySessionConfigType(),
			"tags":                         tftypes.List{ElementType: albTargetGroupsTagType()},
			"target_group_id":              tftypes.String,
			"target_group_name":            tftypes.String,
			"target_group_status":          tftypes.String,
			"target_type":                  tftypes.String,
			"vpc_id":                       tftypes.String,
		},
	}
}

// buildAlbTargetGroupsRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildAlbTargetGroupsRawValue(filters tftypes.Value, targetGroupIds tftypes.Value) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, nil),
		"filters":          filters,
		"target_group_ids": targetGroupIds,
		"target_groups":    tftypes.NewValue(tftypes.List{ElementType: albTargetGroupsItemType()}, nil),
	}

	return tftypes.NewValue(albTargetGroupsRootType(), attrs)
}

// setAlbTargetGroupsClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setAlbTargetGroupsClient(d *svalb.AlbTargetGroupsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbTargetGroupsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbTargetGroupsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbTargetGroups_MetadataAndSchema validates metadata and schema
// definition.
func TestAlbTargetGroups_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbTargetGroupsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_target_groups", metaResp.TypeName)

	sch := albTargetGroupsSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["target_group_ids"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["target_groups"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
	assert.NotContains(t, attrs, "max_results")
	assert.NotContains(t, attrs, "next_token")
}

// TestAlbTargetGroups_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestAlbTargetGroups_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroups", func(request *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		if len(request.Filters) != 1 {
			t.Errorf("expected one filter to be passed to the API request, got %d", len(request.Filters))
		} else {
			if request.Filters[0].Name == nil || *request.Filters[0].Name != "TargetGroupName" {
				t.Errorf("unexpected filter name: %v", request.Filters[0].Name)
			}
			if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "tf-test" {
				t.Errorf("unexpected filter values: %v", request.Filters[0].Values)
			}
		}

		if len(request.TargetGroupIds) != 1 || request.TargetGroupIds[0] == nil || *request.TargetGroupIds[0] != "lbtg-12345abc" {
			t.Errorf("unexpected target group ids: %v", request.TargetGroupIds)
		}

		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
			TargetGroups: []*albv20251030.TargetGroupOutput{
				{
					CreateTime: albTargetGroupsStr("2025-01-01T08:30:00+08:00"),
					HealthCheckConfig: &albv20251030.HealthCheckConfig{
						HealthCheckEnabled:            albTargetGroupsBool(true),
						HealthCheckCodes:              []*string{albTargetGroupsStr("http_2xx")},
						HealthCheckHealthyThreshold:   albTargetGroupsUint64(3),
						HealthCheckHost:               albTargetGroupsStr("check.example.com"),
						HealthCheckHttpVersion:        albTargetGroupsStr("HTTP1.1"),
						HealthCheckInterval:           albTargetGroupsUint64(5),
						HealthCheckMethod:             albTargetGroupsStr("HEAD"),
						HealthCheckPath:               albTargetGroupsStr("/"),
						HealthCheckPort:               albTargetGroupsUint64(80),
						HealthCheckProtocol:           albTargetGroupsStr("HTTP"),
						HealthCheckTimeout:            albTargetGroupsUint64(2),
						HealthCheckUnhealthyThreshold: albTargetGroupsUint64(2),
					},
					KeepaliveEnabled:          albTargetGroupsBool(true),
					Protocol:                  albTargetGroupsStr("HTTP"),
					RelatedLoadBalancersCount: albTargetGroupsInt64(1),
					SchedulerAlgorithm:        albTargetGroupsStr("WRR"),
					StickySessionConfig: &albv20251030.StickySessionConfig{
						StickySessionEnabled: albTargetGroupsBool(true),
						Cookie:               albTargetGroupsStr("tf_test_cookie"),
						CookieTimeout:        albTargetGroupsInt64(1000),
						StickySessionType:    albTargetGroupsStr("Insert"),
					},
					Tags: []*albv20251030.TagInfo{
						{TagKey: albTargetGroupsStr("tf-key"), TagValue: albTargetGroupsStr("tf-value")},
					},
					TargetGroupId:     albTargetGroupsStr("lbtg-12345abc"),
					TargetGroupName:   albTargetGroupsStr("tf-test"),
					TargetGroupStatus: albTargetGroupsStr("Active"),
					TargetType:        albTargetGroupsStr("Instance"),
					VpcId:             albTargetGroupsStr("vpc-12345abc"),
				},
			},
			RequestId: albTargetGroupsStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbTargetGroupsDataSource().(*svalb.AlbTargetGroupsDataSource)
	setAlbTargetGroupsClient(ds, client)

	sch := albTargetGroupsSchema(t)
	filters := tftypes.NewValue(tftypes.List{ElementType: albTargetGroupsFilterType()}, []tftypes.Value{
		tftypes.NewValue(albTargetGroupsFilterType(), map[string]tftypes.Value{
			"name":   tftypes.NewValue(tftypes.String, "TargetGroupName"),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-test")}),
		}),
	})
	targetGroupIds := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
		tftypes.NewValue(tftypes.String, "lbtg-12345abc"),
	})

	raw := buildAlbTargetGroupsRawValue(filters, targetGroupIds)
	req := newAlbTargetGroupsReadRequest(sch, raw)
	resp := newAlbTargetGroupsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbTargetGroupsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.TargetGroups.IsNull())

	var items []svalb.AlbTargetGroupItemModel
	resp.Diagnostics.Append(result.TargetGroups.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "2025-01-01T08:30:00+08:00", items[0].CreateTime.ValueString())
	assert.True(t, items[0].KeepaliveEnabled.ValueBool())
	assert.Equal(t, "HTTP", items[0].Protocol.ValueString())
	assert.Equal(t, int64(1), items[0].RelatedLoadBalancersCount.ValueInt64())
	assert.Equal(t, "WRR", items[0].SchedulerAlgorithm.ValueString())
	assert.Equal(t, "lbtg-12345abc", items[0].TargetGroupId.ValueString())
	assert.Equal(t, "tf-test", items[0].TargetGroupName.ValueString())
	assert.Equal(t, "Active", items[0].TargetGroupStatus.ValueString())
	assert.Equal(t, "Instance", items[0].TargetType.ValueString())
	assert.Equal(t, "vpc-12345abc", items[0].VpcId.ValueString())

	var healthCheckConfig svalb.AlbTargetGroupHealthCheckConfigModel
	resp.Diagnostics.Append(items[0].HealthCheckConfig.As(context.Background(), &healthCheckConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, healthCheckConfig.HealthCheckEnabled.ValueBool())
	assert.Equal(t, int64(3), healthCheckConfig.HealthCheckHealthyThreshold.ValueInt64())
	assert.Equal(t, "check.example.com", healthCheckConfig.HealthCheckHost.ValueString())
	assert.Equal(t, "HTTP1.1", healthCheckConfig.HealthCheckHttpVersion.ValueString())
	assert.Equal(t, int64(5), healthCheckConfig.HealthCheckInterval.ValueInt64())
	assert.Equal(t, "HEAD", healthCheckConfig.HealthCheckMethod.ValueString())
	assert.Equal(t, "/", healthCheckConfig.HealthCheckPath.ValueString())
	assert.Equal(t, int64(80), healthCheckConfig.HealthCheckPort.ValueInt64())
	assert.Equal(t, "HTTP", healthCheckConfig.HealthCheckProtocol.ValueString())
	assert.Equal(t, int64(2), healthCheckConfig.HealthCheckTimeout.ValueInt64())
	assert.Equal(t, int64(2), healthCheckConfig.HealthCheckUnhealthyThreshold.ValueInt64())

	var healthCheckCodes []string
	resp.Diagnostics.Append(healthCheckConfig.HealthCheckCodes.ElementsAs(context.Background(), &healthCheckCodes, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"http_2xx"}, healthCheckCodes)

	var stickySessionConfig svalb.AlbTargetGroupStickySessionConfigModel
	resp.Diagnostics.Append(items[0].StickySessionConfig.As(context.Background(), &stickySessionConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, stickySessionConfig.StickySessionEnabled.ValueBool())
	assert.Equal(t, "tf_test_cookie", stickySessionConfig.Cookie.ValueString())
	assert.Equal(t, int64(1000), stickySessionConfig.CookieTimeout.ValueInt64())
	assert.Equal(t, "Insert", stickySessionConfig.StickySessionType.ValueString())

	var tags []svalb.AlbTargetGroupTagItemModel
	resp.Diagnostics.Append(items[0].Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "tf-key", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-value", tags[0].TagValue.ValueString())
}

// TestAlbTargetGroups_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestAlbTargetGroups_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroups", func(request *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{}}, nil
	})

	ds := svalb.NewAlbTargetGroupsDataSource().(*svalb.AlbTargetGroupsDataSource)
	setAlbTargetGroupsClient(ds, client)

	sch := albTargetGroupsSchema(t)
	filters := tftypes.NewValue(tftypes.List{ElementType: albTargetGroupsFilterType()}, nil)
	targetGroupIds := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)

	raw := buildAlbTargetGroupsRawValue(filters, targetGroupIds)
	req := newAlbTargetGroupsReadRequest(sch, raw)
	resp := newAlbTargetGroupsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbTargetGroupsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.TargetGroups.IsNull())

	var items []svalb.AlbTargetGroupItemModel
	resp.Diagnostics.Append(result.TargetGroups.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbTargetGroups_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestAlbTargetGroups_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroups", func(request *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbTargetGroupsDataSource().(*svalb.AlbTargetGroupsDataSource)
	setAlbTargetGroupsClient(ds, client)

	sch := albTargetGroupsSchema(t)
	filters := tftypes.NewValue(tftypes.List{ElementType: albTargetGroupsFilterType()}, nil)
	targetGroupIds := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)

	raw := buildAlbTargetGroupsRawValue(filters, targetGroupIds)
	req := newAlbTargetGroupsReadRequest(sch, raw)
	resp := newAlbTargetGroupsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAlbTargetGroupsService_ReadAllPages verifies that the service layer
// follows NextToken through every page and returns the complete set (the
// paging token stays internal).
func TestAlbTargetGroupsService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	callCount := 0
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroups", func(request *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		callCount++
		switch callCount {
		case 1:
			if request.NextToken != nil {
				t.Errorf("expected no NextToken on the first call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
				NextToken: albTargetGroupsStr("page-2-token"),
				TargetGroups: []*albv20251030.TargetGroupOutput{
					{TargetGroupId: albTargetGroupsStr("lbtg-page1aaa")},
				},
				TotalCount: albTargetGroupsInt64(2),
				RequestId:  albTargetGroupsStr("fake-request-id"),
			}}, nil
		case 2:
			if request.NextToken == nil || *request.NextToken != "page-2-token" {
				t.Errorf("expected NextToken page-2-token on the second call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
				TargetGroups: []*albv20251030.TargetGroupOutput{
					{TargetGroupId: albTargetGroupsStr("lbtg-page2bbb")},
				},
				TotalCount: albTargetGroupsInt64(2),
				RequestId:  albTargetGroupsStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &albv20251030.DescribeTargetGroupsResponse{}, nil
		}
	})

	service := svalb.NewAlbService(client)
	describeTargetGroupsRequest := albv20251030.NewDescribeTargetGroupsRequest()

	targetGroups, err := service.DescribeTargetGroups(context.Background(), describeTargetGroupsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(targetGroups) != 2 {
		t.Fatalf("expected 2 target groups across pages, got %d", len(targetGroups))
	}
	if targetGroups[0].TargetGroupId == nil || *targetGroups[0].TargetGroupId != "lbtg-page1aaa" {
		t.Errorf("unexpected first target group id: %v", targetGroups[0].TargetGroupId)
	}
	if targetGroups[1].TargetGroupId == nil || *targetGroups[1].TargetGroupId != "lbtg-page2bbb" {
		t.Errorf("unexpected second target group id: %v", targetGroups[1].TargetGroupId)
	}
}
