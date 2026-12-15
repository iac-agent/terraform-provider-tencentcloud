Use this data source to query the list of custom error pages.

Example Usage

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
