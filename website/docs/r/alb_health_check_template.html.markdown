---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_health_check_template"
sidebar_current: "docs-tencentcloud-resource-alb_health_check_template"
description: |-
  Provides a resource to manage an ALB health check template.
---

# tencentcloud_alb_health_check_template

Provides a resource to manage an ALB health check template.

## Example Usage

```hcl
resource "tencentcloud_alb_health_check_template" "example" {
  health_check_template_name       = "tf-test-hct"
  health_check_protocol            = "HTTP"
  health_check_http_version        = "HTTP1.1"
  health_check_method              = "HEAD"
  health_check_path                = "/"
  health_check_host                = "example.com"
  health_check_port                = 8080
  health_check_codes               = ["http_2xx"]
  health_check_interval            = 5
  health_check_timeout             = 2
  health_check_healthy_threshold   = 2
  health_check_unhealthy_threshold = 2
  tags = [
    {
      tag_key   = "tf-test-key"
      tag_value = "tf-test-value"
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `health_check_codes` - (Optional, Set) Health check status codes. Valid values: when the health check protocol is `HTTP` or `HTTPS`, `http_1xx`, `http_2xx` (default), `http_3xx`, `http_4xx`, `http_5xx`; when the health check protocol is `GRPC` or `GRPCS`, the default value is `12` and the value range is 0-99, and the input can be a number, several numbers, a range or a combination of them, for example `20` or `0-99`.
* `health_check_healthy_threshold` - (Optional, Int) Threshold for judging the backend server as healthy, that is, the number of consecutive successful health checks after which the backend server status changes from unhealthy to healthy. Value range: 2-10. Default value: 2.
* `health_check_host` - (Optional, String) Health check domain name. Length: 1-255 characters. It can contain lowercase letters, digits, hyphens (-) and half-width periods (.). This parameter takes effect only when `health_check_protocol` is set to `HTTP`, `HTTPS`, `GRPC` or `GRPCS`.
* `health_check_http_version` - (Optional, String) Health check HTTP protocol version. Valid values: `HTTP1.1` (default), `HTTP1.0`. This parameter takes effect only when `health_check_protocol` is set to `HTTP` or `HTTPS`.
* `health_check_interval` - (Optional, Int) Health check interval. Unit: second. Value range: 2-300. Default value: 5.
* `health_check_method` - (Optional, String) Health check method. Valid values: `GET`, `HEAD` (default). This parameter takes effect only when `health_check_protocol` is set to `HTTP` or `HTTPS`.
* `health_check_path` - (Optional, String) Forwarding rule path of the health check. Length: 1-80 characters. Only letters, digits, the characters `-/.%?#&=` and the extended characters `_;~!()*[]@$^:',+` are allowed. The URL must start with a forward slash (/). This parameter takes effect only when `health_check_protocol` is `HTTP`, `HTTPS`, `GRPC` or `GRPCS`.
* `health_check_port` - (Optional, Int) Port used by the health check to access the backend server. Value range: 0-65535. Default value: 0, which means the port of the backend server.
* `health_check_protocol` - (Optional, String) Health check protocol. Valid values: `HTTP` (default): checks whether the server application is healthy by sending HEAD or GET requests to simulate browser access; `HTTPS`: same as `HTTP` but the data is encrypted, which is more secure; `TCP`: checks whether the server port is alive by sending a SYN handshake packet; `GRPC`: checks whether the server application is healthy by sending POST or GET requests; `GRPCS`: checks whether the server application is healthy by sending POST or GET requests.
* `health_check_template_name` - (Optional, String) Health check template name. Length: 1-255 characters. It can contain digits, uppercase and lowercase letters, Chinese characters, half-width periods (.), underscores (_) and hyphens (-).
* `health_check_timeout` - (Optional, Int) Response timeout of the health check. Unit: second. Value range: 2-60. Default value: 2.
* `health_check_unhealthy_threshold` - (Optional, Int) Threshold for judging the backend server as unhealthy, that is, the number of consecutive failed health checks after which the backend server status changes from healthy to unhealthy. Value range: 2-10. Default value: 2.
* `tags` - (Optional, Set) Tag list.

The `tags` object supports the following:

* `tag_key` - (Required, String) Key of the tag.
* `tag_value` - (Required, String) Value of the tag.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, the health check template ID.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateHealthCheckTemplate](https://www.tencentcloud.com/document/api/1311/84272)
  - [DescribeHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84270)
* Read: [DescribeHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84270)
* Update:
  - [DescribeHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84270)
  - [ModifyHealthCheckTemplate](https://www.tencentcloud.com/document/api/1311/84269)
* Delete: [DeleteHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84271)

## Import

ALB health check template can be imported using the id, e.g.

```
terraform import tencentcloud_alb_health_check_template.example hct-12345678
```

