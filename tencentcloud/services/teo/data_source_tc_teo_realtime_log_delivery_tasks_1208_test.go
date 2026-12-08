package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func teoRealtimeLogDeliveryTasks1208Str(s string) *string { return &s }

func teoRealtimeLogDeliveryTasks1208Bool(b bool) *bool { return &b }

func teoRealtimeLogDeliveryTasks1208Uint64(v uint64) *uint64 { return &v }

// teoRealtimeLogDeliveryTasks1208Schema returns the framework data source
// schema used to build the raw config/state value.
func teoRealtimeLogDeliveryTasks1208Schema(t *testing.T) schema.Schema {
	d := svteo.NewTeoRealtimeLogDeliveryTasks1208DataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoRealtimeLogDeliveryTasks1208FilterType builds the tftypes.Object type for
// a filters element.
func teoRealtimeLogDeliveryTasks1208FilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
			"fuzzy":  tftypes.Bool,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208CustomFieldType builds the tftypes.Object type
// for a custom_fields element.
func teoRealtimeLogDeliveryTasks1208CustomFieldType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":    tftypes.String,
			"value":   tftypes.String,
			"enabled": tftypes.Bool,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208CustomExpressionFieldType builds the
// tftypes.Object type for a custom_expression_fields element.
func teoRealtimeLogDeliveryTasks1208CustomExpressionFieldType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":       tftypes.String,
			"expression": tftypes.String,
			"enabled":    tftypes.Bool,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208ConditionType builds the tftypes.Object type
// for a delivery_conditions[].conditions element.
func teoRealtimeLogDeliveryTasks1208ConditionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"key":      tftypes.String,
			"operator": tftypes.String,
			"value":    tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoRealtimeLogDeliveryTasks1208DeliveryConditionType builds the tftypes.Object
// type for a delivery_conditions element.
func teoRealtimeLogDeliveryTasks1208DeliveryConditionType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"conditions": tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208ConditionType()},
		},
	}
}

// teoRealtimeLogDeliveryTasks1208LogFormatType builds the tftypes.Object type
// for log_format.
func teoRealtimeLogDeliveryTasks1208LogFormatType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"format_type":      tftypes.String,
			"batch_prefix":     tftypes.String,
			"batch_suffix":     tftypes.String,
			"record_prefix":    tftypes.String,
			"record_suffix":    tftypes.String,
			"record_delimiter": tftypes.String,
			"record_template":  tftypes.String,
			"field_delimiter":  tftypes.String,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208ClsType builds the tftypes.Object type for
// cls.
func teoRealtimeLogDeliveryTasks1208ClsType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"log_set_id":     tftypes.String,
			"topic_id":       tftypes.String,
			"log_set_region": tftypes.String,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208HeaderType builds the tftypes.Object type for
// a custom_endpoint.headers element.
func teoRealtimeLogDeliveryTasks1208HeaderType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.String,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208CustomEndpointType builds the tftypes.Object
// type for custom_endpoint.
func teoRealtimeLogDeliveryTasks1208CustomEndpointType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"url":           tftypes.String,
			"access_id":     tftypes.String,
			"access_key":    tftypes.String,
			"compress_type": tftypes.String,
			"protocol":      tftypes.String,
			"headers":       tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208HeaderType()},
		},
	}
}

// teoRealtimeLogDeliveryTasks1208S3Type builds the tftypes.Object type for s3.
func teoRealtimeLogDeliveryTasks1208S3Type() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"endpoint":      tftypes.String,
			"region":        tftypes.String,
			"bucket":        tftypes.String,
			"access_id":     tftypes.String,
			"access_key":    tftypes.String,
			"compress_type": tftypes.String,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208AwsS3Type builds the tftypes.Object type for
// aws_s3.
func teoRealtimeLogDeliveryTasks1208AwsS3Type() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"endpoint":      tftypes.String,
			"bucket_name":   tftypes.String,
			"path":          tftypes.String,
			"role_arn":      tftypes.String,
			"compress_type": tftypes.String,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208TaskType builds the tftypes.Object type for a
// realtime_log_delivery_tasks element.
func teoRealtimeLogDeliveryTasks1208TaskType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"task_id":                  tftypes.String,
			"task_name":                tftypes.String,
			"delivery_status":          tftypes.String,
			"task_type":                tftypes.String,
			"entity_list":              tftypes.List{ElementType: tftypes.String},
			"log_type":                 tftypes.String,
			"area":                     tftypes.String,
			"fields":                   tftypes.List{ElementType: tftypes.String},
			"custom_fields":            tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208CustomFieldType()},
			"custom_expression_fields": tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208CustomExpressionFieldType()},
			"delivery_conditions":      tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208DeliveryConditionType()},
			"sample":                   tftypes.Number,
			"log_format":               teoRealtimeLogDeliveryTasks1208LogFormatType(),
			"cls":                      teoRealtimeLogDeliveryTasks1208ClsType(),
			"custom_endpoint":          teoRealtimeLogDeliveryTasks1208CustomEndpointType(),
			"s3":                       teoRealtimeLogDeliveryTasks1208S3Type(),
			"aws_s3":                   teoRealtimeLogDeliveryTasks1208AwsS3Type(),
			"create_time":              tftypes.String,
			"update_time":              tftypes.String,
		},
	}
}

// teoRealtimeLogDeliveryTasks1208RootType builds the tftypes.Object type for
// the data source root, mirroring every schema attribute.
func teoRealtimeLogDeliveryTasks1208RootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                          tftypes.String,
			"zone_id":                     tftypes.String,
			"filters":                     tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208FilterType()},
			"realtime_log_delivery_tasks": tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208TaskType()},
		},
	}
}

// buildTeoRealtimeLogDeliveryTasks1208RawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildTeoRealtimeLogDeliveryTasks1208RawValue(zoneId string, filters []tftypes.Value) tftypes.Value {
	filtersValue := tftypes.NewValue(tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208FilterType()}, nil)
	if filters != nil {
		filtersValue = tftypes.NewValue(tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208FilterType()}, filters)
	}

	attrs := map[string]tftypes.Value{
		"id":                          tftypes.NewValue(tftypes.String, nil),
		"zone_id":                     tftypes.NewValue(tftypes.String, zoneId),
		"filters":                     filtersValue,
		"realtime_log_delivery_tasks": tftypes.NewValue(tftypes.List{ElementType: teoRealtimeLogDeliveryTasks1208TaskType()}, nil),
	}

	return tftypes.NewValue(teoRealtimeLogDeliveryTasks1208RootType(), attrs)
}

// teoRealtimeLogDeliveryTasks1208FilterValue builds one filters element with
// the given name and values, mirroring the schema of the filter object.
func teoRealtimeLogDeliveryTasks1208FilterValue(name string, values []string) tftypes.Value {
	valueElements := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		valueElements = append(valueElements, tftypes.NewValue(tftypes.String, value))
	}

	return tftypes.NewValue(teoRealtimeLogDeliveryTasks1208FilterType(), map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, name),
		"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, valueElements),
		"fuzzy":  tftypes.NewValue(tftypes.Bool, false),
	})
}

// setTeoRealtimeLogDeliveryTasks1208Client injects a mock connectivity client
// into the data source instance via the Configure method.
func setTeoRealtimeLogDeliveryTasks1208Client(d *svteo.TeoRealtimeLogDeliveryTasks1208DataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoRealtimeLogDeliveryTasks1208ReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoRealtimeLogDeliveryTasks1208ReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/teo/ -run "TestTeoRealtimeLogDeliveryTasks1208" -v -count=1 -gcflags="all=-l"

// TestTeoRealtimeLogDeliveryTasks1208_MetadataAndSchema validates metadata and
// schema definition.
func TestTeoRealtimeLogDeliveryTasks1208_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoRealtimeLogDeliveryTasks1208DataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_realtime_log_delivery_tasks_1208", metaResp.TypeName)

	sch := teoRealtimeLogDeliveryTasks1208Schema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Optional)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Optional)
	assert.True(t, filters.NestedObject.Attributes["fuzzy"].(schema.BoolAttribute).Optional)

	tasks := attrs["realtime_log_delivery_tasks"].(schema.ListNestedAttribute)
	assert.True(t, tasks.Computed)
	assert.True(t, tasks.NestedObject.Attributes["task_id"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["task_name"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["delivery_status"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["task_type"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["entity_list"].(schema.ListAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["log_type"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["area"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["fields"].(schema.ListAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["sample"].(schema.Int64Attribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["create_time"].(schema.StringAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["update_time"].(schema.StringAttribute).Computed)

	assert.True(t, tasks.NestedObject.Attributes["custom_fields"].(schema.ListNestedAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["custom_expression_fields"].(schema.ListNestedAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["delivery_conditions"].(schema.ListNestedAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["log_format"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["cls"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["custom_endpoint"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["s3"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, tasks.NestedObject.Attributes["aws_s3"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoRealtimeLogDeliveryTasks1208_ReadBasic tests a successful read with
// one task and asserts every leaf field is read back.
func TestTeoRealtimeLogDeliveryTasks1208_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeRealtimeLogDeliveryTasks", func(request *teov20220901.DescribeRealtimeLogDeliveryTasksRequest) (*teov20220901.DescribeRealtimeLogDeliveryTasksResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != "zone-12345678" {
			t.Errorf("expected zone id to be passed to the API request, got %v", request.ZoneId)
		}

		if len(request.Filters) != 1 {
			t.Fatalf("expected one filter to be passed to the API request, got %v", request.Filters)
		}

		if request.Filters[0].Name == nil || *request.Filters[0].Name != "task-type" {
			t.Errorf("expected filter name to be passed to the API request, got %v", request.Filters[0].Name)
		}

		if len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil || *request.Filters[0].Values[0] != "cls" {
			t.Errorf("expected filter values to be passed to the API request, got %v", request.Filters[0].Values)
		}

		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != false {
			t.Errorf("expected filter fuzzy to be passed to the API request, got %v", request.Filters[0].Fuzzy)
		}

		return &teov20220901.DescribeRealtimeLogDeliveryTasksResponse{Response: &teov20220901.DescribeRealtimeLogDeliveryTasksResponseParams{
			TotalCount: teoRealtimeLogDeliveryTasks1208Uint64(1),
			RealtimeLogDeliveryTasks: []*teov20220901.RealtimeLogDeliveryTask{
				{
					TaskId:         teoRealtimeLogDeliveryTasks1208Str("task-12345"),
					TaskName:       teoRealtimeLogDeliveryTasks1208Str("tf-example-task"),
					DeliveryStatus: teoRealtimeLogDeliveryTasks1208Str("enabled"),
					TaskType:       teoRealtimeLogDeliveryTasks1208Str("cls"),
					EntityList:     []*string{teoRealtimeLogDeliveryTasks1208Str("domain.example.com")},
					LogType:        teoRealtimeLogDeliveryTasks1208Str("l7-access-logs"),
					Area:           teoRealtimeLogDeliveryTasks1208Str("mainland"),
					Fields:         []*string{teoRealtimeLogDeliveryTasks1208Str("RequestId")},
					CustomFields: []*teov20220901.CustomField{
						{
							Name:    teoRealtimeLogDeliveryTasks1208Str("ReqHeader"),
							Value:   teoRealtimeLogDeliveryTasks1208Str("Accept-Language"),
							Enabled: teoRealtimeLogDeliveryTasks1208Bool(true),
						},
					},
					CustomExpressionFields: []*teov20220901.CustomExpressionField{
						{
							Name:       teoRealtimeLogDeliveryTasks1208Str("custom_field"),
							Expression: teoRealtimeLogDeliveryTasks1208Str("$header['x-test']"),
							Enabled:    teoRealtimeLogDeliveryTasks1208Bool(true),
						},
					},
					DeliveryConditions: []*teov20220901.DeliveryCondition{
						{
							Conditions: []*teov20220901.QueryCondition{
								{
									Key:      teoRealtimeLogDeliveryTasks1208Str("EdgeResponseStatusCode"),
									Operator: teoRealtimeLogDeliveryTasks1208Str("equals"),
									Value:    []*string{teoRealtimeLogDeliveryTasks1208Str("200")},
								},
							},
						},
					},
					Sample: teoRealtimeLogDeliveryTasks1208Uint64(605),
					LogFormat: &teov20220901.LogFormat{
						FormatType:      teoRealtimeLogDeliveryTasks1208Str("json"),
						BatchPrefix:     teoRealtimeLogDeliveryTasks1208Str("["),
						BatchSuffix:     teoRealtimeLogDeliveryTasks1208Str("]"),
						RecordPrefix:    teoRealtimeLogDeliveryTasks1208Str(""),
						RecordSuffix:    teoRealtimeLogDeliveryTasks1208Str(""),
						RecordDelimiter: teoRealtimeLogDeliveryTasks1208Str("\n"),
						RecordTemplate:  teoRealtimeLogDeliveryTasks1208Str("template"),
						FieldDelimiter:  teoRealtimeLogDeliveryTasks1208Str(","),
					},
					CLS: &teov20220901.CLSTopic{
						LogSetId:     teoRealtimeLogDeliveryTasks1208Str("logset-12345"),
						TopicId:      teoRealtimeLogDeliveryTasks1208Str("topic-12345"),
						LogSetRegion: teoRealtimeLogDeliveryTasks1208Str("ap-guangzhou"),
					},
					CustomEndpoint: &teov20220901.CustomEndpoint{
						Url:          teoRealtimeLogDeliveryTasks1208Str("https://example.com/logs"),
						AccessId:     teoRealtimeLogDeliveryTasks1208Str("fake-access-id"),
						AccessKey:    teoRealtimeLogDeliveryTasks1208Str("fake-access-key"),
						CompressType: teoRealtimeLogDeliveryTasks1208Str("gzip"),
						Protocol:     teoRealtimeLogDeliveryTasks1208Str("https"),
						Headers: []*teov20220901.Header{
							{
								Name:  teoRealtimeLogDeliveryTasks1208Str("X-Test"),
								Value: teoRealtimeLogDeliveryTasks1208Str("tf-example"),
							},
						},
					},
					S3: &teov20220901.S3{
						Endpoint:     teoRealtimeLogDeliveryTasks1208Str("https://s3.ap-northeast-2.amazonaws.com"),
						Region:       teoRealtimeLogDeliveryTasks1208Str("ap-northeast-2"),
						Bucket:       teoRealtimeLogDeliveryTasks1208Str("your_bucket_name/EO-logs/"),
						AccessId:     teoRealtimeLogDeliveryTasks1208Str("fake-access-id"),
						AccessKey:    teoRealtimeLogDeliveryTasks1208Str("fake-access-key"),
						CompressType: teoRealtimeLogDeliveryTasks1208Str("gzip"),
					},
					AWSS3: &teov20220901.AWSS3{
						Endpoint:     teoRealtimeLogDeliveryTasks1208Str("s3.us-west-2.amazonaws.com"),
						BucketName:   teoRealtimeLogDeliveryTasks1208Str("tf-example-bucket"),
						Path:         teoRealtimeLogDeliveryTasks1208Str("eo-logs/l7-access-logs"),
						RoleARN:      teoRealtimeLogDeliveryTasks1208Str("arn:aws:iam::123456789012:role/eo-logs"),
						CompressType: teoRealtimeLogDeliveryTasks1208Str("gzip"),
					},
					CreateTime: teoRealtimeLogDeliveryTasks1208Str("2024-01-01T00:00:00+08:00"),
					UpdateTime: teoRealtimeLogDeliveryTasks1208Str("2024-01-02T00:00:00+08:00"),
				},
			},
			RequestId: teoRealtimeLogDeliveryTasks1208Str("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoRealtimeLogDeliveryTasks1208DataSource().(*svteo.TeoRealtimeLogDeliveryTasks1208DataSource)
	setTeoRealtimeLogDeliveryTasks1208Client(ds, client)

	sch := teoRealtimeLogDeliveryTasks1208Schema(t)
	raw := buildTeoRealtimeLogDeliveryTasks1208RawValue("zone-12345678", []tftypes.Value{
		teoRealtimeLogDeliveryTasks1208FilterValue("task-type", []string{"cls"}),
	})
	req := newTeoRealtimeLogDeliveryTasks1208ReadRequest(sch, raw)
	resp := newTeoRealtimeLogDeliveryTasks1208ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoRealtimeLogDeliveryTasks1208DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "zone-12345678", result.ZoneId.ValueString())

	assert.False(t, result.RealtimeLogDeliveryTasks.IsNull())

	var items []svteo.TeoRealtimeLogDeliveryTasks1208TaskModel
	resp.Diagnostics.Append(result.RealtimeLogDeliveryTasks.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "task-12345", items[0].TaskId.ValueString())
	assert.Equal(t, "tf-example-task", items[0].TaskName.ValueString())
	assert.Equal(t, "enabled", items[0].DeliveryStatus.ValueString())
	assert.Equal(t, "cls", items[0].TaskType.ValueString())
	assert.Equal(t, "l7-access-logs", items[0].LogType.ValueString())
	assert.Equal(t, "mainland", items[0].Area.ValueString())
	assert.Equal(t, int64(605), items[0].Sample.ValueInt64())
	assert.Equal(t, "2024-01-01T00:00:00+08:00", items[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-02T00:00:00+08:00", items[0].UpdateTime.ValueString())

	var entityList []string
	resp.Diagnostics.Append(items[0].EntityList.ElementsAs(context.Background(), &entityList, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"domain.example.com"}, entityList)

	var fields []string
	resp.Diagnostics.Append(items[0].Fields.ElementsAs(context.Background(), &fields, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"RequestId"}, fields)

	var customFields []svteo.TeoRealtimeLogDeliveryTasks1208CustomFieldModel
	resp.Diagnostics.Append(items[0].CustomFields.ElementsAs(context.Background(), &customFields, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, customFields, 1)
	assert.Equal(t, "ReqHeader", customFields[0].Name.ValueString())
	assert.Equal(t, "Accept-Language", customFields[0].Value.ValueString())
	assert.True(t, customFields[0].Enabled.ValueBool())

	var customExpressionFields []svteo.TeoRealtimeLogDeliveryTasks1208CustomExpressionFieldModel
	resp.Diagnostics.Append(items[0].CustomExpressionFields.ElementsAs(context.Background(), &customExpressionFields, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, customExpressionFields, 1)
	assert.Equal(t, "custom_field", customExpressionFields[0].Name.ValueString())
	assert.Equal(t, "$header['x-test']", customExpressionFields[0].Expression.ValueString())
	assert.True(t, customExpressionFields[0].Enabled.ValueBool())

	var deliveryConditions []svteo.TeoRealtimeLogDeliveryTasks1208DeliveryConditionModel
	resp.Diagnostics.Append(items[0].DeliveryConditions.ElementsAs(context.Background(), &deliveryConditions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, deliveryConditions, 1)

	var conditions []svteo.TeoRealtimeLogDeliveryTasks1208ConditionModel
	resp.Diagnostics.Append(deliveryConditions[0].Conditions.ElementsAs(context.Background(), &conditions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, conditions, 1)
	assert.Equal(t, "EdgeResponseStatusCode", conditions[0].Key.ValueString())
	assert.Equal(t, "equals", conditions[0].Operator.ValueString())

	var conditionValues []string
	resp.Diagnostics.Append(conditions[0].Value.ElementsAs(context.Background(), &conditionValues, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"200"}, conditionValues)

	var logFormat svteo.TeoRealtimeLogDeliveryTasks1208LogFormatModel
	resp.Diagnostics.Append(items[0].LogFormat.As(context.Background(), &logFormat, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "json", logFormat.FormatType.ValueString())
	assert.Equal(t, "[", logFormat.BatchPrefix.ValueString())
	assert.Equal(t, "]", logFormat.BatchSuffix.ValueString())
	assert.Equal(t, "\n", logFormat.RecordDelimiter.ValueString())
	assert.Equal(t, "template", logFormat.RecordTemplate.ValueString())
	assert.Equal(t, ",", logFormat.FieldDelimiter.ValueString())

	var cls svteo.TeoRealtimeLogDeliveryTasks1208ClsModel
	resp.Diagnostics.Append(items[0].Cls.As(context.Background(), &cls, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "logset-12345", cls.LogSetId.ValueString())
	assert.Equal(t, "topic-12345", cls.TopicId.ValueString())
	assert.Equal(t, "ap-guangzhou", cls.LogSetRegion.ValueString())

	var customEndpoint svteo.TeoRealtimeLogDeliveryTasks1208CustomEndpointModel
	resp.Diagnostics.Append(items[0].CustomEndpoint.As(context.Background(), &customEndpoint, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "https://example.com/logs", customEndpoint.Url.ValueString())
	assert.Equal(t, "fake-access-id", customEndpoint.AccessId.ValueString())
	assert.Equal(t, "fake-access-key", customEndpoint.AccessKey.ValueString())
	assert.Equal(t, "gzip", customEndpoint.CompressType.ValueString())
	assert.Equal(t, "https", customEndpoint.Protocol.ValueString())

	var headers []svteo.TeoRealtimeLogDeliveryTasks1208HeaderModel
	resp.Diagnostics.Append(customEndpoint.Headers.ElementsAs(context.Background(), &headers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, headers, 1)
	assert.Equal(t, "X-Test", headers[0].Name.ValueString())
	assert.Equal(t, "tf-example", headers[0].Value.ValueString())

	var s3 svteo.TeoRealtimeLogDeliveryTasks1208S3Model
	resp.Diagnostics.Append(items[0].S3.As(context.Background(), &s3, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "https://s3.ap-northeast-2.amazonaws.com", s3.Endpoint.ValueString())
	assert.Equal(t, "ap-northeast-2", s3.Region.ValueString())
	assert.Equal(t, "your_bucket_name/EO-logs/", s3.Bucket.ValueString())
	assert.Equal(t, "fake-access-id", s3.AccessId.ValueString())
	assert.Equal(t, "fake-access-key", s3.AccessKey.ValueString())
	assert.Equal(t, "gzip", s3.CompressType.ValueString())

	var awsS3 svteo.TeoRealtimeLogDeliveryTasks1208AwsS3Model
	resp.Diagnostics.Append(items[0].AwsS3.As(context.Background(), &awsS3, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "s3.us-west-2.amazonaws.com", awsS3.Endpoint.ValueString())
	assert.Equal(t, "tf-example-bucket", awsS3.BucketName.ValueString())
	assert.Equal(t, "eo-logs/l7-access-logs", awsS3.Path.ValueString())
	assert.Equal(t, "arn:aws:iam::123456789012:role/eo-logs", awsS3.RoleArn.ValueString())
	assert.Equal(t, "gzip", awsS3.CompressType.ValueString())
}

// TestTeoRealtimeLogDeliveryTasks1208_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an empty
// list.
func TestTeoRealtimeLogDeliveryTasks1208_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeRealtimeLogDeliveryTasks", func(request *teov20220901.DescribeRealtimeLogDeliveryTasksRequest) (*teov20220901.DescribeRealtimeLogDeliveryTasksResponse, error) {
		if request.Filters != nil {
			t.Errorf("expected no filter to be sent, got %v", request.Filters)
		}

		return &teov20220901.DescribeRealtimeLogDeliveryTasksResponse{Response: &teov20220901.DescribeRealtimeLogDeliveryTasksResponseParams{}}, nil
	})

	ds := svteo.NewTeoRealtimeLogDeliveryTasks1208DataSource().(*svteo.TeoRealtimeLogDeliveryTasks1208DataSource)
	setTeoRealtimeLogDeliveryTasks1208Client(ds, client)

	sch := teoRealtimeLogDeliveryTasks1208Schema(t)
	raw := buildTeoRealtimeLogDeliveryTasks1208RawValue("zone-12345678", nil)
	req := newTeoRealtimeLogDeliveryTasks1208ReadRequest(sch, raw)
	resp := newTeoRealtimeLogDeliveryTasks1208ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoRealtimeLogDeliveryTasks1208DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.RealtimeLogDeliveryTasks.IsNull())

	var items []svteo.TeoRealtimeLogDeliveryTasks1208TaskModel
	resp.Diagnostics.Append(result.RealtimeLogDeliveryTasks.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoRealtimeLogDeliveryTasks1208_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestTeoRealtimeLogDeliveryTasks1208_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeRealtimeLogDeliveryTasks", func(request *teov20220901.DescribeRealtimeLogDeliveryTasksRequest) (*teov20220901.DescribeRealtimeLogDeliveryTasksResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoRealtimeLogDeliveryTasks1208DataSource().(*svteo.TeoRealtimeLogDeliveryTasks1208DataSource)
	setTeoRealtimeLogDeliveryTasks1208Client(ds, client)

	sch := teoRealtimeLogDeliveryTasks1208Schema(t)
	raw := buildTeoRealtimeLogDeliveryTasks1208RawValue("zone-12345678", nil)
	req := newTeoRealtimeLogDeliveryTasks1208ReadRequest(sch, raw)
	resp := newTeoRealtimeLogDeliveryTasks1208ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoRealtimeLogDeliveryTasks1208_ReadNilOptionalBlocks asserts that tasks
// without the optional configuration blocks are read back as null objects
// instead of failing.
func TestTeoRealtimeLogDeliveryTasks1208_ReadNilOptionalBlocks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeRealtimeLogDeliveryTasks", func(request *teov20220901.DescribeRealtimeLogDeliveryTasksRequest) (*teov20220901.DescribeRealtimeLogDeliveryTasksResponse, error) {
		return &teov20220901.DescribeRealtimeLogDeliveryTasksResponse{Response: &teov20220901.DescribeRealtimeLogDeliveryTasksResponseParams{
			RealtimeLogDeliveryTasks: []*teov20220901.RealtimeLogDeliveryTask{
				{
					TaskId:   teoRealtimeLogDeliveryTasks1208Str("task-12345"),
					TaskName: teoRealtimeLogDeliveryTasks1208Str("tf-example-task"),
				},
			},
		}}, nil
	})

	ds := svteo.NewTeoRealtimeLogDeliveryTasks1208DataSource().(*svteo.TeoRealtimeLogDeliveryTasks1208DataSource)
	setTeoRealtimeLogDeliveryTasks1208Client(ds, client)

	sch := teoRealtimeLogDeliveryTasks1208Schema(t)
	raw := buildTeoRealtimeLogDeliveryTasks1208RawValue("zone-12345678", nil)
	req := newTeoRealtimeLogDeliveryTasks1208ReadRequest(sch, raw)
	resp := newTeoRealtimeLogDeliveryTasks1208ReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoRealtimeLogDeliveryTasks1208DataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svteo.TeoRealtimeLogDeliveryTasks1208TaskModel
	resp.Diagnostics.Append(result.RealtimeLogDeliveryTasks.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.True(t, items[0].LogFormat.IsNull())
	assert.True(t, items[0].Cls.IsNull())
	assert.True(t, items[0].CustomEndpoint.IsNull())
	assert.True(t, items[0].S3.IsNull())
	assert.True(t, items[0].AwsS3.IsNull())
	assert.True(t, items[0].Sample.IsNull())
}

// TestTeoRealtimeLogDeliveryTasks1208Service_ReadAllPages verifies that the
// service layer loops through every page and returns the complete set (the
// total count stays internal).
func TestTeoRealtimeLogDeliveryTasks1208Service_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeRealtimeLogDeliveryTasks", func(request *teov20220901.DescribeRealtimeLogDeliveryTasksRequest) (*teov20220901.DescribeRealtimeLogDeliveryTasksResponse, error) {
		callCount++

		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}

		var offset int64
		if request.Offset != nil {
			offset = *request.Offset
		}

		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}

			tasks := make([]*teov20220901.RealtimeLogDeliveryTask, 0, 100)
			for i := 0; i < 100; i++ {
				tasks = append(tasks, &teov20220901.RealtimeLogDeliveryTask{
					TaskId:   teoRealtimeLogDeliveryTasks1208Str(fmt.Sprintf("task-page1-%d", i)),
					TaskType: teoRealtimeLogDeliveryTasks1208Str("cls"),
				})
			}

			return &teov20220901.DescribeRealtimeLogDeliveryTasksResponse{Response: &teov20220901.DescribeRealtimeLogDeliveryTasksResponseParams{
				TotalCount:               teoRealtimeLogDeliveryTasks1208Uint64(101),
				RealtimeLogDeliveryTasks: tasks,
				RequestId:                teoRealtimeLogDeliveryTasks1208Str("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeRealtimeLogDeliveryTasksResponse{Response: &teov20220901.DescribeRealtimeLogDeliveryTasksResponseParams{
				TotalCount: teoRealtimeLogDeliveryTasks1208Uint64(101),
				RealtimeLogDeliveryTasks: []*teov20220901.RealtimeLogDeliveryTask{
					{TaskId: teoRealtimeLogDeliveryTasks1208Str("task-page2-0"), TaskType: teoRealtimeLogDeliveryTasks1208Str("s3")},
				},
				RequestId: teoRealtimeLogDeliveryTasks1208Str("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeRealtimeLogDeliveryTasksResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeRealtimeLogDeliveryTasksRequest := teov20220901.NewDescribeRealtimeLogDeliveryTasksRequest()
	describeRealtimeLogDeliveryTasksRequest.ZoneId = teoRealtimeLogDeliveryTasks1208Str("zone-12345678")

	tasks, err := service.DescribeTeoRealtimeLogDeliveryTasks(context.Background(), describeRealtimeLogDeliveryTasksRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}

	if len(tasks) != 101 {
		t.Fatalf("expected 101 tasks across pages, got %d", len(tasks))
	}

	if tasks[0].TaskId == nil || *tasks[0].TaskId != "task-page1-0" {
		t.Errorf("unexpected first task id: %v", tasks[0].TaskId)
	}

	if tasks[100].TaskId == nil || *tasks[100].TaskId != "task-page2-0" {
		t.Errorf("unexpected last task id: %v", tasks[100].TaskId)
	}
}
