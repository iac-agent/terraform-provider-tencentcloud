Use this data source to query the quotas of the current account or region, including the quota limit, used amount and available amount.

Example Usage

```hcl
data "tencentcloud_alb_quota" "example" {
  quota_types    = ["alb_quota_loadbalancers_num"]
  display_fields = ["used", "available"]
}
```
