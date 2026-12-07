Provides a resource to add a backend service to an ALB target group.

Example Usage

```hcl
resource "tencentcloud_alb_target_group_target" "example" {
  target_group_id = "lbtg-0zrnc9qa"
  target_ip       = "10.0.0.1"
  port            = 80
  weight          = 10
}
```

Import

ALB target group target can be imported using the composite id target_group_id#target_id#port, e.g.

```
terraform import tencentcloud_alb_target_group_target.example lbtg-0zrnc9qa#ins-0zrnc9qa#80
```
