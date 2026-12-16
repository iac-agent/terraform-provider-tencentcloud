Use this data source to query the list of alias domains.

Example Usage

```hcl
data "tencentcloud_teo_alias_domains_1216_01" "example" {
  zone_id = "zone-2qtuhspy7cr6"
  filters = [
    {
      name   = "alias-name"
      values = ["alias.example.com"]
      fuzzy  = false
    },
  ]
}
```
