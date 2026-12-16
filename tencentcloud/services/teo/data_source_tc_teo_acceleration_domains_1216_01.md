Use this data source to query the list of acceleration domains.

Example Usage

```hcl
data "tencentcloud_teo_acceleration_domains_1216_01" "example" {
  zone_id = "zone-12345678"
  filters = [
    {
      name   = "domain-name"
      values = ["www.example.com"]
      fuzzy  = false
    },
  ]
}
```
