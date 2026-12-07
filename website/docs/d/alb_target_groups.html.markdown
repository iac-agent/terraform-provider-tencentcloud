---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_target_groups"
sidebar_current: "docs-tencentcloud-data_source-alb_target_groups"
description: |-
  Use this data source to query the list of target groups of Application Load Balancer.
---

# tencentcloud_alb_target_groups

Use this data source to query the list of target groups of Application Load Balancer.

## Example Usage

```hcl
data "tencentcloud_alb_target_groups" "example" {
  target_group_ids = ["lbtg-0zrnc9qa"]

  filters = [
    {
      name   = "TargetGroupName"
      values = ["tf-example-target-group"]
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Filter. Use the specified filter conditions to query backend services. Supported filters: - Name is **VpcId**: filter target groups by VPC instance, **Values** is the list of VPC unique IDs. - Name is **TargetType**: filter target groups by backend service type, **Values** can be **Instance**. - Name is **TargetGroupName**: filter target groups by target group name, **Values** is the list of target group names. - Name is **Protocol**: filter target groups by target group backend service protocol, **Values** is the list of target group backend service protocols. - Filter by tag.
* `target_group_ids` - (Optional, List) List of target group IDs. The ID format is lbtg- followed by 8 alphanumeric characters.

The `filters` object supports the following:

* `name` - (Required, String) Name of the filter.
* `values` - (Required, List) Value array of the filter.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `cookie_timeout` - Sticky session duration. Value range: **1-86400**, unit: **second**. Default value: **1000**. This parameter takes effect only when **StickySessionEnabled** is **true**. Note: this field may return null, indicating that no valid value can be obtained.
    * `cookie` - Custom cookie name. The length is 1-255 characters, only English letters and digits are allowed, and it cannot be `tgw_l7_tg_route`, which is a reserved field for the cookie of sticky sessions among target groups. This parameter takes effect only when **StickySessionEnabled** is **true**.
    * `health_check_codes` - Health check status codes. Valid values: - When the health check protocol is **HTTP/HTTPS**: **http_1xx**, **http_2xx** (default), **http_3xx**, **http_4xx**, **http_5xx**. - When the health check protocol is **gRPC**: the default value is 12 and the range is 0-99; the input can be a single number, multiple numbers, a range, or a combination of them, such as **"20"** and **"0-99"**. This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC** or **GRPCS**.
    * `health_check_enabled` - Whether to enable health check. - **true**: enabled. - **false**: disabled.
    * `health_check_healthy_threshold` - Threshold for determining that a backend service is healthy: the number of consecutive successful health checks after which the backend service status changes from unhealthy to healthy. Value range: **2**-**10**. Default value: **2**.
    * `health_check_host` - Health check domain name. If this parameter is not set, the private IP of the backend service is used as the health check address by default. Domain name limits: - The length is **1-255** characters. - Lowercase letters, digits, hyphens (-) and periods (.) are allowed. - It must contain at least one period (.), which cannot appear at the beginning or the end. - The rightmost domain label can contain only letters, not digits or hyphens (-). - A hyphen (-) cannot appear at the beginning or the end. This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC** or **GRPCS**.
    * `health_check_http_version` - Health check HTTP protocol version. Valid values: - **HTTP1.1** (default) - **HTTP1.0**. This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.
    * `health_check_interval` - Health check interval. Unit: second. Value range: **2**-**300**. Default value: **5**.
    * `health_check_method` - Health check method. Valid values: - **GET** - **HEAD** (default). This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.
    * `health_check_path` - Forwarding rule path of the health check. The length is 1-80 characters and only letters, digits, the characters `-/.%?#&=`, and the extended characters `_;~!()*[]@$^:',+` are allowed. The URL must start with a forward slash (/). This parameter takes effect only when **HealthCheckProtocol** is **HTTP**, **HTTPS**, **GRPC** or **GRPCS**.
    * `health_check_port` - Port of the backend server accessed by the health check. Value range: **0-65535**. Default value: **0**, which indicates the port of the backend server.
    * `health_check_protocol` - Health check protocol. Valid values: - **HTTP** (default): sends HEAD or GET requests to simulate browser access behavior to check whether the server application is healthy. - **HTTPS**: sends HEAD or GET requests to simulate browser access behavior to check whether the server application is healthy (data is encrypted, which is more secure than HTTP). - **TCP**: detects whether the server port is alive by sending SYN handshake packets. - **GRPC**: sends POST requests to check whether the server application is healthy. - **GRPCS**: sends POST requests to check whether the server application is healthy.
    * `health_check_timeout` - Response timeout of the health check. Unit: second. Value range: **2**-**60**. Default value: **2**.
    * `health_check_unhealthy_threshold` - Threshold for determining that a backend service is unhealthy: the number of consecutive failed health checks after which the backend service status changes from healthy to unhealthy. Value range: **2**-**10**. Default value: **2**.
    * `sticky_session_enabled` - Whether to enable sticky sessions. - **true**: enabled. - **false**: disabled. Note: this field may return null, indicating that no valid value can be obtained.
    * `sticky_session_type` - Sticky session type (the way cookies are handled). - **Insert** (default): inserts a cookie. The application load balancer inserts a cookie in the returned request when the client accesses the backend service for the first time. The client carries this cookie in subsequent requests, and the load balancer forwards the requests to the same backend service as the previous request. - **Rewrite**: rewrites the cookie. The load balancer rewrites the user-defined cookie, the client carries this cookie in subsequent requests, and the load balancer forwards the requests to the same backend service as the previous request. This parameter takes effect only when **StickySessionEnabled** is **true**. Note: this field may return null, indicating that no valid value can be obtained.
    * `tag_key` - Key of the tag.
    * `tag_value` - Value of the tag.
  * `create_time` - Creation time.
  * `health_check_config` - Health check configuration.
  * `keepalive_enabled` - Whether to enable persistent connections.
  * `protocol` - Backend service protocol type. Valid values: - **HTTP** (default): supports binding HTTP and HTTPS listeners. - **HTTPS**: supports binding HTTPS listeners. - **GRPC**: supports binding HTTPS listeners. - **GRPCS**: supports binding HTTPS listeners.
  * `related_load_balancers_count` - Number of load balancers associated with the target group.
  * `scheduler_algorithm` - Scheduling algorithm.
  * `sticky_session_config` - Sticky session configuration.
  * `tags` - Tags.
  * `target_group_id` - Target group ID. The format is lbtg- followed by 8 alphanumeric characters.
  * `target_group_name` - Target group name. The default value is the target group ID. The length is **1-255** characters and may contain digits, uppercase and lowercase letters, Chinese characters, periods (.), underscores (_) and hyphens (-).
  * `target_group_status` - Target group status. Valid values: - **Provisioning**: creating. - **ProvisionFailed**: creation failed. - **Active**: running. - **Configuring**: configuration being changed.
  * `target_type` - Target group type. Valid values: - **Instance**: CVM server type or ENI elastic network interface type.
  * `vpc_id` - Private network ID.
* `id` - ID of the data source, a random token.
* `target_groups` - Target group information.


