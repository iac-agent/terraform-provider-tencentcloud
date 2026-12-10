---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_health_check_templates"
sidebar_current: "docs-tencentcloud-data_source-alb_health_check_templates"
description: |-
  Use this data source to query the health check template list.
---

# tencentcloud_alb_health_check_templates

Use this data source to query the health check template list.

## Example Usage

```hcl
data "tencentcloud_alb_health_check_templates" "example" {
  filters = [
    {
      name   = "HealthCheckTemplateName"
      values = ["tf-example-hct"]
    },
  ]
  health_check_template_ids = ["hct-m4x8q2pa"]
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Filters. The following filter conditions are supported: when Name is HealthCheckTemplateName, health check templates are filtered by name and Values is the list of template names; when Name is HealthCheckProtocol, health check templates are filtered by health check protocol and Values is the list of protocols; filtering by tags is also supported.
* `health_check_template_ids` - (Optional, List) List of health check template IDs. The ID format is hct- followed by letters and digits.

The `filters` object supports the following:

* `name` - (Required, String) Name of the filter.
* `values` - (Required, List) Values of the filter.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `health_check_templates` - Health check template list.
  * `create_time` - Creation time.
  * `health_check_codes` - Health check status codes. Valid values: when the health check protocol is HTTP/HTTPS: http_1xx, http_2xx (default), http_3xx, http_4xx, http_5xx; when the health check protocol is GRPC/GRPCS: the default value is 12, the value range is 0-99, and the input value can be a number, multiple numbers, a range, or a combination of them, such as "20" or "0-99".
  * `health_check_healthy_threshold` - Threshold for judging whether the backend service is healthy, that is, the number of consecutive successful health checks after which the backend service status changes from unhealthy to healthy. Value range: 2-10. Default value: 2.
  * `health_check_host` - Health check domain name. Length limit: 1-255 characters. It can contain lowercase letters, digits, hyphens (-) and periods (.). Note: this parameter takes effect only when HealthCheckProtocol is set to HTTP/HTTPS/GRPC/GRPCS.
  * `health_check_http_version` - Health check HTTP protocol version. Valid values: HTTP1.1 (default), HTTP1.0. Note: this parameter takes effect only when HealthCheckProtocol is set to HTTP or HTTPS.
  * `health_check_interval` - Interval of the health check. Unit: second. Value range: 2-300. Default value: 5.
  * `health_check_method` - Health check method. Valid values: GET, HEAD (default). Note: this parameter takes effect only when HealthCheckProtocol is set to HTTP or HTTPS.
  * `health_check_path` - Forwarding rule path of the health check. Length: 1-80 characters. Only letters, digits, the characters -/.%?#&= and the extended characters _;~!()*[]@$^:',+ can be used. The URL must start with a forward slash (/). Note: this parameter takes effect only when HealthCheckProtocol is HTTP/HTTPS/GRPC/GRPCS.
  * `health_check_port` - Port of the backend server accessed by the health check. Value range: 0-65535. Default value: 0, which indicates the port of the backend server.
  * `health_check_protocol` - Health check protocol. Valid values: HTTP (default): checks whether the server application is healthy by sending HEAD or GET requests to simulate browser access; HTTPS: checks whether the server application is healthy by sending HEAD or GET requests (data is encrypted, which is more secure than HTTP); TCP: detects whether the server port is alive by sending SYN handshake packets; GRPC: checks whether the server application is healthy by sending POST or GET requests; GRPCS: checks whether the server application is healthy by sending POST or GET requests.
  * `health_check_template_id` - Health check template ID. The format is hct- followed by letters and digits. All APIs (create, query, modify, delete) use the hct- prefix.
  * `health_check_template_name` - Health check template name. Length: 1-255 characters. It can contain digits, uppercase and lowercase letters, Chinese characters, periods (.), underscores (_) and hyphens (-).
  * `health_check_timeout` - Response timeout of the health check. Unit: second. Value range: 2-60. Default value: 2.
  * `health_check_unhealthy_threshold` - Threshold for judging whether the backend service is unhealthy, that is, the number of consecutive failed health checks after which the backend service status changes from healthy to unhealthy. Value range: 2-10. Default value: 2.
  * `modify_time` - Modification time.
  * `tags` - Tags.
    * `tag_key` - Key of the tag.
    * `tag_value` - Value of the tag.
* `id` - ID of the data source, a random token.


