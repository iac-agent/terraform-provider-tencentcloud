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
	albHealthCheckTemplateTestId                  = "hct-12345"
	albHealthCheckTemplateTestName                = "tf-example-hct"
	albHealthCheckTemplateTestRenamedName         = "tf-example-hct-renamed"
	albHealthCheckTemplateTestCloudNormalizedName = "tf-example-hct-normalized"
	albHealthCheckTemplateTestProtocol            = "HTTP"
	albHealthCheckTemplateTestCloudProtocol       = "HTTPS"
	albHealthCheckTemplateTestHost                = "example.com"
	albHealthCheckTemplateTestPath                = "/healthz"
	albHealthCheckTemplateTestMethod              = "HEAD"
	albHealthCheckTemplateTestHttpVersion         = "HTTP1.1"
	albHealthCheckTemplateTestCode                = "http_2xx"
	albHealthCheckTemplateTestDriftedCode         = "http_3xx"
	albHealthCheckTemplateTestTagKeyA             = "env"
	albHealthCheckTemplateTestTagValueA           = "test"
	albHealthCheckTemplateTestTagKeyB             = "owner"
	albHealthCheckTemplateTestTagValueB           = "terraform"
	albHealthCheckTemplateTestRequestId           = "fake-request-id"
)

func albHealthCheckTemplateStr(v string) *string { return &v }

func albHealthCheckTemplateUint64(v uint64) *uint64 { return &v }

// albHealthCheckTemplateTestItem builds the DescribeHealthCheckTemplates
// response item.
func albHealthCheckTemplateTestItem() *albv20251030.HealthCheckTemplate {
	return &albv20251030.HealthCheckTemplate{
		HealthCheckTemplateId:         albHealthCheckTemplateStr(albHealthCheckTemplateTestId),
		HealthCheckTemplateName:       albHealthCheckTemplateStr(albHealthCheckTemplateTestName),
		HealthCheckProtocol:           albHealthCheckTemplateStr(albHealthCheckTemplateTestProtocol),
		HealthCheckHost:               albHealthCheckTemplateStr(albHealthCheckTemplateTestHost),
		HealthCheckPath:               albHealthCheckTemplateStr(albHealthCheckTemplateTestPath),
		HealthCheckMethod:             albHealthCheckTemplateStr(albHealthCheckTemplateTestMethod),
		HealthCheckHttpVersion:        albHealthCheckTemplateStr(albHealthCheckTemplateTestHttpVersion),
		HealthCheckCodes:              []*string{albHealthCheckTemplateStr(albHealthCheckTemplateTestCode)},
		HealthCheckHealthyThreshold:   albHealthCheckTemplateUint64(3),
		HealthCheckUnhealthyThreshold: albHealthCheckTemplateUint64(4),
		HealthCheckInterval:           albHealthCheckTemplateUint64(10),
		HealthCheckTimeout:            albHealthCheckTemplateUint64(5),
		HealthCheckPort:               albHealthCheckTemplateUint64(80),
		Tags: []*albv20251030.TagInfo{
			{TagKey: albHealthCheckTemplateStr(albHealthCheckTemplateTestTagKeyA), TagValue: albHealthCheckTemplateStr(albHealthCheckTemplateTestTagValueA)},
			{TagKey: albHealthCheckTemplateStr(albHealthCheckTemplateTestTagKeyB), TagValue: albHealthCheckTemplateStr(albHealthCheckTemplateTestTagValueB)},
		},
	}
}

// albHealthCheckTemplateTestTag creates one element of the tags set.
func albHealthCheckTemplateTestTag(key, value string) attr.Value {
	return types.ObjectValueMust(
		albHealthCheckTemplateTagAttrTypes(),
		map[string]attr.Value{
			"tag_key":   types.StringValue(key),
			"tag_value": types.StringValue(value),
		},
	)
}

func albHealthCheckTemplateTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albHealthCheckTemplateTestModel builds the terraform model used for
// plan/state; every attribute carries an explicit typed value.
func albHealthCheckTemplateTestModel() svalb.AlbHealthCheckTemplateResourceModel {
	return svalb.AlbHealthCheckTemplateResourceModel{
		Id:                            types.StringValue(albHealthCheckTemplateTestId),
		HealthCheckCodes:              types.SetValueMust(types.StringType, []attr.Value{types.StringValue(albHealthCheckTemplateTestCode)}),
		HealthCheckHealthyThreshold:   types.Int64Value(3),
		HealthCheckHost:               types.StringValue(albHealthCheckTemplateTestHost),
		HealthCheckHttpVersion:        types.StringValue(albHealthCheckTemplateTestHttpVersion),
		HealthCheckInterval:           types.Int64Value(10),
		HealthCheckMethod:             types.StringValue(albHealthCheckTemplateTestMethod),
		HealthCheckPath:               types.StringValue(albHealthCheckTemplateTestPath),
		HealthCheckPort:               types.Int64Value(80),
		HealthCheckProtocol:           types.StringValue(albHealthCheckTemplateTestProtocol),
		HealthCheckTemplateName:       types.StringValue(albHealthCheckTemplateTestName),
		HealthCheckTimeout:            types.Int64Value(5),
		HealthCheckUnhealthyThreshold: types.Int64Value(4),
		Tags: types.SetValueMust(albHealthCheckTemplateTagObjectType(), []attr.Value{
			albHealthCheckTemplateTestTag(albHealthCheckTemplateTestTagKeyA, albHealthCheckTemplateTestTagValueA),
			albHealthCheckTemplateTestTag(albHealthCheckTemplateTestTagKeyB, albHealthCheckTemplateTestTagValueB),
		}),
	}
}

func albHealthCheckTemplateTagObjectType() attr.Type {
	return types.ObjectType{AttrTypes: albHealthCheckTemplateTagAttrTypes()}
}

// albHealthCheckTemplateTestCreateModel is the create-time plan: the user sets
// the name only, so every other attribute is unknown (Computed/Optional+Computed
// planned unknown when the user omits it at create).
func albHealthCheckTemplateTestCreateModel() svalb.AlbHealthCheckTemplateResourceModel {
	return svalb.AlbHealthCheckTemplateResourceModel{
		Id:                            types.StringUnknown(),
		HealthCheckCodes:              types.SetUnknown(types.StringType),
		HealthCheckHealthyThreshold:   types.Int64Unknown(),
		HealthCheckHost:               types.StringUnknown(),
		HealthCheckHttpVersion:        types.StringUnknown(),
		HealthCheckInterval:           types.Int64Unknown(),
		HealthCheckMethod:             types.StringUnknown(),
		HealthCheckPath:               types.StringUnknown(),
		HealthCheckPort:               types.Int64Unknown(),
		HealthCheckProtocol:           types.StringUnknown(),
		HealthCheckTemplateName:       types.StringValue(albHealthCheckTemplateTestName),
		HealthCheckTimeout:            types.Int64Unknown(),
		HealthCheckUnhealthyThreshold: types.Int64Unknown(),
		Tags:                          types.SetUnknown(albHealthCheckTemplateTagObjectType()),
	}
}

// patchAlbHealthCheckTemplateSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods each case patches.
func patchAlbHealthCheckTemplateSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// albHealthCheckTemplateTestContext wires the resource to a configured client.
type albHealthCheckTemplateTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbHealthCheckTemplateTestContext(t *testing.T) *albHealthCheckTemplateTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbHealthCheckTemplateResource()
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

	return &albHealthCheckTemplateTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albHealthCheckTemplateTestContext) plan(t *testing.T, m svalb.AlbHealthCheckTemplateResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albHealthCheckTemplateTestContext) state(t *testing.T, m svalb.AlbHealthCheckTemplateResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestAlbHealthCheckTemplateMetadataAndSchema verifies the registered type name
// and the import support of the resource.
func TestAlbHealthCheckTemplateMetadataAndSchema(t *testing.T) {
	ctx := newAlbHealthCheckTemplateTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_health_check_template" {
		t.Errorf("type name = %q, want %q", metadataResp.TypeName, "tencentcloud_alb_health_check_template")
	}

	if _, ok := ctx.resource.(resource.ResourceWithImportState); !ok {
		t.Error("resource should implement resource.ResourceWithImportState")
	}

	if _, ok := ctx.schema.Attributes["tags"]; !ok {
		t.Error("schema should declare the tags attribute")
	}
}

// TestAlbHealthCheckTemplateCreateSuccess verifies that Create sends every
// planned attribute, tracks the returned id and merges the unknown computed
// values from the read-back.
func TestAlbHealthCheckTemplateCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateHealthCheckTemplateRequest
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplate", func(req *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		captured = req

		return &albv20251030.CreateHealthCheckTemplateResponse{Response: &albv20251030.CreateHealthCheckTemplateResponseParams{
			HealthCheckTemplateId: albHealthCheckTemplateStr(albHealthCheckTemplateTestId),
			RequestId:             albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		if len(req.HealthCheckTemplateIds) != 1 || req.HealthCheckTemplateIds[0] == nil {
			t.Errorf("expected the health check template id filter to be passed")
		} else if got := *req.HealthCheckTemplateIds[0]; got != albHealthCheckTemplateTestId {
			t.Errorf("describe filter id = %q, want %q", got, albHealthCheckTemplateTestId)
		}

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()},
			RequestId:            albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	model := albHealthCheckTemplateTestCreateModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateHealthCheckTemplate request is nil")
	}
	if captured.HealthCheckTemplateName == nil || *captured.HealthCheckTemplateName != albHealthCheckTemplateTestName {
		t.Errorf("create request health_check_template_name = %v, want %q", captured.HealthCheckTemplateName, albHealthCheckTemplateTestName)
	}
	if captured.HealthCheckCodes != nil {
		t.Errorf("create request health_check_codes = %v, want nil (planned unknown)", captured.HealthCheckCodes)
	}
	if captured.Tags != nil {
		t.Errorf("create request tags = %v, want nil (planned unknown)", captured.Tags)
	}

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albHealthCheckTemplateTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), albHealthCheckTemplateTestId)
	}
	if got.HealthCheckTemplateName.ValueString() != albHealthCheckTemplateTestName {
		t.Errorf("health_check_template_name = %q, want the planned %q", got.HealthCheckTemplateName.ValueString(), albHealthCheckTemplateTestName)
	}
	// Unknown planned values adopt the read-back answer.
	if got.HealthCheckProtocol.ValueString() != albHealthCheckTemplateTestProtocol {
		t.Errorf("health_check_protocol = %q, want the read-back %q", got.HealthCheckProtocol.ValueString(), albHealthCheckTemplateTestProtocol)
	}
	if got.HealthCheckInterval.ValueInt64() != 10 {
		t.Errorf("health_check_interval = %d, want the read-back 10", got.HealthCheckInterval.ValueInt64())
	}
	var codes []string
	if diags := got.HealthCheckCodes.ElementsAs(context.Background(), &codes, false); diags.HasError() {
		t.Fatalf("health_check_codes: %v", diags.Errors())
	}
	if len(codes) != 1 || codes[0] != albHealthCheckTemplateTestCode {
		t.Errorf("health_check_codes = %v, want [%q]", codes, albHealthCheckTemplateTestCode)
	}
	var tags []svalb.AlbHealthCheckTemplateTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 2 {
		t.Errorf("tags = %v, want 2 items", tags)
	}
}

// TestAlbHealthCheckTemplateCreateEmptyId verifies that Create fails loudly when
// the API returns no template id.
func TestAlbHealthCheckTemplateCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplate", func(req *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		return &albv20251030.CreateHealthCheckTemplateResponse{Response: &albv20251030.CreateHealthCheckTemplateResponseParams{
			RequestId: albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	model := albHealthCheckTemplateTestCreateModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty health check template id")
	}
}

// TestAlbHealthCheckTemplateCreateApiError verifies that API failures surface as
// errors.
func TestAlbHealthCheckTemplateCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplate", func(req *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := albHealthCheckTemplateTestCreateModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbHealthCheckTemplateReadSuccess verifies that Read refreshes every
// attribute from the cloud.
func TestAlbHealthCheckTemplateReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var gotTemplateId string
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		if len(req.HealthCheckTemplateIds) != 1 || req.HealthCheckTemplateIds[0] == nil {
			t.Errorf("expected the health check template id filter to be passed")
		} else {
			gotTemplateId = *req.HealthCheckTemplateIds[0]
		}

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()},
			RequestId:            albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTemplateId != albHealthCheckTemplateTestId {
		t.Errorf("DescribeHealthCheckTemplates called with %q, want %q", gotTemplateId, albHealthCheckTemplateTestId)
	}

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.HealthCheckProtocol.ValueString() != albHealthCheckTemplateTestProtocol {
		t.Errorf("health_check_protocol = %q, want %q", got.HealthCheckProtocol.ValueString(), albHealthCheckTemplateTestProtocol)
	}
	if got.HealthCheckTimeout.ValueInt64() != 5 {
		t.Errorf("health_check_timeout = %d, want 5", got.HealthCheckTimeout.ValueInt64())
	}
	if got.HealthCheckUnhealthyThreshold.ValueInt64() != 4 {
		t.Errorf("health_check_unhealthy_threshold = %d, want 4", got.HealthCheckUnhealthyThreshold.ValueInt64())
	}
	if got.HealthCheckPort.ValueInt64() != 80 {
		t.Errorf("health_check_port = %d, want 80", got.HealthCheckPort.ValueInt64())
	}
	if got.HealthCheckPath.ValueString() != albHealthCheckTemplateTestPath {
		t.Errorf("health_check_path = %q, want %q", got.HealthCheckPath.ValueString(), albHealthCheckTemplateTestPath)
	}
}

// TestAlbHealthCheckTemplateReadDetectsCodesDrift verifies that a
// user-configurable collection is refreshed from the cloud, so a change made
// outside Terraform shows up in the next plan.
func TestAlbHealthCheckTemplateReadDetectsCodesDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		drifted := albHealthCheckTemplateTestItem()
		drifted.HealthCheckCodes = []*string{albHealthCheckTemplateStr(albHealthCheckTemplateTestDriftedCode)}

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{drifted},
			RequestId:            albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var codes []string
	if diags := got.HealthCheckCodes.ElementsAs(context.Background(), &codes, false); diags.HasError() {
		t.Fatalf("health_check_codes: %v", diags.Errors())
	}
	if len(codes) != 1 || codes[0] != albHealthCheckTemplateTestDriftedCode {
		t.Errorf("health_check_codes = %v, want the cloud value [%q]", codes, albHealthCheckTemplateTestDriftedCode)
	}
}

// TestAlbHealthCheckTemplateReadNotFound verifies that a describe answer without
// the tracked template drops the resource from state.
func TestAlbHealthCheckTemplateReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			RequestId: albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the health check template is confirmed gone")
	}
}

// TestAlbHealthCheckTemplateReadApiError verifies that describe failures surface
// as errors.
func TestAlbHealthCheckTemplateReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestAlbHealthCheckTemplateUpdateSuccess verifies that Update sends the PLANNED
// values to the modify request, keeps every KNOWN planned value verbatim and
// resolves the UNKNOWN computed values from the read-back.
func TestAlbHealthCheckTemplateUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyHealthCheckTemplateRequest
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplate", func(req *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		captured = req

		return &albv20251030.ModifyHealthCheckTemplateResponse{Response: &albv20251030.ModifyHealthCheckTemplateResponseParams{
			RequestId: albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		normalized := albHealthCheckTemplateTestItem()
		normalized.HealthCheckTemplateName = albHealthCheckTemplateStr(albHealthCheckTemplateTestCloudNormalizedName)
		normalized.HealthCheckProtocol = albHealthCheckTemplateStr(albHealthCheckTemplateTestCloudProtocol)

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{normalized},
			RequestId:            albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	plannedModel := albHealthCheckTemplateTestModel()
	plannedModel.HealthCheckTemplateName = types.StringValue(albHealthCheckTemplateTestRenamedName)
	plannedModel.HealthCheckProtocol = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albHealthCheckTemplateTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyHealthCheckTemplate request is nil")
	}
	if captured.HealthCheckTemplateId == nil || *captured.HealthCheckTemplateId != albHealthCheckTemplateTestId {
		t.Errorf("update request health_check_template_id = %v, want %q", captured.HealthCheckTemplateId, albHealthCheckTemplateTestId)
	}
	if captured.HealthCheckTemplateName == nil || *captured.HealthCheckTemplateName != albHealthCheckTemplateTestRenamedName {
		t.Errorf("update request health_check_template_name = %v, want the planned %q", captured.HealthCheckTemplateName, albHealthCheckTemplateTestRenamedName)
	}
	if captured.HealthCheckInterval == nil || *captured.HealthCheckInterval != 10 {
		t.Errorf("update request health_check_interval = %v, want 10", captured.HealthCheckInterval)
	}
	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albHealthCheckTemplateTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), albHealthCheckTemplateTestId)
	}
	if got.HealthCheckTemplateName.ValueString() != albHealthCheckTemplateTestRenamedName {
		t.Errorf("health_check_template_name = %q, want the planned value %q (never the diverging cloud value)", got.HealthCheckTemplateName.ValueString(), albHealthCheckTemplateTestRenamedName)
	}
	if got.HealthCheckProtocol.ValueString() != albHealthCheckTemplateTestCloudProtocol {
		t.Errorf("health_check_protocol = %q, want the read-back value %q (planned unknown)", got.HealthCheckProtocol.ValueString(), albHealthCheckTemplateTestCloudProtocol)
	}
}

// TestAlbHealthCheckTemplateUpdateNoChangeSkipsModify verifies that an update
// whose plan equals the state calls no write API, while the read-back still runs.
func TestAlbHealthCheckTemplateUpdateNoChangeSkipsModify(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplate", func(req *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()},
			RequestId:            albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	plannedModel := albHealthCheckTemplateTestModel()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albHealthCheckTemplateTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyHealthCheckTemplate was called %d time(s) for an unchanged plan", modifyCalls)
	}

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.HealthCheckTemplateName.ValueString() != albHealthCheckTemplateTestName {
		t.Errorf("health_check_template_name = %q, want %q", got.HealthCheckTemplateName.ValueString(), albHealthCheckTemplateTestName)
	}
}

// TestAlbHealthCheckTemplateUpdateApiError verifies that modify failures surface
// as errors.
func TestAlbHealthCheckTemplateUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplate", func(req *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := albHealthCheckTemplateTestModel()
	plannedModel.HealthCheckTimeout = types.Int64Value(20)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albHealthCheckTemplateTestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestAlbHealthCheckTemplateDeleteSuccess verifies that Delete sends the tracked
// template id.
func TestAlbHealthCheckTemplateDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteHealthCheckTemplatesRequest
	patches.ApplyMethodFunc(albClient, "DeleteHealthCheckTemplates", func(req *albv20251030.DeleteHealthCheckTemplatesRequest) (*albv20251030.DeleteHealthCheckTemplatesResponse, error) {
		captured = req

		return &albv20251030.DeleteHealthCheckTemplatesResponse{Response: &albv20251030.DeleteHealthCheckTemplatesResponseParams{
			RequestId: albHealthCheckTemplateStr(albHealthCheckTemplateTestRequestId),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteHealthCheckTemplates request is nil")
	}
	if len(captured.HealthCheckTemplateIds) != 1 || captured.HealthCheckTemplateIds[0] == nil {
		t.Fatalf("delete request health_check_template_ids = %v, want one id", captured.HealthCheckTemplateIds)
	}
	if got := *captured.HealthCheckTemplateIds[0]; got != albHealthCheckTemplateTestId {
		t.Errorf("delete request id = %q, want %q", got, albHealthCheckTemplateTestId)
	}
}

// TestAlbHealthCheckTemplateDeleteApiError verifies that delete failures surface
// as errors.
func TestAlbHealthCheckTemplateDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteHealthCheckTemplates", func(req *albv20251030.DeleteHealthCheckTemplatesRequest) (*albv20251030.DeleteHealthCheckTemplatesResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
