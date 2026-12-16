package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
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

func teoL7AccRules121601Str(s string) *string { return &s }

func teoL7AccRules121601Int64(v int64) *int64 { return &v }

// teoL7AccRules121601Schema returns the framework data source schema used to
// build the raw config/state value.
func teoL7AccRules121601Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoL7AccRules121601DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

func teoL7AccRules121601RootType(t *testing.T, sch schema.Schema) tftypes.Object {
	t.Helper()

	rootType, ok := sch.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("expected object root type, got %T", sch.Type().TerraformType(context.Background()))
	}

	return rootType
}

func teoL7AccRules121601ConfigValue(t *testing.T, sch schema.Schema, zoneId string, filterName string, filterValues []string) tftypes.Value {
	t.Helper()

	rootType := teoL7AccRules121601RootType(t, sch)
	attrs := make(map[string]tftypes.Value, len(rootType.AttributeTypes))
	for name, attrType := range rootType.AttributeTypes {
		attrs[name] = tftypes.NewValue(attrType, nil)
	}
	attrs["zone_id"] = tftypes.NewValue(tftypes.String, zoneId)

	if filterName != "" {
		filtersType, ok := rootType.AttributeTypes["filters"].(tftypes.List)
		if !ok {
			t.Fatalf("filters attribute must be a list, got %T", rootType.AttributeTypes["filters"])
		}
		filterType, ok := filtersType.ElementType.(tftypes.Object)
		if !ok {
			t.Fatalf("filters element must be an object, got %T", filtersType.ElementType)
		}
		values := make([]tftypes.Value, 0, len(filterValues))
		for _, v := range filterValues {
			values = append(values, tftypes.NewValue(tftypes.String, v))
		}
		filter := tftypes.NewValue(filterType, map[string]tftypes.Value{
			"name":   tftypes.NewValue(tftypes.String, filterName),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, values),
		})
		attrs["filters"] = tftypes.NewValue(filtersType, []tftypes.Value{filter})
	}

	return tftypes.NewValue(rootType, attrs)
}

func setTeoL7AccRules121601Client(d *svteo.TeoL7AccRules121601DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoL7AccRules121601ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoL7AccRules121601ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

func teoL7AccRules121601ObjectAttrs(t *testing.T, value attr.Value) map[string]attr.Value {
	t.Helper()

	obj, ok := value.(types.Object)
	if !ok {
		t.Fatalf("expected object value, got %T", value)
	}

	return obj.Attributes()
}

func teoL7AccRules121601ListElement(t *testing.T, value attr.Value, index int) attr.Value {
	t.Helper()

	list, ok := value.(types.List)
	if !ok {
		t.Fatalf("expected list value, got %T", value)
	}
	elems := list.Elements()
	if index < 0 || index >= len(elems) {
		t.Fatalf("list index %d out of range (len %d)", index, len(elems))
	}

	return elems[index]
}

func teoL7AccRules121601StringList(l types.List) []string {
	elems := l.Elements()
	out := make([]string, 0, len(elems))
	for _, e := range elems {
		out = append(out, e.(types.String).ValueString())
	}

	return out
}

// TestTeoL7AccRules121601_MetadataAndSchema validates metadata and schema.
func TestTeoL7AccRules121601_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoL7AccRules121601DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_l7_acc_rules_1216_01", metaResp.TypeName)

	sch := teoL7AccRules121601Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)

	rules := attrs["rules"].(schema.ListNestedAttribute)
	assert.True(t, rules.Computed)
	ruleAttrs := rules.NestedObject.Attributes
	assert.True(t, ruleAttrs["status"].(schema.StringAttribute).Computed)
	assert.True(t, ruleAttrs["rule_id"].(schema.StringAttribute).Computed)
	assert.True(t, ruleAttrs["rule_name"].(schema.StringAttribute).Computed)
	assert.True(t, ruleAttrs["rule_priority"].(schema.Int64Attribute).Computed)

	branches := ruleAttrs["branches"].(schema.ListNestedAttribute)
	branchAttrs := branches.NestedObject.Attributes
	assert.True(t, branchAttrs["condition"].(schema.StringAttribute).Computed)
	actions := branchAttrs["actions"].(schema.ListNestedAttribute)
	actionAttrs := actions.NestedObject.Attributes
	assert.True(t, actionAttrs["name"].(schema.StringAttribute).Computed)
	assert.True(t, actionAttrs["cache_parameters"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, actionAttrs["site_failover_parameters"].(schema.SingleNestedAttribute).Computed)

	subRules := branchAttrs["sub_rules"].(schema.ListNestedAttribute)
	subRuleAttrs := subRules.NestedObject.Attributes
	assert.True(t, subRuleAttrs["description"].(schema.ListAttribute).Computed)
	assert.True(t, subRuleAttrs["branches"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
	assert.NotContains(t, attrs, "request_id")
}

// TestTeoL7AccRules121601_ReadBasic tests a successful read with one rule and
// asserts the request mapping and the nested response fields are read back.
func TestTeoL7AccRules121601_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL7AccRules", func(request *teov20220901.DescribeL7AccRulesRequest) (*teov20220901.DescribeL7AccRulesResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected one filter to be passed to the API request, got %v", request.Filters)
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "rule-id" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "rule-12345" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		return &teov20220901.DescribeL7AccRulesResponse{Response: &teov20220901.DescribeL7AccRulesResponseParams{
			TotalCount: teoL7AccRules121601Int64(1),
			Rules: []*teov20220901.RuleEngineItem{
				{
					Status:       teoL7AccRules121601Str("enable"),
					RuleId:       teoL7AccRules121601Str("rule-12345"),
					RuleName:     teoL7AccRules121601Str("tf-example-rule"),
					Description:  []*string{teoL7AccRules121601Str("note-a"), teoL7AccRules121601Str("note-b")},
					RulePriority: teoL7AccRules121601Int64(1),
					CustomVariables: []*teov20220901.CustomVariable{
						{
							Name:         teoL7AccRules121601Str("user.rule.sample"),
							InitialValue: teoL7AccRules121601Str("init"),
							Description:  teoL7AccRules121601Str("custom var"),
						},
					},
					CustomVariableOperations: []*teov20220901.CustomVariableOperation{
						{
							Description: []*string{teoL7AccRules121601Str("op note")},
							Branches: []*teov20220901.CustomVariableOperationRuleBranch{
								{
									Condition: teoL7AccRules121601Str("${http.request.uri} == \"/foo\""),
									Actions: []*teov20220901.CustomVariableOperationRuleAction{
										{
											Name: teoL7AccRules121601Str("Set"),
											SetParameters: &teov20220901.SetParameters{
												Name:  teoL7AccRules121601Str("user.rule.sample"),
												Value: teoL7AccRules121601Str("value"),
											},
										},
									},
									SubRules: []*teov20220901.CustomVariableOperationSubRule{
										{
											Description: []*string{teoL7AccRules121601Str("sub op note")},
											Branches: []*teov20220901.CustomVariableOperationRuleBranch{
												{
													Condition: teoL7AccRules121601Str("${http.request.uri} == \"/bar\""),
													Actions: []*teov20220901.CustomVariableOperationRuleAction{
														{
															Name: teoL7AccRules121601Str("Set"),
															SetParameters: &teov20220901.SetParameters{
																Name:  teoL7AccRules121601Str("user.rule.nested"),
																Value: teoL7AccRules121601Str("nested"),
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
					Branches: []*teov20220901.RuleBranch{
						{
							Condition: teoL7AccRules121601Str("${http.request.uri} == \"/cache\""),
							Actions: []*teov20220901.RuleEngineAction{
								{
									Name: teoL7AccRules121601Str("Cache"),
									CacheParameters: &teov20220901.CacheParameters{
										FollowOrigin: &teov20220901.FollowOrigin{
											Switch:               teoL7AccRules121601Str("on"),
											DefaultCache:         teoL7AccRules121601Str("on"),
											DefaultCacheStrategy: teoL7AccRules121601Str("off"),
											DefaultCacheTime:     teoL7AccRules121601Int64(600),
										},
									},
								},
								{
									Name:           teoL7AccRules121601Str("QUIC"),
									QUICParameters: &teov20220901.QUICParameters{Switch: teoL7AccRules121601Str("on")},
								},
								{
									Name: teoL7AccRules121601Str("SiteFailover"),
									SiteFailoverParameters: &teov20220901.SiteFailoverParameters{
										SiteFailoverStatusCodes: []*int64{teoL7AccRules121601Int64(500), teoL7AccRules121601Int64(502)},
										SiteFailoverParams: []*teov20220901.SiteFailover{
											{
												Mode:           teoL7AccRules121601Str("FailoverToHost"),
												Origin:         teoL7AccRules121601Str("origin.example.com"),
												OriginProtocol: teoL7AccRules121601Str("https"),
												StatusCode:     teoL7AccRules121601Int64(503),
											},
										},
									},
								},
							},
							SubRules: []*teov20220901.RuleEngineSubRule{
								{
									Description: []*string{teoL7AccRules121601Str("sub note")},
									Branches: []*teov20220901.RuleBranch{
										{
											Condition: teoL7AccRules121601Str("${http.request.uri} == \"/sub\""),
											Actions: []*teov20220901.RuleEngineAction{
												{
													Name: teoL7AccRules121601Str("HSTS"),
													HSTSParameters: &teov20220901.HSTSParameters{
														Switch:            teoL7AccRules121601Str("on"),
														Timeout:           teoL7AccRules121601Int64(3600),
														IncludeSubDomains: teoL7AccRules121601Str("on"),
														Preload:           teoL7AccRules121601Str("off"),
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			RequestId: teoL7AccRules121601Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoL7AccRules121601DataSource().(*svteo.TeoL7AccRules121601DataSource)
	setTeoL7AccRules121601Client(ds, client)

	sch := teoL7AccRules121601Schema(t)
	raw := teoL7AccRules121601ConfigValue(t, sch, "zone-12345678", "rule-id", []string{"rule-12345"})
	req := newTeoL7AccRules121601ReadRequest(sch, raw)
	resp := newTeoL7AccRules121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoL7AccRules121601DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())
	assert.False(t, result.Rules.IsNull())

	ruleAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, result.Rules, 0))
	assert.Equal(t, "enable", ruleAttrs["status"].(types.String).ValueString())
	assert.Equal(t, "rule-12345", ruleAttrs["rule_id"].(types.String).ValueString())
	assert.Equal(t, "tf-example-rule", ruleAttrs["rule_name"].(types.String).ValueString())
	assert.Equal(t, int64(1), ruleAttrs["rule_priority"].(types.Int64).ValueInt64())
	assert.Equal(t, []string{"note-a", "note-b"}, teoL7AccRules121601StringList(ruleAttrs["description"].(types.List)))

	customVarAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, ruleAttrs["custom_variables"], 0))
	assert.Equal(t, "user.rule.sample", customVarAttrs["name"].(types.String).ValueString())
	assert.Equal(t, "init", customVarAttrs["initial_value"].(types.String).ValueString())
	assert.Equal(t, "custom var", customVarAttrs["description"].(types.String).ValueString())

	customOpAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, ruleAttrs["custom_variable_operations"], 0))
	customOpBranchAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, customOpAttrs["branches"], 0))
	assert.Equal(t, "${http.request.uri} == \"/foo\"", customOpBranchAttrs["condition"].(types.String).ValueString())
	customOpActionAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, customOpBranchAttrs["actions"], 0))
	assert.Equal(t, "Set", customOpActionAttrs["name"].(types.String).ValueString())
	setParams := teoL7AccRules121601ObjectAttrs(t, customOpActionAttrs["set_parameters"])
	assert.Equal(t, "user.rule.sample", setParams["name"].(types.String).ValueString())
	assert.Equal(t, "value", setParams["value"].(types.String).ValueString())
	customOpSubRuleAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, customOpBranchAttrs["sub_rules"], 0))
	assert.Equal(t, []string{"sub op note"}, teoL7AccRules121601StringList(customOpSubRuleAttrs["description"].(types.List)))
	nestedCustomBranchAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, customOpSubRuleAttrs["branches"], 0))
	assert.Equal(t, "${http.request.uri} == \"/bar\"", nestedCustomBranchAttrs["condition"].(types.String).ValueString())

	branchAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, ruleAttrs["branches"], 0))
	assert.Equal(t, "${http.request.uri} == \"/cache\"", branchAttrs["condition"].(types.String).ValueString())
	actionsList := branchAttrs["actions"].(types.List)
	assert.Len(t, actionsList.Elements(), 3)

	cacheActionAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, branchAttrs["actions"], 0))
	assert.Equal(t, "Cache", cacheActionAttrs["name"].(types.String).ValueString())
	cacheParams := teoL7AccRules121601ObjectAttrs(t, cacheActionAttrs["cache_parameters"])
	followOrigin := teoL7AccRules121601ObjectAttrs(t, cacheParams["follow_origin"])
	assert.Equal(t, "on", followOrigin["switch"].(types.String).ValueString())
	assert.Equal(t, "on", followOrigin["default_cache"].(types.String).ValueString())
	assert.Equal(t, int64(600), followOrigin["default_cache_time"].(types.Int64).ValueInt64())

	quicActionAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, branchAttrs["actions"], 1))
	assert.Equal(t, "QUIC", quicActionAttrs["name"].(types.String).ValueString())
	quicParams := teoL7AccRules121601ObjectAttrs(t, quicActionAttrs["quic_parameters"])
	assert.Equal(t, "on", quicParams["switch"].(types.String).ValueString())

	failoverActionAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, branchAttrs["actions"], 2))
	failoverParams := teoL7AccRules121601ObjectAttrs(t, failoverActionAttrs["site_failover_parameters"])
	assert.Equal(t, []string{"500", "502"}, teoL7AccRules121601StringListFromInt64(failoverParams["site_failover_status_codes"].(types.List)))
	failoverItem := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, failoverParams["site_failover_params"], 0))
	assert.Equal(t, "FailoverToHost", failoverItem["mode"].(types.String).ValueString())
	assert.Equal(t, "origin.example.com", failoverItem["origin"].(types.String).ValueString())
	assert.Equal(t, int64(503), failoverItem["status_code"].(types.Int64).ValueInt64())

	subRuleAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, branchAttrs["sub_rules"], 0))
	assert.Equal(t, []string{"sub note"}, teoL7AccRules121601StringList(subRuleAttrs["description"].(types.List)))
	innerBranchAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, subRuleAttrs["branches"], 0))
	assert.Equal(t, "${http.request.uri} == \"/sub\"", innerBranchAttrs["condition"].(types.String).ValueString())
	innerActionAttrs := teoL7AccRules121601ObjectAttrs(t, teoL7AccRules121601ListElement(t, innerBranchAttrs["actions"], 0))
	assert.Equal(t, "HSTS", innerActionAttrs["name"].(types.String).ValueString())
	hstsParams := teoL7AccRules121601ObjectAttrs(t, innerActionAttrs["hsts_parameters"])
	assert.Equal(t, "on", hstsParams["switch"].(types.String).ValueString())
	assert.Equal(t, int64(3600), hstsParams["timeout"].(types.Int64).ValueInt64())
}

func teoL7AccRules121601StringListFromInt64(l types.List) []string {
	elems := l.Elements()
	out := make([]string, 0, len(elems))
	for _, e := range elems {
		out = append(out, fmt.Sprintf("%d", e.(types.Int64).ValueInt64()))
	}

	return out
}

// TestTeoL7AccRules121601_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestTeoL7AccRules121601_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL7AccRules", func(request *teov20220901.DescribeL7AccRulesRequest) (*teov20220901.DescribeL7AccRulesResponse, error) {
		if request.Filters != nil {
			t.Errorf("expected no filter to be sent, got %v", request.Filters)
		}

		return &teov20220901.DescribeL7AccRulesResponse{Response: &teov20220901.DescribeL7AccRulesResponseParams{}}, nil
	})

	ds := svteo.NewTeoL7AccRules121601DataSource().(*svteo.TeoL7AccRules121601DataSource)
	setTeoL7AccRules121601Client(ds, client)

	sch := teoL7AccRules121601Schema(t)
	raw := teoL7AccRules121601ConfigValue(t, sch, "zone-12345678", "", nil)
	req := newTeoL7AccRules121601ReadRequest(sch, raw)
	resp := newTeoL7AccRules121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoL7AccRules121601DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Rules.IsNull())
	assert.Len(t, result.Rules.Elements(), 0)
}

// TestTeoL7AccRules121601_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTeoL7AccRules121601_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeL7AccRules", func(request *teov20220901.DescribeL7AccRulesRequest) (*teov20220901.DescribeL7AccRulesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoL7AccRules121601DataSource().(*svteo.TeoL7AccRules121601DataSource)
	setTeoL7AccRules121601Client(ds, client)

	sch := teoL7AccRules121601Schema(t)
	raw := teoL7AccRules121601ConfigValue(t, sch, "zone-12345678", "", nil)
	req := newTeoL7AccRules121601ReadRequest(sch, raw)
	resp := newTeoL7AccRules121601ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoL7AccRules121601Service_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// rule set (the total count stays internal).
func TestTeoL7AccRules121601Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeL7AccRules", func(request *teov20220901.DescribeL7AccRulesRequest) (*teov20220901.DescribeL7AccRulesResponse, error) {
		callCount++

		if request.Limit == nil || *request.Limit != 1000 {
			t.Errorf("expected Limit 1000 on call %d, got %v", callCount, request.Limit)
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

			rules := make([]*teov20220901.RuleEngineItem, 0, 1000)
			for i := 0; i < 1000; i++ {
				rules = append(rules, &teov20220901.RuleEngineItem{
					RuleId:   teoL7AccRules121601Str(fmt.Sprintf("rule-page1-%d", i)),
					RuleName: teoL7AccRules121601Str("tf-example"),
					Status:   teoL7AccRules121601Str("enable"),
				})
			}

			return &teov20220901.DescribeL7AccRulesResponse{Response: &teov20220901.DescribeL7AccRulesResponseParams{
				TotalCount: teoL7AccRules121601Int64(1001),
				Rules:      rules,
				RequestId:  teoL7AccRules121601Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 1000 {
				t.Errorf("expected offset 1000 on second call, got %d", offset)
			}

			return &teov20220901.DescribeL7AccRulesResponse{Response: &teov20220901.DescribeL7AccRulesResponseParams{
				TotalCount: teoL7AccRules121601Int64(1001),
				Rules: []*teov20220901.RuleEngineItem{
					{RuleId: teoL7AccRules121601Str("rule-page2-0"), Status: teoL7AccRules121601Str("disable")},
				},
				RequestId: teoL7AccRules121601Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeL7AccRulesResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeL7AccRulesRequest := teov20220901.NewDescribeL7AccRulesRequest()
	describeL7AccRulesRequest.ZoneId = teoL7AccRules121601Str("zone-12345678")

	rules, err := service.DescribeTeoL7AccRules(context.Background(), describeL7AccRulesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(rules) != 1001 {
		t.Fatalf("expected 1001 rules across pages, got %d", len(rules))
	}

	if rules[0].RuleId == nil || *rules[0].RuleId != "rule-page1-0" {
		t.Errorf("unexpected first rule id: %v", rules[0].RuleId)
	}

	if rules[1000].RuleId == nil || *rules[1000].RuleId != "rule-page2-0" {
		t.Errorf("unexpected last rule id: %v", rules[1000].RuleId)
	}
}
