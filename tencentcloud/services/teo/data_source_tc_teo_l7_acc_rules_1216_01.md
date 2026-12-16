Use this data source to query the list of L7 acceleration rules.

Example Usage

```hcl
data "tencentcloud_teo_l7_acc_rules_1216_01" "example" {
  zone_id = "zone-12345678"
  filters = [
    {
      name   = "rule-id"
      values = ["rule-12345"]
    },
  ]
}
```
