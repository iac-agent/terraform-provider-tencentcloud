package alb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

func albP0VerifyStr(s string) *string    { return &s }
func albP0VerifyUint64(v uint64) *uint64 { return &v }
func albP0VerifyInt64(v int64) *int64    { return &v }

// albP0VerifySchema returns the framework data source schema used to build
// the raw config/state value.
func albP0VerifySchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbP0VerifyDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albP0VerifyFilterType builds the tftypes.Object type for a filters element.
func albP0VerifyFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// albP0VerifyItemType builds the tftypes.Object type for a targets element.
func albP0VerifyItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"eni_id":        tftypes.String,
			"port":          tftypes.Number,
			"target_id":     tftypes.String,
			"target_ip":     tftypes.String,
			"target_name":   tftypes.String,
			"target_status": tftypes.String,
			"target_type":   tftypes.String,
			"weight":        tftypes.Number,
		},
	}
}

// albP0VerifyRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func albP0VerifyRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":              tftypes.String,
			"target_group_id": tftypes.String,
			"filters":         tftypes.List{ElementType: albP0VerifyFilterType()},
			"targets":         tftypes.List{ElementType: albP0VerifyItemType()},
		},
	}
}

// buildAlbP0VerifyRawValue builds the raw config value with the given query
// inputs; every output attribute is unset (nil).
func buildAlbP0VerifyRawValue(targetGroupId string, filters []tftypes.Value) tftypes.Value {
	var filtersValue tftypes.Value
	if filters == nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: albP0VerifyFilterType()}, nil)
	} else {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: albP0VerifyFilterType()}, filters)
	}

	attrs := map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, nil),
		"target_group_id": tftypes.NewValue(tftypes.String, targetGroupId),
		"filters":         filtersValue,
		"targets":         tftypes.NewValue(tftypes.List{ElementType: albP0VerifyItemType()}, nil),
	}

	return tftypes.NewValue(albP0VerifyRootType(), attrs)
}

// buildAlbP0VerifyFilterValue builds one raw filters element.
func buildAlbP0VerifyFilterValue(name string, values []string) tftypes.Value {
	valueList := make([]tftypes.Value, 0, len(values))
	for _, v := range values {
		valueList = append(valueList, tftypes.NewValue(tftypes.String, v))
	}

	return tftypes.NewValue(albP0VerifyFilterType(), map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, name),
		"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, valueList),
	})
}

// setAlbP0VerifyClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setAlbP0VerifyClient(d *svalb.AlbP0VerifyDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbP0VerifyReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbP0VerifyReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbP0Verify_MetadataAndSchema validates metadata and schema definition.
func TestAlbP0Verify_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbP0VerifyDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_p0_verify", metaResp.TypeName)

	sch := albP0VerifySchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["target_group_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["targets"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "next_token")
	assert.NotContains(t, attrs, "max_results")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbP0Verify_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestAlbP0Verify_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		if request.TargetGroupId == nil || *request.TargetGroupId != "lbtg-0zrnc9qa" {
			t.Errorf("expected TargetGroupId to be passed to the API request, got %v", request.TargetGroupId)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "TargetId" {
			t.Errorf("expected filter name TargetId, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "ins-x8q2m4pa" {
			t.Errorf("unexpected filter values: %v", request.Filters[0].Values)
		}

		return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
			Targets: []*albv20251030.TargetOutput{
				{
					EniId:        albP0VerifyStr("eni-p4q7x2ma"),
					Port:         albP0VerifyUint64(80),
					TargetId:     albP0VerifyStr("ins-x8q2m4pa"),
					TargetIp:     albP0VerifyStr("10.0.0.1"),
					TargetName:   albP0VerifyStr("tf-example-target"),
					TargetStatus: albP0VerifyStr("Active"),
					TargetType:   albP0VerifyStr("CVM"),
					Weight:       albP0VerifyUint64(10),
				},
			},
			TotalCount: albP0VerifyInt64(1),
			RequestId:  albP0VerifyStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbP0VerifyDataSource().(*svalb.AlbP0VerifyDataSource)
	setAlbP0VerifyClient(ds, client)

	sch := albP0VerifySchema(t)
	raw := buildAlbP0VerifyRawValue("lbtg-0zrnc9qa", []tftypes.Value{
		buildAlbP0VerifyFilterValue("TargetId", []string{"ins-x8q2m4pa"}),
	})
	req := newAlbP0VerifyReadRequest(sch, raw)
	resp := newAlbP0VerifyReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbP0VerifyDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Targets.IsNull())

	var items []svalb.AlbP0VerifyItemModel
	resp.Diagnostics.Append(result.Targets.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "eni-p4q7x2ma", items[0].EniId.ValueString())
	assert.Equal(t, int64(80), items[0].Port.ValueInt64())
	assert.Equal(t, "ins-x8q2m4pa", items[0].TargetId.ValueString())
	assert.Equal(t, "10.0.0.1", items[0].TargetIp.ValueString())
	assert.Equal(t, "tf-example-target", items[0].TargetName.ValueString())
	assert.Equal(t, "Active", items[0].TargetStatus.ValueString())
	assert.Equal(t, "CVM", items[0].TargetType.ValueString())
	assert.Equal(t, int64(10), items[0].Weight.ValueInt64())
}

// TestAlbP0Verify_ReadEmpty covers an empty result: a legitimate answer, not
// a failure — the data source must succeed with an empty list.
func TestAlbP0Verify_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{}}, nil
	})

	ds := svalb.NewAlbP0VerifyDataSource().(*svalb.AlbP0VerifyDataSource)
	setAlbP0VerifyClient(ds, client)

	sch := albP0VerifySchema(t)
	raw := buildAlbP0VerifyRawValue("lbtg-0zrnc9qa", nil)
	req := newAlbP0VerifyReadRequest(sch, raw)
	resp := newAlbP0VerifyReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbP0VerifyDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Targets.IsNull())

	var items []svalb.AlbP0VerifyItemModel
	resp.Diagnostics.Append(result.Targets.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbP0Verify_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestAlbP0Verify_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbP0VerifyDataSource().(*svalb.AlbP0VerifyDataSource)
	setAlbP0VerifyClient(ds, client)

	sch := albP0VerifySchema(t)
	raw := buildAlbP0VerifyRawValue("lbtg-0zrnc9qa", nil)
	req := newAlbP0VerifyReadRequest(sch, raw)
	resp := newAlbP0VerifyReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAlbP0VerifyService_ReadAllPages verifies that the service layer pages
// through NextToken with the fixed page size and returns the complete set
// (the total count stays internal).
func TestAlbP0VerifyService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	callCount := 0
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargets", func(request *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		callCount++

		if request.MaxResults == nil || *request.MaxResults != 100 {
			t.Errorf("expected MaxResults 100 on call %d, got %v", callCount, request.MaxResults)
		}

		switch callCount {
		case 1:
			if request.NextToken != nil {
				t.Errorf("expected no NextToken on first call, got %v", request.NextToken)
			}

			page := make([]*albv20251030.TargetOutput, 0, 100)
			for i := 0; i < 100; i++ {
				page = append(page, &albv20251030.TargetOutput{
					TargetId:     albP0VerifyStr(fmt.Sprintf("ins-page1-%03d", i)),
					TargetStatus: albP0VerifyStr("Active"),
				})
			}

			return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
				Targets:    page,
				NextToken:  albP0VerifyStr("next-page-token"),
				TotalCount: albP0VerifyInt64(101),
				RequestId:  albP0VerifyStr("fake-request-id"),
			}}, nil
		case 2:
			if request.NextToken == nil || *request.NextToken != "next-page-token" {
				t.Errorf("expected NextToken to be carried over on the second call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
				Targets: []*albv20251030.TargetOutput{
					{TargetId: albP0VerifyStr("ins-page2-000"), TargetStatus: albP0VerifyStr("Active")},
				},
				TotalCount: albP0VerifyInt64(101),
				RequestId:  albP0VerifyStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &albv20251030.DescribeTargetGroupTargetsResponse{}, nil
		}
	})

	service := svalb.NewAlbService(client)
	describeTargetGroupTargetsRequest := albv20251030.NewDescribeTargetGroupTargetsRequest()
	describeTargetGroupTargetsRequest.TargetGroupId = albP0VerifyStr("lbtg-0zrnc9qa")

	targets, err := service.DescribeTargetGroupTargets(context.Background(), describeTargetGroupTargetsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(targets) != 101 {
		t.Fatalf("expected 101 targets across pages, got %d", len(targets))
	}
	if targets[0].TargetId == nil || *targets[0].TargetId != "ins-page1-000" {
		t.Errorf("unexpected first target id: %v", targets[0].TargetId)
	}
	if targets[100].TargetId == nil || *targets[100].TargetId != "ins-page2-000" {
		t.Errorf("unexpected last target id: %v", targets[100].TargetId)
	}
}
