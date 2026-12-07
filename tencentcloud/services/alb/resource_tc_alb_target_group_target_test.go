package alb_test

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

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albTargetGroupTargetTestTargetGroupId = "lbtg-0zrnc9qa"
	albTargetGroupTargetTestTargetId      = "ins-0zrnc9qa"
	albTargetGroupTargetTestTargetIp      = "10.0.0.1"
	albTargetGroupTargetTestPort          = int64(80)
	albTargetGroupTargetTestWeight        = int64(20)
	albTargetGroupTargetTestCloudWeight   = int64(10)
	albTargetGroupTargetTestId            = "lbtg-0zrnc9qa#ins-0zrnc9qa#80"
)

func albTargetGroupTargetStr(v string) *string { return &v }

func albTargetGroupTargetUint(v uint64) *uint64 { return &v }

// albTargetGroupTargetTestOutput builds the describe answer for the target
// under test. The cloud-side weight deliberately differs from the configured
// one so the read-back assertions have discriminating power.
func albTargetGroupTargetTestOutput() *albv20251030.TargetOutput {
	return &albv20251030.TargetOutput{
		TargetId: albTargetGroupTargetStr(albTargetGroupTargetTestTargetId),
		TargetIp: albTargetGroupTargetStr(albTargetGroupTargetTestTargetIp),
		Port:     albTargetGroupTargetUint(uint64(albTargetGroupTargetTestPort)),
		Weight:   albTargetGroupTargetUint(uint64(albTargetGroupTargetTestCloudWeight)),
		EniId:    albTargetGroupTargetStr("eni-0zrnc9qa"),
	}
}

// albTargetGroupTargetTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value: the
// raw zero value breaks tfsdk Plan/State reflection.
func albTargetGroupTargetTestModel() svalb.AlbTargetGroupTargetResourceModel {
	return svalb.AlbTargetGroupTargetResourceModel{
		Id:            types.StringValue(albTargetGroupTargetTestId),
		TargetGroupId: types.StringValue(albTargetGroupTargetTestTargetGroupId),
		Port:          types.Int64Value(albTargetGroupTargetTestPort),
		TargetIp:      types.StringValue(albTargetGroupTargetTestTargetIp),
		Weight:        types.Int64Null(),
	}
}

func patchAlbTargetGroupTargetSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

func stubAlbTargetGroupTargetDescribe(patches *gomonkey.Patches, albClient *albv20251030.Client, targets []*albv20251030.TargetOutput) {
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
			Targets:   targets,
			RequestId: albTargetGroupTargetStr("fake-request-id"),
		}}, nil
	})
}

// albTargetGroupTargetTestContext wires the resource to a configured client.
type albTargetGroupTargetTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbTargetGroupTargetTestContext(t *testing.T) *albTargetGroupTargetTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbTargetGroupTargetResource()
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

	return &albTargetGroupTargetTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *albTargetGroupTargetTestContext) plan(t *testing.T, m svalb.AlbTargetGroupTargetResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albTargetGroupTargetTestContext) state(t *testing.T, m svalb.AlbTargetGroupTargetResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestAlbTargetGroupTargetMetadata verifies the registered type name.
func TestAlbTargetGroupTargetMetadata(t *testing.T) {
	res := svalb.NewAlbTargetGroupTargetResource()

	var resp resource.MetadataResponse
	res.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &resp)
	if resp.TypeName != "tencentcloud_alb_target_group_target" {
		t.Errorf("TypeName = %q, want %q", resp.TypeName, "tencentcloud_alb_target_group_target")
	}
}

// TestAlbTargetGroupTargetCreateSuccess verifies Create sends the bind request,
// composes the composite id from the read-back target id and adopts the omitted
// weight from the cloud.
func TestAlbTargetGroupTargetCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var captured *albv20251030.AddTargetsToTargetGroupRequest
	patches.ApplyMethodFunc(albClient, "AddTargetsToTargetGroup", func(request *albv20251030.AddTargetsToTargetGroupRequest) (*albv20251030.AddTargetsToTargetGroupResponse, error) {
		captured = request

		return &albv20251030.AddTargetsToTargetGroupResponse{Response: &albv20251030.AddTargetsToTargetGroupResponseParams{
			RequestId: albTargetGroupTargetStr("fake-request-id"),
		}}, nil
	})
	stubAlbTargetGroupTargetDescribe(patches, albClient, []*albv20251030.TargetOutput{albTargetGroupTargetTestOutput()})

	// An omitted weight is unknown in the plan of a create, mirroring the
	// Optional+Computed plan value Terraform produces.
	planModel := albTargetGroupTargetTestModel()
	planModel.Weight = types.Int64Unknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, planModel)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddTargetsToTargetGroup request is nil")
	}
	if captured.TargetGroupId == nil || *captured.TargetGroupId != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("bind request target_group_id = %v, want %q", captured.TargetGroupId, albTargetGroupTargetTestTargetGroupId)
	}
	if len(captured.Targets) != 1 {
		t.Fatalf("bind request targets length = %d, want 1", len(captured.Targets))
	}
	if captured.Targets[0].TargetIp == nil || *captured.Targets[0].TargetIp != albTargetGroupTargetTestTargetIp {
		t.Errorf("bind request target_ip = %v, want %q", captured.Targets[0].TargetIp, albTargetGroupTargetTestTargetIp)
	}
	if captured.Targets[0].Port == nil || int64(*captured.Targets[0].Port) != albTargetGroupTargetTestPort {
		t.Errorf("bind request port = %v, want %d", captured.Targets[0].Port, albTargetGroupTargetTestPort)
	}
	if captured.Targets[0].Weight != nil {
		t.Errorf("bind request weight = %v, want nil for an omitted weight", *captured.Targets[0].Weight)
	}

	var got svalb.AlbTargetGroupTargetResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albTargetGroupTargetTestId {
		t.Errorf("id = %q, want the composite %q", got.Id.ValueString(), albTargetGroupTargetTestId)
	}
	if got.Weight.ValueInt64() != albTargetGroupTargetTestCloudWeight {
		t.Errorf("weight = %d, want the cloud value %d for an omitted weight", got.Weight.ValueInt64(), albTargetGroupTargetTestCloudWeight)
	}
}

// TestAlbTargetGroupTargetCreateApiError verifies a bind failure surfaces as an
// error diagnostic.
func TestAlbTargetGroupTargetCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "AddTargetsToTargetGroup", func(request *albv20251030.AddTargetsToTargetGroupRequest) (*albv20251030.AddTargetsToTargetGroupResponse, error) {
		return nil, fmt.Errorf("add targets failed")
	})

	model := albTargetGroupTargetTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbTargetGroupTargetCreateNotReadable verifies that a target missing from
// the read-back fails the create instead of persisting a half-built id.
func TestAlbTargetGroupTargetCreateNotReadable(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "AddTargetsToTargetGroup", func(request *albv20251030.AddTargetsToTargetGroupRequest) (*albv20251030.AddTargetsToTargetGroupResponse, error) {
		return &albv20251030.AddTargetsToTargetGroupResponse{Response: &albv20251030.AddTargetsToTargetGroupResponseParams{
			RequestId: albTargetGroupTargetStr("fake-request-id"),
		}}, nil
	})
	stubAlbTargetGroupTargetDescribe(patches, albClient, []*albv20251030.TargetOutput{})

	model := albTargetGroupTargetTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the target cannot be read back")
	}
}

// TestAlbTargetGroupTargetReadSuccess verifies Read addresses the target group
// and picks the target by id + port out of the response.
func TestAlbTargetGroupTargetReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var gotTargetGroupId string
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		if request.TargetGroupId == nil {
			t.Error("expected the target group id to be passed")
		} else {
			gotTargetGroupId = *request.TargetGroupId
		}

		return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
			Targets:   []*albv20251030.TargetOutput{albTargetGroupTargetTestOutput()},
			RequestId: albTargetGroupTargetStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTargetGroupId != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("DescribeTargetGroupTargets called with %q, want %q", gotTargetGroupId, albTargetGroupTargetTestTargetGroupId)
	}

	var got svalb.AlbTargetGroupTargetResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Weight.ValueInt64() != albTargetGroupTargetTestCloudWeight {
		t.Errorf("weight = %d, want the cloud value %d", got.Weight.ValueInt64(), albTargetGroupTargetTestCloudWeight)
	}
}

// TestAlbTargetGroupTargetReadNotFound verifies a describe answer without the
// target drops the resource from state.
func TestAlbTargetGroupTargetReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	stubAlbTargetGroupTargetDescribe(patches, albClient, []*albv20251030.TargetOutput{})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a target that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the target is confirmed gone")
	}
}

// TestAlbTargetGroupTargetReadApiError verifies a describe failure surfaces as
// an error diagnostic.
func TestAlbTargetGroupTargetReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestAlbTargetGroupTargetDeleteSuccess verifies Delete builds the unbind
// request from the composite id and the state address.
func TestAlbTargetGroupTargetDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var captured *albv20251030.RemoveTargetsFromTargetGroupRequest
	patches.ApplyMethodFunc(albClient, "RemoveTargetsFromTargetGroup", func(request *albv20251030.RemoveTargetsFromTargetGroupRequest) (*albv20251030.RemoveTargetsFromTargetGroupResponse, error) {
		captured = request

		return &albv20251030.RemoveTargetsFromTargetGroupResponse{Response: &albv20251030.RemoveTargetsFromTargetGroupResponseParams{
			RequestId: albTargetGroupTargetStr("fake-request-id"),
		}}, nil
	})

	model := albTargetGroupTargetTestModel()
	model.Weight = types.Int64Value(albTargetGroupTargetTestWeight)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("RemoveTargetsFromTargetGroup request is nil")
	}
	if captured.TargetGroupId == nil || *captured.TargetGroupId != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("unbind request target_group_id = %v, want %q", captured.TargetGroupId, albTargetGroupTargetTestTargetGroupId)
	}
	if len(captured.Targets) != 1 {
		t.Fatalf("unbind request targets length = %d, want 1", len(captured.Targets))
	}
	if captured.Targets[0].TargetIp == nil || *captured.Targets[0].TargetIp != albTargetGroupTargetTestTargetIp {
		t.Errorf("unbind request target_ip = %v, want %q", captured.Targets[0].TargetIp, albTargetGroupTargetTestTargetIp)
	}
	if captured.Targets[0].Port == nil || int64(*captured.Targets[0].Port) != albTargetGroupTargetTestPort {
		t.Errorf("unbind request port = %v, want %d", captured.Targets[0].Port, albTargetGroupTargetTestPort)
	}
}

// TestAlbTargetGroupTargetDeleteApiError verifies an unbind failure surfaces as
// an error diagnostic.
func TestAlbTargetGroupTargetDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "RemoveTargetsFromTargetGroup", func(request *albv20251030.RemoveTargetsFromTargetGroupRequest) (*albv20251030.RemoveTargetsFromTargetGroupResponse, error) {
		return nil, fmt.Errorf("remove targets failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestAlbTargetGroupTargetImportState verifies the composite id is split into
// the id, the target group id and the port.
func TestAlbTargetGroupTargetImportState(t *testing.T) {
	ctx := newAlbTargetGroupTargetTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: albTargetGroupTargetTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svalb.AlbTargetGroupTargetResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.TargetGroupId.ValueString() != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("target_group_id = %q, want %q", got.TargetGroupId.ValueString(), albTargetGroupTargetTestTargetGroupId)
	}
	if got.Port.ValueInt64() != albTargetGroupTargetTestPort {
		t.Errorf("port = %d, want %d", got.Port.ValueInt64(), albTargetGroupTargetTestPort)
	}
}

// TestAlbTargetGroupTargetImportStateInvalidId verifies malformed ids are
// rejected instead of producing a half-filled state.
func TestAlbTargetGroupTargetImportStateInvalidId(t *testing.T) {
	ctx := newAlbTargetGroupTargetTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	for _, id := range []string{"lbtg-0zrnc9qa#ins-0zrnc9qa", "lbtg-0zrnc9qa#ins-0zrnc9qa#not-a-port"} {
		resp := resource.ImportStateResponse{State: tfsdk.State{
			Schema: ctx.schema,
			Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
		}}
		importer.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Errorf("ImportState should reject the id %q", id)
		}
	}
}

// TestAlbTargetGroupTargetDescribePaging verifies the built-in NextToken paging
// loop collects every page of the describe answer.
func TestAlbTargetGroupTargetDescribePaging(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	callCount := 0
	var nextTokens []*string
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		callCount++
		if request.MaxResults == nil {
			t.Error("expected the page size to be sent")
		}

		nextTokens = append(nextTokens, request.NextToken)

		switch callCount {
		case 1:
			return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
				Targets:   []*albv20251030.TargetOutput{albTargetGroupTargetTestOutput()},
				NextToken: albTargetGroupTargetStr("page-2"),
				RequestId: albTargetGroupTargetStr("fake-request-id"),
			}}, nil
		case 2:
			return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
				Targets:   []*albv20251030.TargetOutput{albTargetGroupTargetTestOutput()},
				RequestId: albTargetGroupTargetStr("fake-request-id"),
			}}, nil
		default:
			t.Fatalf("unexpected extra describe call %d", callCount)

			return nil, nil
		}
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if callCount != 2 {
		t.Errorf("describe calls = %d, want 2 (one per page)", callCount)
	}
	if len(nextTokens) != 2 || nextTokens[0] != nil || nextTokens[1] == nil || *nextTokens[1] != "page-2" {
		t.Errorf("next tokens = %v, want [nil page-2]", nextTokens)
	}
}
