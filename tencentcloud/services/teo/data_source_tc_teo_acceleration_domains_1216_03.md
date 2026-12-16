Use this data source to query the list of acceleration domains.

Example Usage

```hcl
data "tencentcloud_teo_acceleration_domains_1216_03" "example" {
  zone_id = "zone-12345"
  filters = [
    {
      name   = "domain-name"
      values = ["example.com"]
      fuzzy  = true
    },
  ]
  order     = "created_on"
  direction = "desc"
  match     = "all"
}
```
