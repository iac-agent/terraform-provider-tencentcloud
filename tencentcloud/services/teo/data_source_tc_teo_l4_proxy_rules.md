Use this data source to query the list of TEO L4 proxy rules.

Example Usage

```hcl
data "tencentcloud_teo_l4_proxy_rules" "example" {
  zone_id  = "zone-12345"
  proxy_id = "proxy-12345"

  filters = [
    {
      name   = "rule-id"
      values = ["rule-12345"]
    },
  ]
}
```
