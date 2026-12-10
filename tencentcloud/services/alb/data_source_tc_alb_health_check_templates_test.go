package alb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

func albHealthCheckTemplatesStr(s string) *string    { return &s }
func albHealthCheckTemplatesUint64(v uint64) *uint64 { return &v }

func albHealthCheckTemplatesSchema(t *testing.T) schema.Schema {
	d := svalb.NewAlbHealthCheckTemplatesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albHealthCheckTemplatesRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func albHealthCheckTemplatesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                        tftypes.String,
			"filters":                   tftypes.List{ElementType: albHealthCheckTemplatesFilterType()},
			"health_check_template_ids": tftypes.List{ElementType: tftypes.String},
			"health_check_templates":    tftypes.List{ElementType: albHealthCheckTemplatesItemType()},
		},
	}
}

// albHealthCheckTemplatesFilterType builds the tftypes.Object type for a
// filters element.
func albHealthCheckTemplatesFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// albHealthCheckTemplatesTagType builds the tftypes.Object type for a
// health_check_templates[].tags element.
func albHealthCheckTemplatesTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// albHealthCheckTemplatesItemType builds the tftypes.Object type for a
// health_check_templates element.
func albHealthCheckTemplatesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"create_time":                      tftypes.String,
			"health_check_codes":               tftypes.Set{ElementType: tftypes.String},
			"health_check_healthy_threshold":   tftypes.Number,
			"health_check_host":                tftypes.String,
			"health_check_http_version":        tftypes.String,
			"health_check_interval":            tftypes.Number,
			"health_check_method":              tftypes.String,
			"health_check_path":                tftypes.String,
			"health_check_port":                tftypes.Number,
			"health_check_protocol":            tftypes.String,
			"health_check_template_id":         tftypes.String,
			"health_check_template_name":       tftypes.String,
			"health_check_timeout":             tftypes.Number,
			"health_check_unhealthy_threshold": tftypes.Number,
			"modify_time":                      tftypes.String,
			"tags":                             tftypes.List{ElementType: albHealthCheckTemplatesTagType()},
		},
	}
}

// buildAlbHealthCheckTemplatesRawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildAlbHealthCheckTemplatesRawValue(templateId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                        tftypes.NewValue(tftypes.String, nil),
		"filters":                   tftypes.NewValue(tftypes.List{ElementType: albHealthCheckTemplatesFilterType()}, nil),
		"health_check_template_ids": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, templateId)}),
		"health_check_templates":    tftypes.NewValue(tftypes.List{ElementType: albHealthCheckTemplatesItemType()}, nil),
	}

	return tftypes.NewValue(albHealthCheckTemplatesRootType(), attrs)
}

// setAlbHealthCheckTemplatesClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setAlbHealthCheckTemplatesClient(d *svalb.AlbHealthCheckTemplatesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbHealthCheckTemplatesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbHealthCheckTemplatesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbHealthCheckTemplates_MetadataAndSchema validates metadata and schema
// definition.
func TestAlbHealthCheckTemplates_MetadataAndSchema(t *testing.T) {
	d := svalb.NewAlbHealthCheckTemplatesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_health_check_templates", metaResp.TypeName)

	sch := albHealthCheckTemplatesSchema(t)
	attrs := sch.Attributes

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	filtersAttrs := filters.NestedObject.Attributes
	assert.True(t, filtersAttrs["name"].(schema.StringAttribute).Required)
	assert.True(t, filtersAttrs["values"].(schema.ListAttribute).Required)

	templateIds := attrs["health_check_template_ids"].(schema.ListAttribute)
	assert.True(t, templateIds.Optional)
	assert.Equal(t, types.StringType, templateIds.ElementType)

	templates := attrs["health_check_templates"].(schema.ListNestedAttribute)
	assert.True(t, templates.Computed)
	assert.Len(t, templates.NestedObject.Attributes, 16)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
	assert.NotContains(t, attrs, "max_results")
	assert.NotContains(t, attrs, "next_token")
}

// TestAlbHealthCheckTemplates_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestAlbHealthCheckTemplates_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		if len(request.HealthCheckTemplateIds) != 1 || request.HealthCheckTemplateIds[0] == nil || *request.HealthCheckTemplateIds[0] != "hct-12345" {
			t.Errorf("expected health check template ids to be passed to the API request")
		}

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{
				{
					CreateTime:                    albHealthCheckTemplatesStr("2024-01-01 00:00:00"),
					HealthCheckCodes:              []*string{albHealthCheckTemplatesStr("http_2xx"), albHealthCheckTemplatesStr("http_3xx")},
					HealthCheckHealthyThreshold:   albHealthCheckTemplatesUint64(3),
					HealthCheckHost:               albHealthCheckTemplatesStr("tf-example.com"),
					HealthCheckHttpVersion:        albHealthCheckTemplatesStr("HTTP1.1"),
					HealthCheckInterval:           albHealthCheckTemplatesUint64(10),
					HealthCheckMethod:             albHealthCheckTemplatesStr("GET"),
					HealthCheckPath:               albHealthCheckTemplatesStr("/tf-example"),
					HealthCheckPort:               albHealthCheckTemplatesUint64(8080),
					HealthCheckProtocol:           albHealthCheckTemplatesStr("HTTP"),
					HealthCheckTemplateId:         albHealthCheckTemplatesStr("hct-12345"),
					HealthCheckTemplateName:       albHealthCheckTemplatesStr("tf-alb-hct"),
					HealthCheckTimeout:            albHealthCheckTemplatesUint64(5),
					HealthCheckUnhealthyThreshold: albHealthCheckTemplatesUint64(4),
					ModifyTime:                    albHealthCheckTemplatesStr("2024-01-02 00:00:00"),
					Tags: []*albv20251030.TagInfo{
						{
							TagKey:   albHealthCheckTemplatesStr("env"),
							TagValue: albHealthCheckTemplatesStr("tf-example"),
						},
					},
				},
			},
			RequestId: albHealthCheckTemplatesStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbHealthCheckTemplatesDataSource().(*svalb.AlbHealthCheckTemplatesDataSource)
	setAlbHealthCheckTemplatesClient(ds, client)

	sch := albHealthCheckTemplatesSchema(t)
	raw := buildAlbHealthCheckTemplatesRawValue("hct-12345")
	req := newAlbHealthCheckTemplatesReadRequest(sch, raw)
	resp := newAlbHealthCheckTemplatesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbHealthCheckTemplatesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.HealthCheckTemplates.IsNull())

	var items []svalb.AlbHealthCheckTemplatesItemModel
	resp.Diagnostics.Append(result.HealthCheckTemplates.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreateTime.ValueString())
	assert.Equal(t, int64(3), items[0].HealthCheckHealthyThreshold.ValueInt64())
	assert.Equal(t, "tf-example.com", items[0].HealthCheckHost.ValueString())
	assert.Equal(t, "HTTP1.1", items[0].HealthCheckHttpVersion.ValueString())
	assert.Equal(t, int64(10), items[0].HealthCheckInterval.ValueInt64())
	assert.Equal(t, "GET", items[0].HealthCheckMethod.ValueString())
	assert.Equal(t, "/tf-example", items[0].HealthCheckPath.ValueString())
	assert.Equal(t, int64(8080), items[0].HealthCheckPort.ValueInt64())
	assert.Equal(t, "HTTP", items[0].HealthCheckProtocol.ValueString())
	assert.Equal(t, "hct-12345", items[0].HealthCheckTemplateId.ValueString())
	assert.Equal(t, "tf-alb-hct", items[0].HealthCheckTemplateName.ValueString())
	assert.Equal(t, int64(5), items[0].HealthCheckTimeout.ValueInt64())
	assert.Equal(t, int64(4), items[0].HealthCheckUnhealthyThreshold.ValueInt64())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].ModifyTime.ValueString())

	// health_check_codes is a Set: the cloud may return the codes in any
	// order, so only membership is asserted.
	codes := make([]string, 0, 2)
	resp.Diagnostics.Append(items[0].HealthCheckCodes.ElementsAs(context.Background(), &codes, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.ElementsMatch(t, []string{"http_2xx", "http_3xx"}, codes)

	var tags []svalb.AlbHealthCheckTemplatesTagModel
	resp.Diagnostics.Append(items[0].Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-example", tags[0].TagValue.ValueString())
}

// TestAlbHealthCheckTemplates_ReadWithFilters asserts that the filters input
// is forwarded to the API request.
func TestAlbHealthCheckTemplates_ReadWithFilters(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		if len(request.Filters) != 1 {
			t.Errorf("expected 1 filter in the request, got %d", len(request.Filters))
		}
		filter := request.Filters[0]
		if filter.Name == nil || *filter.Name != "HealthCheckTemplateName" {
			t.Errorf("expected filter name HealthCheckTemplateName, got %v", filter.Name)
		}
		if len(filter.Values) != 1 || filter.Values[0] == nil || *filter.Values[0] != "tf-alb-hct" {
			t.Errorf("expected filter values to be passed to the API request")
		}

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{
				{HealthCheckTemplateId: albHealthCheckTemplatesStr("hct-12345")},
			},
			RequestId: albHealthCheckTemplatesStr("fake-request-id"),
		}}, nil
	})

	ds := svalb.NewAlbHealthCheckTemplatesDataSource().(*svalb.AlbHealthCheckTemplatesDataSource)
	setAlbHealthCheckTemplatesClient(ds, client)

	sch := albHealthCheckTemplatesSchema(t)

	attrs := map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, nil),
		"filters": tftypes.NewValue(tftypes.List{ElementType: albHealthCheckTemplatesFilterType()}, []tftypes.Value{
			tftypes.NewValue(albHealthCheckTemplatesFilterType(), map[string]tftypes.Value{
				"name": tftypes.NewValue(tftypes.String, "HealthCheckTemplateName"),
				"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "tf-alb-hct"),
				}),
			}),
		}),
		"health_check_template_ids": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"health_check_templates":    tftypes.NewValue(tftypes.List{ElementType: albHealthCheckTemplatesItemType()}, nil),
	}
	raw := tftypes.NewValue(albHealthCheckTemplatesRootType(), attrs)

	req := newAlbHealthCheckTemplatesReadRequest(sch, raw)
	resp := newAlbHealthCheckTemplatesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbHealthCheckTemplatesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svalb.AlbHealthCheckTemplatesItemModel
	resp.Diagnostics.Append(result.HealthCheckTemplates.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)
	assert.Equal(t, "hct-12345", items[0].HealthCheckTemplateId.ValueString())
}

// TestAlbHealthCheckTemplates_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestAlbHealthCheckTemplates_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{}}, nil
	})

	ds := svalb.NewAlbHealthCheckTemplatesDataSource().(*svalb.AlbHealthCheckTemplatesDataSource)
	setAlbHealthCheckTemplatesClient(ds, client)

	sch := albHealthCheckTemplatesSchema(t)
	raw := buildAlbHealthCheckTemplatesRawValue("hct-empty")
	req := newAlbHealthCheckTemplatesReadRequest(sch, raw)
	resp := newAlbHealthCheckTemplatesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svalb.AlbHealthCheckTemplatesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.HealthCheckTemplates.IsNull())

	var items []svalb.AlbHealthCheckTemplatesItemModel
	resp.Diagnostics.Append(result.HealthCheckTemplates.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbHealthCheckTemplates_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestAlbHealthCheckTemplates_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svalb.NewAlbHealthCheckTemplatesDataSource().(*svalb.AlbHealthCheckTemplatesDataSource)
	setAlbHealthCheckTemplatesClient(ds, client)

	sch := albHealthCheckTemplatesSchema(t)
	raw := buildAlbHealthCheckTemplatesRawValue("hct-12345")
	req := newAlbHealthCheckTemplatesReadRequest(sch, raw)
	resp := newAlbHealthCheckTemplatesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestAlbHealthCheckTemplatesService_ReadAllPages verifies that the service
// layer follows NextToken through every page and returns the complete set
// (the total count stays internal).
func TestAlbHealthCheckTemplatesService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	callCount := 0
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplates", func(request *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		callCount++

		switch callCount {
		case 1:
			if request.NextToken != nil {
				t.Errorf("expected no NextToken on the first call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
				HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{
					{HealthCheckTemplateId: albHealthCheckTemplatesStr("hct-page1-0")},
					{HealthCheckTemplateId: albHealthCheckTemplatesStr("hct-page1-1")},
				},
				NextToken: albHealthCheckTemplatesStr("token-page2"),
				RequestId: albHealthCheckTemplatesStr("fake-request-id"),
			}}, nil
		case 2:
			if request.NextToken == nil || *request.NextToken != "token-page2" {
				t.Errorf("expected NextToken token-page2 on the second call, got %v", request.NextToken)
			}

			return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
				HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{
					{HealthCheckTemplateId: albHealthCheckTemplatesStr("hct-page2-0")},
				},
				RequestId: albHealthCheckTemplatesStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &albv20251030.DescribeHealthCheckTemplatesResponse{}, nil
		}
	})

	service := svalb.NewAlbService(client)
	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()

	templates, err := service.DescribeHealthCheckTemplates(context.Background(), describeHealthCheckTemplatesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(templates) != 3 {
		t.Fatalf("expected 3 health check templates across pages, got %d", len(templates))
	}
	if templates[0].HealthCheckTemplateId == nil || *templates[0].HealthCheckTemplateId != "hct-page1-0" {
		t.Errorf("unexpected first template id: %v", templates[0].HealthCheckTemplateId)
	}
	if templates[2].HealthCheckTemplateId == nil || *templates[2].HealthCheckTemplateId != "hct-page2-0" {
		t.Errorf("unexpected last template id: %v", templates[2].HealthCheckTemplateId)
	}
}
