---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_realtime_log_delivery_tasks_1208"
sidebar_current: "docs-tencentcloud-data_source-teo_realtime_log_delivery_tasks_1208"
description: |-
  Use this data source to query the list of TEO realtime log delivery tasks.
---

# tencentcloud_teo_realtime_log_delivery_tasks_1208

Use this data source to query the list of TEO realtime log delivery tasks.

## Example Usage

```hcl
data "tencentcloud_teo_realtime_log_delivery_tasks_1208" "example" {
  zone_id = "zone-2qtuhspy7cr6"

  filters = [
    {
      name   = "task-type"
      values = ["cls"]
      fuzzy  = false
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter conditions. The upper limit of Filters.Values is 20. When this parameter is not specified, all realtime log delivery task information under the current zone-id is returned. The detailed filter conditions are as follows: task-id: filter by realtime log delivery task ID; fuzzy query is not supported. task-name: filter by realtime log delivery task name; fuzzy query is supported, and only one realtime log delivery task name can be specified when fuzzy query is used. entity-list: filter by the entity corresponding to the realtime log delivery task; fuzzy query is not supported. Example values: domain.example.com or sid-2s69eb5wcms7. task-type: filter by realtime log delivery task type; fuzzy query is not supported. Valid values: cls (deliver to Tencent Cloud CLS); custom_endpoint (deliver to a custom HTTP(S) address); s3 (deliver to an S3 compatible bucket address); log_analysis (deliver to EdgeOne log analysis).

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.
* `name` - (Optional, String) Field to be filtered.
* `values` - (Optional, List) Filter value of the field.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

      * `key` - Key of the filter condition.
      * `name` - HTTP header name.
      * `operator` - Query condition operator. Operation types are: equals (equal); notEquals (not equal); include (include); notInclude (not include); startWith (start with value); notStartWith (not start with value); endWith (end with value); notEndWith (not end with value).
      * `value` - HTTP header value.
      * `value` - Value of the filter condition.
    * `access_id` - Access Key ID used to access the bucket.
    * `access_id` - Custom SecretId used to generate the encryption signature. This parameter is required if the origin requires authentication.
    * `access_key` - Custom SecretKey used to generate the encryption signature. This parameter is required if the origin requires authentication.
    * `access_key` - Secret key used to access the bucket.
    * `batch_prefix` - String added before each log delivery batch. Each log delivery batch may contain multiple log records.
    * `batch_suffix` - String appended after each log delivery batch.
    * `bucket_name` - AWS S3 bucket name. You can view the corresponding bucket name in the Buckets list of the AWS S3 console. The length must be 3-63 characters, can contain only lowercase letters, digits, periods (.) and hyphens (-), and must start and end with a letter or digit.
    * `bucket` - Bucket name and log storage directory, for example: your_bucket_name/EO-logs/. If this directory does not exist in the bucket, it is created automatically.
    * `compress_type` - Data compression type. Valid values: gzip (compress using gzip). If not specified, compression is not enabled.
    * `compress_type` - Data compression type. Valid values: gzip (gzip compression). If not specified, compression is not enabled.
    * `compress_type` - Data compression type. Valid values: gzip (gzip compression). If not specified, compression is not enabled.
    * `conditions` - Log filter conditions. The detailed filter conditions are as follows: EdgeResponseStatusCode: filter by the status code returned by the EdgeOne node to the client. Supported operators: equal, great, less, great_equal, less_equal; value range: any integer greater than or equal to 0. OriginResponseStatusCode: filter by the origin response status code. Supported operators: equal, great, less, great_equal, less_equal; value range: any integer greater than or equal to -1. SecurityAction: filter by the final disposal action after the request hits a security rule. Supported operators: equal; valid values: - (unknown/not hit), Monitor (observe), JSChallenge (JavaScript challenge), Deny (block), Allow (allow), BlockIP (IP ban), Redirect (redirect), ReturnCustomPage (return custom page), ManagedChallenge (managed challenge), Silence (silence), LongDelay (respond after a long wait), ShortDelay (respond after a short wait). SecurityModule: filter by the name of the security module that finally handles the request. Supported operators: equal; valid values: - (unknown/not hit), CustomRule (web protection - custom rule), RateLimitingCustomRule (web protection - rate limiting rule), ManagedRule (web protection - managed rule), L7DDoS (web protection - CC attack protection), BotManagement (bot management - bot basic management), BotClientReputation (bot management - client reputation analysis), BotBehaviorAnalysis (bot management - bot behavior analysis), BotCustomRule (bot management - custom bot rule), BotActiveDetection (bot management - active detection).
    * `enabled` - Whether to deliver this field. If not specified, this field is not delivered.
    * `enabled` - Whether to deliver this field. If not specified, this field is not delivered.
    * `endpoint` - Service endpoint domain name corresponding to the AWS S3 bucket. For values, see AWS service endpoints. For example: s3.us-west-2.amazonaws.com.
    * `endpoint` - URL that does not contain the bucket name or path, for example: https://storage.googleapis.com, https://s3.ap-northeast-2.amazonaws.com, https://cos.ap-nanjing.myqcloud.com.
    * `expression` - Value expression of the custom log field. The expression length is limited to 4KB. For syntax details, see Custom log field expression.
    * `field_delimiter` - Field delimiter, a string inserted between fields as a separator within a single log record. Takes effect only when FormatType = csv. Valid values: \t tab character; ，full-width comma; ; semicolon.
    * `format_type` - Log output format. Valid values: json (use the preset JSON Lines log output format, where fields in a single log are presented as key-value pairs); csv (use the preset csv log output format, where only field values are presented in a single log, without field names); template (use a user-defined output template, where a single log supports custom layout and concatenation according to the custom template, and must be used together with the RecordTemplate field).
    * `headers` - Custom request headers carried when delivering logs. If the header name you fill in is a header carried by default for EdgeOne log push such as Content-Type, the header value you fill in will override the default value. The header value references the single variable ${batchSize} to obtain the number of log entries contained in each POST request.
    * `log_set_id` - Tencent Cloud CLS logset ID.
    * `log_set_region` - Region of the Tencent Cloud CLS logset.
    * `name` - Custom log field name. 1-100 characters can be entered; allowed characters are letters, digits and _; it must start with a letter, and the name cannot be repeated.
    * `name` - Custom log field type. Data is extracted from the specified location in the HTTP request and response. Valid values: ReqHeader (extract the specified field value from the HTTP request header); RspHeader (extract the specified field value from the HTTP response header); Cookie (extract the specified field value from the Cookie); ReqBody (extract the specified content from the HTTP request body through a Google RE2 regular expression).
    * `path` - Storage directory path of log files in the AWS S3 bucket. Multi-level directories can be created separated by /. Relative path segments such as ./.. cannot be included, and the total path length must not exceed 1024 bytes. If the directory path exists, it is used directly; if it does not exist, it is created automatically. Directory names can contain only letters, digits and !-_.*'(). Example: eo-logs/l7-access-logs.
    * `protocol` - Application-layer protocol type used when delivering logs through POST requests. Valid values: http (HTTP protocol); https (HTTPS protocol). If not specified, the protocol type is parsed from the specified URL address by default.
    * `record_delimiter` - Log delimiter, a string inserted between log records as a separator. Valid values: \n newline character; \t tab character; ，full-width comma.
    * `record_prefix` - Single log prefix, a string added before each log record.
    * `record_suffix` - Single log suffix, a string appended after each log record.
    * `record_template` - Log template, the output template of a single log, with a length limit of 4KB. Takes effect only when FormatType = template. Supports custom layout and concatenation of configured push fields according to the template.
    * `region` - Region where the bucket is located, for example: ap-northeast-2.
    * `role_arn` - ARN of the IAM role that authorizes EdgeOne to access the AWS S3 bucket. You need to first create an IAM role that grants EdgeOne write permission in your AWS account (see Push to AWS S3 for details on how to create it); after creation, you can view and copy the ARN of the role at the top of the role details page in the AWS IAM console. Example: arn:aws:iam::123456789012:role/eo-logs.
    * `topic_id` - Tencent Cloud CLS log topic ID.
    * `url` - Custom HTTP endpoint address for realtime log delivery. Currently only the HTTP/HTTPS protocol is supported.
    * `value` - Fill in the definition of the field value according to the field type (Name). It is case-sensitive. When the field type is ReqHeader, RspHeader or Cookie, fill in the name of the parameter whose value needs to be extracted, for example: Accept-Language. 1-100 characters can be entered; allowed characters start with a letter, contain letters, digits and - in the middle, and end with a letter or digit. When the field type is ReqBody, fill in a Google RE2 regular expression; the regular expression length is limited to 4KB.
  * `area` - Data delivery area. Valid values: mainland (within mainland China); overseas (worldwide, excluding mainland China).
  * `aws_s3` - Configuration information of the AWS S3 object storage, which uses IAM role authorization without long-term keys and applies only to native AWS S3. Note: this field may return null, indicating that no valid value can be obtained.
  * `cls` - CLS configuration information. Note: this field may return null, indicating that no valid value can be obtained.
  * `create_time` - Creation time.
  * `custom_endpoint` - Configuration information of the custom HTTP service. Note: this field may return null, indicating that no valid value can be obtained.
  * `custom_expression_fields` - List of custom expression fields for delivery.
  * `custom_fields` - List of custom fields for delivery.
  * `delivery_conditions` - Filter conditions for log delivery.
  * `delivery_status` - Status of the realtime log delivery task. Valid values: enabled (enabled); disabled (disabled); deleted (abnormally deleted status, please check whether the destination Tencent Cloud CLS logset/log topic has been deleted).
  * `entity_list` - List of entities (layer-7 domain names or layer-4 proxy instances) corresponding to the realtime log delivery task. Example values: layer-7 domain name: domain.example.com; layer-4 proxy instance: sid-2s69eb5wcms7.
  * `fields` - List of preset fields for delivery.
  * `log_format` - Output format of log delivery. A null output indicates the default format. The default format logic is as follows: when TaskType is custom_endpoint, the default format is an array of multiple JSON objects, each JSON object being one log; when TaskType is s3, the default format is JSON Lines. Note: this field may return null, indicating that no valid value can be obtained.
  * `log_type` - Data delivery type. Valid values: l7-access-logs (layer-7 access logs); application (layer-4 proxy logs); function (edge function running logs); web-attack (managed rule logs); domain (site acceleration logs); web-rateLiming (rate limiting and CC attack protection logs); web-rule (custom rule logs); web-bot (bot management logs).
  * `s3` - Configuration information of the S3 compatible (SigV4 authentication algorithm compatible) object storage. Note: this field may return null, indicating that no valid value can be obtained.
  * `sample` - Sampling ratio in thousandths, ranging from 1 to 1000. For example, 605 means the sampling ratio is 60.5%.
  * `task_id` - Realtime log delivery task ID.
  * `task_name` - Name of the realtime log delivery task.
  * `task_type` - Realtime log delivery task type. Valid values: cls (deliver to Tencent Cloud CLS); custom_endpoint (deliver to a custom HTTP(S) address); s3 (deliver to an S3 compatible (SigV4 authentication algorithm compatible) object storage address); aws_s3 (deliver to an AWS S3 bucket address); log_analysis (deliver to EdgeOne log analysis).
  * `update_time` - Update time.
* `id` - ID of the data source, a random token.
* `realtime_log_delivery_tasks` - List of all realtime log delivery tasks that meet the query conditions.


