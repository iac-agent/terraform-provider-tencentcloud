Use this data source to query the list of ALB forwarding rules.

Example Usage

```hcl
data "tencentcloud_alb_rules_1208" "example" {
  listener_id      = "lst-rf3w1234"
  load_balancer_id = "alb-8nx2k1qa"
}
```
