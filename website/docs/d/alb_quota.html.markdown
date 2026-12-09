---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_quota"
sidebar_current: "docs-tencentcloud-data_source-alb_quota"
description: |-
  Use this data source to query the quotas of the current account or region, including the quota limit, used amount and available amount.
---

# tencentcloud_alb_quota

Use this data source to query the quotas of the current account or region, including the quota limit, used amount and available amount.

## Example Usage

```hcl
data "tencentcloud_alb_quota" "example" {
  quota_types    = ["alb_quota_loadbalancers_num"]
  display_fields = ["used", "available"]
}
```

## Argument Reference

The following arguments are supported:

* `quota_types` - (Required, List) List of quota types. Multiple quota types can be specified at the same time. When querying resource-level quotas, use ResourceIds to pass the corresponding resource IDs; to return the used and available amounts, pass used and available in DisplayFields. Valid values: alb_quota_loadbalancers_num (number of ALB instances per region), alb_quota_targetgroups_num (number of ALB target groups per region), alb_quota_loadbalancer_listeners_num (number of listeners per ALB instance, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_rules_num (number of forwarding rules per ALB instance, excluding default rules, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_certificates_num (number of extended certificates per ALB instance, excluding default certificates, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_targetgroup_num (number of target groups per ALB instance, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_servers_num (number of backend servers per ALB instance, ResourceIds is the ALB instance ID), alb_quota_server_added_num (times a single backend server IP can be added to ALB backend target groups), alb_quota_targetgroup_attached_num (times a target group can be associated by ALB forwarding rules, ResourceIds is the target group ID), alb_quota_targetgroup_targets_num (number of backend servers per target group, for IP and port type backends, ResourceIds is the target group ID), alb_quota_targetgroup_targets_num_scf (number of SCF function backends per target group, ResourceIds is the target group ID), alb_quota_max_request_timeout (maximum connection request timeout that can be configured when creating a listener), alb_quota_max_idle_timeout (maximum connection idle timeout that can be configured when creating a listener), alb_quota_listener_certificates_num (number of certificates per listener, ResourceIds is the listener ID), alb_quota_rule_targetgroups_num (number of target groups per forwarding rule), alb_quota_rule_conditions_num (number of match condition entries per forwarding rule), alb_quota_rule_wildcards_num (number of wildcard match entries per forwarding rule), alb_quota_rule_actions_num (number of action entries per forwarding rule), alb_quota_cipher_template_listeners_num (number of listeners per cipher template), alb_quota_healthcheck_templates_num (number of health check templates per region), alb_quota_securitygroup_templates_num (number of security groups per ALB instance), alb_quota_securitygroup_rules_per_sg_num (number of rule entries per security group of an ALB instance), alb_quota_security_policies_num (number of custom security policies per region).
* `display_fields` - (Optional, List) List of display fields, used to control whether usage information is additionally returned. Supported values are used and available: used returns the current used amount, available returns the current remaining available amount. QuotaType and Limit are always returned; ResourceId is returned when ResourceIds is passed in the request.
* `resource_ids` - (Optional, List) List of resource IDs. Used to query quotas and usage at the specific resource level; when not specified, the default quota configuration at the account or region level is queried. The type of the resource ID is determined by QuotaTypes, for example an ALB instance ID for instance-level quotas, a listener ID for listener-level quotas, or a target group ID for target group-level quotas.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `available` - Current remaining available amount, calculated as Limit - Used. A valid value is returned only when DisplayFields contains available; otherwise it is not returned or is empty.
  * `limit` - Quota limit. The unit varies by quota type, usually the number of resources; timeout quotas are expressed in seconds.
  * `quota_type` - Quota type, corresponding to a value in the request parameter QuotaTypes. See the QuotaTypes parameter description for the meaning of each quota type.
  * `resource_id` - Resource ID.
  * `used` - Current used amount. A valid value is returned only when DisplayFields contains used; otherwise it is not returned or is empty.
* `id` - ID of the data source, a random token.
* `quotas` - Quota list. Each element represents the query result of one quota type; when ResourceIds is passed in the request, each element represents the query result of one quota type and one resource ID combination.


