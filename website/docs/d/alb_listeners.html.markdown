---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_listeners"
sidebar_current: "docs-tencentcloud-data_source-alb_listeners"
description: |-
  Use this data source to query the list of ALB listeners.
---

# tencentcloud_alb_listeners

Use this data source to query the list of ALB listeners.

## Example Usage

```hcl
data "tencentcloud_alb_listeners" "example" {
  load_balancer_id = "alb-12345678"

  filters = [
    {
      name   = "Protocol"
      values = ["HTTP"]
    }
  ]

  listener_ids = ["lst-12345678"]
}
```

## Argument Reference

The following arguments are supported:

* `load_balancer_id` - (Required, String) ID of the load balancer instance, in the format of alb- followed by 8 alphanumeric characters.
* `filters` - (Optional, List) List of filter conditions. Up to 20 filters are supported. The following fields are supported: Protocol (protocol type), Tags (tags).
* `listener_ids` - (Optional, List) List of listener IDs. The ID is in the format of lst- followed by 8 alphanumeric characters.

The `filters` object supports the following:

* `name` - (Required, String) Name of the filter.
* `values` - (Required, List) Array of filter values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `tag_key` - Key of the tag.
    * `tag_value` - Value of the tag.
    * `x_forwarded_for_alb_id_enabled` - Whether to obtain the load balancer instance ID through the ALB-ID header field. true: yes. false: no.
    * `x_forwarded_for_client_src_port_enabled` - Whether to obtain the port of the client accessing the load balancer instance through the X-Forwarded-Client-srcport header field. true: yes. false: no.
    * `x_forwarded_for_host_enabled` - Whether to obtain the domain name of the client accessing the load balancer instance through the X-Forwarded-Host header field. true: yes. false: no.
    * `x_forwarded_for_mode` - Specifies how to process the X-Forwarded-For (XFF) HTTP header field. append: append mode (default), appends the real IP address of the client to the end of the X-Forwarded-For header, keeping the existing XFF chain information. remove: remove mode, removes the X-Forwarded-For header field and does not pass it to the backend server. passthrough: passthrough mode, keeps the X-Forwarded-For header unchanged and passes it directly to the backend server without any modification.
    * `x_forwarded_for_port_enabled` - Whether to obtain the listening port of the load balancer instance through the X-Forwarded-Port header field. true: yes. false: no.
    * `x_forwarded_for_proto_enabled` - Whether to obtain the listening protocol of the load balancer instance through the X-Forwarded-Proto header field. true: yes. false: no.
    * `x_tencent_client_idn_enabled` - Whether to access the issuer of the client certificate $ssl_client_i_dn through the X-Tencent-Client-IDN header. true: yes. false: no.
    * `x_tencent_client_sdn_enabled` - Whether to access the subject of the client certificate $ssl_client_s_dn through the X-Tencent-Client-SDN header. true: yes. false: no.
    * `x_tencent_client_serial_enabled` - Whether to access the serial number of the client certificate $ssl_client_serial through the X-Tencent-Client-Serial header. true: yes. false: no.
    * `x_tencent_client_verify_enabled` - Whether to access the verification result of the client certificate $ssl_client_verify through the X-Tencent-Client-Verify header. true: yes. false: no.
  * `ca_enable` - Whether mutual authentication is enabled.
  * `create_time` - Creation time of the listener instance. Format: ISO 8601 (for example, 2025-01-01T08:30:00+08:00).
  * `gzip_enabled` - Whether Gzip compression is enabled.
  * `http2_enable` - Whether HTTP/2 is enabled.
  * `idle_timeout` - Idle timeout.
  * `listener_id` - Listener ID, in the format of lst- followed by 8 alphanumeric characters.
  * `listener_name` - Listener name.
  * `listener_port` - Listener port.
  * `listener_protocol` - Listener protocol.
  * `listener_status` - Listener status. Valid values: Active (running), Provisioning (creating), Configuring (modifying), ProvisionFailed (creation failed).
  * `modify_time` - Last modification time of the listener instance. Format: ISO 8601 (for example, 2025-01-01T08:30:00+08:00).
  * `request_timeout` - Connection request timeout.
  * `tags` - Tags.
  * `tls_security_policy_id` - ID of the security policy.
  * `x_forwarded_for_config` - XForwardedFor configuration.
* `id` - ID of the data source, a random token.
* `listeners` - Listener information.


