Use this data source to query the list of custom error pages.

Example Usage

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
