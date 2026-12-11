Use this data source to query the application load balancer list.

Example Usage

```hcl
data "tencentcloud_alb_load_balancers" "example" {
  filters = [
    {
      name   = "LoadBalancerName"
      values = ["tf-test-alb"]
    },
  ]
}
```
