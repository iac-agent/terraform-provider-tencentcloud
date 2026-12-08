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
  health_check_codes               = ["http_2xx"]
  health_check_healthy_threshold   = 2
  health_check_host                = "example.com"
  health_check_http_version        = "HTTP1.1"
  health_check_interval            = 5
  health_check_method              = "HEAD"
  health_check_path                = "/healthz"
  health_check_port                = 80
  health_check_protocol            = "HTTP"
  health_check_template_name       = "example-health-check-template"
  health_check_timeout             = 2
  health_check_unhealthy_threshold = 2
  tags = [
    {
      tag_key   = "env"
      tag_value = "test"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `health_check_codes` - (Optional, Set) Health check status codes. Values: when the health check protocol is HTTP/HTTPS: http_1xx, http_2xx (default), http_3xx, http_4xx, http_5xx; when the health check protocol is GRPC/GRPCS: the default is 12, the value range is 0-99, and the value can be a single number, multiple numbers, a range or a combination of them, e.g. "20", "0-99".
* `health_check_healthy_threshold` - (Optional, Int) Threshold of judging the backend service healthy: how many consecutive successful health checks are required before the backend service status changes from unhealthy to healthy. Value range: 2-10. Default: 2.
* `health_check_host` - (Optional, String) Health check domain name. Length limit: 1-255 characters. It can contain lowercase letters, digits, hyphens (-) and half-width dots (.). Note: this parameter takes effect only when health_check_protocol is set to HTTP/HTTPS/GRPC/GRPCS.
* `health_check_http_version` - (Optional, String) Health check HTTP protocol version. Values: HTTP1.1 (default), HTTP1.0. Note: this parameter takes effect only when health_check_protocol is set to HTTP or HTTPS.
* `health_check_interval` - (Optional, Int) Health check interval in seconds. Value range: 2-300. Default: 5.
* `health_check_method` - (Optional, String) Health check method. Values: GET, HEAD (default). Note: this parameter takes effect only when health_check_protocol is set to HTTP or HTTPS.
* `health_check_path` - (Optional, String) Forwarding rule path of the health check. Length: 1-80 characters, and it can only contain letters, digits, the characters `-/.%?#&=` and the extended characters `_;~!()*[]@$^:',+`. The URL must start with a forward slash (/). Note: this parameter takes effect only when health_check_protocol is HTTP/HTTPS/GRPC/GRPCS.
* `health_check_port` - (Optional, Int) Port used by the health check to access the backend server. Value range: 0-65535. Default: 0, which means the port of the backend server.
* `health_check_protocol` - (Optional, String) Health check protocol. Values: HTTP (default): sends HEAD or GET requests to simulate browser access and check whether the server application is healthy. HTTPS: same as HTTP, with data encryption and therefore more secure. TCP: sends SYN handshake packets to check whether the server port is alive. GRPC: sends POST or GET requests to check whether the server application is healthy. GRPCS: sends POST or GET requests to check whether the server application is healthy.
* `health_check_template_name` - (Optional, String) Health check template name. Length: 1-255 characters; it can contain digits, upper and lower case letters, Chinese characters, half-width dots (.), underscores (_) and hyphens (-).
* `health_check_timeout` - (Optional, Int) Response timeout of the health check in seconds. Value range: 2-60. Default: 2.
* `health_check_unhealthy_threshold` - (Optional, Int) Threshold of judging the backend service unhealthy: how many consecutive failed health checks are required before the backend service status changes from healthy to unhealthy. Value range: 2-10. Default: 2.
* `tags` - (Optional, Set) Tags of the health check template.

The `tags` object supports the following:

* `tag_key` - (Required, String) Key of the tag.
* `tag_value` - (Required, String) Value of the tag.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the health check template.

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

