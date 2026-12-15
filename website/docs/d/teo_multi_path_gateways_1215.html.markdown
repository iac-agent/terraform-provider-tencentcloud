---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_multi_path_gateways_1215"
sidebar_current: "docs-tencentcloud-data_source-teo_multi_path_gateways_1215"
description: |-
  Use this data source to query the list of multi-path gateways.
---

# tencentcloud_teo_multi_path_gateways_1215

Use this data source to query the list of multi-path gateways.

## Example Usage

```hcl
data "tencentcloud_teo_multi_path_gateways_1215" "example" {
  zone_id = "zone-2qtuhspy7cr6"
  filters = [
    {
      name   = "gateway-type"
      values = ["cloud"]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter fields for the gateway list. If this parameter is not specified, all gateway information under the current appid is returned. Detailed filter conditions are as follows: gateway-type: filter by gateway type, supporting values cloud and private, representing filtering cloud gateways and private gateways respectively; keyword: filter by gateway name keyword.

The `filters` object supports the following:

* `name` - (Required, String) The field to be filtered.
* `values` - (Required, List) The filter values of the field.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `gateways` - Gateway details.
  * `gateway_id` - Gateway ID.
  * `gateway_ip` - Gateway IP, in IPv4 format.
  * `gateway_name` - Gateway name.
  * `gateway_port` - Gateway port, range 1 to 65535 (excluding 8888).
  * `gateway_type` - Gateway type. Valid values: cloud: cloud gateway created and managed by Tencent Cloud; private: private gateway deployed by users.
  * `lines` - Line information. This is returned when querying gateway details with DescribeMultiPathGateway, and is not returned when querying the gateway list with DescribeMultiPathGateways.
    * `line_address` - Line address, in host:port format.
    * `line_id` - Line ID. line-0 and line-1 are system built-in line IDs. Valid values: line-0: direct connection line, does not support adding, editing, or deleting; line-1: EdgeOne layer-4 proxy line, supports modifying instances and rules, does not support deleting; line-2 and above: EdgeOne layer-4 proxy line or custom line, supports modifying and deleting instances and rules.
    * `line_type` - Line type. Valid values: direct: direct connection line, does not support editing or deleting; proxy: EdgeOne layer-4 proxy line, supports editing instances and rules, does not support deleting; custom: custom line, supports editing and deleting.
    * `proxy_id` - Layer-4 proxy instance ID. Returned when the line type LineType is proxy (EdgeOne layer-4 proxy).
    * `rule_id` - Forwarding rule ID. Returned when the line type LineType is proxy (EdgeOne layer-4 proxy).
  * `need_confirm` - Whether the gateway origin IP list has changed and needs to be reconfirmed. Valid values: true: the origin IP list has changed and needs confirmation; false: the origin IP list has not changed, no confirmation needed.
  * `region_id` - Gateway region ID. The RegionId list can be obtained from the DescribeMultiPathGatewayRegions API.
  * `status` - Gateway status. Valid values: creating: creating; online: online; offline: offline; disable: disabled.
* `id` - ID of the data source, a random token.


