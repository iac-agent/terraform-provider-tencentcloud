Use this data source to query the list of multi-path gateways.

Example Usage

```hcl
data "tencentcloud_teo_multi_path_gateways_1215" "example" {
  zone_id = "zone-2qtuhspy7cr6"
  filters = [
    {
      name   = "gateway-type"
      values = ["cloud"]
    },
  ]
}
```
