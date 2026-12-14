---
subcategory: "Anti-DDoS(antiddos)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_antiddos_port_acl_list"
sidebar_current: "docs-tencentcloud-data_source-antiddos_port_acl_list"
description: |-
  Use this data source to query the port ACL policy list of AntiDDoS.
---

# tencentcloud_antiddos_port_acl_list

Use this data source to query the port ACL policy list of AntiDDoS.

## Example Usage

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgpip-0000011x"
  filter_ip          = "117.175.94.230"
}
```

## Argument Reference

The following arguments are supported:

* `filter_instance_id` - (Required, String) Search by resource instance ID. Prefix wildcard search is supported, for example, bgp-* indicates to query resource instances of the BGP protection package type.
* `filter_ip` - (Optional, String) Search by IP.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `acl_list` - Port ACL policy.
  * `acl_config` - ACL policy.
    * `action` - Action. Valid values: drop, transmit, forward.
    * `d_port_end` - End of the destination port. Value range: 0~65535.
    * `d_port_start` - Start of the destination port. Value range: 0~65535.
    * `forward_protocol` - Protocol type. Valid values: tcp, udp, all.
    * `priority` - Policy priority. The smaller the number, the higher the level, and the earlier the rule is matched. Value range: 1-1000.
    * `s_port_end` - End of the source port. Value range: 0~65535.
    * `s_port_start` - Start of the source port. Value range: 0~65535.
  * `instance_detail_list` - Instance list.
    * `eip_list` - IPs of the resource instance.
    * `instance_id` - ID of the resource instance.
* `id` - ID of the data source, a random token.


