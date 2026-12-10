---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_custom_groups_1207"
sidebar_current: "docs-tencentcloud-data_source-teo_custom_groups_1207"
description: |-
  Use this data source to query the list of TEO custom groups.
---

# tencentcloud_teo_custom_groups_1207

Use this data source to query the list of TEO custom groups.

## Example Usage

```hcl
data "tencentcloud_teo_custom_groups_1207" "example" {
  zone_id = "zone-2qtuhspy7cr6"

  group_types = ["TLSFingerprint"]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID.
* `group_types` - (Optional, List) Custom group type list. If this parameter is not specified, the list of all types is queried.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `custom_groups` - Custom group list that meets the type list condition.
  * `group_id` - Unique identifier ID of the custom group.
  * `group_item_total_count` - Total number of custom group items.
  * `group_items` - Custom group item list.
    * `content` - Item content.
    * `item_type` - Item type. Valid values: JA3 (JA3 fingerprint, available only when the GroupType of the group is TLSFingerprint), JA4 (JA4 fingerprint, available only when the GroupType of the group is TLSFingerprint), UA (UA value, available only when the GroupType of the group is UA), Referer (Referer value, available only when the GroupType of the group is Referer).
  * `group_name` - Custom group name.
  * `group_type` - Custom group type. Valid values: TLSFingerprint (TLS fingerprint group), UA (UA group), Referer (Referer group).
  * `ref_count` - Number of times the custom group is referenced.
* `id` - ID of the data source, a random token.


