---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_l4_proxy_rules"
sidebar_current: "docs-tencentcloud-data_source-teo_l4_proxy_rules"
description: |-
  Use this data source to query the list of TEO L4 proxy rules.
---

# tencentcloud_teo_l4_proxy_rules

Use this data source to query the list of TEO L4 proxy rules.

## Example Usage

```hcl
data "tencentcloud_teo_l4_proxy_rules" "example" {
  zone_id  = "zone-2o5f8e2w3d4a"
  proxy_id = "proxy-2o5f8e2w3d4a"
  filters = [
    {
      name   = "rule-id"
      values = ["rule-31vv7qig0vjy"]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `proxy_id` - (Required, String) Layer 4 Proxy Instance ID.
* `zone_id` - (Required, String) Zone ID.
* `filters` - (Optional, List) Filter criteria. The upper limit of Filters.Values is 20. If it is not filled in, all rule information under the current layer-4 instance will be returned. The detailed filter criteria are as follows: rule-id: filter as per the rules under the layer-4 proxy instance by Rule ID. Rule ID is in the form: rule-31vv7qig0vjy; rule-tag: filter as per the rules under the layer-4 proxy instance by Rule Tag.

The `filters` object supports the following:

* `name` - (Required, String) Fields to be filtered.
* `values` - (Required, List) Filter value of the field.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `l4_proxy_rules` - Forwarding rule list.
  * `bu_id` - BuID.
  * `client_ip_pass_through_mode` - Transmission of the client IP address. Valid values: TOA: TOA (selectable only when Protocol = TCP); PPV1: passing via Proxy Protocol V1, available only when Protocol = TCP; PPV2: passing via Proxy Protocol V2; SPP: transmission via Simple Proxy Protocol (selectable only when Protocol = UDP); `OFF`: Do not pass the client IP. Note: L4ProxyRule is optional as an input parameter in CreateL4ProxyRules. If not specified, it defaults to OFF. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `origin_port_range` - Origin server port, which can be set as follows: A single port, such as 80; A port range, such as 81-85, indicating five ports 81, 82, 83, 84, and 85. When entering a port range, ensure the length corresponds with the forwarding port range. For example, if the forwarding port is 80-90, the forwarding port should be 90-100. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `origin_type` - Origin server type. Valid values: IP_DOMAIN: IP/domain origin server; ORIGIN_GROUP: origin server group; LB: load balancing. Currently only available to the allowlist. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `origin_value` - Origin server address: When OriginType is IP_DOMAIN, enter an IP address or domain name, for example, 8.8.8.8 or test.com; When OriginType is ORIGIN_GROUP, fill in the origin server group ID, such as og-537y24vf5b41; if referencing an origin server group from another site, the format is {origin server group ID}@{ZoneID}. For example: og-testorigin@zone-38moq1z10wwwy; When OriginType is LB, fill in the Cloud Load Balancer instance ID, for example, lb-2qwk30xf7s9g. If a load balancer from another site is referenced, the format is {Cloud Load Balancer ID}@{ZoneID}. For example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `port_range` - Forwarding port. You can fill it in based on the following format: A single port, such as 80; A port range, such as 81-85, indicating five ports 81, 82, 83, 84, and 85. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `protocol` - Forwarding protocol. Valid values: TCP: TCP protocol; UDP: UDP protocol. Note: L4ProxyRule is required as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `remote_auth` - Remote authentication information. Note: RemoteAuth cannot be used as an input parameter in CreateL4ProxyRules or ModifyL4ProxyRules. If this parameter is input, it will be ignored. If the returned data of DescribeL4ProxyRules is empty, it indicates that remote authentication is disabled.
    * `address` - Remote authentication service address, in the format of domain/ip:port, such as example.auth.com:8888.
    * `server_faulty_behavior` - Default origin-pull behavior based on L4 forwarding rules after remote authentication service inaccessibility. Valid values: reject: Block and deny access; allow: Allow access.
    * `switch` - L4 remote authentication switch. Valid values: on: Enable; off: Disable.
  * `rule_id` - Forwarding rule ID. Note: Do not fill in L4ProxyRule as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, this parameter is required.
  * `rule_tag` - Rule tag. Enter 1-50 characters. Note: L4ProxyRule is optional as an input parameter in CreateL4ProxyRules. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `session_persist` - Whether to enable session persistence. Valid values: `on`: Enable; off: Disable. Note: When L4ProxyRule is used as an input parameter in CreateL4ProxyRules, this parameter is optional and defaults to off if left empty. When used as an input parameter in ModifyL4ProxyRules, this parameter is optional and retains its existing value if not specified.
  * `session_persist_time` - Session persistence duration, in seconds. Value range: 30-3600. Note: L4ProxyRule is optional as an input parameter in CreateL4ProxyRules. It is valid only when SessionPersist = on. If not specified when SessionPersist = on, it defaults to 3600. In ModifyL4ProxyRules, it is optional. If not specified, it will retain its existing value.
  * `status` - Rule status. Valid values: online: enabled; offline: disabled; progress: deploying; stopping: disabling; fail: deployment or disabling failed. Note: Do not fill in this parameter when L4ProxyRule is used as an input parameter in CreateL4ProxyRules or ModifyL4ProxyRules.


