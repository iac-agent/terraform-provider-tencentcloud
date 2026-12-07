Use this data source to query the list of target groups of Application Load Balancer.

Example Usage

```hcl
data "tencentcloud_alb_target_groups" "example" {
  target_group_ids = ["lbtg-0zrnc9qa"]

  filters = [
    {
      name   = "TargetGroupName"
      values = ["tf-example-target-group"]
    }
  ]
}
```
