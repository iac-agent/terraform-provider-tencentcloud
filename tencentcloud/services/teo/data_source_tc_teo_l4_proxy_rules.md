Use this data source to query the list of TEO L4 proxy rules.

Example Usage

```hcl
data "tencentcloud_teo_l4_proxy_rules" "example" {
  zone_id  = "zone-2o5f8e2w3d4a"
  proxy_id = "proxy-2o5f8e2w3d4a"
  filters = [
    {
      name   = "rule-id"
      values = ["rule-31vv7qig0vjy"]
    },
  ]
}
```
