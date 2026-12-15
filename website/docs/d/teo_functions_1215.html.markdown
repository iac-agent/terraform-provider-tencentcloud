---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_functions_1215"
sidebar_current: "docs-tencentcloud-data_source-teo_functions_1215"
description: |-
  Use this data source to query the list of edge functions.
---

# tencentcloud_teo_functions_1215

Use this data source to query the list of edge functions.

## Example Usage

```hcl
data "tencentcloud_teo_functions_1215" "example" {
  zone_id      = "zone-293e7s5jne1"
  function_ids = ["ef-jjhvk7ec"]
  filters = [
    {
      name   = "name"
      values = ["example-function"]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter condition list. Multiple conditions are in AND relation, and the upper limit of Filters.Values is 20. Detailed filter conditions are as follows: name: fuzzy match by function name. remark: fuzzy match by function description.
* `function_ids` - (Optional, List) Filter by function ID list.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter value of the field.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `functions` - All function information that meets the query conditions.
  * `content` - Function content.
  * `create_time` - Creation time. The time is in UTC, following the ISO 8601 date and time format.
  * `domain` - Function default domain.
  * `domain_compliance_restrictions` - Region access restriction list caused by compliance issues for the edge function default domain.
    * `reason` - Reason for issuing the access restriction. Valid values: ICP_RECORD_REQUIRED: no ICP filing; GOVERNMENT_ORDER: government order.
    * `region` - Specific country/region code of the restricted access region, using the ISO 3166 country/region code standard. Parameter format: see https://www.iso.org/iso-3166-country-codes.html.
  * `function_id` - Function ID.
  * `name` - Function name.
  * `remark` - Function description.
  * `update_time` - Modification time. The time is in UTC, following the ISO 8601 date and time format.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


