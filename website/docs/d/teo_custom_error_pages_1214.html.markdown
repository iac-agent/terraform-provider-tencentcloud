---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_custom_error_pages_1214"
sidebar_current: "docs-tencentcloud-data_source-teo_custom_error_pages_1214"
description: |-
  Use this data source to query the list of custom error pages.
---

# tencentcloud_teo_custom_error_pages_1214

Use this data source to query the list of custom error pages.

## Example Usage

```hcl
data "tencentcloud_teo_custom_error_pages_1214" "example" {
  zone_id = "zone-12345"
  filters = [
    {
      name   = "page-id"
      values = ["page-12345"]
      fuzzy  = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter conditions. The upper limit of Filters.Values is 20. The detailed filter conditions are as follows: page-id: filter by page ID; name: filter by page name; description: filter by page description; content-type: filter by page type.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter value of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `error_pages` - List of custom error page data.
  * `content` - Custom error page content.
  * `content_type` - Custom error page type.
  * `description` - Custom error page description.
  * `name` - Custom error page name.
  * `page_id` - Custom error page ID.
  * `references` - Custom error page references.
    * `business_id` - Business ID of the reference, such as the ID of a custom interception rule.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


