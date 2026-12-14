---
subcategory: "Anti-DDoS(antiddos)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_antiddos_port_acl_list"
sidebar_current: "docs-tencentcloud-data_source-antiddos_port_acl_list"
description: |-
  Use this data source to query the port ACL policy list of Anti-DDoS (DDoS protection) resources.
---

# tencentcloud_antiddos_port_acl_list

Use this data source to query the port ACL policy list of Anti-DDoS (DDoS protection) resources.

## Example Usage

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgpip-0000011x"
  filter_ip          = "1.1.1.3"
}
```

## Argument Reference

The following arguments are supported:

* `filter_instance_id` - (Required, String) Anti-DDoS instance ID filter. For example, you can filter the Anti-DDoS Advanced instance ID by `bgpip-00000001`.
* `filter_ip` - (Optional, String) Specifies a blocklist/allowlist IP.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `acl_list` - Port ACL policy list.
  * `acl_config` - ACL policy.
    * `action` - Action of limiting request frequency. Valid values: `alg` (limit request frequency via verification codes) and `drop`(drop requests).
    * `d_port_end` - End of the destination port range. Value range: 0-65535.
    * `d_port_start` - Start of the destination port range. Value range: 0-65535.
    * `forward_protocol` - Forwarding protocol. Valid values: `TCP` `UDP` ].
    * `priority` - Policy priority. The smaller the number, the higher the priority, so the rule is matched earlier. Value range: 1-1000.
    * `s_port_end` - End of the source port range. Value range: 0-65535.
    * `s_port_start` - Start of the source port range. Value range: 0-65535.
  * `instance_detail_list` - Anti-DDoS instance configured.
    * `eip_list` - Instance IP.
    * `instance_id` - Anti-DDoS instance ID.
* `id` - ID of the data source, a random token.


