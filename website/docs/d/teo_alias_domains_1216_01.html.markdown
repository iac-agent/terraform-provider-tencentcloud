---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_alias_domains_1216_01"
sidebar_current: "docs-tencentcloud-data_source-teo_alias_domains_1216_01"
description: |-
  Use this data source to query the list of alias domains.
---

# tencentcloud_teo_alias_domains_1216_01

Use this data source to query the list of alias domains.

## Example Usage

```hcl
data "tencentcloud_teo_alias_domains_1216_01" "example" {
  zone_id = "zone-2qtuhspy7cr6"
  filters = [
    {
      name   = "alias-name"
      values = ["alias.example.com"]
      fuzzy  = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter conditions. The upper limit of Filters.Values is 20. The detailed filter conditions are as follows: target-name: filter by target domain name; alias-name: filter by alias domain name. Fuzzy query only supports the filter field name alias-name.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter values of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `alias_domains` - Detailed information list of alias domains.
  * `alias_name` - Alias domain name.
  * `created_on` - Alias domain creation time.
  * `forbid_mode` - Forbid mode. Valid values: 0 (not forbidden); 11 (compliance forbidden); 14 (unfiled forbidden).
  * `modified_on` - Alias domain modification time.
  * `status` - Alias domain status. Valid values: active (effective); pending (deploying); conflict (reclaimed); stop (stopped).
  * `target_name` - Target domain name.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


