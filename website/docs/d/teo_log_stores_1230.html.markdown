---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_log_stores_1230"
sidebar_current: "docs-tencentcloud-data_source-teo_log_stores_1230"
description: |-
  Use this data source to query the list of TEO log stores.
---

# tencentcloud_teo_log_stores_1230

Use this data source to query the list of TEO log stores.

## Example Usage

```hcl
data "tencentcloud_teo_log_stores_1230" "example" {
  zone_ids = ["zone-2p9qk8x7"]
  filters = [
    {
      name   = "log-type"
      values = ["l7-access-logs"]
      fuzzy  = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_ids` - (Required, List) List of zone IDs. You can pass in up to 100 zone IDs. To query data of all zones under the Tencent Cloud root account, use ["*"] instead. To query account-level data, you must have permissions for all zone resources of this API.
* `filters` - (Optional, List) Filter criteria. The maximum number of Filters.Values is 20. The detailed filter criteria are as follows: log-store-id: filters by log store ID; area: filters by data area. Valid values: mainland: Chinese mainland; overseas: global (excluding the Chinese mainland); log-type: filters by log type. Valid values: l7-access-logs: L7 access logs; web-attack: managed rule logs.

The `filters` object supports the following:

* `name` - (Required, String) Fields to be filtered.
* `values` - (Required, List) Filter value of the field.
* `fuzzy` - (Optional, Bool) Indicates whether fuzzy query is enabled.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `log_stores` - List of log stores that meet the conditions.
  * `area` - Data area. Valid values: mainland: Chinese mainland; overseas: Global (excluding the Chinese mainland).
  * `create_time` - Creation time.
  * `data_sources` - List of log source details in the log store.
    * `realtime_log_delivery_task_id` - ID of the real-time log shipping task that writes to this log store.
    * `zone_id` - ID of the zone to which the log store belongs.
  * `log_store_id` - Log store ID.
  * `log_type` - Log type. Valid values: l7-access-logs: L7 access logs; web-attack: Managed rule logs.
  * `retention_days` - Retention period of logs in the log store, in the unit of days. Valid values: 31; 183; 365.
  * `update_time` - Update time.
  * `used_storage_size` - Current storage capacity of the log store, in the unit of Byte.
  * `zone_id` - ID of the zone to which the log store belongs.


