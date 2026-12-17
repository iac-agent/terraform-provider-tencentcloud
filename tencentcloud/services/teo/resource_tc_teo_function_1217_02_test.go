package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

const (
	teoFunction121702TestId              = "ef-12345abc"
	teoFunction121702TestZoneId          = "zone-12345"
	teoFunction121702TestName            = "tf-example-function"
	teoFunction121702TestCloudName       = "tf-example-function-zone-12345"
	teoFunction121702TestContent         = "addEventListener('fetch', e => { e.respondWith(new Response('Hello World')); });"
	teoFunction121702TestNewContent      = "addEventListener('fetch', e => { e.respondWith(new Response('Hello')); });"
	teoFunction121702TestRemark          = "created by terraform"
	teoFunction121702TestRenamedRemark   = "updated by terraform"
	teoFunction121702TestCloudRemark     = "cloud-normalized-remark"
	teoFunction121702TestCompositeId     = teoFunction121702TestZoneId + "#" + teoFunction121702TestId
	teoFunction121702TestOtherFunctionId = "ef-other"
)

func teoFunction121702Str(v string) *string { return &v }

// teoFunction121702TestItem builds the DescribeFunctions response item. The
// cloud echoes the function name with the `-<zone_id>` suffix appended.
func teoFunction121702TestItem() *teov20220901.Function {
	return &teov20220901.Function{
		FunctionId: teoFunction121702Str(teoFunction121702TestId),
		ZoneId:     teoFunction121702Str(teoFunction121702TestZoneId),
		Name:       teoFunction121702Str(teoFunction121702TestCloudName),
		Content:    teoFunction121702Str(teoFunction121702TestContent),
		Remark:     teoFunction121702Str(teoFunction121702TestRemark),
	}
}

// teoFunction121702TestModel builds the terraform model used for plan/state.
// Every attribute is explicitly typed.
func teoFunction121702TestModel() svteo.TeoFunction121702ResourceModel {
	return svteo.TeoFunction121702ResourceModel{
		Id:      types.StringValue(teoFunction121702TestCompositeId),
		ZoneId:  types.StringValue(teoFunction121702TestZoneId),
		Name:    types.StringValue(teoFunction121702TestName),
		Content: types.StringValue(teoFunction121702TestContent),
		Remark:  types.StringValue(teoFunction121702TestRemark),
	}
}

// teoFunction121702TestUnknownComputed marks the cloud-owned id, which the
// framework plans as unknown on create. The configured remark stays known.
func teoFunction121702TestUnknownComputed(m svteo.TeoFunction121702ResourceModel) svteo.TeoFunction121702ResourceModel {
	m.Id = types.StringUnknown()

	return m
}

// teoFunction121702TestContext wires the resource to a configured client.
type teoFunction121702TestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTeoFunction121702TestContext(t *testing.T) *teoFunction121702TestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svteo.NewTeoFunction121702Resource()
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

	return &teoFunction121702TestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *teoFunction121702TestContext) plan(t *testing.T, m svteo.TeoFunction121702ResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *teoFunction121702TestContext) state(t *testing.T, m svteo.TeoFunction121702ResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchTeoFunction121702SdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchTeoFunction121702SdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *teov20220901.Client {
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	return teoClient
}

// TestTeoFunction121702_MetadataAndSchema verifies the resource type name and
// the schema shape.
func TestTeoFunction121702_MetadataAndSchema(t *testing.T) {
	ctx := newTeoFunction121702TestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_teo_function_1217_02" {
		t.Errorf("type name = %q, want tencentcloud_teo_function_1217_02", metadataResp.TypeName)
	}

	for _, name := range []string{"id", "zone_id", "name", "content", "remark"} {
		if _, ok := ctx.schema.Attributes[name]; !ok {
			t.Errorf("schema attribute %q is missing", name)
		}
	}
}

// TestTeoFunction121702_CreateSuccess verifies that Create sends all request
// fields, tracks the returned function id and refreshes the state.
func TestTeoFunction121702_CreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)

	var captured *teov20220901.CreateFunctionRequest
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		captured = req

		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			FunctionId: teoFunction121702Str(teoFunction121702TestId),
			RequestId:  teoFunction121702Str("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction121702TestItem()},
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction121702TestUnknownComputed(teoFunction121702TestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction121702TestZoneId {
		t.Errorf("create request zone_id = %v, want %q", captured.ZoneId, teoFunction121702TestZoneId)
	}
	if captured.Name == nil || *captured.Name != teoFunction121702TestName {
		t.Errorf("create request name = %v, want %q", captured.Name, teoFunction121702TestName)
	}
	if captured.Content == nil || *captured.Content != teoFunction121702TestContent {
		t.Errorf("create request content = %v, want %q", captured.Content, teoFunction121702TestContent)
	}
	if captured.Remark == nil || *captured.Remark != teoFunction121702TestRemark {
		t.Errorf("create request remark = %v, want %q", captured.Remark, teoFunction121702TestRemark)
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction121702TestCompositeId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), teoFunction121702TestCompositeId)
	}
	if got.ZoneId.ValueString() != teoFunction121702TestZoneId {
		t.Errorf("zone_id = %q, want %q", got.ZoneId.ValueString(), teoFunction121702TestZoneId)
	}
	if got.Name.ValueString() != teoFunction121702TestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), teoFunction121702TestName)
	}
	if got.Content.ValueString() != teoFunction121702TestContent {
		t.Errorf("content = %q, want %q", got.Content.ValueString(), teoFunction121702TestContent)
	}
	if got.Remark.ValueString() != teoFunction121702TestRemark {
		t.Errorf("remark = %q, want %q", got.Remark.ValueString(), teoFunction121702TestRemark)
	}
}

// TestTeoFunction121702_CreateOmittedRemarkAdoptsCloud verifies the
// Optional+Computed shape of remark: when the config omits it the plan is
// unknown, the create request carries none, and the state adopts the cloud
// value — an unknown value never reaches the state.
func TestTeoFunction121702_CreateOmittedRemarkAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)

	var captured *teov20220901.CreateFunctionRequest
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		captured = req

		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			FunctionId: teoFunction121702Str(teoFunction121702TestId),
			RequestId:  teoFunction121702Str("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction121702TestItem()},
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction121702TestUnknownComputed(teoFunction121702TestModel())
	model.Remark = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateFunction request is nil")
	}
	if captured.Remark != nil {
		t.Errorf("create request remark = %v, want none (omitted from the config)", captured.Remark)
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Remark.ValueString() != teoFunction121702TestRemark {
		t.Errorf("remark = %q, want the cloud value %q (planned unknown)", got.Remark.ValueString(), teoFunction121702TestRemark)
	}
}

// TestTeoFunction121702_CreateEmptyId verifies that Create fails loudly when
// the API returns no function id.
func TestTeoFunction121702_CreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, teoFunction121702TestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty function id")
	}
}

// TestTeoFunction121702_CreateApiError verifies API failures surface as errors.
func TestTeoFunction121702_CreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, teoFunction121702TestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTeoFunction121702_ReadSuccess verifies Read refreshes all leaf fields.
func TestTeoFunction121702_ReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		if req.ZoneId == nil || *req.ZoneId != teoFunction121702TestZoneId {
			t.Errorf("DescribeFunctions called with zone id %v, want %q", req.ZoneId, teoFunction121702TestZoneId)
		}
		if len(req.FunctionIds) != 1 || req.FunctionIds[0] == nil || *req.FunctionIds[0] != teoFunction121702TestId {
			t.Errorf("DescribeFunctions called with function ids %v, want [%q]", req.FunctionIds, teoFunction121702TestId)
		}

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction121702TestItem()},
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121702TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != teoFunction121702TestName {
		t.Errorf("name = %q, want %q (the cloud-appended zone suffix is stripped)", got.Name.ValueString(), teoFunction121702TestName)
	}
	if got.Content.ValueString() != teoFunction121702TestContent {
		t.Errorf("content = %q, want %q", got.Content.ValueString(), teoFunction121702TestContent)
	}
	if got.Remark.ValueString() != teoFunction121702TestRemark {
		t.Errorf("remark = %q, want %q", got.Remark.ValueString(), teoFunction121702TestRemark)
	}
}

// TestTeoFunction121702_ReadDetectsDrift verifies that a drifted cloud value is
// recorded by Read instead of keeping the previous state value.
func TestTeoFunction121702_ReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		drifted := teoFunction121702TestItem()
		drifted.Remark = teoFunction121702Str(teoFunction121702TestCloudRemark)
		drifted.Content = teoFunction121702Str(teoFunction121702TestNewContent)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{drifted},
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121702TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Remark.ValueString() != teoFunction121702TestCloudRemark {
		t.Errorf("remark = %q, want the cloud value %q", got.Remark.ValueString(), teoFunction121702TestCloudRemark)
	}
	if got.Content.ValueString() != teoFunction121702TestNewContent {
		t.Errorf("content = %q, want the cloud value %q", got.Content.ValueString(), teoFunction121702TestNewContent)
	}
}

// TestTeoFunction121702_ReadNotFound verifies that a describe list without the
// tracked function drops the resource from state (confirmed not-found).
func TestTeoFunction121702_ReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121702TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the function is confirmed gone")
	}
}

// TestTeoFunction121702_ReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state.
func TestTeoFunction121702_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121702TestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTeoFunction121702_UpdateSuccess verifies Update sends the PLANNED values
// to the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN Computed values from the read-back.
func TestTeoFunction121702_UpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)

	var captured *teov20220901.ModifyFunctionRequest
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		captured = req

		return &teov20220901.ModifyFunctionResponse{Response: &teov20220901.ModifyFunctionResponseParams{
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		normalized := teoFunction121702TestItem()
		normalized.Remark = teoFunction121702Str(teoFunction121702TestCloudRemark)
		normalized.Content = teoFunction121702Str(teoFunction121702TestContent)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{normalized},
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	plannedModel := teoFunction121702TestModel()
	plannedModel.Content = types.StringValue(teoFunction121702TestNewContent)
	plannedModel.Remark = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction121702TestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction121702TestZoneId {
		t.Errorf("update request zone_id = %v, want %q", captured.ZoneId, teoFunction121702TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction121702TestId {
		t.Errorf("update request function_id = %v, want %q", captured.FunctionId, teoFunction121702TestId)
	}
	if captured.Content == nil || *captured.Content != teoFunction121702TestNewContent {
		t.Errorf("update request content = %v, want the planned %q", captured.Content, teoFunction121702TestNewContent)
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction121702TestCompositeId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), teoFunction121702TestCompositeId)
	}
	if got.Content.ValueString() != teoFunction121702TestNewContent {
		t.Errorf("content = %q, want the planned value %q (never the diverging cloud value)", got.Content.ValueString(), teoFunction121702TestNewContent)
	}
	if got.Remark.ValueString() != teoFunction121702TestCloudRemark {
		t.Errorf("remark = %q, want the read-back value %q (planned unknown)", got.Remark.ValueString(), teoFunction121702TestCloudRemark)
	}
}

// TestTeoFunction121702_UpdateNoChangeSkipsWrite verifies that a plan whose
// tracked attributes did not change calls NO write API: no attribute
// ModifyFunction covers changed, so the call would be a pointless no-change
// request. The read-back still runs.
func TestTeoFunction121702_UpdateNoChangeSkipsWrite(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction121702TestItem()},
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	plannedModel := teoFunction121702TestModel()
	// The config-omitted Optional+Computed remark is planned unknown whenever
	// the plan changes; the unknown remark is NOT a change and must not
	// trigger the modify API.
	plannedModel.Remark = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction121702TestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyFunction was called %d time(s) for a no-change plan", modifyCalls)
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Remark.ValueString() != teoFunction121702TestRemark {
		t.Errorf("remark = %q, want the read-back value %q", got.Remark.ValueString(), teoFunction121702TestRemark)
	}
}

// TestTeoFunction121702_UpdateApiError verifies Update API failures surface as
// errors.
func TestTeoFunction121702_UpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := teoFunction121702TestModel()
	plannedModel.Remark = types.StringValue(teoFunction121702TestRenamedRemark)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction121702TestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestTeoFunction121702_DeleteSuccess verifies Delete sends the delete request
// with the tracked zone id and function id.
func TestTeoFunction121702_DeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)

	var captured *teov20220901.DeleteFunctionRequest
	patches.ApplyMethodFunc(teoClient, "DeleteFunction", func(req *teov20220901.DeleteFunctionRequest) (*teov20220901.DeleteFunctionResponse, error) {
		captured = req

		return &teov20220901.DeleteFunctionResponse{Response: &teov20220901.DeleteFunctionResponseParams{
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, teoFunction121702TestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction121702TestZoneId {
		t.Errorf("delete request zone_id = %v, want %q", captured.ZoneId, teoFunction121702TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction121702TestId {
		t.Errorf("delete request function_id = %v, want %q", captured.FunctionId, teoFunction121702TestId)
	}
}

// TestTeoFunction121702_DeleteApiError verifies Delete API failures surface as
// errors.
func TestTeoFunction121702_DeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DeleteFunction", func(req *teov20220901.DeleteFunctionRequest) (*teov20220901.DeleteFunctionResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, teoFunction121702TestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestTeoFunction121702_ImportState verifies the composite id import support.
func TestTeoFunction121702_ImportState(t *testing.T) {
	ctx := newTeoFunction121702TestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State.Schema = ctx.schema
	importResp.State.Raw = tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil)
	importer.ImportState(context.Background(), resource.ImportStateRequest{
		ID: teoFunction121702TestCompositeId,
	}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back imported state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction121702TestCompositeId {
		t.Errorf("imported id = %q, want %q", got.Id.ValueString(), teoFunction121702TestCompositeId)
	}
	if got.ZoneId.ValueString() != teoFunction121702TestZoneId {
		t.Errorf("imported zone_id = %q, want %q", got.ZoneId.ValueString(), teoFunction121702TestZoneId)
	}
}

// TestTeoFunction121702_ReadFiltersOtherFunctions verifies the find helper
// ignores functions that do not carry the tracked id.
func TestTeoFunction121702_ReadFiltersOtherFunctions(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121702TestContext(t)
	teoClient := patchTeoFunction121702SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		other := teoFunction121702TestItem()
		other.FunctionId = teoFunction121702Str(teoFunction121702TestOtherFunctionId)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{other, teoFunction121702TestItem()},
			RequestId: teoFunction121702Str("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121702TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121702TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svteo.TeoFunction121702ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Content.ValueString() != teoFunction121702TestContent {
		t.Errorf("content = %q, want %q", got.Content.ValueString(), teoFunction121702TestContent)
	}
}
