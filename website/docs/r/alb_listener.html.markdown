---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_listener"
sidebar_current: "docs-tencentcloud-resource-alb_listener"
description: |-
  Provides a resource to manage an ALB listener.
---

# tencentcloud_alb_listener

Provides a resource to manage an ALB listener.

## Example Usage

```hcl
resource "tencentcloud_alb_listener" "example" {
  load_balancer_id  = "alb-AbCd1234"
  listener_port     = 443
  listener_protocol = "HTTPS"
  listener_name     = "tf-example-listener"

  default_actions = [
    {
      type = "TargetGroup"
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-AbCd1234"
            weight          = 10
          }
        ]
        target_group_sticky_session = {
          enabled = true
          timeout = 1000
        }
      }
    }
  ]

  ca_enabled         = false
  certificate_ids    = ["cert-AbCd1234"]
  security_policy_id = "tls-AbCd1234"
  http2_enabled      = true
  gzip_enabled       = true
  # idle_timeout is the connection idle timeout in seconds, it must be between 1 and 600.
  idle_timeout    = 15
  request_timeout = 60

  x_forwarded_for_config = {
    x_forwarded_for_host_enabled = true
    x_forwarded_for_mode         = "append"
  }

  tags = [
    {
      tag_key   = "tf-example-key"
      tag_value = "tf-example-value"
    }
  ]
}

# idle_timeout is the connection idle timeout in seconds. It must be between 1
# and 600; the cloud default is 15.
resource "tencentcloud_alb_listener" "example_idle_timeout" {
  load_balancer_id  = "alb-AbCd1234"
  listener_port     = 80
  listener_protocol = "HTTP"
  idle_timeout      = 60

  default_actions = [
    {
      type = "TargetGroup"
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-AbCd1234"
            weight          = 10
          }
        ]
      }
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `default_actions` - (Required, List) List of default forwarding rule actions. Currently only one default forwarding rule action can be added to a listener.
* `listener_port` - (Required, Int) Port used by the frontend of the load balancer instance. Value range: 1 to 65535.
* `listener_protocol` - (Required, String) Listener protocol. Valid values: `HTTP`, `HTTPS`.
* `load_balancer_id` - (Required, String) ID of the load balancer instance, in the format of alb- followed by 8 alphanumeric characters.
* `ca_certificate_ids` - (Optional, List) List of CA certificate IDs configured for the listener. Currently only one CA certificate can be added to a listener. This parameter is required when `ca_enabled` is `true`.
* `ca_enabled` - (Optional, Bool) Whether to enable mutual authentication. Valid values: `true` (enabled), `false` (default value, disabled).
* `certificate_ids` - (Optional, List) List of server certificate IDs.
* `client_token` - (Optional, String) Client token used to ensure request idempotency. Generate a value on your client and make sure it is unique among different requests. `client_token` supports only ASCII characters.
* `gzip_enabled` - (Optional, Bool) Whether to enable Gzip compression. Valid values: `true` (default value, enabled), `false` (disabled).
* `http2_enabled` - (Optional, Bool) Whether to enable HTTP/2. The default value is `false` for the HTTP protocol and `true` for the HTTPS protocol. Only the HTTPS protocol supports this parameter.
* `idle_timeout` - (Optional, Int) Connection idle timeout in seconds. Value range: 1 to 600. Default value: 15. If no request arrives within the timeout, the load balancer disconnects the current connection and creates a new one for the next request.
* `listener_name` - (Optional, String) Custom listener name. It must be 1 to 255 characters long and consist of characters from the Chinese and harmless character sets; it can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), half-width periods (.) and underscores (_).
* `request_timeout` - (Optional, Int) Connection request timeout in seconds. Value range: 1 to 600. Default value: 60. If the backend server does not respond within the timeout, the load balancer gives up waiting and returns HTTP 504 to the client.
* `security_policy_id` - (Optional, String) Security policy ID, in the format of tls- followed by 8 alphanumeric characters.
* `tags` - (Optional, Set) Tag list. A maximum of 20 tags are supported.
* `x_forwarded_for_config` - (Optional, Object) X-Forwarded-For configuration.

The `default_actions` object supports the following:

* `target_group_config` - (Required, Object) Forwarding target group configuration. When creating a listener, the target group configuration in the forwarding action supports only a single target group.
* `type` - (Required, String) Forwarding action type. When creating a listener, the default forwarding action type supports only forwarding to a target group.

The `target_group_config` object of `default_actions` supports the following:

* `target_groups` - (Required, List) List of target groups.
* `target_group_sticky_session` - (Optional, Object) Session persistence between target groups.

The `target_group_sticky_session` object of `target_group_config` supports the following:

* `enabled` - (Required, Bool) Whether to enable session persistence. Disabled by default.
* `timeout` - (Optional, Int) Timeout in seconds. Value range: 1 to 86400. Default value: 1000.

The `target_groups` object of `target_group_config` supports the following:

* `target_group_id` - (Required, String) Target group ID, in the format of lbtg- followed by 8 alphanumeric characters.
* `weight` - (Optional, Int) Weight. Value range: [0, 100]. Default value: 10.

The `tags` object supports the following:

* `tag_key` - (Required, String) Key of the tag.
* `tag_value` - (Required, String) Value of the tag.

The `x_forwarded_for_config` object supports the following:

* `x_forwarded_for_alb_id_enabled` - (Optional, Bool) Whether to obtain the load balancer instance ID through the ALB-ID header field. `true`: yes. `false`: no.
* `x_forwarded_for_client_src_port_enabled` - (Optional, Bool) Whether to obtain the port of the client accessing the load balancer through the X-Forwarded-Client-srcport header field. `true`: yes. `false`: no.
* `x_forwarded_for_host_enabled` - (Optional, Bool) Whether to enable obtaining the domain name of the client accessing the load balancer through the X-Forwarded-Host header field. `true`: yes. `false`: no.
* `x_forwarded_for_mode` - (Optional, String) Specifies how to process the X-Forwarded-For (XFF) HTTP header field. `append`: append mode (default), appends the real client IP address to the end of the X-Forwarded-For header while keeping the original XFF chain information. `remove`: remove mode, removes the X-Forwarded-For header field and does not pass it to the backend server. `passthrough`: passthrough mode, keeps the X-Forwarded-For header unchanged and passes it to the backend server without any modification.
* `x_forwarded_for_port_enabled` - (Optional, Bool) Whether to obtain the listening port of the load balancer through the X-Forwarded-Port header field. `true`: yes. `false`: no.
* `x_forwarded_for_proto_enabled` - (Optional, Bool) Whether to obtain the listener protocol of the load balancer through the X-Forwarded-Proto header field. `true`: yes. `false`: no.
* `x_tencent_client_idn_enabled` - (Optional, Bool) Whether to access the issuer of the client certificate `$ssl_client_i_dn` through the X-Tencent-Client-IDN header. `true`: yes. `false`: no.
* `x_tencent_client_sdn_enabled` - (Optional, Bool) Whether to access the subject of the client certificate `$ssl_client_s_dn` through the X-Tencent-Client-SDN header. `true`: yes. `false`: no.
* `x_tencent_client_serial_enabled` - (Optional, Bool) Whether to access the serial number of the client certificate `$ssl_client_serial` through the X-Tencent-Client-Serial header. `true`: yes. `false`: no.
* `x_tencent_client_verify_enabled` - (Optional, Bool) Whether to access the verification result of the client certificate `$ssl_client_verify` through the X-Tencent-Client-Verify header. `true`: yes. `false`: no.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the listener, in the format of lst- followed by 8 alphanumeric characters.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateListener](https://www.tencentcloud.com/document/api/1311/84262)
  - [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
* Read: [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
* Update:
  - [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
  - [ModifyListenerAttributes](https://www.tencentcloud.com/document/api/1311/84255)
* Delete: [DeleteListener](https://www.tencentcloud.com/document/api/1311/84261)

## Import

ALB listener can be imported using the composite id load_balancer_id#listener_id, e.g.

```
terraform import tencentcloud_alb_listener.example alb-AbCd1234#lst-AbCd1234
```

