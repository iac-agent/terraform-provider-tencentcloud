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
	svcteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

const (
	teoFunction1203TestId       = "zone-12345#ef-teofunction"
	teoFunction1203TestZoneId   = "zone-12345"
	teoFunction1203TestFuncId   = "ef-teofunction"
	teoFunction1203TestName     = "tf-example-function"
	teoFunction1203TestContent  = "addEventListener('fetch', e => e.respondWith(new Response('Hello')))"
	teoFunction1203TestRemark   = "created by terraform"
	teoFunction1203UpdatedBody  = "addEventListener('fetch', e => e.respondWith(new Response('Updated')))"
	teoFunction1203UpdatedNote  = "updated by terraform"
	teoFunction1203CloudContent = "addEventListener('fetch', e => e.respondWith(new Response('Cloud')))"
)

func teoFunction1203Str(v string) *string { return &v }

// teoFunction1203TestItem builds the DescribeFunctions response item. The cloud
// appends the `-<zone_id>` suffix to the stored function name, which the
// resource must strip back to the configured value.
func teoFunction1203TestItem() *teov20220901.Function {
	return &teov20220901.Function{
		FunctionId: teoFunction1203Str(teoFunction1203TestFuncId),
		ZoneId:     teoFunction1203Str(teoFunction1203TestZoneId),
		Name:       teoFunction1203Str(teoFunction1203TestName + "-" + teoFunction1203TestZoneId),
		Remark:     teoFunction1203Str(teoFunction1203TestRemark),
		Content:    teoFunction1203Str(teoFunction1203TestContent),
	}
}

// teoFunction1203TestModel builds the model used for plan/state. Every unset
// attribute carries an explicit typed null value.
func teoFunction1203TestModel() svcteo.TeoFunctionResourceModel {
	return svcteo.TeoFunctionResourceModel{
		Id:         types.StringValue(teoFunction1203TestId),
		ZoneId:     types.StringValue(teoFunction1203TestZoneId),
		Name:       types.StringValue(teoFunction1203TestName),
		Content:    types.StringValue(teoFunction1203TestContent),
		Remark:     types.StringValue(teoFunction1203TestRemark),
		FunctionId: types.StringValue(teoFunction1203TestFuncId),
	}
}

// teoFunction1203PatchClient stubs the versioned SDK client accessor and
// returns the mock client whose methods each case patches next.
func teoFunction1203PatchClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *teov20220901.Client {
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	return teoClient
}

type teoFunction1203TestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTeoFunction1203TestContext(t *testing.T) *teoFunction1203TestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcteo.NewTeoFunctionResource()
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

	return &teoFunction1203TestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *teoFunction1203TestContext) plan(t *testing.T, m svcteo.TeoFunctionResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *teoFunction1203TestContext) state(t *testing.T, m svcteo.TeoFunctionResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestTeoFunction1203Metadata verifies the registered type name.
func TestTeoFunction1203Metadata(t *testing.T) {
	res := svcteo.NewTeoFunctionResource()

	var metadataResp resource.MetadataResponse
	res.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_teo_function_1203" {
		t.Fatalf("type name = %q, want tencentcloud_teo_function_1203", metadataResp.TypeName)
	}
}

// TestTeoFunction1203CreateSuccess verifies that Create sends every request
// field, records the composite id and refreshes the state from the cloud.
func TestTeoFunction1203CreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)

	var captured *teov20220901.CreateFunctionRequest
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		captured = req

		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			FunctionId: teoFunction1203Str(teoFunction1203TestFuncId),
			RequestId:  teoFunction1203Str("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction1203TestItem()},
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction1203TestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction1203TestZoneId {
		t.Errorf("create request zone_id = %v, want %q", captured.ZoneId, teoFunction1203TestZoneId)
	}
	if captured.Name == nil || *captured.Name != teoFunction1203TestName {
		t.Errorf("create request name = %v, want %q", captured.Name, teoFunction1203TestName)
	}
	if captured.Content == nil || *captured.Content != teoFunction1203TestContent {
		t.Errorf("create request content = %v, want %q", captured.Content, teoFunction1203TestContent)
	}
	if captured.Remark == nil || *captured.Remark != teoFunction1203TestRemark {
		t.Errorf("create request remark = %v, want %q", captured.Remark, teoFunction1203TestRemark)
	}

	var got svcteo.TeoFunctionResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction1203TestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), teoFunction1203TestId)
	}
	if got.FunctionId.ValueString() != teoFunction1203TestFuncId {
		t.Errorf("function_id = %q, want %q", got.FunctionId.ValueString(), teoFunction1203TestFuncId)
	}
	// The cloud-reported name carries the `-<zone_id>` suffix; the state must
	// keep the value the practitioner configured.
	if got.Name.ValueString() != teoFunction1203TestName {
		t.Errorf("name = %q, want the configured %q", got.Name.ValueString(), teoFunction1203TestName)
	}
}

// TestTeoFunction1203CreateEmptyId verifies that Create fails loudly when the
// API returns no function id.
func TestTeoFunction1203CreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction1203TestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty function id")
	}
}

// TestTeoFunction1203CreateApiError verifies API failures surface as errors.
func TestTeoFunction1203CreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(req *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := teoFunction1203TestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTeoFunction1203ReadSuccess verifies Read queries by the id segments and
// refreshes every leaf field.
func TestTeoFunction1203ReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)

	var gotZoneId, gotFunctionId string
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		if req.ZoneId != nil {
			gotZoneId = *req.ZoneId
		}
		if len(req.FunctionIds) != 1 || req.FunctionIds[0] == nil {
			t.Errorf("expected the function id filter to be passed")
		} else {
			gotFunctionId = *req.FunctionIds[0]
		}

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction1203TestItem()},
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction1203TestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotZoneId != teoFunction1203TestZoneId {
		t.Errorf("DescribeFunctions called with zone %q, want %q", gotZoneId, teoFunction1203TestZoneId)
	}
	if gotFunctionId != teoFunction1203TestFuncId {
		t.Errorf("DescribeFunctions called with function %q, want %q", gotFunctionId, teoFunction1203TestFuncId)
	}

	var got svcteo.TeoFunctionResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != teoFunction1203TestName {
		t.Errorf("name = %q, want the configured %q", got.Name.ValueString(), teoFunction1203TestName)
	}
	if got.Remark.ValueString() != teoFunction1203TestRemark {
		t.Errorf("remark = %q, want %q", got.Remark.ValueString(), teoFunction1203TestRemark)
	}
	if got.FunctionId.ValueString() != teoFunction1203TestFuncId {
		t.Errorf("function_id = %q, want %q", got.FunctionId.ValueString(), teoFunction1203TestFuncId)
	}
}

// TestTeoFunction1203ReadDetectsContentDrift verifies the state records the
// cloud value rather than keeping the previous one, so an out-of-band change
// shows up in the next plan.
func TestTeoFunction1203ReadDetectsContentDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		drifted := teoFunction1203TestItem()
		drifted.Content = teoFunction1203Str(teoFunction1203CloudContent)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{drifted},
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction1203TestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcteo.TeoFunctionResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Content.ValueString() != teoFunction1203CloudContent {
		t.Errorf("content = %q, want the cloud value %q", got.Content.ValueString(), teoFunction1203CloudContent)
	}
}

// TestTeoFunction1203ReadNotFound verifies that an empty describe answer drops
// the resource from state.
func TestTeoFunction1203ReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction1203TestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the function is confirmed gone")
	}
}

// TestTeoFunction1203ReadApiError verifies API failures surface as errors.
func TestTeoFunction1203ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := teoFunction1203TestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestTeoFunction1203UpdateSuccess verifies Update sends the PLANNED values to
// the modify request and records the post-update cloud state from the
// read-back rather than the plan.
func TestTeoFunction1203UpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)

	var captured *teov20220901.ModifyFunctionRequest
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		captured = req

		return &teov20220901.ModifyFunctionResponse{Response: &teov20220901.ModifyFunctionResponseParams{
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(req *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		normalized := teoFunction1203TestItem()
		normalized.Content = teoFunction1203Str(teoFunction1203CloudContent)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{normalized},
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})

	plannedModel := teoFunction1203TestModel()
	plannedModel.Content = types.StringValue(teoFunction1203UpdatedBody)
	plannedModel.Remark = types.StringValue(teoFunction1203UpdatedNote)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction1203TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction1203TestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction1203TestZoneId {
		t.Errorf("update request zone_id = %v, want %q", captured.ZoneId, teoFunction1203TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction1203TestFuncId {
		t.Errorf("update request function_id = %v, want %q", captured.FunctionId, teoFunction1203TestFuncId)
	}
	if captured.Content == nil || *captured.Content != teoFunction1203UpdatedBody {
		t.Errorf("update request content = %v, want the planned %q", captured.Content, teoFunction1203UpdatedBody)
	}
	if captured.Remark == nil || *captured.Remark != teoFunction1203UpdatedNote {
		t.Errorf("update request remark = %v, want the planned %q", captured.Remark, teoFunction1203UpdatedNote)
	}

	var got svcteo.TeoFunctionResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction1203TestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), teoFunction1203TestId)
	}
	if got.Content.ValueString() != teoFunction1203CloudContent {
		t.Errorf("content = %q, want the read-back cloud value %q", got.Content.ValueString(), teoFunction1203CloudContent)
	}
}

// TestTeoFunction1203UpdateApiError verifies modify failures surface as errors.
func TestTeoFunction1203UpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := teoFunction1203TestModel()
	plannedModel.Content = types.StringValue(teoFunction1203UpdatedBody)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction1203TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction1203TestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestTeoFunction1203UpdateRejectsRemarkClear verifies that removing `remark`
// from the configuration is rejected: ModifyFunction treats an omitted value as
// "keep the previous one", so the clear cannot be applied.
func TestTeoFunction1203UpdateRejectsRemarkClear(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(req *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})

	plannedModel := teoFunction1203TestModel()
	plannedModel.Remark = types.StringNull()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction1203TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction1203TestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail when `remark` is removed from the configuration")
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyFunction was called %d time(s) for an unapplicable clear", modifyCalls)
	}
}

// TestTeoFunction1203DeleteSuccess verifies Delete sends the tracked zone id
// and function id.
func TestTeoFunction1203DeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)

	var captured *teov20220901.DeleteFunctionRequest
	patches.ApplyMethodFunc(teoClient, "DeleteFunction", func(req *teov20220901.DeleteFunctionRequest) (*teov20220901.DeleteFunctionResponse, error) {
		captured = req

		return &teov20220901.DeleteFunctionResponse{Response: &teov20220901.DeleteFunctionResponseParams{
			RequestId: teoFunction1203Str("fake-request-id"),
		}}, nil
	})

	model := teoFunction1203TestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction1203TestZoneId {
		t.Errorf("delete request zone_id = %v, want %q", captured.ZoneId, teoFunction1203TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction1203TestFuncId {
		t.Errorf("delete request function_id = %v, want %q", captured.FunctionId, teoFunction1203TestFuncId)
	}
}

// TestTeoFunction1203DeleteApiError verifies delete failures surface as errors.
func TestTeoFunction1203DeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1203TestContext(t)
	teoClient := teoFunction1203PatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DeleteFunction", func(req *teov20220901.DeleteFunctionRequest) (*teov20220901.DeleteFunctionResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	model := teoFunction1203TestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
