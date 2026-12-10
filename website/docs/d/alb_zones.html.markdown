---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_zones"
sidebar_current: "docs-tencentcloud-data_source-alb_zones"
description: |-
  Use this data source to query the availability zone list of the current region.
---

# tencentcloud_alb_zones

Use this data source to query the availability zone list of the current region.

## Example Usage

```hcl
data "tencentcloud_alb_zones" "example" {
}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `local_name` - Availability zone name.
  * `zone_id` - Availability zone ID.
  * `zone_status` - Availability zone status.
* `id` - ID of the data source, a random token.
* `zones` - Availability zone list.


