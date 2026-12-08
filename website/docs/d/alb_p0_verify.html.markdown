---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_p0_verify"
sidebar_current: "docs-tencentcloud-data_source-alb_p0_verify"
description: |-
  Use this data source to query the backend services in an ALB target group.
---

# tencentcloud_alb_p0_verify

Use this data source to query the backend services in an ALB target group.

## Example Usage

```hcl
data "tencentcloud_alb_p0_verify" "example" {
  target_group_id = "lbtg-12345678"
}
```

## Argument Reference

The following arguments are supported:

* `target_group_id` - (Required, String) Target group ID, in the format of `lbtg-` followed by 8 alphanumeric characters.
* `filters` - (Optional, List) Filter conditions used to query backend services. Supported: - Name is TargetId: filter backend services by resource ID, effective when the target group backend type is Instance, where Values holds the resource IDs of CVM or ENI. - Name is TargetIp: filter backend services by resource IP, effective when the target group backend type is Ip, where Values holds the backend service IPs. - Filter by tags.

The `filters` object supports the following:

* `name` - (Required, String) Name of the filter.
* `values` - (Required, List) Array of filter values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `eni_id` - Elastic network interface ID.
  * `port` - Port used by the backend server. Value range: 1 - 65535.
  * `target_id` - Backend service instance ID. The CVM instance format is `ins-` followed by 8 alphanumeric characters.
  * `target_ip` - Backend service IP. At least one of TargetIp and TargetId must be specified. When the server group is of type Instance, this parameter is the primary private IP or secondary private IP of the ENI.
  * `target_name` - Backend service name. Currently only backend services of the CVM backend type return a valid name.
  * `target_status` - Status of the backend service. Values: Adding (being added), Active (normal and available), Configuring (being configured), Removing (being removed).
  * `target_type` - Backend service type.
  * `weight` - Weight of the backend service. Value range: 0 - 100. Default value: 100. If the weight is set to 0, requests are not forwarded to this backend service.
* `id` - ID of the data source, a random token.
* `targets` - Backend service information.


