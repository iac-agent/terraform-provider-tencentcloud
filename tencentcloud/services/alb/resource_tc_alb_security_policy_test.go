package alb_test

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

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albSecurityPolicyTestId             = "tls-t2ckydug"
	albSecurityPolicyTestName           = "tf-example-policy"
	albSecurityPolicyTestRenamedName    = "tf-example-policy-renamed"
	albSecurityPolicyTestNormalizedName = "tf-example-policy-normalized"
	albSecurityPolicyTestTlsV12         = "TLSv1.2"
	albSecurityPolicyTestTlsV13         = "TLSv1.3"
	albSecurityPolicyTestCipherA        = "TLS_AES_128_GCM_SHA256"
	albSecurityPolicyTestCipherB        = "ECDHE-RSA-AES128-GCM-SHA256"
	albSecurityPolicyTestTagKey         = "env"
	albSecurityPolicyTestTagValue       = "test"
	albSecurityPolicyTestRequestId      = "fake-request-id"
)

func albSecurityPolicyStr(v string) *string { return &v }

// albSecurityPolicyTagObjectType mirrors the element type of the tags set.
func albSecurityPolicyTagObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}}
}

func albSecurityPolicyTestTags() types.Set {
	return types.SetValueMust(albSecurityPolicyTagObjectType(), []attr.Value{
		types.ObjectValueMust(
			map[string]attr.Type{
				"tag_key":   types.StringType,
				"tag_value": types.StringType,
			},
			map[string]attr.Value{
				"tag_key":   types.StringValue(albSecurityPolicyTestTagKey),
				"tag_value": types.StringValue(albSecurityPolicyTestTagValue),
			},
		),
	})
}

// albSecurityPolicyTestItem builds the DescribeSecurityPolicies response item.
func albSecurityPolicyTestItem() *albv20251030.SecurityPolicyInfo {
	return &albv20251030.SecurityPolicyInfo{
		SecurityPolicyId:   albSecurityPolicyStr(albSecurityPolicyTestId),
		SecurityPolicyName: albSecurityPolicyStr(albSecurityPolicyTestName),
		TLSVersions:        []*string{albSecurityPolicyStr(albSecurityPolicyTestTlsV12), albSecurityPolicyStr(albSecurityPolicyTestTlsV13)},
		Ciphers:            []*string{albSecurityPolicyStr(albSecurityPolicyTestCipherA), albSecurityPolicyStr(albSecurityPolicyTestCipherB)},
		Status:             albSecurityPolicyStr("Active"),
		CreateTime:         albSecurityPolicyStr("2024-01-01 00:00:00"),
		Tags: []*albv20251030.TagInfo{
			{
				TagKey:   albSecurityPolicyStr(albSecurityPolicyTestTagKey),
				TagValue: albSecurityPolicyStr(albSecurityPolicyTestTagValue),
			},
		},
	}
}

// albSecurityPolicyTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func albSecurityPolicyTestModel() svalb.AlbSecurityPolicyResourceModel {
	return svalb.AlbSecurityPolicyResourceModel{
		Id:                 types.StringValue(albSecurityPolicyTestId),
		SecurityPolicyName: types.StringValue(albSecurityPolicyTestName),
		TlsVersions: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(albSecurityPolicyTestTlsV12),
			types.StringValue(albSecurityPolicyTestTlsV13),
		}),
		Ciphers: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(albSecurityPolicyTestCipherA),
			types.StringValue(albSecurityPolicyTestCipherB),
		}),
		Tags: albSecurityPolicyTestTags(),
	}
}

// albSecurityPolicyTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type albSecurityPolicyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbSecurityPolicyTestContext(t *testing.T) *albSecurityPolicyTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbSecurityPolicyResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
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

	return &albSecurityPolicyTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albSecurityPolicyTestContext) plan(t *testing.T, m svalb.AlbSecurityPolicyResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albSecurityPolicyTestContext) state(t *testing.T, m svalb.AlbSecurityPolicyResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

func patchAlbSecurityPolicySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbSecurityPolicyDescribe stubs DescribeSecurityPolicies with a fixed
// list of security policies.
func stubAlbSecurityPolicyDescribe(patches *gomonkey.Patches, albClient *albv20251030.Client, items []*albv20251030.SecurityPolicyInfo) {
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicies", func(request *albv20251030.DescribeSecurityPoliciesRequest) (*albv20251030.DescribeSecurityPoliciesResponse, error) {
		return &albv20251030.DescribeSecurityPoliciesResponse{Response: &albv20251030.DescribeSecurityPoliciesResponseParams{
			SecurityPolicies: items,
			RequestId:        albSecurityPolicyStr(albSecurityPolicyTestRequestId),
		}}, nil
	})
}

func albSecurityPolicyStrings(t *testing.T, set types.Set) []string {
	t.Helper()

	var values []string
	if diags := set.ElementsAs(context.Background(), &values, false); diags.HasError() {
		t.Fatalf("failed to read the set elements: %v", diags.Errors())
	}

	return values
}

func assertAlbSecurityPolicyModel(t *testing.T, m svalb.AlbSecurityPolicyResourceModel, wantName string) {
	t.Helper()

	if m.Id.ValueString() != albSecurityPolicyTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albSecurityPolicyTestId)
	}
	if m.SecurityPolicyName.ValueString() != wantName {
		t.Errorf("security_policy_name = %q, want %q", m.SecurityPolicyName.ValueString(), wantName)
	}

	tlsVersions := albSecurityPolicyStrings(t, m.TlsVersions)
	if len(tlsVersions) != 2 {
		t.Errorf("tls_versions = %v, want two elements", tlsVersions)
	}

	ciphers := albSecurityPolicyStrings(t, m.Ciphers)
	if len(ciphers) != 2 {
		t.Errorf("ciphers = %v, want two elements", ciphers)
	}

	var tags []svalb.AlbSecurityPolicyTagModel
	if diags := m.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("failed to read the tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != albSecurityPolicyTestTagKey || tags[0].TagValue.ValueString() != albSecurityPolicyTestTagValue {
		t.Errorf("tags = %v, want one {%q %q} element", tags, albSecurityPolicyTestTagKey, albSecurityPolicyTestTagValue)
	}
}

// TestAlbSecurityPolicyMetadata verifies the registered type name.
func TestAlbSecurityPolicyMetadata(t *testing.T) {
	var resp resource.MetadataResponse
	svalb.NewAlbSecurityPolicyResource().Metadata(context.Background(), resource.MetadataRequest{}, &resp)

	if resp.TypeName != "tencentcloud_alb_security_policy" {
		t.Errorf("TypeName = %q, want tencentcloud_alb_security_policy", resp.TypeName)
	}
}

// TestAlbSecurityPolicyCreateSuccess verifies that Create sends every request
// field, tracks the returned security policy id and refreshes the state.
func TestAlbSecurityPolicyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)

	var captured *albv20251030.CreateSecurityPolicyRequest
	patches.ApplyMethodFunc(albClient, "CreateSecurityPolicy", func(request *albv20251030.CreateSecurityPolicyRequest) (*albv20251030.CreateSecurityPolicyResponse, error) {
		captured = request

		return &albv20251030.CreateSecurityPolicyResponse{Response: &albv20251030.CreateSecurityPolicyResponseParams{
			SecurityPolicyId: albSecurityPolicyStr(albSecurityPolicyTestId),
			RequestId:        albSecurityPolicyStr(albSecurityPolicyTestRequestId),
		}}, nil
	})
	stubAlbSecurityPolicyDescribe(patches, albClient, []*albv20251030.SecurityPolicyInfo{albSecurityPolicyTestItem()})

	model := albSecurityPolicyTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateSecurityPolicy request is nil")
	}
	if captured.SecurityPolicyName == nil || *captured.SecurityPolicyName != albSecurityPolicyTestName {
		t.Errorf("create request security_policy_name = %v, want %q", captured.SecurityPolicyName, albSecurityPolicyTestName)
	}
	if len(captured.TLSVersions) != 2 {
		t.Errorf("create request tls_versions = %v, want two elements", captured.TLSVersions)
	}
	if len(captured.Ciphers) != 2 {
		t.Errorf("create request ciphers = %v, want two elements", captured.Ciphers)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albSecurityPolicyTestTagKey {
		t.Errorf("create request tags = %v, want one element with key %q", captured.Tags, albSecurityPolicyTestTagKey)
	}
	if captured.ClientToken == nil || *captured.ClientToken == "" {
		t.Error("create request client_token must carry an idempotency token")
	}

	var got svalb.AlbSecurityPolicyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbSecurityPolicyModel(t, got, albSecurityPolicyTestName)
}

// TestAlbSecurityPolicyCreateEmptyId verifies that Create fails loudly when
// the API returns no security policy id.
func TestAlbSecurityPolicyCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateSecurityPolicy", func(request *albv20251030.CreateSecurityPolicyRequest) (*albv20251030.CreateSecurityPolicyResponse, error) {
		return &albv20251030.CreateSecurityPolicyResponse{Response: &albv20251030.CreateSecurityPolicyResponseParams{
			RequestId: albSecurityPolicyStr(albSecurityPolicyTestRequestId),
		}}, nil
	})

	model := albSecurityPolicyTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty security policy id")
	}
}

// TestAlbSecurityPolicyCreateApiError verifies API failures surface as errors.
func TestAlbSecurityPolicyCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateSecurityPolicy", func(request *albv20251030.CreateSecurityPolicyRequest) (*albv20251030.CreateSecurityPolicyResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := albSecurityPolicyTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbSecurityPolicyReadSuccess verifies Read refreshes all fields from the
// cloud, including values changed outside Terraform.
func TestAlbSecurityPolicyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)

	drifted := albSecurityPolicyTestItem()
	drifted.SecurityPolicyName = albSecurityPolicyStr(albSecurityPolicyTestNormalizedName)
	drifted.TLSVersions = []*string{albSecurityPolicyStr(albSecurityPolicyTestTlsV13)}
	drifted.Ciphers = []*string{albSecurityPolicyStr(albSecurityPolicyTestCipherA)}

	var captured *albv20251030.DescribeSecurityPoliciesRequest
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicies", func(request *albv20251030.DescribeSecurityPoliciesRequest) (*albv20251030.DescribeSecurityPoliciesResponse, error) {
		captured = request

		return &albv20251030.DescribeSecurityPoliciesResponse{Response: &albv20251030.DescribeSecurityPoliciesResponseParams{
			SecurityPolicies: []*albv20251030.SecurityPolicyInfo{drifted},
			RequestId:        albSecurityPolicyStr(albSecurityPolicyTestRequestId),
		}}, nil
	})

	model := albSecurityPolicyTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if captured == nil || len(captured.SecurityPolicyIds) != 1 || captured.SecurityPolicyIds[0] == nil || *captured.SecurityPolicyIds[0] != albSecurityPolicyTestId {
		t.Fatalf("DescribeSecurityPolicies was not filtered by the tracked security policy id")
	}

	var got svalb.AlbSecurityPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.SecurityPolicyName.ValueString() != albSecurityPolicyTestNormalizedName {
		t.Errorf("security_policy_name = %q, want the cloud value %q", got.SecurityPolicyName.ValueString(), albSecurityPolicyTestNormalizedName)
	}

	tlsVersions := albSecurityPolicyStrings(t, got.TlsVersions)
	if len(tlsVersions) != 1 || tlsVersions[0] != albSecurityPolicyTestTlsV13 {
		t.Errorf("tls_versions = %v, want the cloud value [%q]", tlsVersions, albSecurityPolicyTestTlsV13)
	}

	ciphers := albSecurityPolicyStrings(t, got.Ciphers)
	if len(ciphers) != 1 || ciphers[0] != albSecurityPolicyTestCipherA {
		t.Errorf("ciphers = %v, want the cloud value [%q]", ciphers, albSecurityPolicyTestCipherA)
	}
}

// TestAlbSecurityPolicyReadNotFound verifies that a describe list without the
// tracked security policy drops the resource from state.
func TestAlbSecurityPolicyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)
	stubAlbSecurityPolicyDescribe(patches, albClient, nil)

	model := albSecurityPolicyTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the security policy is confirmed gone")
	}
}

// TestAlbSecurityPolicyReadApiError verifies describe failures surface as
// errors.
func TestAlbSecurityPolicyReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicies", func(request *albv20251030.DescribeSecurityPoliciesRequest) (*albv20251030.DescribeSecurityPoliciesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := albSecurityPolicyTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestAlbSecurityPolicyUpdateSuccess verifies Update sends the planned values
// to ModifySecurityPolicyAttributes and persists them.
func TestAlbSecurityPolicyUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)

	var captured *albv20251030.ModifySecurityPolicyAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifySecurityPolicyAttributes", func(request *albv20251030.ModifySecurityPolicyAttributesRequest) (*albv20251030.ModifySecurityPolicyAttributesResponse, error) {
		captured = request

		return &albv20251030.ModifySecurityPolicyAttributesResponse{Response: &albv20251030.ModifySecurityPolicyAttributesResponseParams{
			RequestId: albSecurityPolicyStr(albSecurityPolicyTestRequestId),
		}}, nil
	})
	stubAlbSecurityPolicyDescribe(patches, albClient, []*albv20251030.SecurityPolicyInfo{albSecurityPolicyTestItem()})

	plannedModel := albSecurityPolicyTestModel()
	plannedModel.SecurityPolicyName = types.StringValue(albSecurityPolicyTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albSecurityPolicyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albSecurityPolicyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifySecurityPolicyAttributes request is nil")
	}
	if captured.SecurityPolicyId == nil || *captured.SecurityPolicyId != albSecurityPolicyTestId {
		t.Errorf("update request security_policy_id = %v, want %q", captured.SecurityPolicyId, albSecurityPolicyTestId)
	}
	if captured.SecurityPolicyName == nil || *captured.SecurityPolicyName != albSecurityPolicyTestRenamedName {
		t.Errorf("update request security_policy_name = %v, want the planned %q", captured.SecurityPolicyName, albSecurityPolicyTestRenamedName)
	}
	if len(captured.TLSVersions) != 2 {
		t.Errorf("update request tls_versions = %v, want two elements", captured.TLSVersions)
	}
	if len(captured.Ciphers) != 2 {
		t.Errorf("update request ciphers = %v, want two elements", captured.Ciphers)
	}

	var got svalb.AlbSecurityPolicyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbSecurityPolicyModel(t, got, albSecurityPolicyTestRenamedName)
}

// TestAlbSecurityPolicyUpdateApiError verifies modify failures surface as
// errors.
func TestAlbSecurityPolicyUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "ModifySecurityPolicyAttributes", func(request *albv20251030.ModifySecurityPolicyAttributesRequest) (*albv20251030.ModifySecurityPolicyAttributesResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := albSecurityPolicyTestModel()
	plannedModel.SecurityPolicyName = types.StringValue(albSecurityPolicyTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albSecurityPolicyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albSecurityPolicyTestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestAlbSecurityPolicyDeleteSuccess verifies Delete sends the tracked id.
func TestAlbSecurityPolicyDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteSecurityPolicyRequest
	patches.ApplyMethodFunc(albClient, "DeleteSecurityPolicy", func(request *albv20251030.DeleteSecurityPolicyRequest) (*albv20251030.DeleteSecurityPolicyResponse, error) {
		captured = request

		return &albv20251030.DeleteSecurityPolicyResponse{Response: &albv20251030.DeleteSecurityPolicyResponseParams{
			RequestId: albSecurityPolicyStr(albSecurityPolicyTestRequestId),
		}}, nil
	})

	model := albSecurityPolicyTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteSecurityPolicy request is nil")
	}
	if len(captured.SecurityPolicyIds) != 1 || captured.SecurityPolicyIds[0] == nil || *captured.SecurityPolicyIds[0] != albSecurityPolicyTestId {
		t.Errorf("delete request security_policy_ids = %v, want [%q]", captured.SecurityPolicyIds, albSecurityPolicyTestId)
	}
}

// TestAlbSecurityPolicyDeleteApiError verifies delete failures surface as
// errors.
func TestAlbSecurityPolicyDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbSecurityPolicyTestContext(t)
	albClient := patchAlbSecurityPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteSecurityPolicy", func(request *albv20251030.DeleteSecurityPolicyRequest) (*albv20251030.DeleteSecurityPolicyResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	model := albSecurityPolicyTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
