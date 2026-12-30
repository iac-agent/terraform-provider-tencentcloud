Use this data source to query the list of TEO log stores.

Example Usage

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
