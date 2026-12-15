Use this data source to query the list of TEO zones.

Example Usage

```hcl
data "tencentcloud_teo_zones_1215" "example" {
  filters = [
    {
      name   = "name"
      values = ["zone-12345.example.com"]
      fuzzy  = false
    },
  ]
}
```
