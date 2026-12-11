---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_load_balancers"
sidebar_current: "docs-tencentcloud-data_source-alb_load_balancers"
description: |-
  Use this data source to query the application load balancer list.
---

# tencentcloud_alb_load_balancers

Use this data source to query the application load balancer list.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Query filter conditions. Supported filter fields: LoadBalancerId (load balancer instance ID), LoadBalancerName (load balancer name), LoadBalancerStatus (load balancer status), VpcId (VPC ID), tag:tag-key (filter by tag key/value pair, replace tag-key with the actual tag key), AddressType (network type: Intranet or Internet), AddressIpVersion (IP version: IPv4 or IPv6), and SecurityGroupId (security group ID).

The `filters` object supports the following:

* `name` - (Required, String) Name of the filter.
* `values` - (Required, List) Values of the filter.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `load_balancers` - Application load balancer instance list.
  * `address_ip_version` - IP address version, IPv4 or IPv6. Note: this field may return null, indicating that no valid value can be obtained.
  * `address_type` - Address type of the load balancer. Valid values: Internet (the load balancer has a public IP address and its DNS domain name is resolved to the public IP, so it can be accessed from the public network) and Intranet (the load balancer has only a private IP address and its DNS domain name is resolved to the private IP, so it can only be accessed from the internal network of the VPC where the load balancer resides). Note: this field may return null, indicating that no valid value can be obtained.
  * `create_time` - Resource creation time. Note: this field may return null, indicating that no valid value can be obtained.
  * `deletion_protection` - Deletion protection settings.
    * `deletion_protection_enabled` - Whether deletion protection is enabled. When enabled, the instance can be prevented from being accidentally deleted. true: enabled; false: disabled.
    * `reason` - Reason for enabling deletion protection. It contains 1 to 255 characters, must be Chinese characters and characters from harmless strings, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).
  * `domain` - DNS domain name. Note: this field may return null, indicating that no valid value can be obtained.
  * `load_balancer_billing_config` - Billing configuration of the load balancer instance.
    * `bandwidth_package_id` - ID of the shared bandwidth package.
    * `charge_type` - Billing type of the instance. Valid value: POSTPAID_BY_HOUR, which means pay-as-you-go. Note: this field may return null, indicating that no valid value can be obtained.
  * `load_balancer_id` - Load balancer instance ID. The format is alb- followed by 8 letters or digits. Note: this field may return null, indicating that no valid value can be obtained.
  * `load_balancer_name` - Load balancer instance name. Note: this field may return null, indicating that no valid value can be obtained.
  * `load_balancer_operation_locks` - Operation lock configuration of the load balancer. Note: this field may return null, indicating that no valid value can be obtained.
    * `lock_reason` - Reason for the lock. It is valid only when LoadBalancerStatus is Abnormal. Note: this field may return null, indicating that no valid value can be obtained.
    * `lock_type` - Type of the lock. Valid values: SecurityLocked (security lock), RelatedResourceLocked (associated resource lock), FinancialLocked (arrears lock), and ResidualLocked (residual lock). Note: this field may return null, indicating that no valid value can be obtained.
  * `load_balancer_status` - Status of the application load balancer instance. Valid values: Provisioning (creating), Active (running), Configuring (configuration changing), Deleting (deleting), ProvisionFailed (creation failed), ConfigureFailed (configuration change failed), DeletionFailed (deletion failed), and Abnormal (abnormal state; see the LoadBalancerOperationLocks field for the specific reason). Note: this field may return null, indicating that no valid value can be obtained.
  * `modification_protection` - Modification protection settings.
    * `modification_protection_enabled` - Whether modification protection is enabled. When enabled, the instance can be prevented from being accidentally modified or deleted. true: enabled; false: disabled.
    * `operator_uin` - Sub-account UIN that sets modification protection.
    * `reason` - Reason for enabling modification protection. It contains 1 to 255 characters, must be Chinese characters and characters from harmless strings, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).
  * `tags` - Tag list. Note: this field may return null, indicating that no valid value can be obtained.
    * `tag_key` - Key of the tag.
    * `tag_value` - Value of the tag.
  * `vpc_id` - VPC ID. Note: this field may return null, indicating that no valid value can be obtained.


