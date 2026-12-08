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

func albRules1208Str(s string) *string { return &s }
func albRules1208Int64(v int64) *int64 { return &v }
func albRules1208Bool(v bool) *bool    { return &v }

func albRules1208Schema(t *testing.T) schema.Schema {
	d := svalb.NewAlbRules1208DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albRules1208RawObject builds a tftypes.Object with the given attribute
// types.
func albRules1208RawObject(attrs map[string]tftypes.Type) tftypes.Object {
	return tftypes.Object{AttributeTypes: attrs}
}

// albRules1208TagType mirrors rules[].tags.
func albRules1208TagType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"tag_key":   tftypes.String,
		"tag_value": tftypes.String,
	})
}

// albRules1208FixedResponseConfigType mirrors
// rules[].actions[].fixed_response_config.
func albRules1208FixedResponseConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"http_code":    tftypes.Number,
		"content":      tftypes.String,
		"content_type": tftypes.String,
	})
}

// albRules1208InsertHeaderConfigType mirrors
// rules[].actions[].insert_header_config.
func albRules1208InsertHeaderConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"key":        tftypes.String,
		"value":      tftypes.String,
		"value_type": tftypes.String,
	})
}

// albRules1208RedirectConfigType mirrors
// rules[].actions[].redirect_config.
func albRules1208RedirectConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"http_code": tftypes.Number,
		"host":      tftypes.String,
		"path":      tftypes.String,
		"port":      tftypes.String,
		"protocol":  tftypes.String,
		"query":     tftypes.String,
	})
}

// albRules1208RemoveHeaderConfigType mirrors
// rules[].actions[].remove_header_config.
func albRules1208RemoveHeaderConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"key": tftypes.String,
	})
}

// albRules1208RewriteConfigType mirrors rules[].actions[].rewrite_config.
func albRules1208RewriteConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"host":  tftypes.String,
		"path":  tftypes.String,
		"query": tftypes.String,
	})
}

// albRules1208TargetGroupType mirrors
// rules[].actions[].target_group_config.target_groups.
func albRules1208TargetGroupType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"target_group_id": tftypes.String,
		"weight":          tftypes.Number,
	})
}

// albRules1208TargetGroupStickySessionType mirrors
// rules[].actions[].target_group_config.target_group_sticky_session.
func albRules1208TargetGroupStickySessionType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"enabled": tftypes.Bool,
		"timeout": tftypes.Number,
	})
}

// albRules1208TargetGroupConfigType mirrors
// rules[].actions[].target_group_config.
func albRules1208TargetGroupConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"target_groups":               tftypes.List{ElementType: albRules1208TargetGroupType()},
		"target_group_sticky_session": albRules1208TargetGroupStickySessionType(),
	})
}

// albRules1208ActionType mirrors rules[].actions.
func albRules1208ActionType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"order":                 tftypes.Number,
		"type":                  tftypes.String,
		"fixed_response_config": albRules1208FixedResponseConfigType(),
		"insert_header_config":  albRules1208InsertHeaderConfigType(),
		"redirect_config":       albRules1208RedirectConfigType(),
		"remove_header_config":  albRules1208RemoveHeaderConfigType(),
		"rewrite_config":        albRules1208RewriteConfigType(),
		"target_group_config":   albRules1208TargetGroupConfigType(),
	})
}

// albRules1208CookieConfigType mirrors rules[].conditions[].cookie_config.
func albRules1208CookieConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"key":   tftypes.String,
		"value": tftypes.String,
	})
}

// albRules1208HeaderConfigType mirrors rules[].conditions[].header_config.
func albRules1208HeaderConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"key":    tftypes.String,
		"values": tftypes.List{ElementType: tftypes.String},
	})
}

// albRules1208QueryStringConfigType mirrors
// rules[].conditions[].query_string_config.
func albRules1208QueryStringConfigType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"key":   tftypes.String,
		"value": tftypes.String,
	})
}

// albRules1208ConditionType mirrors rules[].conditions.
func albRules1208ConditionType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"type":                tftypes.String,
		"cookie_config":       tftypes.List{ElementType: albRules1208CookieConfigType()},
		"header_config":       albRules1208HeaderConfigType(),
		"host_config":         tftypes.List{ElementType: tftypes.String},
		"method_config":       tftypes.List{ElementType: tftypes.String},
		"path_config":         tftypes.List{ElementType: tftypes.String},
		"query_string_config": tftypes.List{ElementType: albRules1208QueryStringConfigType()},
		"source_ip_config":    tftypes.List{ElementType: tftypes.String},
	})
}

// albRules1208RuleType mirrors rules.
func albRules1208RuleType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"actions":     tftypes.List{ElementType: albRules1208ActionType()},
		"conditions":  tftypes.List{ElementType: albRules1208ConditionType()},
		"create_time": tftypes.String,
		"direction":   tftypes.String,
		"modify_time": tftypes.String,
		"priority":    tftypes.Number,
		"rule_id":     tftypes.String,
		"rule_name":   tftypes.String,
		"status":      tftypes.String,
		"tags":        tftypes.List{ElementType: albRules1208TagType()},
	})
}

// albRules1208FilterType mirrors filters.
func albRules1208FilterType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"name":   tftypes.String,
		"values": tftypes.List{ElementType: tftypes.String},
	})
}

// albRules1208RootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func albRules1208RootType() tftypes.Object {
	return albRules1208RawObject(map[string]tftypes.Type{
		"id":               tftypes.String,
		"listener_id":      tftypes.String,
		"load_balancer_id": tftypes.String,
		"filters":          tftypes.List{ElementType: albRules1208FilterType()},
		"rule_ids":         tftypes.List{ElementType: tftypes.String},
		"rules":            tftypes.List{ElementType: albRules1208RuleType()},
	})
}

// buildAlbRules1208RawValue builds the raw config value with the given query
// inputs; the remaining optional attributes are unset (nil).
func buildAlbRules1208RawValue(listenerId, loadBalancerId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, nil),
		"listener_id":      tftypes.NewValue(tftypes.String, listenerId),
		"load_balancer_id": tftypes.NewValue(tftypes.String, loadBalancerId),
		"filters":          tftypes.NewValue(tftypes.List{ElementType: albRules1208FilterType()}, nil),
		"rule_ids":         tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"rules":            tftypes.NewValue(tftypes.List{ElementType: albRules1208RuleType()}, nil),
	}

	return tftypes.NewValue(albRules1208RootType(), attrs)
}

// setAlbRules1208Client injects a mock connectivity client into the data
// source instance via the Configure method.
func setAlbRules1208Client(d *svalb.AlbRules1208DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbRules1208ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbRules1208ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbRules1208_MetadataAndSchema validates metadata and schema definition.
func TestAlbRules1208_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbRules1208DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_rules_1208", metaResp.TypeName)

	sch := albRules1208Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["listener_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["load_balancer_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["rule_ids"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["rules"].(schema.ListNestedAttribute).Computed)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)

	ruleAttrs := attrs["rules"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, ruleAttrs["actions"].(schema.ListNestedAttribute).Computed)
	assert.True(t, ruleAttrs["conditions"].(schema.ListNestedAttribute).Computed)
	assert.True(t, ruleAttrs["tags"].(schema.ListNestedAttribute).Computed)
	assert.True(t, ruleAttrs["priority"].(schema.Int64Attribute).Computed)

	actionAttrs := ruleAttrs["actions"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, actionAttrs["order"].(schema.Int64Attribute).Computed)
	assert.True(t, actionAttrs["fixed_response_config"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, actionAttrs["target_group_config"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "max_results")
	assert.NotContains(t, attrs, "next_token")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbRules1208_ReadBasic tests a successful read with one rule and
// asserts every leaf field is read back.
func TestAlbRules1208_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeRules", func(request *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		if request.ListenerId == nil || *request.ListenerId != "lst-12345678" {
			t.Errorf("expected listener id to be passed to the API request, got %v", request.ListenerId)
		}

		if request.LoadBalancerId == nil || *request.LoadBalancerId != "alb-12345678" {
			t.Errorf("expected load balancer id to be passed to the API request, got %v", request.LoadBalancerId)
		}

		return &albv20251030.DescribeRulesResponse{Response: &albv20251030.DescribeRulesResponseParams{
			Rules: []*albv20251030.RuleOutput{
				{
					Actions: []*albv20251030.RuleAction{
						{
							Order: albRules1208Int64(1),
							Type:  albRules1208Str("FixedResponse"),
							FixedResponseConfig: &albv20251030.FixedResponseInfo{
								HttpCode:    albRules1208Int64(200),
								Content:     albRules1208Str("tf-test-content"),
								ContentType: albRules1208Str("text/plain"),
							},
						},
						{
							Order: albRules1208Int64(2),
							Type:  albRules1208Str("TargetGroup"),
							TargetGroupConfig: &albv20251030.TargetGroupConfig{
								TargetGroups: []*albv20251030.TargetGroupTuple{
									{
										TargetGroupId: albRules1208Str("lbtg-12345678"),
										Weight:        albRules1208Int64(10),
									},
								},
								TargetGroupStickySession: &albv20251030.TargetGroupStickySession{
									Enabled: albRules1208Bool(false),
									Timeout: albRules1208Int64(1000),
								},
							},
						},
					},
					Conditions: []*albv20251030.RuleCondition{
						{
							Type:       albRules1208Str("Host"),
							HostConfig: []*string{albRules1208Str("tf-test.example.com")},
						},
					},
					CreateTime: albRules1208Str("2024-01-01 00:00:00"),
					Direction:  albRules1208Str("Request"),
					ModifyTime: albRules1208Str("2024-01-02 00:00:00"),
					Priority:   albRules1208Int64(5),
					RuleId:     albRules1208Str("rule-12345678"),
					RuleName:   albRules1208Str("tf-test-rule"),
					Status:     albRules1208Str("Active"),
					Tags: []*albv20251030.TagInfo{
						{
							TagKey:   albRules1208Str("tf-test-key"),
							TagValue: albRules1208Str("tf-test-value"),
						},
					},
				},
			},
			RequestId: albRules1208Str("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbRules1208DataSource().(*svalb.AlbRules1208DataSource)
	setAlbRules1208Client(ds, client)

	sch := albRules1208Schema(t)
	raw := buildAlbRules1208RawValue("lst-12345678", "alb-12345678")
	req := newAlbRules1208ReadRequest(sch, raw)
	resp := newAlbRules1208ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbRules1208DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "lst-12345678", result.ListenerId.ValueString())
	assert.Equal(t, "alb-12345678", result.LoadBalancerId.ValueString())
	assert.False(t, result.Rules.IsNull())

	var rules []svalb.AlbRules1208RuleModel
	resp.Diagnostics.Append(result.Rules.ElementsAs(context.Background(), &rules, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, rules, 1)

	assert.Equal(t, "rule-12345678", rules[0].RuleId.ValueString())
	assert.Equal(t, "tf-test-rule", rules[0].RuleName.ValueString())
	assert.Equal(t, "Active", rules[0].Status.ValueString())
	assert.Equal(t, "Request", rules[0].Direction.ValueString())
	assert.Equal(t, int64(5), rules[0].Priority.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", rules[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", rules[0].ModifyTime.ValueString())

	var tags []svalb.AlbRules1208TagModel
	resp.Diagnostics.Append(rules[0].Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "tf-test-key", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-test-value", tags[0].TagValue.ValueString())

	var actions []svalb.AlbRules1208ActionModel
	resp.Diagnostics.Append(rules[0].Actions.ElementsAs(context.Background(), &actions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, actions, 2)
	assert.Equal(t, "FixedResponse", actions[0].Type.ValueString())
	assert.Equal(t, int64(1), actions[0].Order.ValueInt64())

	var fixedResponse svalb.AlbRules1208FixedResponseConfigModel
	resp.Diagnostics.Append(actions[0].FixedResponseConfig.As(context.Background(), &fixedResponse, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(200), fixedResponse.HttpCode.ValueInt64())
	assert.Equal(t, "tf-test-content", fixedResponse.Content.ValueString())
	assert.Equal(t, "text/plain", fixedResponse.ContentType.ValueString())

	assert.True(t, actions[0].InsertHeaderConfig.IsNull())
	assert.True(t, actions[0].RedirectConfig.IsNull())
	assert.True(t, actions[0].RemoveHeaderConfig.IsNull())
	assert.True(t, actions[0].RewriteConfig.IsNull())

	var targetGroupConfig svalb.AlbRules1208TargetGroupConfigModel
	resp.Diagnostics.Append(actions[1].TargetGroupConfig.As(context.Background(), &targetGroupConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var targetGroups []svalb.AlbRules1208TargetGroupModel
	resp.Diagnostics.Append(targetGroupConfig.TargetGroups.ElementsAs(context.Background(), &targetGroups, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, targetGroups, 1)
	assert.Equal(t, "lbtg-12345678", targetGroups[0].TargetGroupId.ValueString())
	assert.Equal(t, int64(10), targetGroups[0].Weight.ValueInt64())

	var stickySession svalb.AlbRules1208TargetGroupStickySessionModel
	resp.Diagnostics.Append(targetGroupConfig.TargetGroupStickySession.As(context.Background(), &stickySession, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.False(t, stickySession.Enabled.ValueBool())
	assert.Equal(t, int64(1000), stickySession.Timeout.ValueInt64())

	var conditions []svalb.AlbRules1208ConditionModel
	resp.Diagnostics.Append(rules[0].Conditions.ElementsAs(context.Background(), &conditions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, conditions, 1)
	assert.Equal(t, "Host", conditions[0].Type.ValueString())

	var hostConfig []string
	resp.Diagnostics.Append(conditions[0].HostConfig.ElementsAs(context.Background(), &hostConfig, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"tf-test.example.com"}, hostConfig)
	assert.True(t, conditions[0].HeaderConfig.IsNull())
}

// TestAlbRules1208_ReadEmpty covers an empty result: a legitimate answer, not
// a failure — the data source must succeed with an empty list.
func TestAlbRules1208_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeRules", func(request *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		return &albv20251030.DescribeRulesResponse{Response: &albv20251030.DescribeRulesResponseParams{}}, nil
	})

	ds := svalb.NewAlbRules1208DataSource().(*svalb.AlbRules1208DataSource)
	setAlbRules1208Client(ds, client)

	sch := albRules1208Schema(t)
	raw := buildAlbRules1208RawValue("lst-empty01", "alb-empty01")
	req := newAlbRules1208ReadRequest(sch, raw)
	resp := newAlbRules1208ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbRules1208DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Rules.IsNull())

	var rules []svalb.AlbRules1208RuleModel
	resp.Diagnostics.Append(result.Rules.ElementsAs(context.Background(), &rules, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, rules, 0)
}

// TestAlbRules1208_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestAlbRules1208_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeRules", func(request *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbRules1208DataSource().(*svalb.AlbRules1208DataSource)
	setAlbRules1208Client(ds, client)

	sch := albRules1208Schema(t)
	raw := buildAlbRules1208RawValue("lst-12345678", "alb-12345678")
	req := newAlbRules1208ReadRequest(sch, raw)
	resp := newAlbRules1208ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAlbRules1208Service_ReadAllPages verifies that the service layer follows
// NextToken until the last page and returns the complete set.
func TestAlbRules1208Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	callCount := 0
	patches.ApplyMethodFunc(albClient, "DescribeRules", func(request *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		callCount++
		if request.MaxResults == nil || *request.MaxResults != 100 {
			t.Errorf("expected MaxResults 100 on call %d, got %v", callCount, request.MaxResults)
		}

		switch callCount {
		case 1:
			if request.NextToken != nil {
				t.Errorf("expected no NextToken on the first call, got %v", *request.NextToken)
			}

			rules := make([]*albv20251030.RuleOutput, 0, 100)
			for i := 0; i < 100; i++ {
				rules = append(rules, &albv20251030.RuleOutput{
					RuleId: albRules1208Str(fmt.Sprintf("rule-page1-%d", i)),
				})
			}

			return &albv20251030.DescribeRulesResponse{Response: &albv20251030.DescribeRulesResponseParams{
				NextToken:  albRules1208Str("fake-next-token"),
				Rules:      rules,
				TotalCount: albRules1208Int64(101),
				RequestId:  albRules1208Str("fake-request-id"),
			}}, nil
		case 2:
			if request.NextToken == nil || *request.NextToken != "fake-next-token" {
				t.Errorf("expected the NextToken from the first page on the second call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeRulesResponse{Response: &albv20251030.DescribeRulesResponseParams{
				Rules: []*albv20251030.RuleOutput{
					{RuleId: albRules1208Str("rule-page2-0")},
				},
				TotalCount: albRules1208Int64(101),
				RequestId:  albRules1208Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &albv20251030.DescribeRulesResponse{}, nil
		}
	})

	service := svalb.NewAlbService(client)
	describeRulesRequest := albv20251030.NewDescribeRulesRequest()
	describeRulesRequest.ListenerId = albRules1208Str("lst-12345678")
	describeRulesRequest.LoadBalancerId = albRules1208Str("alb-12345678")

	rules, err := service.DescribeAlbRules(context.Background(), describeRulesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(rules) != 101 {
		t.Fatalf("expected 101 rules across pages, got %d", len(rules))
	}

	if rules[0] == nil || rules[0].RuleId == nil || *rules[0].RuleId != "rule-page1-0" {
		t.Errorf("unexpected first rule id: %v", rules[0].RuleId)
	}

	if rules[100] == nil || rules[100].RuleId == nil || *rules[100].RuleId != "rule-page2-0" {
		t.Errorf("unexpected last rule id: %v", rules[100].RuleId)
	}
}
