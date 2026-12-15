Use this data source to query the list of origin groups.

Example Usage

```hcl
data "tencentcloud_teo_origin_group_1215" "example" {
  zone_id = "zone-123456"

  filters = [
    {
      name   = "origin-group-name"
      values = ["example-origin-group"]
      fuzzy  = false
    },
  ]
}
```
