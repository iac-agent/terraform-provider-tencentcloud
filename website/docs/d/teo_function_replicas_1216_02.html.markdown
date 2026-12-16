---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_function_replicas_1216_02"
sidebar_current: "docs-tencentcloud-data_source-teo_function_replicas_1216_02"
description: |-
  Use this data source to query the list of edge function replicas.
---

# tencentcloud_teo_function_replicas_1216_02

Use this data source to query the list of edge function replicas.

## Example Usage

```hcl
data "tencentcloud_teo_function_replicas_1216_02" "example" {
  zone_id     = "zone-3exa7oergn0l"
  function_id = "ef-crkwnfy0"
  sort_by     = "created-on"
  sort_order  = "desc"
  filters = [
    {
      name   = "replica-name"
      values = ["Hello-World-Replica"]
      fuzzy  = true
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `function_id` - (Required, String) Function ID.
* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter conditions. The upper limit of Filters.Values is 20. If this parameter is not specified, all function replicas under the function ID are returned. Detailed filter conditions are as follows: replica-name: filter by function replica name, fuzzy query is supported.
* `sort_by` - (Optional, String) Sorting field. Valid values: created-on (creation time). Defaults to sorting by the created-on attribute.
* `sort_order` - (Optional, String) List sorting order. Valid values: asc (ascending order), desc (descending order). Default value: asc.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter values of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `function_replicas` - Edge function replica list.
  * `content` - Edge function replica content. The format is JavaScript code.
  * `created_on` - Creation time of the edge function replica.
  * `function_id` - Function ID.
  * `modified_on` - Update time of the edge function replica.
  * `remark` - Edge function replica description.
  * `replica_name` - Edge function replica name.
* `id` - ID of the data source, a random token.


