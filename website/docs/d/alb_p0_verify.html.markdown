---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_p0_verify"
sidebar_current: "docs-tencentcloud-data_source-alb_p0_verify"
description: |-
  Use this data source to query the backend services in a target group.
---

# tencentcloud_alb_p0_verify

Use this data source to query the backend services in a target group.

## Example Usage

```hcl
data "tencentcloud_alb_p0_verify" "example" {
  target_group_id = "lbtg-0zrnc9qa"

  filters = [
    {
      name   = "TargetId"
      values = ["ins-x8q2m4pa"]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `target_group_id` - (Required, String) Target group ID, in the format of lbtg- followed by 8 alphanumeric characters.
* `filters` - (Optional, List) Filter. Use the specified filter conditions to query backend services. Supported: - Name is TargetId, filtering backend services by resource ID, effective when the backend type of the target group is Instance; Values are resource IDs of CVM or ENI. - Name is TargetIp, filtering backend services by resource IP, effective when the backend type of the target group is Ip; Values are IPs of backend services. - Filter by tags.

The `filters` object supports the following:

* `name` - (Required, String) Name of the filter.
* `values` - (Required, List) Value array of the filter.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `eni_id` - Elastic network interface ID.
  * `port` - Port used by the backend server. Value range: 1 - 65535.
  * `target_id` - Backend service instance ID, in the format of ins- followed by 8 alphanumeric characters for CVM instances.
  * `target_ip` - Backend service IP. At least one of TargetIp and TargetId must be specified. When the server group is of type Instance, this parameter is the primary private IP or secondary private IP of the Eni.
  * `target_name` - Backend service name. Currently only backend services of CVM backend type return a valid name.
  * `target_status` - Status of the backend service. Valid values: Adding (being added), Active (normally available), Configuring (being configured), Removing (being removed).
  * `target_type` - Backend service type.
  * `weight` - Weight of the backend service. Value range: 0 - 100. Default value: 100. If the weight is set to 0, requests will not be forwarded to this backend service.
* `id` - ID of the data source, a random token.
* `targets` - Backend service information.


