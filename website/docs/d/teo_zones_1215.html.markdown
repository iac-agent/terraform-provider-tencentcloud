---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_zones_1215"
sidebar_current: "docs-tencentcloud-data_source-teo_zones_1215"
description: |-
  Use this data source to query the list of TEO zones.
---

# tencentcloud_teo_zones_1215

Use this data source to query the list of TEO zones.

## Example Usage

```hcl
data "tencentcloud_teo_zones_1215" "example" {
  filters = [
    {
      name   = "name"
      values = ["zone-12345.example.com"]
      fuzzy  = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Query condition filters, a complex type.

The `filters` object supports the following:

* `name` - (Required, String) Filter field name. Supported fields are as follows: name: site name; status: site status; tagKey: tag key; tagValue: tag value.
* `values` - (Required, List) Filter field values.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query. Only the field named name is supported for fuzzy query. When fuzzy query is enabled, the length of Values is at most 1. Default value: false.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `zones` - Site details list.
  * `area` - Site access region. Valid values: global: global; mainland: Chinese mainland; overseas: overseas region.
  * `cname_speed_up` - Whether CNAME acceleration is enabled. Valid values: enabled: enabled; disabled: disabled.
  * `cname_status` - CNAME access status. Valid values: finished: site verified; pending: site being verified.
  * `created_on` - Site creation time.
  * `modified_on` - Site modification time.
  * `name_servers` - NS list assigned by Tencent Cloud.
  * `original_name_servers` - NS list currently used by the site.
  * `paused` - Whether the site is disabled.
  * `resources` - Billing resource list.
    * `area` - Region. Valid values: mainland: Chinese mainland; overseas: overseas.
    * `auto_renew_flag` - Whether to enable auto-renewal. Valid values: 0: default status; 1: enable auto-renewal; 2: disable auto-renewal.
    * `create_time` - Creation time.
    * `enable_time` - Effective time.
    * `expire_time` - Expiration time.
    * `id` - Resource ID.
    * `pay_mode` - Billing mode. Valid values: 0: pay-as-you-go.
    * `plan_id` - Resource ID associated with the plan.
    * `status` - Plan status. Valid values: normal: normal; isolated: isolated; destroyed: destroyed.
    * `sv` - Pricing query parameters.
      * `key` - Pricing query parameter key.
      * `value` - Pricing query parameter value.
  * `status` - Site status. Valid values: active: NS switched; pending: NS not switched; moved: NS moved away; deactivated: banned.
  * `tags` - Resource tag list.
    * `tag_key` - Tag key. Note: This field may return null, indicating that no valid value can be obtained.
    * `tag_value` - Tag value. Note: This field may return null, indicating that no valid value can be obtained.
  * `type` - Site access method. Valid values: full: NS access; partial: CNAME access.
  * `zone_id` - Site ID.
  * `zone_name` - Site name.


