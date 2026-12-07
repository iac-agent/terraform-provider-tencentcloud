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
	"github.com/stretchr/testify/assert"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albHealthCheckTemplateTestId             = "hct-12345678"
	albHealthCheckTemplateTestName           = "tf-example-hct"
	albHealthCheckTemplateTestRenamedName    = "tf-example-hct-renamed"
	albHealthCheckTemplateTestNormalizedName = "tf-example-hct-normalized"
	albHealthCheckTemplateTestProtocol       = "HTTP"
	albHealthCheckTemplateTestHttpVersion    = "HTTP1.1"
	albHealthCheckTemplateTestMethod         = "HEAD"
	albHealthCheckTemplateTestPath           = "/"
	albHealthCheckTemplateTestHost           = "example.com"
	albHealthCheckTemplateTestCode           = "http_2xx"
	albHealthCheckTemplateTestTagKey         = "tf-example-key"
	albHealthCheckTemplateTestTagValue       = "tf-example-value"
)

var (
	albHealthCheckTemplateTestPort        = uint64(8080)
	albHealthCheckTemplateTestInterval    = uint64(5)
	albHealthCheckTemplateTestTimeout     = uint64(2)
	albHealthCheckTemplateTestHealthy     = uint64(2)
	albHealthCheckTemplateTestUnhealthy   = uint64(3)
	albHealthCheckTemplateTestPortChanged = uint64(9090)
)

func albHealthCheckTemplateStr(v string) *string { return &v }

func albHealthCheckTemplateUint(v uint64) *uint64 { return &v }

// albHealthCheckTemplateTestItem builds the DescribeHealthCheckTemplates
// response item.
func albHealthCheckTemplateTestItem() *albv20251030.HealthCheckTemplate {
	return &albv20251030.HealthCheckTemplate{
		HealthCheckTemplateId:         albHealthCheckTemplateStr(albHealthCheckTemplateTestId),
		HealthCheckTemplateName:       albHealthCheckTemplateStr(albHealthCheckTemplateTestName),
		HealthCheckProtocol:           albHealthCheckTemplateStr(albHealthCheckTemplateTestProtocol),
		HealthCheckHttpVersion:        albHealthCheckTemplateStr(albHealthCheckTemplateTestHttpVersion),
		HealthCheckMethod:             albHealthCheckTemplateStr(albHealthCheckTemplateTestMethod),
		HealthCheckPath:               albHealthCheckTemplateStr(albHealthCheckTemplateTestPath),
		HealthCheckHost:               albHealthCheckTemplateStr(albHealthCheckTemplateTestHost),
		HealthCheckPort:               albHealthCheckTemplateUint(albHealthCheckTemplateTestPort),
		HealthCheckCodes:              []*string{albHealthCheckTemplateStr(albHealthCheckTemplateTestCode)},
		HealthCheckInterval:           albHealthCheckTemplateUint(albHealthCheckTemplateTestInterval),
		HealthCheckTimeout:            albHealthCheckTemplateUint(albHealthCheckTemplateTestTimeout),
		HealthCheckHealthyThreshold:   albHealthCheckTemplateUint(albHealthCheckTemplateTestHealthy),
		HealthCheckUnhealthyThreshold: albHealthCheckTemplateUint(albHealthCheckTemplateTestUnhealthy),
		Tags: []*albv20251030.TagInfo{
			{
				TagKey:   albHealthCheckTemplateStr(albHealthCheckTemplateTestTagKey),
				TagValue: albHealthCheckTemplateStr(albHealthCheckTemplateTestTagValue),
			},
		},
		CreateTime: albHealthCheckTemplateStr("2024-01-01 00:00:00"),
		ModifyTime: albHealthCheckTemplateStr("2024-01-01 00:00:00"),
	}
}

// albHealthCheckTemplateTagsElemType mirrors the tags element type declared by
// the resource schema.
func albHealthCheckTemplateTagsElemType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}}
}

// albHealthCheckTemplateTestTags builds the tags set used by the model.
func albHealthCheckTemplateTestTags() types.Set {
	return types.SetValueMust(albHealthCheckTemplateTagsElemType(), []attr.Value{
		types.ObjectValueMust(
			map[string]attr.Type{
				"tag_key":   types.StringType,
				"tag_value": types.StringType,
			},
			map[string]attr.Value{
				"tag_key":   types.StringValue(albHealthCheckTemplateTestTagKey),
				"tag_value": types.StringValue(albHealthCheckTemplateTestTagValue),
			},
		),
	})
}

// albHealthCheckTemplateTestModel builds the terraform model used for
// plan/state. Every field carries an explicit typed value so tfsdk reflection
// never sees a zero value.
func albHealthCheckTemplateTestModel() svalb.AlbHealthCheckTemplateResourceModel {
	return svalb.AlbHealthCheckTemplateResourceModel{
		Id:                            types.StringValue(albHealthCheckTemplateTestId),
		HealthCheckTemplateName:       types.StringValue(albHealthCheckTemplateTestName),
		HealthCheckProtocol:           types.StringValue(albHealthCheckTemplateTestProtocol),
		HealthCheckHttpVersion:        types.StringValue(albHealthCheckTemplateTestHttpVersion),
		HealthCheckMethod:             types.StringValue(albHealthCheckTemplateTestMethod),
		HealthCheckPath:               types.StringValue(albHealthCheckTemplateTestPath),
		HealthCheckHost:               types.StringValue(albHealthCheckTemplateTestHost),
		HealthCheckPort:               types.Int64Value(int64(albHealthCheckTemplateTestPort)),
		HealthCheckCodes:              types.SetValueMust(types.StringType, []attr.Value{types.StringValue(albHealthCheckTemplateTestCode)}),
		HealthCheckInterval:           types.Int64Value(int64(albHealthCheckTemplateTestInterval)),
		HealthCheckTimeout:            types.Int64Value(int64(albHealthCheckTemplateTestTimeout)),
		HealthCheckHealthyThreshold:   types.Int64Value(int64(albHealthCheckTemplateTestHealthy)),
		HealthCheckUnhealthyThreshold: types.Int64Value(int64(albHealthCheckTemplateTestUnhealthy)),
		Tags:                          albHealthCheckTemplateTestTags(),
	}
}

// albHealthCheckTemplateCreateModel builds the plan of a creation where the
// practitioner omitted health_check_method: the id is unknown before apply and
// the omitted Optional+Computed attribute is unknown too.
func albHealthCheckTemplateCreateModel() svalb.AlbHealthCheckTemplateResourceModel {
	m := albHealthCheckTemplateTestModel()
	m.Id = types.StringUnknown()
	m.HealthCheckMethod = types.StringUnknown()

	return m
}

// assertAlbHealthCheckTemplateModel asserts every model field against the
// values reported by albHealthCheckTemplateTestItem.
func assertAlbHealthCheckTemplateModel(t *testing.T, m svalb.AlbHealthCheckTemplateResourceModel) {
	t.Helper()

	assert.Equal(t, albHealthCheckTemplateTestId, m.Id.ValueString())
	assert.Equal(t, albHealthCheckTemplateTestName, m.HealthCheckTemplateName.ValueString())
	assert.Equal(t, albHealthCheckTemplateTestProtocol, m.HealthCheckProtocol.ValueString())
	assert.Equal(t, albHealthCheckTemplateTestHttpVersion, m.HealthCheckHttpVersion.ValueString())
	assert.Equal(t, albHealthCheckTemplateTestMethod, m.HealthCheckMethod.ValueString())
	assert.Equal(t, albHealthCheckTemplateTestPath, m.HealthCheckPath.ValueString())
	assert.Equal(t, albHealthCheckTemplateTestHost, m.HealthCheckHost.ValueString())
	assert.Equal(t, int64(albHealthCheckTemplateTestPort), m.HealthCheckPort.ValueInt64())
	assert.Equal(t, int64(albHealthCheckTemplateTestInterval), m.HealthCheckInterval.ValueInt64())
	assert.Equal(t, int64(albHealthCheckTemplateTestTimeout), m.HealthCheckTimeout.ValueInt64())
	assert.Equal(t, int64(albHealthCheckTemplateTestHealthy), m.HealthCheckHealthyThreshold.ValueInt64())
	assert.Equal(t, int64(albHealthCheckTemplateTestUnhealthy), m.HealthCheckUnhealthyThreshold.ValueInt64())

	var codes []string
	if diags := m.HealthCheckCodes.ElementsAs(context.Background(), &codes, false); diags.HasError() {
		t.Fatalf("health_check_codes: %v", diags.Errors())
	}
	assert.Equal(t, []string{albHealthCheckTemplateTestCode}, codes)

	var tags []svalb.AlbHealthCheckTemplateTagModel
	if diags := m.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	assert.Len(t, tags, 1)
	if len(tags) == 1 {
		assert.Equal(t, albHealthCheckTemplateTestTagKey, tags[0].TagKey.ValueString())
		assert.Equal(t, albHealthCheckTemplateTestTagValue, tags[0].TagValue.ValueString())
	}
}

// patchAlbHealthCheckTemplateSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchAlbHealthCheckTemplateSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// albHealthCheckTemplateTestContext wires the resource to a configured client;
// the SDK client methods are stubbed per test case.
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

// TestAlbHealthCheckTemplate_MetadataAndSchema validates metadata and the
// schema definition.
func TestAlbHealthCheckTemplate_MetadataAndSchema(t *testing.T) {
	r := svalb.NewAlbHealthCheckTemplateResource()

	metaResp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), resource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_health_check_template", metaResp.TypeName)

	ctx := newAlbHealthCheckTemplateTestContext(t)
	attrs := ctx.schema.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["health_check_template_name"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["health_check_template_name"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["health_check_interval"].(schema.Int64Attribute).Optional)
	assert.True(t, attrs["health_check_interval"].(schema.Int64Attribute).Computed)
	assert.True(t, attrs["health_check_codes"].(schema.SetAttribute).Computed)

	tags, ok := attrs["tags"].(schema.SetNestedAttribute)
	assert.True(t, ok)
	assert.True(t, tags.Optional)
	assert.True(t, tags.NestedObject.Attributes["tag_key"].(schema.StringAttribute).Required)
	assert.True(t, tags.NestedObject.Attributes["tag_value"].(schema.StringAttribute).Required)

	// Paging knobs, cloud timestamps and the preview switch are not exposed.
	assert.NotContains(t, attrs, "next_token")
	assert.NotContains(t, attrs, "max_results")
	assert.NotContains(t, attrs, "create_time")
	assert.NotContains(t, attrs, "modify_time")
	assert.NotContains(t, attrs, "dry_run")
}

// TestAlbHealthCheckTemplate_CreateSuccess verifies that Create sends every
// request field, tracks the returned template id and refreshes the state.
func TestAlbHealthCheckTemplate_CreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateHealthCheckTemplateRequest
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplate", func(request *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		captured = request

		return &albv20251030.CreateHealthCheckTemplateResponse{Response: &albv20251030.CreateHealthCheckTemplateResponseParams{
			HealthCheckTemplateId: albHealthCheckTemplateStr(albHealthCheckTemplateTestId),
			RequestId:             albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()},
			RequestId:            albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	model := albHealthCheckTemplateCreateModel()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateHealthCheckTemplate request is nil")
	}
	assert.Equal(t, albHealthCheckTemplateTestName, *captured.HealthCheckTemplateName)
	assert.Equal(t, albHealthCheckTemplateTestProtocol, *captured.HealthCheckProtocol)
	assert.Equal(t, albHealthCheckTemplateTestHttpVersion, *captured.HealthCheckHttpVersion)
	assert.Equal(t, albHealthCheckTemplateTestPath, *captured.HealthCheckPath)
	assert.Equal(t, albHealthCheckTemplateTestHost, *captured.HealthCheckHost)
	assert.Equal(t, albHealthCheckTemplateTestPort, *captured.HealthCheckPort)
	assert.Equal(t, albHealthCheckTemplateTestInterval, *captured.HealthCheckInterval)
	assert.Equal(t, albHealthCheckTemplateTestTimeout, *captured.HealthCheckTimeout)
	assert.Equal(t, albHealthCheckTemplateTestHealthy, *captured.HealthCheckHealthyThreshold)
	assert.Equal(t, albHealthCheckTemplateTestUnhealthy, *captured.HealthCheckUnhealthyThreshold)
	assert.Len(t, captured.HealthCheckCodes, 1)
	if len(captured.HealthCheckCodes) == 1 {
		assert.Equal(t, albHealthCheckTemplateTestCode, *captured.HealthCheckCodes[0])
	}
	assert.Len(t, captured.Tags, 1)
	if len(captured.Tags) == 1 {
		assert.Equal(t, albHealthCheckTemplateTestTagKey, *captured.Tags[0].TagKey)
		assert.Equal(t, albHealthCheckTemplateTestTagValue, *captured.Tags[0].TagValue)
	}
	// health_check_method was omitted in the plan and must not be sent.
	assert.Nil(t, captured.HealthCheckMethod)

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// health_check_method was unknown in the plan, so the read-back value is
	// adopted: only a Create that reads the resource back can know it.
	assert.Equal(t, albHealthCheckTemplateTestMethod, got.HealthCheckMethod.ValueString())
	assertAlbHealthCheckTemplateModel(t, got)
}

// TestAlbHealthCheckTemplate_CreateEmptyId verifies that Create fails loudly
// when the API returns no template id.
func TestAlbHealthCheckTemplate_CreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplate", func(request *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		return &albv20251030.CreateHealthCheckTemplateResponse{Response: &albv20251030.CreateHealthCheckTemplateResponseParams{
			RequestId: albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	model := albHealthCheckTemplateCreateModel()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty health check template id")
	}
}

// TestAlbHealthCheckTemplate_CreateApiError verifies that API failures surface
// as diagnostics.
func TestAlbHealthCheckTemplate_CreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplate", func(request *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := albHealthCheckTemplateCreateModel()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbHealthCheckTemplate_ReadSuccess verifies that Read queries by id and
// records the cloud values.
func TestAlbHealthCheckTemplate_ReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var gotTemplateId string
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		if len(request.HealthCheckTemplateIds) != 1 || request.HealthCheckTemplateIds[0] == nil {
			t.Errorf("expected the health check template id filter to be passed")
		} else {
			gotTemplateId = *request.HealthCheckTemplateIds[0]
		}

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()},
			RequestId:            albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	stateModel := albHealthCheckTemplateTestModel()

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	assert.Equal(t, albHealthCheckTemplateTestId, gotTemplateId)

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbHealthCheckTemplateModel(t, got)
}

// TestAlbHealthCheckTemplate_ReadDetectsDrift verifies that Read records a
// port changed outside Terraform instead of keeping the previous state value.
func TestAlbHealthCheckTemplate_ReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		drifted := albHealthCheckTemplateTestItem()
		drifted.HealthCheckPort = albHealthCheckTemplateUint(albHealthCheckTemplateTestPortChanged)

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{drifted},
			RequestId:            albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	stateModel := albHealthCheckTemplateTestModel()

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, int64(albHealthCheckTemplateTestPortChanged), got.HealthCheckPort.ValueInt64())
}

// TestAlbHealthCheckTemplate_ReadNotFound verifies that a describe result
// without the tracked template drops the resource from state.
func TestAlbHealthCheckTemplate_ReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			RequestId: albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	stateModel := albHealthCheckTemplateTestModel()

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the health check template is confirmed gone")
	}
}

// TestAlbHealthCheckTemplate_ReadApiError verifies that describe failures
// surface as diagnostics.
func TestAlbHealthCheckTemplate_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	stateModel := albHealthCheckTemplateTestModel()

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestAlbHealthCheckTemplate_UpdateSuccess verifies that Update sends the
// planned values and records the read-back state.
func TestAlbHealthCheckTemplate_UpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyHealthCheckTemplateRequest
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplate", func(request *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		captured = request

		return &albv20251030.ModifyHealthCheckTemplateResponse{Response: &albv20251030.ModifyHealthCheckTemplateResponseParams{
			RequestId: albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		// The cloud normalizes the name: only a state built from the read-back
		// can carry this value.
		normalized := albHealthCheckTemplateTestItem()
		normalized.HealthCheckTemplateName = albHealthCheckTemplateStr(albHealthCheckTemplateTestNormalizedName)

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{normalized},
			RequestId:            albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	plannedModel := albHealthCheckTemplateTestModel()
	plannedModel.HealthCheckTemplateName = types.StringValue(albHealthCheckTemplateTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, albHealthCheckTemplateTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyHealthCheckTemplate request is nil")
	}
	assert.Equal(t, albHealthCheckTemplateTestId, *captured.HealthCheckTemplateId)
	assert.Equal(t, albHealthCheckTemplateTestRenamedName, *captured.HealthCheckTemplateName)

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, albHealthCheckTemplateTestId, got.Id.ValueString())
	assert.Equal(t, albHealthCheckTemplateTestNormalizedName, got.HealthCheckTemplateName.ValueString())
}

// TestAlbHealthCheckTemplate_UpdateNoAttributeChange verifies that a plan
// without changes to the attributes the modify API covers calls no write API.
func TestAlbHealthCheckTemplate_UpdateNoAttributeChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplate", func(request *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()},
			RequestId:            albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, albHealthCheckTemplateTestModel()),
		State: ctx.state(t, albHealthCheckTemplateTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	assert.Equal(t, 0, modifyCalls)

	var got svalb.AlbHealthCheckTemplateResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbHealthCheckTemplateModel(t, got)
}

// TestAlbHealthCheckTemplate_UpdateApiError verifies that modify failures
// surface as diagnostics.
func TestAlbHealthCheckTemplate_UpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplate", func(request *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := albHealthCheckTemplateTestModel()
	plannedModel.HealthCheckTemplateName = types.StringValue(albHealthCheckTemplateTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, albHealthCheckTemplateTestModel()),
	}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestAlbHealthCheckTemplate_DeleteSuccess verifies that Delete sends the
// tracked template id.
func TestAlbHealthCheckTemplate_DeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteHealthCheckTemplatesRequest
	patches.ApplyMethodFunc(albClient, "DeleteHealthCheckTemplates", func(request *albv20251030.DeleteHealthCheckTemplatesRequest) (*albv20251030.DeleteHealthCheckTemplatesResponse, error) {
		captured = request

		return &albv20251030.DeleteHealthCheckTemplatesResponse{Response: &albv20251030.DeleteHealthCheckTemplatesResponseParams{
			RequestId: albHealthCheckTemplateStr("fake-request-id"),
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
	assert.Len(t, captured.HealthCheckTemplateIds, 1)
	if len(captured.HealthCheckTemplateIds) == 1 {
		assert.Equal(t, albHealthCheckTemplateTestId, *captured.HealthCheckTemplateIds[0])
	}
}

// TestAlbHealthCheckTemplate_DeleteApiError verifies that delete failures
// surface as diagnostics.
func TestAlbHealthCheckTemplate_DeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteHealthCheckTemplates", func(request *albv20251030.DeleteHealthCheckTemplatesRequest) (*albv20251030.DeleteHealthCheckTemplatesResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
