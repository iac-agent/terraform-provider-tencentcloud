---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_custom_error_pages_1215"
sidebar_current: "docs-tencentcloud-data_source-teo_custom_error_pages_1215"
description: |-
  Use this data source to query the list of custom error pages.
---

# tencentcloud_teo_custom_error_pages_1215

Use this data source to query the list of custom error pages.

## Example Usage

```hcl
data "tencentcloud_teo_custom_error_pages_1215" "example" {
  zone_id = "zone-2qtuhspy7cr6"
  filters = [
    {
      name   = "name"
      values = ["tf-example-page"]
      fuzzy  = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter conditions. The upper limit of Filters.Values is 20. The detailed filter condition Name values are as follows: page-id: filter by page ID; name: filter by page name; description: filter by page description; content-type: filter by page type.

The `filters` object supports the following:

* `name` - (Required, String) The field to be filtered.
* `values` - (Required, List) The filter values of the field.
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
    * `business_id` - The referenced business ID, such as the custom block rule ID.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


