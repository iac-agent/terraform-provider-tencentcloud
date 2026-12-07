package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

const (
	csipRiskScanCronConfigTestMemberId    = "mem-12345"
	csipRiskScanCronConfigTestPlanContent = "0 0 17 * * 1,2,3,4,5,6,7 *"
	csipRiskScanCronConfigTestTimezone    = "Asia/Shanghai"

	// Values the cloud reports back; deliberately different from the planned
	// ones so a missing read-back or an adopted cloud value is visible.
	csipRiskScanCronConfigTestCloudPlanContent = "0 0 3 * * 1,2,3,4,5,6,7 *"
	csipRiskScanCronConfigTestCloudTimezone    = "UTC"
)

func csipRiskScanCronConfigStr(v string) *string { return &v }

func csipRiskScanCronConfigUint64(v uint64) *uint64 { return &v }

func csipRiskScanCronConfigBool(v bool) *bool { return &v }

// csipRiskScanCronConfigTestCloudConfig builds the configuration object the
// cloud reports.
func csipRiskScanCronConfigTestCloudConfig() *csipv20221121.RiskCronConfig {
	return &csipv20221121.RiskCronConfig{
		CreateAppID:            csipRiskScanCronConfigUint64(1300000001),
		PlanContent:            csipRiskScanCronConfigStr(csipRiskScanCronConfigTestCloudPlanContent),
		CronStatus:             csipRiskScanCronConfigUint64(1),
		AddRuleEnableStatus:    csipRiskScanCronConfigBool(true),
		ScanPlanTimezone:       csipRiskScanCronConfigStr(csipRiskScanCronConfigTestCloudTimezone),
		IncrementAssetScanRisk: csipRiskScanCronConfigBool(false),
	}
}

// csipRiskScanCronConfigTestModel builds the terraform model used for
// plan/state: every attribute carries an explicit typed value.
func csipRiskScanCronConfigTestModel() svcsip.CsipRiskScanCronConfigResourceModel {
	return svcsip.CsipRiskScanCronConfigResourceModel{
		Id:                     types.StringValue("imported-id"),
		MemberId:               types.SetValueMust(types.StringType, []attr.Value{types.StringValue(csipRiskScanCronConfigTestMemberId)}),
		CronStatus:             types.Int64Value(1),
		CronPlanContent:        types.StringValue(csipRiskScanCronConfigTestPlanContent),
		RuleAutoEnable:         types.BoolValue(true),
		ScanPlanTimezone:       types.StringValue(csipRiskScanCronConfigTestTimezone),
		IncrementAssetScanRisk: types.BoolValue(true),
	}
}

// patchCsipRiskScanCronConfigSdkClient stubs the client accessor and returns the
// mock SDK client whose methods the test patches next.
func patchCsipRiskScanCronConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	return csipClient
}

// stubCsipRiskScanCronConfigDescribe stubs the describe API with the given
// configuration (nil = the cloud answers without a configuration object, which
// the service layer turns into fwHelper.ErrNotFound).
func stubCsipRiskScanCronConfigDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, config *csipv20221121.RiskCronConfig) {
	patches.ApplyMethodFunc(csipClient, "DescribeRiskScanCronConfigWithContext", func(_ context.Context, request *csipv20221121.DescribeRiskScanCronConfigRequest) (*csipv20221121.DescribeRiskScanCronConfigResponse, error) {
		return &csipv20221121.DescribeRiskScanCronConfigResponse{Response: &csipv20221121.DescribeRiskScanCronConfigResponseParams{
			CronConfig: config,
			RequestId:  csipRiskScanCronConfigStr("fake-request-id"),
		}}, nil
	})
}

// csipRiskScanCronConfigTestContext wires the resource to a configured client.
type csipRiskScanCronConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipRiskScanCronConfigTestContext(t *testing.T) *csipRiskScanCronConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipRiskScanCronConfigResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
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

	return &csipRiskScanCronConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipRiskScanCronConfigTestContext) plan(t *testing.T, m svcsip.CsipRiskScanCronConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipRiskScanCronConfigTestContext) state(t *testing.T, m svcsip.CsipRiskScanCronConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipRiskScanCronConfigMetadata verifies the registered type name.
func TestCsipRiskScanCronConfigMetadata(t *testing.T) {
	ctx := newCsipRiskScanCronConfigTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_csip_risk_scan_cron_config" {
		t.Errorf("type name = %q, want %q", metadataResp.TypeName, "tencentcloud_csip_risk_scan_cron_config")
	}
}

// TestCsipRiskScanCronConfigCreateSuccess verifies Create sends every planned
// configuration value and records an opaque, non-empty state id.
func TestCsipRiskScanCronConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipRiskScanCronConfigTestContext(t)
	csipClient := patchCsipRiskScanCronConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyRiskScanCronConfigRequest
	patches.ApplyMethodFunc(csipClient, "ModifyRiskScanCronConfigWithContext", func(_ context.Context, request *csipv20221121.ModifyRiskScanCronConfigRequest) (*csipv20221121.ModifyRiskScanCronConfigResponse, error) {
		captured = request

		return &csipv20221121.ModifyRiskScanCronConfigResponse{Response: &csipv20221121.ModifyRiskScanCronConfigResponseParams{
			Message:   csipRiskScanCronConfigStr("Success"),
			RequestId: csipRiskScanCronConfigStr("fake-request-id"),
		}}, nil
	})
	stubCsipRiskScanCronConfigDescribe(patches, csipClient, csipRiskScanCronConfigTestCloudConfig())

	model := csipRiskScanCronConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyRiskScanCronConfig request is nil")
	}
	if captured.CronStatus == nil || *captured.CronStatus != 1 {
		t.Errorf("request cron_status = %v, want 1", captured.CronStatus)
	}
	if captured.CronPlanContent == nil || *captured.CronPlanContent != csipRiskScanCronConfigTestPlanContent {
		t.Errorf("request cron_plan_content = %v, want %q", captured.CronPlanContent, csipRiskScanCronConfigTestPlanContent)
	}
	if captured.RuleAutoEnable == nil || !*captured.RuleAutoEnable {
		t.Errorf("request rule_auto_enable = %v, want true", captured.RuleAutoEnable)
	}
	if captured.ScanPlanTimezone == nil || *captured.ScanPlanTimezone != csipRiskScanCronConfigTestTimezone {
		t.Errorf("request scan_plan_timezone = %v, want %q", captured.ScanPlanTimezone, csipRiskScanCronConfigTestTimezone)
	}
	if captured.IncrementAssetScanRisk == nil || !*captured.IncrementAssetScanRisk {
		t.Errorf("request increment_asset_scan_risk = %v, want true", captured.IncrementAssetScanRisk)
	}
	if len(captured.MemberId) != 1 || captured.MemberId[0] == nil || *captured.MemberId[0] != csipRiskScanCronConfigTestMemberId {
		t.Errorf("request member_id = %v, want [%q]", captured.MemberId, csipRiskScanCronConfigTestMemberId)
	}

	var got svcsip.CsipRiskScanCronConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.IsNull() || got.Id.IsUnknown() || got.Id.ValueString() == "" {
		t.Errorf("id = %v, want a non-empty generated token", got.Id)
	}
	// Known planned values must be kept verbatim (plan equality), the cloud
	// reporting a normalised expression must not be adopted during apply.
	if got.CronPlanContent.ValueString() != csipRiskScanCronConfigTestPlanContent {
		t.Errorf("cron_plan_content = %q, want the planned value %q", got.CronPlanContent.ValueString(), csipRiskScanCronConfigTestPlanContent)
	}
	if got.ScanPlanTimezone.ValueString() != csipRiskScanCronConfigTestTimezone {
		t.Errorf("scan_plan_timezone = %q, want the planned value %q", got.ScanPlanTimezone.ValueString(), csipRiskScanCronConfigTestTimezone)
	}
}

// TestCsipRiskScanCronConfigCreateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestCsipRiskScanCronConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipRiskScanCronConfigTestContext(t)
	csipClient := patchCsipRiskScanCronConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "ModifyRiskScanCronConfigWithContext", func(_ context.Context, _ *csipv20221121.ModifyRiskScanCronConfigRequest) (*csipv20221121.ModifyRiskScanCronConfigResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := csipRiskScanCronConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipRiskScanCronConfigReadSuccess verifies Read refreshes every field from
// the cloud and keeps the state id untouched.
func TestCsipRiskScanCronConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipRiskScanCronConfigTestContext(t)
	csipClient := patchCsipRiskScanCronConfigSdkClient(patches, ctx.client)
	stubCsipRiskScanCronConfigDescribe(patches, csipClient, csipRiskScanCronConfigTestCloudConfig())

	model := csipRiskScanCronConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipRiskScanCronConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != "imported-id" {
		t.Errorf("id = %q, want the unchanged state id %q", got.Id.ValueString(), "imported-id")
	}
	if got.CronPlanContent.ValueString() != csipRiskScanCronConfigTestCloudPlanContent {
		t.Errorf("cron_plan_content = %q, want the cloud value %q", got.CronPlanContent.ValueString(), csipRiskScanCronConfigTestCloudPlanContent)
	}
	if got.ScanPlanTimezone.ValueString() != csipRiskScanCronConfigTestCloudTimezone {
		t.Errorf("scan_plan_timezone = %q, want the cloud value %q", got.ScanPlanTimezone.ValueString(), csipRiskScanCronConfigTestCloudTimezone)
	}
	if got.IncrementAssetScanRisk.ValueBool() {
		t.Error("increment_asset_scan_risk = true, want the cloud value false")
	}
}

// TestCsipRiskScanCronConfigReadNotFound verifies that a describe answer without
// a configuration object drops the resource from state.
func TestCsipRiskScanCronConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipRiskScanCronConfigTestContext(t)
	csipClient := patchCsipRiskScanCronConfigSdkClient(patches, ctx.client)
	stubCsipRiskScanCronConfigDescribe(patches, csipClient, nil)

	model := csipRiskScanCronConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipRiskScanCronConfigReadApiError verifies a describe failure surfaces as
// an error diagnostic.
func TestCsipRiskScanCronConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipRiskScanCronConfigTestContext(t)
	csipClient := patchCsipRiskScanCronConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeRiskScanCronConfigWithContext", func(_ context.Context, _ *csipv20221121.DescribeRiskScanCronConfigRequest) (*csipv20221121.DescribeRiskScanCronConfigResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := csipRiskScanCronConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipRiskScanCronConfigUpdateSuccess verifies Update shares the write path
// with Create and keeps the id of the existing state.
func TestCsipRiskScanCronConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipRiskScanCronConfigTestContext(t)
	csipClient := patchCsipRiskScanCronConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyRiskScanCronConfigRequest
	patches.ApplyMethodFunc(csipClient, "ModifyRiskScanCronConfigWithContext", func(_ context.Context, request *csipv20221121.ModifyRiskScanCronConfigRequest) (*csipv20221121.ModifyRiskScanCronConfigResponse, error) {
		captured = request

		return &csipv20221121.ModifyRiskScanCronConfigResponse{Response: &csipv20221121.ModifyRiskScanCronConfigResponseParams{
			Message:   csipRiskScanCronConfigStr("Success"),
			RequestId: csipRiskScanCronConfigStr("fake-request-id"),
		}}, nil
	})
	stubCsipRiskScanCronConfigDescribe(patches, csipClient, csipRiskScanCronConfigTestCloudConfig())

	model := csipRiskScanCronConfigTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, model)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, model),
			State: ctx.state(t, model),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyRiskScanCronConfig request is nil")
	}
	if captured.CronPlanContent == nil || *captured.CronPlanContent != csipRiskScanCronConfigTestPlanContent {
		t.Errorf("request cron_plan_content = %v, want %q", captured.CronPlanContent, csipRiskScanCronConfigTestPlanContent)
	}

	var got svcsip.CsipRiskScanCronConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != "imported-id" {
		t.Errorf("id = %q, want the state id %q carried through update", got.Id.ValueString(), "imported-id")
	}
	if got.CronPlanContent.ValueString() != csipRiskScanCronConfigTestPlanContent {
		t.Errorf("cron_plan_content = %q, want the planned value %q", got.CronPlanContent.ValueString(), csipRiskScanCronConfigTestPlanContent)
	}
}

// TestCsipRiskScanCronConfigDeleteIsNoop verifies Delete calls no API: the
// configuration is account-wide and always exists.
func TestCsipRiskScanCronConfigDeleteIsNoop(t *testing.T) {
	ctx := newCsipRiskScanCronConfigTestContext(t)

	model := csipRiskScanCronConfigTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}
