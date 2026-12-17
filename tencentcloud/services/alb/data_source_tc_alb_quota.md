Use this data source to query the ALB quota configuration and usage for the specified quota types.

Example Usage

```hcl
data "tencentcloud_alb_quota" "example" {
  quota_types    = ["alb_quota_loadbalancer_listeners_num"]
  display_fields = ["used", "available"]
  resource_ids   = ["alb-12345678"]
}
```
