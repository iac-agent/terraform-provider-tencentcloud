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

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

const (
	teoFunction121701TestZoneId         = "zone-12345"
	teoFunction121701TestFunctionId     = "ef-12345"
	teoFunction121701TestId             = "zone-12345#ef-12345"
	teoFunction121701TestName           = "tf-example-function"
	teoFunction121701TestContent        = "addEventListener('fetch', e => { e.respondWith(new Response('hello')); });"
	teoFunction121701TestRemark         = "created by terraform"
	teoFunction121701TestUpdatedContent = "addEventListener('fetch', e => { e.respondWith(new Response('updated')); });"
	teoFunction121701TestCloudRemark    = "cloud-normalized-remark"
	teoFunction121701TestDriftedRemark  = "drifted-remark"
)

func teoFunction121701Str(v string) *string { return &v }

// teoFunction121701TestItem builds the DescribeFunctions response item.
func teoFunction121701TestItem() *teov20220901.Function {
	return &teov20220901.Function{
		FunctionId: teoFunction121701Str(teoFunction121701TestFunctionId),
		ZoneId:     teoFunction121701Str(teoFunction121701TestZoneId),
		Name:       teoFunction121701Str(teoFunction121701TestName),
		Content:    teoFunction121701Str(teoFunction121701TestContent),
		Remark:     teoFunction121701Str(teoFunction121701TestRemark),
	}
}

// teoFunction121701TestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func teoFunction121701TestModel() svteo.TeoFunction121701ResourceModel {
	return svteo.TeoFunction121701ResourceModel{
		Id:         types.StringValue(teoFunction121701TestId),
		ZoneId:     types.StringValue(teoFunction121701TestZoneId),
		FunctionId: types.StringValue(teoFunction121701TestFunctionId),
		Name:       types.StringValue(teoFunction121701TestName),
		Content:    types.StringValue(teoFunction121701TestContent),
		Remark:     types.StringValue(teoFunction121701TestRemark),
	}
}

// teoFunction121701TestUnknownComputed marks the attributes the framework
// plans as unknown on a create: the cloud-generated function_id and the
// user-omitted Optional+Computed remark.
func teoFunction121701TestUnknownComputed(m svteo.TeoFunction121701ResourceModel) svteo.TeoFunction121701ResourceModel {
	m.FunctionId = types.StringUnknown()
	m.Remark = types.StringUnknown()

	return m
}

// assertTeoFunction121701Model asserts the identity and the read-back fields.
func assertTeoFunction121701Model(t *testing.T, m svteo.TeoFunction121701ResourceModel) {
	t.Helper()

	if m.Id.ValueString() != teoFunction121701TestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), teoFunction121701TestId)
	}
	if m.ZoneId.ValueString() != teoFunction121701TestZoneId {
		t.Errorf("zone_id = %q, want %q", m.ZoneId.ValueString(), teoFunction121701TestZoneId)
	}
	if m.FunctionId.ValueString() != teoFunction121701TestFunctionId {
		t.Errorf("function_id = %q, want %q", m.FunctionId.ValueString(), teoFunction121701TestFunctionId)
	}
	if m.Name.ValueString() != teoFunction121701TestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), teoFunction121701TestName)
	}
	if m.Content.ValueString() != teoFunction121701TestContent {
		t.Errorf("content = %q, want %q", m.Content.ValueString(), teoFunction121701TestContent)
	}
	if m.Remark.ValueString() != teoFunction121701TestRemark {
		t.Errorf("remark = %q, want %q", m.Remark.ValueString(), teoFunction121701TestRemark)
	}
}

// patchTeoFunction121701SdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchTeoFunction121701SdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *teov20220901.Client {
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	return teoClient
}

// teoFunction121701TestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type teoFunction121701TestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTeoFunction121701TestContext(t *testing.T) *teoFunction121701TestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svteo.NewTeoFunction121701Resource()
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

	return &teoFunction121701TestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *teoFunction121701TestContext) plan(t *testing.T, m svteo.TeoFunction121701ResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *teoFunction121701TestContext) state(t *testing.T, m svteo.TeoFunction121701ResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestTeoFunction121701CreateSuccess verifies that Create sends all request
// fields, tracks the returned function id and refreshes the state.
func TestTeoFunction121701CreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)

	var captured *teov20220901.CreateFunctionRequest
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		captured = req

		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			FunctionId: teoFunction121701Str(teoFunction121701TestFunctionId),
			RequestId:  teoFunction121701Str("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction121701TestItem()},
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction121701TestUnknownComputed(teoFunction121701TestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction121701TestZoneId {
		t.Errorf("create request zone_id = %v, want %q", captured.ZoneId, teoFunction121701TestZoneId)
	}
	if captured.Name == nil || *captured.Name != teoFunction121701TestName {
		t.Errorf("create request name = %v, want %q", captured.Name, teoFunction121701TestName)
	}
	if captured.Content == nil || *captured.Content != teoFunction121701TestContent {
		t.Errorf("create request content = %v, want %q", captured.Content, teoFunction121701TestContent)
	}
	if captured.Remark != nil {
		t.Errorf("create request remark = %v, want none (planned unknown / omitted)", captured.Remark)
	}

	var got svteo.TeoFunction121701ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction121701TestId {
		t.Errorf("id = %q, want the composite id %q", got.Id.ValueString(), teoFunction121701TestId)
	}
	if got.FunctionId.ValueString() != teoFunction121701TestFunctionId {
		t.Errorf("function_id = %q, want the created id %q", got.FunctionId.ValueString(), teoFunction121701TestFunctionId)
	}
	if got.Remark.ValueString() != teoFunction121701TestRemark {
		t.Errorf("remark = %q, want the cloud value %q (planned unknown)", got.Remark.ValueString(), teoFunction121701TestRemark)
	}
}

// TestTeoFunction121701CreateEmptyId verifies that Create fails loudly when
// the API returns no function id.
func TestTeoFunction121701CreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, teoFunction121701TestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty function id")
	}
}

// TestTeoFunction121701CreateApiError verifies API failures surface as errors.
func TestTeoFunction121701CreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, teoFunction121701TestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTeoFunction121701ReadSuccess verifies Read refreshes all fields.
func TestTeoFunction121701ReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)

	var gotZoneId, gotFunctionId string
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		if req.ZoneId != nil {
			gotZoneId = *req.ZoneId
		}
		if len(req.FunctionIds) == 1 && req.FunctionIds[0] != nil {
			gotFunctionId = *req.FunctionIds[0]
		} else {
			t.Errorf("expected the function id filter to be passed")
		}

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction121701TestItem()},
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121701TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotZoneId != teoFunction121701TestZoneId {
		t.Errorf("DescribeFunctions called with zone_id %q, want %q", gotZoneId, teoFunction121701TestZoneId)
	}
	if gotFunctionId != teoFunction121701TestFunctionId {
		t.Errorf("DescribeFunctions called with function_id %q, want %q", gotFunctionId, teoFunction121701TestFunctionId)
	}

	var got svteo.TeoFunction121701ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTeoFunction121701Model(t, got)
}

// TestTeoFunction121701ReadDetectsRemarkDrift verifies a user-configurable
// field is refreshed from the cloud: the state holds the configured remark,
// the cloud now answers a different one, and Read must record the cloud value.
func TestTeoFunction121701ReadDetectsRemarkDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		drifted := teoFunction121701TestItem()
		drifted.Remark = teoFunction121701Str(teoFunction121701TestDriftedRemark)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{drifted},
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121701TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svteo.TeoFunction121701ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Remark.ValueString() != teoFunction121701TestDriftedRemark {
		t.Errorf("remark = %q, want the cloud value %q", got.Remark.ValueString(), teoFunction121701TestDriftedRemark)
	}
}

// TestTeoFunction121701ReadNotFound verifies that a describe list without the
// tracked function drops the resource from state (confirmed not-found).
func TestTeoFunction121701ReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121701TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the function is confirmed gone")
	}
}

// TestTeoFunction121701ReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state.
func TestTeoFunction121701ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction121701TestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTeoFunction121701UpdateSuccess verifies Update sends the PLANNED values
// to the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN Computed value from the read-back.
func TestTeoFunction121701UpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)

	var captured *teov20220901.ModifyFunctionRequest
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		captured = req

		return &teov20220901.ModifyFunctionResponse{Response: &teov20220901.ModifyFunctionResponseParams{
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		normalized := teoFunction121701TestItem()
		normalized.Content = teoFunction121701Str("cloud-normalized-content")
		normalized.Remark = teoFunction121701Str(teoFunction121701TestCloudRemark)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{normalized},
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	plannedModel := teoFunction121701TestModel()
	plannedModel.Content = types.StringValue(teoFunction121701TestUpdatedContent)
	plannedModel.Remark = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction121701TestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction121701TestZoneId {
		t.Errorf("update request zone_id = %v, want %q", captured.ZoneId, teoFunction121701TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction121701TestFunctionId {
		t.Errorf("update request function_id = %v, want %q", captured.FunctionId, teoFunction121701TestFunctionId)
	}
	if captured.Content == nil || *captured.Content != teoFunction121701TestUpdatedContent {
		t.Errorf("update request content = %v, want the planned %q", captured.Content, teoFunction121701TestUpdatedContent)
	}
	if captured.Remark != nil {
		t.Errorf("update request remark = %v, want none (planned unknown / omitted)", captured.Remark)
	}

	var got svteo.TeoFunction121701ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction121701TestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), teoFunction121701TestId)
	}
	if got.Content.ValueString() != teoFunction121701TestUpdatedContent {
		t.Errorf("content = %q, want the planned value %q (never the diverging cloud value)", got.Content.ValueString(), teoFunction121701TestUpdatedContent)
	}
	if got.Remark.ValueString() != teoFunction121701TestCloudRemark {
		t.Errorf("remark = %q, want the read-back value %q (planned unknown)", got.Remark.ValueString(), teoFunction121701TestCloudRemark)
	}
}

// TestTeoFunction121701UpdateNoChangeSkipsModify verifies that a plan with no
// change in the attributes ModifyFunction covers (only the unknown remark)
// does not call the write API, and the read-back still resolves it.
func TestTeoFunction121701UpdateNoChangeSkipsModify(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction121701TestItem()},
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	plannedModel := teoFunction121701TestModel()
	// The config-omitted Optional+Computed remark is planned unknown whenever
	// the plan changes; it is NOT a change and must not trigger ModifyFunction.
	plannedModel.Remark = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction121701TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction121701TestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyFunction was called %d time(s) for a no-change plan", modifyCalls)
	}

	var got svteo.TeoFunction121701ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTeoFunction121701Model(t, got)
}

// TestTeoFunction121701DeleteSuccess verifies Delete sends the delete request
// with the tracked zone and function ids.
func TestTeoFunction121701DeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction121701TestContext(t)
	teoClient := patchTeoFunction121701SdkClient(patches, ctx.client)

	var captured *teov20220901.DeleteFunctionRequest
	patches.ApplyMethodFunc(teoClient, "DeleteFunction", func(req *teov20220901.DeleteFunctionRequest) (*teov20220901.DeleteFunctionResponse, error) {
		captured = req

		return &teov20220901.DeleteFunctionResponse{Response: &teov20220901.DeleteFunctionResponseParams{
			RequestId: teoFunction121701Str("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, teoFunction121701TestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction121701TestZoneId {
		t.Errorf("delete request zone_id = %v, want %q", captured.ZoneId, teoFunction121701TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction121701TestFunctionId {
		t.Errorf("delete request function_id = %v, want %q", captured.FunctionId, teoFunction121701TestFunctionId)
	}
}

// TestTeoFunction121701ImportState verifies the composite id is split into the
// zone_id and function_id attributes.
func TestTeoFunction121701ImportState(t *testing.T) {
	ctx := newTeoFunction121701TestContext(t)

	importable, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, teoFunction121701TestModel())
	importable.ImportState(context.Background(),
		resource.ImportStateRequest{ID: teoFunction121701TestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svteo.TeoFunction121701ResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction121701TestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), teoFunction121701TestId)
	}
	if got.ZoneId.ValueString() != teoFunction121701TestZoneId {
		t.Errorf("zone_id = %q, want %q", got.ZoneId.ValueString(), teoFunction121701TestZoneId)
	}
	if got.FunctionId.ValueString() != teoFunction121701TestFunctionId {
		t.Errorf("function_id = %q, want %q", got.FunctionId.ValueString(), teoFunction121701TestFunctionId)
	}
}
