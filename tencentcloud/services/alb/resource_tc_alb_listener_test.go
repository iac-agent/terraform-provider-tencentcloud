package alb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albListenerTestId             = "lst-AbCd1234"
	albListenerTestLoadBalancerId = "alb-AbCd1234"
	albListenerTestName           = "tf-example-listener"
	albListenerTestRenamedName    = "tf-example-listener-renamed"
	albListenerTestCloudName      = "cloud-normalized-listener"
	albListenerTestProtocol       = "HTTPS"
	albListenerTestPort           = int64(443)
	albListenerTestTargetGroupId  = "lbtg-AbCd1234"
	albListenerTestCertificateId  = "cert-AbCd1234"
	albListenerTestCaCertId       = "cert-CaCd1234"
	albListenerTestSecurityPolicy = "tls-AbCd1234"
	albListenerTestTagKey         = "tf-example-key"
	albListenerTestTagValue       = "tf-example-value"
	albListenerTestXffMode        = "append"

	// The documented idle_timeout range is 1 to 600.
	albListenerIdleTimeoutMinValue = int64(1)
	albListenerIdleTimeoutMaxValue = int64(600)
)

func albListenerStr(v string) *string { return &v }

func albListenerInt64(v int64) *int64 { return &v }

func albListenerUint64(v uint64) *uint64 { return &v }

func albListenerBool(v bool) *bool { return &v }

// albListenerTestDefaultActions builds the default_actions attribute value.
func albListenerTestDefaultActions() types.List {
	stickySession := types.ObjectValueMust(svalb.AlbListenerTargetGroupStickySessionAttrTypes, map[string]attr.Value{
		"enabled": types.BoolValue(true),
		"timeout": types.Int64Value(1000),
	})
	targetGroupConfig := types.ObjectValueMust(svalb.AlbListenerTargetGroupConfigAttrTypes, map[string]attr.Value{
		"target_groups": types.ListValueMust(types.ObjectType{AttrTypes: svalb.AlbListenerTargetGroupTupleAttrTypes}, []attr.Value{
			types.ObjectValueMust(svalb.AlbListenerTargetGroupTupleAttrTypes, map[string]attr.Value{
				"target_group_id": types.StringValue(albListenerTestTargetGroupId),
				"weight":          types.Int64Value(10),
			}),
		}),
		"target_group_sticky_session": stickySession,
	})

	return types.ListValueMust(types.ObjectType{AttrTypes: svalb.AlbListenerDefaultActionAttrTypes}, []attr.Value{
		types.ObjectValueMust(svalb.AlbListenerDefaultActionAttrTypes, map[string]attr.Value{
			"target_group_config": targetGroupConfig,
			"type":                types.StringValue("TargetGroup"),
		}),
	})
}

// albListenerTestXForwardedForConfig builds the x_forwarded_for_config value.
func albListenerTestXForwardedForConfig() types.Object {
	return types.ObjectValueMust(svalb.AlbListenerXForwardedForConfigAttrTypes, map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          types.BoolValue(false),
		"x_forwarded_for_client_src_port_enabled": types.BoolValue(false),
		"x_forwarded_for_host_enabled":            types.BoolValue(true),
		"x_forwarded_for_mode":                    types.StringValue(albListenerTestXffMode),
		"x_forwarded_for_port_enabled":            types.BoolValue(false),
		"x_forwarded_for_proto_enabled":           types.BoolValue(false),
		"x_tencent_client_idn_enabled":            types.BoolValue(false),
		"x_tencent_client_sdn_enabled":            types.BoolValue(false),
		"x_tencent_client_serial_enabled":         types.BoolValue(false),
		"x_tencent_client_verify_enabled":         types.BoolValue(false),
	})
}

// albListenerTestTags builds the tags attribute value.
func albListenerTestTags() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: svalb.AlbListenerTagAttrTypes}, []attr.Value{
		types.ObjectValueMust(svalb.AlbListenerTagAttrTypes, map[string]attr.Value{
			"tag_key":   types.StringValue(albListenerTestTagKey),
			"tag_value": types.StringValue(albListenerTestTagValue),
		}),
	})
}

// albListenerTestModel builds the terraform model used for plan/state. Every
// attribute carries an explicit typed value (typed null when unset).
func albListenerTestModel() svalb.AlbListenerResourceModel {
	return svalb.AlbListenerResourceModel{
		Id:                  types.StringValue(albListenerTestId),
		ListenerName:        types.StringValue(albListenerTestName),
		ListenerPort:        types.Int64Value(albListenerTestPort),
		ListenerProtocol:    types.StringValue(albListenerTestProtocol),
		LoadBalancerId:      types.StringValue(albListenerTestLoadBalancerId),
		DefaultActions:      albListenerTestDefaultActions(),
		CaEnabled:           types.BoolValue(true),
		CaCertificateIds:    types.ListValueMust(types.StringType, []attr.Value{types.StringValue(albListenerTestCaCertId)}),
		CertificateIds:      types.ListValueMust(types.StringType, []attr.Value{types.StringValue(albListenerTestCertificateId)}),
		SecurityPolicyId:    types.StringValue(albListenerTestSecurityPolicy),
		Http2Enabled:        types.BoolValue(true),
		GzipEnabled:         types.BoolValue(true),
		IdleTimeout:         types.Int64Value(15),
		RequestTimeout:      types.Int64Value(60),
		XForwardedForConfig: albListenerTestXForwardedForConfig(),
		ClientToken:         types.StringValue("tf-example-client-token"),
		Tags:                albListenerTestTags(),
	}
}

// albListenerTestItem builds the DescribeListenerDetail response payload.
func albListenerTestItem() *albv20251030.DescribeListenerDetailResponseParams {
	return &albv20251030.DescribeListenerDetailResponseParams{
		ListenerId:       albListenerStr(albListenerTestId),
		LoadBalancerId:   albListenerStr(albListenerTestLoadBalancerId),
		ListenerName:     albListenerStr(albListenerTestName),
		ListenerPort:     albListenerUint64(uint64(albListenerTestPort)),
		ListenerProtocol: albListenerStr(albListenerTestProtocol),
		ListenerStatus:   albListenerStr("Active"),
		CaEnabled:        albListenerBool(true),
		CaCertificateIds: []*string{albListenerStr(albListenerTestCaCertId)},
		CertificateIds:   []*string{albListenerStr(albListenerTestCertificateId)},
		SecurityPolicyId: albListenerStr(albListenerTestSecurityPolicy),
		Http2Enabled:     albListenerBool(true),
		GzipEnabled:      albListenerBool(true),
		IdleTimeout:      albListenerUint64(15),
		RequestTimeout:   albListenerUint64(60),
		DefaultActions: []*albv20251030.DefaultAction{
			{
				Type: albListenerStr("TargetGroup"),
				TargetGroupConfig: &albv20251030.TargetGroupConfig{
					TargetGroups: []*albv20251030.TargetGroupTuple{
						{
							TargetGroupId: albListenerStr(albListenerTestTargetGroupId),
							Weight:        albListenerInt64(10),
						},
					},
					TargetGroupStickySession: &albv20251030.TargetGroupStickySession{
						Enabled: albListenerBool(true),
						Timeout: albListenerInt64(1000),
					},
				},
			},
		},
		Tags: []*albv20251030.TagInfo{
			{
				TagKey:   albListenerStr(albListenerTestTagKey),
				TagValue: albListenerStr(albListenerTestTagValue),
			},
		},
		XForwardedForConfig: &albv20251030.XForwardedForConfig{
			XForwardedForHostEnabled: albListenerBool(true),
			XForwardedForMode:        albListenerStr(albListenerTestXffMode),
		},
		RequestId: albListenerStr("fake-request-id"),
	}
}

// albListenerTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type albListenerTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbListenerTestContext(t *testing.T) *albListenerTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbListenerResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: connectivityClient}},
		&configureResp,
	)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure resource: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &albListenerTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albListenerTestContext) plan(t *testing.T, m svalb.AlbListenerResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albListenerTestContext) state(t *testing.T, m svalb.AlbListenerResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAlbListenerSdkClient stubs the versioned client accessor and returns the
// mock SDK client whose methods the test patches next.
func patchAlbListenerSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// TestAlbListener_MetadataAndSchema validates metadata and the schema shape.
func TestAlbListener_MetadataAndSchema(t *testing.T) {
	res := svalb.NewAlbListenerResource()

	var metaResp resource.MetadataResponse
	res.Metadata(context.Background(), resource.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_alb_listener" {
		t.Errorf("type name = %q, want tencentcloud_alb_listener", metaResp.TypeName)
	}

	ctx := newAlbListenerTestContext(t)
	attrs := ctx.schema.Attributes

	for _, required := range []string{"listener_port", "listener_protocol", "load_balancer_id", "default_actions"} {
		attr, ok := attrs[required]
		if !ok {
			t.Fatalf("attribute %s is missing", required)
		}
		if !attr.IsRequired() {
			t.Errorf("attribute %s must be required", required)
		}
	}

	// The tags are not covered by ModifyListenerAttributes, so changing them
	// has to force a recreation.
	if tags, ok := attrs["tags"].(schema.SetNestedAttribute); !ok {
		t.Error("tags must be a set nested attribute")
	} else if tags.Optional != true || tags.Required {
		t.Error("tags must be optional and not required")
	}
}

// TestAlbListenerCreateSuccess verifies that Create sends every configured
// attribute, tracks the returned listener id and refreshes the state.
func TestAlbListenerCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateListenerRequest
	patches.ApplyMethodFunc(albClient, "CreateListener", func(req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		captured = req

		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			ListenerId: albListenerStr(albListenerTestId),
			RequestId:  albListenerStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: albListenerTestItem()}, nil
	})

	model := albListenerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateListener request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancerId {
		t.Errorf("create request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancerId)
	}
	if captured.ListenerPort == nil || *captured.ListenerPort != uint64(albListenerTestPort) {
		t.Errorf("create request listener_port = %v, want %d", captured.ListenerPort, albListenerTestPort)
	}
	if captured.ListenerProtocol == nil || *captured.ListenerProtocol != albListenerTestProtocol {
		t.Errorf("create request listener_protocol = %v, want %q", captured.ListenerProtocol, albListenerTestProtocol)
	}
	if captured.ListenerName == nil || *captured.ListenerName != albListenerTestName {
		t.Errorf("create request listener_name = %v, want %q", captured.ListenerName, albListenerTestName)
	}
	if captured.CaEnabled == nil || !*captured.CaEnabled {
		t.Errorf("create request ca_enabled = %v, want true", captured.CaEnabled)
	}
	if len(captured.CaCertificateIds) != 1 || captured.CaCertificateIds[0] == nil || *captured.CaCertificateIds[0] != albListenerTestCaCertId {
		t.Errorf("create request ca_certificate_ids = %v, want [%q]", captured.CaCertificateIds, albListenerTestCaCertId)
	}
	if len(captured.CertificateIds) != 1 || captured.CertificateIds[0] == nil || *captured.CertificateIds[0] != albListenerTestCertificateId {
		t.Errorf("create request certificate_ids = %v, want [%q]", captured.CertificateIds, albListenerTestCertificateId)
	}
	if captured.SecurityPolicyId == nil || *captured.SecurityPolicyId != albListenerTestSecurityPolicy {
		t.Errorf("create request security_policy_id = %v, want %q", captured.SecurityPolicyId, albListenerTestSecurityPolicy)
	}
	if captured.Http2Enabled == nil || !*captured.Http2Enabled {
		t.Errorf("create request http2_enabled = %v, want true", captured.Http2Enabled)
	}
	if captured.GzipEnabled == nil || !*captured.GzipEnabled {
		t.Errorf("create request gzip_enabled = %v, want true", captured.GzipEnabled)
	}
	if captured.IdleTimeout == nil || *captured.IdleTimeout != 15 {
		t.Errorf("create request idle_timeout = %v, want 15", captured.IdleTimeout)
	}
	if captured.RequestTimeout == nil || *captured.RequestTimeout != 60 {
		t.Errorf("create request request_timeout = %v, want 60", captured.RequestTimeout)
	}
	if captured.ClientToken == nil || *captured.ClientToken != "tf-example-client-token" {
		t.Errorf("create request client_token = %v, want tf-example-client-token", captured.ClientToken)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albListenerTestTagKey {
		t.Errorf("create request tags = %v, want one tag with key %q", captured.Tags, albListenerTestTagKey)
	}
	if captured.XForwardedForConfig == nil || captured.XForwardedForConfig.XForwardedForMode == nil || *captured.XForwardedForConfig.XForwardedForMode != albListenerTestXffMode {
		t.Errorf("create request x_forwarded_for_config = %v, want mode %q", captured.XForwardedForConfig, albListenerTestXffMode)
	}
	if len(captured.DefaultActions) != 1 || captured.DefaultActions[0] == nil || captured.DefaultActions[0].TargetGroupConfig == nil {
		t.Fatalf("create request default_actions = %v, want one action with target group config", captured.DefaultActions)
	}
	if groups := captured.DefaultActions[0].TargetGroupConfig.TargetGroups; len(groups) != 1 || groups[0] == nil ||
		groups[0].TargetGroupId == nil || *groups[0].TargetGroupId != albListenerTestTargetGroupId {
		t.Errorf("create request target_groups = %v, want one group %q", groups, albListenerTestTargetGroupId)
	}
	if sticky := captured.DefaultActions[0].TargetGroupConfig.TargetGroupStickySession; sticky == nil || sticky.Enabled == nil || !*sticky.Enabled {
		t.Errorf("create request target_group_sticky_session = %v, want enabled", sticky)
	}

	var got svalb.AlbListenerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albListenerTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), albListenerTestId)
	}
	if got.ListenerName.ValueString() != albListenerTestName {
		t.Errorf("listener_name = %q, want the configured %q", got.ListenerName.ValueString(), albListenerTestName)
	}
}

// TestAlbListenerCreateAdoptsCloudDefaultsForOmittedAttributes verifies that a
// create whose Optional+Computed attributes were left out records the cloud
// values in state instead of keeping null.
func TestAlbListenerCreateAdoptsCloudDefaultsForOmittedAttributes(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListener", func(req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			ListenerId: albListenerStr(albListenerTestId),
			RequestId:  albListenerStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: albListenerTestItem()}, nil
	})

	model := albListenerTestModel()
	model.ListenerName = types.StringNull()
	model.IdleTimeout = types.Int64Null()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svalb.AlbListenerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ListenerName.ValueString() != albListenerTestName {
		t.Errorf("listener_name = %q, want the cloud value %q", got.ListenerName.ValueString(), albListenerTestName)
	}
	if got.IdleTimeout.ValueInt64() != 15 {
		t.Errorf("idle_timeout = %d, want the cloud value 15", got.IdleTimeout.ValueInt64())
	}
}

// TestAlbListenerCreateEmptyId verifies that Create fails loudly when the API
// returns no listener id.
func TestAlbListenerCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListener", func(req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			RequestId: albListenerStr("fake-request-id"),
		}}, nil
	})

	model := albListenerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty listener id")
	}
}

// TestAlbListenerCreateApiError verifies API failures surface as errors.
func TestAlbListenerCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListener", func(req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := albListenerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbListenerReadSuccess verifies Read refreshes the cloud values and that a
// change made outside Terraform becomes visible in state.
func TestAlbListenerReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		if req.ListenerId == nil || *req.ListenerId != albListenerTestId {
			t.Errorf("describe request listener_id = %v, want %q", req.ListenerId, albListenerTestId)
		}
		if req.LoadBalancerId == nil || *req.LoadBalancerId != albListenerTestLoadBalancerId {
			t.Errorf("describe request load_balancer_id = %v, want %q", req.LoadBalancerId, albListenerTestLoadBalancerId)
		}

		drifted := albListenerTestItem()
		drifted.ListenerName = albListenerStr(albListenerTestCloudName)

		return &albv20251030.DescribeListenerDetailResponse{Response: drifted}, nil
	})

	model := albListenerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbListenerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ListenerName.ValueString() != albListenerTestCloudName {
		t.Errorf("listener_name = %q, want the cloud value %q", got.ListenerName.ValueString(), albListenerTestCloudName)
	}
	if got.Id.ValueString() != albListenerTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), albListenerTestId)
	}
}

// TestAlbListenerReadDetectsXForwardedForConfigDrift verifies a configured
// X-Forwarded-For sub-field is refreshed from the cloud, so a change made
// outside Terraform shows up in the next plan.
func TestAlbListenerReadDetectsXForwardedForConfigDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		drifted := albListenerTestItem()
		drifted.XForwardedForConfig = &albv20251030.XForwardedForConfig{
			XForwardedForHostEnabled: albListenerBool(false),
			XForwardedForMode:        albListenerStr("passthrough"),
		}

		return &albv20251030.DescribeListenerDetailResponse{Response: drifted}, nil
	})

	model := albListenerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbListenerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var config svalb.AlbListenerXForwardedForConfigModel
	if diags := got.XForwardedForConfig.As(context.Background(), &config, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to read x_forwarded_for_config: %v", diags.Errors())
	}
	if config.XForwardedForMode.ValueString() != "passthrough" {
		t.Errorf("x_forwarded_for_mode = %q, want the cloud value passthrough", config.XForwardedForMode.ValueString())
	}
	if config.XForwardedForHostEnabled.ValueBool() {
		t.Error("x_forwarded_for_host_enabled = true, want the cloud value false")
	}
}

// TestAlbListenerIdleTimeoutValidation verifies the idle_timeout range
// validator rejects values outside 1 to 600 and accepts the documented range and
// a null value.
func TestAlbListenerIdleTimeoutValidation(t *testing.T) {
	ctx := newAlbListenerTestContext(t)

	attr, ok := ctx.schema.Attributes["idle_timeout"].(schema.Int64Attribute)
	if !ok {
		t.Fatal("idle_timeout must be an int64 attribute")
	}

	validators := attr.Int64Validators()
	if len(validators) == 0 {
		t.Fatal("idle_timeout must declare a validator")
	}

	cases := []struct {
		name      string
		value     types.Int64
		wantError bool
	}{
		{"null", types.Int64Null(), false},
		{"unknown", types.Int64Unknown(), false},
		{"lower", types.Int64Value(albListenerIdleTimeoutMinValue), false},
		{"upper", types.Int64Value(albListenerIdleTimeoutMaxValue), false},
		{"default", types.Int64Value(15), false},
		{"below", types.Int64Value(albListenerIdleTimeoutMinValue - 1), true},
		{"above", types.Int64Value(albListenerIdleTimeoutMaxValue + 1), true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var gotError bool
			for _, v := range validators {
				resp := &validator.Int64Response{}
				v.ValidateInt64(context.Background(), validator.Int64Request{
					Path:        path.Root("idle_timeout"),
					ConfigValue: c.value,
				}, resp)
				if resp.Diagnostics.HasError() {
					gotError = true
				}
			}

			if gotError != c.wantError {
				t.Errorf("idle_timeout %s: validation error = %v, want %v", c.value, gotError, c.wantError)
			}
		})
	}
}

// TestAlbListenerReadNotFound verifies that a listener the cloud no longer
// returns drops the resource from state.
func TestAlbListenerReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: &albv20251030.DescribeListenerDetailResponseParams{
			RequestId: albListenerStr("fake-request-id"),
		}}, nil
	})

	model := albListenerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the listener is confirmed gone")
	}
}

// TestAlbListenerReadApiError verifies read failures surface as errors.
func TestAlbListenerReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := albListenerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestAlbListenerUpdateSuccess verifies Update sends the planned values and
// keeps them in state (the read-back never overwrites a configured value with a
// cloud-normalized one; that drift shows up in the next refresh instead).
func TestAlbListenerUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyListenerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributes", func(req *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyListenerAttributesResponse{Response: &albv20251030.ModifyListenerAttributesResponseParams{
			RequestId: albListenerStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		normalized := albListenerTestItem()
		normalized.ListenerName = albListenerStr(albListenerTestCloudName)

		return &albv20251030.DescribeListenerDetailResponse{Response: normalized}, nil
	})

	stateModel := albListenerTestModel()
	plannedModel := albListenerTestModel()
	plannedModel.ListenerName = types.StringValue(albListenerTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{Plan: ctx.plan(t, plannedModel), State: ctx.state(t, stateModel)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyListenerAttributes request is nil")
	}
	if captured.ListenerId == nil || *captured.ListenerId != albListenerTestId {
		t.Errorf("update request listener_id = %v, want %q", captured.ListenerId, albListenerTestId)
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancerId {
		t.Errorf("update request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancerId)
	}
	if captured.ListenerName == nil || *captured.ListenerName != albListenerTestRenamedName {
		t.Errorf("update request listener_name = %v, want the planned %q", captured.ListenerName, albListenerTestRenamedName)
	}

	var got svalb.AlbListenerResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ListenerName.ValueString() != albListenerTestRenamedName {
		t.Errorf("listener_name = %q, want the planned %q", got.ListenerName.ValueString(), albListenerTestRenamedName)
	}
}

// TestAlbListenerUpdateWithoutUpdatableChange verifies that a plan which changes
// no attribute covered by ModifyListenerAttributes calls no write API. The
// tags are RequiresReplace, so a tag change never reaches this update path.
func TestAlbListenerUpdateWithoutUpdatableChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributes", func(req *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetail", func(req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: albListenerTestItem()}, nil
	})

	stateModel := albListenerTestModel()
	plannedModel := albListenerTestModel()
	plannedModel.Tags = types.SetNull(types.ObjectType{AttrTypes: svalb.AlbListenerTagAttrTypes})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{Plan: ctx.plan(t, plannedModel), State: ctx.state(t, stateModel)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyListenerAttributes was called %d time(s) for a change it does not cover", modifyCalls)
	}
}

// TestAlbListenerUpdateApiError verifies update failures surface as errors.
func TestAlbListenerUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributes", func(req *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	stateModel := albListenerTestModel()
	plannedModel := albListenerTestModel()
	plannedModel.ListenerName = types.StringValue(albListenerTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{Plan: ctx.plan(t, plannedModel), State: ctx.state(t, stateModel)}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestAlbListenerDeleteSuccess verifies Delete sends both addressing fields.
func TestAlbListenerDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteListenerRequest
	patches.ApplyMethodFunc(albClient, "DeleteListener", func(req *albv20251030.DeleteListenerRequest) (*albv20251030.DeleteListenerResponse, error) {
		captured = req

		return &albv20251030.DeleteListenerResponse{Response: &albv20251030.DeleteListenerResponseParams{
			RequestId: albListenerStr("fake-request-id"),
		}}, nil
	})

	model := albListenerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteListener request is nil")
	}
	if len(captured.ListenerIds) != 1 || captured.ListenerIds[0] == nil || *captured.ListenerIds[0] != albListenerTestId {
		t.Errorf("delete request listener_ids = %v, want [%q]", captured.ListenerIds, albListenerTestId)
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancerId {
		t.Errorf("delete request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancerId)
	}
}

// TestAlbListenerDeleteApiError verifies delete failures surface as errors.
func TestAlbListenerDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteListener", func(req *albv20251030.DeleteListenerRequest) (*albv20251030.DeleteListenerResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	model := albListenerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
