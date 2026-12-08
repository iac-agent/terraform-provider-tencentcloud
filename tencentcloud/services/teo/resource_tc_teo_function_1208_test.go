package teo_test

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

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

const (
	teoFunction1208TestZoneId       = "zone-12345"
	teoFunction1208TestFunctionId   = "ef-12345"
	teoFunction1208TestName         = "tf-example-function"
	teoFunction1208TestRemark       = "created by terraform"
	teoFunction1208TestRemarkNew    = "updated by terraform"
	teoFunction1208TestContent      = "addEventListener('fetch', () => {})"
	teoFunction1208TestContentNew   = "addEventListener('fetch', () => { return })"
	teoFunction1208TestContentAlt   = "addEventListener('fetch', () => { return 1 })"
	teoFunction1208TestDomain       = "ef-12345.example.com"
	teoFunction1208TestId           = teoFunction1208TestZoneId + "#" + teoFunction1208TestFunctionId
	teoFunction1208TestRequestIdMsg = "fake-request-id"
)

// teoFunction1208Str builds a *string for the SDK stubs.
func teoFunction1208Str(v string) *string { return &v }

// teoFunction1208TestItem builds a DescribeFunctions response item. The cloud
// appends the zone suffix to the function name.
func teoFunction1208TestItem() *teov20220901.Function {
	return &teov20220901.Function{
		FunctionId: teoFunction1208Str(teoFunction1208TestFunctionId),
		ZoneId:     teoFunction1208Str(teoFunction1208TestZoneId),
		Name:       teoFunction1208Str(teoFunction1208TestName + "-" + teoFunction1208TestZoneId),
		Remark:     teoFunction1208Str(teoFunction1208TestRemark),
		Content:    teoFunction1208Str(teoFunction1208TestContent),
		Domain:     teoFunction1208Str(teoFunction1208TestDomain),
		CreateTime: teoFunction1208Str("2024-01-01T00:00:00Z"),
		UpdateTime: teoFunction1208Str("2024-01-01T00:00:00Z"),
	}
}

// teoFunction1208TimeoutsAttrTypes mirrors the attribute types of the
// resource's timeouts block.
func teoFunction1208TimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
	}
}

// teoFunction1208TestModel builds the model used for plan/state. Every unset
// attribute carries an explicit typed null value.
func teoFunction1208TestModel() svteo.TeoFunction1208ResourceModel {
	return svteo.TeoFunction1208ResourceModel{
		Id:      types.StringValue(teoFunction1208TestId),
		ZoneId:  types.StringValue(teoFunction1208TestZoneId),
		Name:    types.StringValue(teoFunction1208TestName),
		Content: types.StringValue(teoFunction1208TestContent),
		Remark:  types.StringValue(teoFunction1208TestRemark),
		// Cases exercising a wait path pass a second-scale short user value.
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			teoFunction1208TimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
			},
		)},
	}
}

// teoFunction1208TestContext wires the resource to a configured client.
type teoFunction1208TestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTeoFunction1208TestContext(t *testing.T) *teoFunction1208TestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svteo.NewTeoFunction1208Resource()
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

	return &teoFunction1208TestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *teoFunction1208TestContext) plan(t *testing.T, m svteo.TeoFunction1208ResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *teoFunction1208TestContext) state(t *testing.T, m svteo.TeoFunction1208ResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchTeoFunction1208SdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods are patched per case.
func patchTeoFunction1208SdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *teov20220901.Client {
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	return teoClient
}

// TestTeoFunction1208CreateSuccess verifies Create sends all request fields,
// tracks the composite id and refreshes the state from the read-back.
func TestTeoFunction1208CreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)

	var captured *teov20220901.CreateFunctionRequest
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(request *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		captured = request

		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			FunctionId: teoFunction1208Str(teoFunction1208TestFunctionId),
			RequestId:  teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction1208TestItem()},
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	model := teoFunction1208TestModel()
	model.Id = types.StringUnknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction1208TestZoneId {
		t.Errorf("create request zone_id = %v, want %q", captured.ZoneId, teoFunction1208TestZoneId)
	}
	if captured.Name == nil || *captured.Name != teoFunction1208TestName {
		t.Errorf("create request name = %v, want %q", captured.Name, teoFunction1208TestName)
	}
	if captured.Content == nil || *captured.Content != teoFunction1208TestContent {
		t.Errorf("create request content = %v, want %q", captured.Content, teoFunction1208TestContent)
	}
	if captured.Remark == nil || *captured.Remark != teoFunction1208TestRemark {
		t.Errorf("create request remark = %v, want %q", captured.Remark, teoFunction1208TestRemark)
	}

	var got svteo.TeoFunction1208ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction1208TestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), teoFunction1208TestId)
	}
	if got.Name.ValueString() != teoFunction1208TestName {
		t.Errorf("name = %q, want the zone suffix stripped %q", got.Name.ValueString(), teoFunction1208TestName)
	}
	if got.Content.ValueString() != teoFunction1208TestContent {
		t.Errorf("content = %q, want %q", got.Content.ValueString(), teoFunction1208TestContent)
	}
	if got.Remark.ValueString() != teoFunction1208TestRemark {
		t.Errorf("remark = %q, want %q", got.Remark.ValueString(), teoFunction1208TestRemark)
	}
}

// TestTeoFunction1208CreateEmptyId verifies Create fails loudly when the API
// returns no function id.
func TestTeoFunction1208CreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(request *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	model := teoFunction1208TestModel()
	model.Id = types.StringUnknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty function id")
	}
}

// TestTeoFunction1208CreateWaitTimeout verifies that a function which never
// becomes readable ends the apply with an error once the short user timeout
// elapses — this exercises the `timeouts` block end to end.
func TestTeoFunction1208CreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(request *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return &teov20220901.CreateFunctionResponse{Response: &teov20220901.CreateFunctionResponseParams{
			FunctionId: teoFunction1208Str(teoFunction1208TestFunctionId),
			RequestId:  teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})
	// Never reports a domain, so the wait can only end at the short timeout.
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		deploying := teoFunction1208TestItem()
		deploying.Domain = nil

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{deploying},
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	model := teoFunction1208TestModel()
	model.Id = types.StringUnknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the function never becomes ready")
	}
}

// TestTeoFunction1208CreateApiError verifies API failures surface as errors.
func TestTeoFunction1208CreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateFunction", func(request *teov20220901.CreateFunctionRequest) (*teov20220901.CreateFunctionResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := teoFunction1208TestModel()
	model.Id = types.StringUnknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTeoFunction1208ReadSuccess verifies Read refreshes all leaf fields.
func TestTeoFunction1208ReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)

	var gotZoneId, gotFunctionId string
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		if request.ZoneId != nil {
			gotZoneId = *request.ZoneId
		}
		if len(request.FunctionIds) == 1 && request.FunctionIds[0] != nil {
			gotFunctionId = *request.FunctionIds[0]
		}

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction1208TestItem()},
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction1208TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotZoneId != teoFunction1208TestZoneId {
		t.Errorf("DescribeFunctions called with zone %q, want %q", gotZoneId, teoFunction1208TestZoneId)
	}
	if gotFunctionId != teoFunction1208TestFunctionId {
		t.Errorf("DescribeFunctions called with function %q, want %q", gotFunctionId, teoFunction1208TestFunctionId)
	}

	var got svteo.TeoFunction1208ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != teoFunction1208TestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), teoFunction1208TestName)
	}
	if got.Content.ValueString() != teoFunction1208TestContent {
		t.Errorf("content = %q, want %q", got.Content.ValueString(), teoFunction1208TestContent)
	}
}

// TestTeoFunction1208ReadDetectsContentDrift verifies a user-configurable
// attribute is refreshed from the cloud: the state holds the old content, the
// cloud answers a different one, and Read must record the cloud value.
func TestTeoFunction1208ReadDetectsContentDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		drifted := teoFunction1208TestItem()
		drifted.Content = teoFunction1208Str(teoFunction1208TestContentAlt)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{drifted},
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction1208TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svteo.TeoFunction1208ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Content.ValueString() != teoFunction1208TestContentAlt {
		t.Errorf("content = %q, want the cloud value %q", got.Content.ValueString(), teoFunction1208TestContentAlt)
	}
}

// TestTeoFunction1208ReadNotFound verifies that a describe list without the
// tracked function drops the resource from state (confirmed not-found).
func TestTeoFunction1208ReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction1208TestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the function is confirmed gone")
	}
}

// TestTeoFunction1208ReadApiError verifies describe failures surface as errors.
func TestTeoFunction1208ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoFunction1208TestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestTeoFunction1208UpdateSuccess verifies Update sends the planned values, and
// records the POST-update cloud state from the read-back — not the plan.
func TestTeoFunction1208UpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)

	var captured *teov20220901.ModifyFunctionRequest
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(request *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		captured = request

		return &teov20220901.ModifyFunctionResponse{Response: &teov20220901.ModifyFunctionResponseParams{
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})
	// The cloud normalizes the content, so only a state built from the
	// read-back can equal the reported value.
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		normalized := teoFunction1208TestItem()
		normalized.Content = teoFunction1208Str(teoFunction1208TestContentNew)

		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{normalized},
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	plannedModel := teoFunction1208TestModel()
	plannedModel.Content = types.StringValue(teoFunction1208TestContentNew)
	plannedModel.Remark = types.StringValue(teoFunction1208TestRemarkNew)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction1208TestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction1208TestZoneId {
		t.Errorf("update request zone_id = %v, want %q", captured.ZoneId, teoFunction1208TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction1208TestFunctionId {
		t.Errorf("update request function_id = %v, want %q", captured.FunctionId, teoFunction1208TestFunctionId)
	}
	if captured.Content == nil || *captured.Content != teoFunction1208TestContentNew {
		t.Errorf("update request content = %v, want the planned %q", captured.Content, teoFunction1208TestContentNew)
	}
	if captured.Remark == nil || *captured.Remark != teoFunction1208TestRemarkNew {
		t.Errorf("update request remark = %v, want the planned %q", captured.Remark, teoFunction1208TestRemarkNew)
	}

	var got svteo.TeoFunction1208ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoFunction1208TestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), teoFunction1208TestId)
	}
	if got.Content.ValueString() != teoFunction1208TestContentNew {
		t.Errorf("content = %q, want the read-back cloud value %q", got.Content.ValueString(), teoFunction1208TestContentNew)
	}
}

// TestTeoFunction1208UpdateTimeoutsOnly verifies that a plan differing from the
// state in the `timeouts` block alone calls NO write API.
func TestTeoFunction1208UpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(request *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(teoClient, "DescribeFunctions", func(request *teov20220901.DescribeFunctionsRequest) (*teov20220901.DescribeFunctionsResponse, error) {
		return &teov20220901.DescribeFunctionsResponse{Response: &teov20220901.DescribeFunctionsResponseParams{
			Functions: []*teov20220901.Function{teoFunction1208TestItem()},
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	plannedModel := teoFunction1208TestModel()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		teoFunction1208TimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("7s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction1208TestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyFunction was called %d time(s) for a timeouts-only change", modifyCalls)
	}

	var got svteo.TeoFunction1208ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Remark.ValueString() != teoFunction1208TestRemark {
		t.Errorf("remark = %q, want %q", got.Remark.ValueString(), teoFunction1208TestRemark)
	}
}

// TestTeoFunction1208UpdateApiError verifies modify failures surface as errors.
func TestTeoFunction1208UpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "ModifyFunction", func(request *teov20220901.ModifyFunctionRequest) (*teov20220901.ModifyFunctionResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := teoFunction1208TestModel()
	plannedModel.Content = types.StringValue(teoFunction1208TestContentNew)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoFunction1208TestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoFunction1208TestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestTeoFunction1208DeleteSuccess verifies Delete sends the delete request
// with the tracked id.
func TestTeoFunction1208DeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)

	var captured *teov20220901.DeleteFunctionRequest
	patches.ApplyMethodFunc(teoClient, "DeleteFunction", func(request *teov20220901.DeleteFunctionRequest) (*teov20220901.DeleteFunctionResponse, error) {
		captured = request

		return &teov20220901.DeleteFunctionResponse{Response: &teov20220901.DeleteFunctionResponseParams{
			RequestId: teoFunction1208Str(teoFunction1208TestRequestIdMsg),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, teoFunction1208TestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteFunction request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoFunction1208TestZoneId {
		t.Errorf("delete request zone_id = %v, want %q", captured.ZoneId, teoFunction1208TestZoneId)
	}
	if captured.FunctionId == nil || *captured.FunctionId != teoFunction1208TestFunctionId {
		t.Errorf("delete request function_id = %v, want %q", captured.FunctionId, teoFunction1208TestFunctionId)
	}
}

// TestTeoFunction1208DeleteApiError verifies delete failures surface as errors.
func TestTeoFunction1208DeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoFunction1208TestContext(t)
	teoClient := patchTeoFunction1208SdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DeleteFunction", func(request *teov20220901.DeleteFunctionRequest) (*teov20220901.DeleteFunctionResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, teoFunction1208TestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
