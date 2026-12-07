---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_target_group_target"
sidebar_current: "docs-tencentcloud-resource-alb_target_group_target"
description: |-
  Provides a resource to add a backend service to an ALB target group.
---

# tencentcloud_alb_target_group_target

Provides a resource to add a backend service to an ALB target group.

## Example Usage

```hcl
resource "tencentcloud_alb_target_group_target" "example" {
  target_group_id = "lbtg-0zrnc9qa"
  target_ip       = "10.0.0.1"
  port            = 80
  weight          = 10
}
```

## Argument Reference

The following arguments are supported:

* `port` - (Required, Int) Port used by the backend server. Value range: 1 - 65535.
* `target_group_id` - (Required, String) Target group ID, in the format of `lbtg-` followed by 8 alphanumeric characters.
* `target_ip` - (Required, String) Backend service IP. This parameter is the primary or secondary private IP of the ENI when the target type of the target group is `Instance`.
* `weight` - (Optional, Int) Weight of the backend service. Value range: 0 - 100. Default value: 10. If the weight is set to 0, requests are not forwarded to this backend service.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the target group target, formatted as `target_group_id#target_id#port`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddTargetsToTargetGroup](https://www.tencentcloud.com/document/api/1311/84234)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
* Read: [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
* Delete: [RemoveTargetsFromTargetGroup](https://www.tencentcloud.com/document/api/1311/84226)

## Import

ALB target group target can be imported using the composite id target_group_id#target_id#port, e.g.

```
terraform import tencentcloud_alb_target_group_target.example lbtg-0zrnc9qa#ins-0zrnc9qa#80
```

