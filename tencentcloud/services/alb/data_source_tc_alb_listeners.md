Use this data source to query the list of ALB listeners.

Example Usage

```hcl
data "tencentcloud_alb_listeners" "example" {
  load_balancer_id = "alb-12345678"

  filters = [
    {
      name   = "Protocol"
      values = ["HTTP"]
    }
  ]

  listener_ids = ["lst-12345678"]
}
```
