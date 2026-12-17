Use this data source to query the list of zones.

Example Usage

```hcl
data "tencentcloud_teo_zones_1217_01" "example" {
  filters = [
    {
      name   = "zone-name"
      values = ["example.com"]
    },
  ]
  order     = "zone-name"
  direction = "desc"
}
```
