---
subcategory: "Anti-DDoS(antiddos)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_antiddos_port_acl_list"
sidebar_current: "docs-tencentcloud-data_source-antiddos_port_acl_list"
description: |-
  Use this data source to query the port ACL strategy list of Anti-DDoS resources.
---

# tencentcloud_antiddos_port_acl_list

Use this data source to query the port ACL strategy list of Anti-DDoS resources.

## Example Usage

### Query the port ACL strategies of one Anti-DDoS instance

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgpip-0000011x"
}
```

### Query the port ACL strategies of all BGP package instances by prefix wildcard and IP

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgp-*"
  filter_ip          = "1.1.1.1"
}
```

## Argument Reference

The following arguments are supported:

* `filter_instance_id` - (Required, String) Resource instance ID used for searching. Prefix wildcard search is supported, for example `bgp-*` returns the resource instances of the BGP package type.
* `filter_ip` - (Optional, String) Resource IP used for searching.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `acl_list` - Port ACL strategy list.
  * `acl_config` - ACL strategy.
    * `action` - Action of the strategy. Valid values: `drop`, `transmit`, `forward`.
    * `d_port_end` - End of the destination port range. Valid values: 0 to 65535.
    * `d_port_start` - Start of the destination port range. Valid values: 0 to 65535.
    * `forward_protocol` - Protocol type. Valid values: `tcp`, `udp`, `all`.
    * `priority` - Priority of the strategy. The smaller the number, the higher the priority and the earlier the rule is matched. Valid values: 1 to 1000.
    * `s_port_end` - End of the source port range. Valid values: 0 to 65535.
    * `s_port_start` - Start of the source port range. Valid values: 0 to 65535.
  * `instance_detail_list` - Instance list.
    * `eip_list` - IPs of the resource instance.
    * `instance_id` - ID of the resource instance.
* `total` - Total number of port ACL strategies matching the query.


