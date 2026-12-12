---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_risk_scan_cron_config"
sidebar_current: "docs-tencentcloud-resource-csip_risk_scan_cron_config"
description: |-
  Provides a resource to manage the CSIP risk scan cron configuration.
---

# tencentcloud_csip_risk_scan_cron_config

Provides a resource to manage the CSIP risk scan cron configuration.

## Example Usage

```hcl
resource "tencentcloud_csip_risk_scan_cron_config" "example" {
  cron_status               = 1
  cron_plan_content         = "0 0 17 * * 1,2,3,4,5,6,7 *"
  rule_auto_enable          = true
  scan_plan_timezone        = "Asia/Shanghai"
  increment_asset_scan_risk = true
}
```

## Argument Reference

The following arguments are supported:

* `cron_plan_content` - (Optional, String) Plan expression.
* `cron_status` - (Optional, Int) Whether the plan is enabled.
* `increment_asset_scan_risk` - (Optional, Bool) Whether to enable risk scanning for incremental assets.
* `member_id` - (Optional, Set) Member IDs of the group account.
* `rule_auto_enable` - (Optional, Bool) Whether newly added rules are executed automatically.
* `scan_plan_timezone` - (Optional, String) Time zone.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the risk scan cron configuration, an opaque value without cloud-side meaning.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeRiskScanCronConfig](https://www.tencentcloud.com/search/?wd=DescribeRiskScanCronConfig&type=document&lang=en)
  - [ModifyRiskScanCronConfig](https://www.tencentcloud.com/search/?wd=ModifyRiskScanCronConfig&type=document&lang=en)
* Read: [DescribeRiskScanCronConfig](https://www.tencentcloud.com/search/?wd=DescribeRiskScanCronConfig&type=document&lang=en)
* Update:
  - [DescribeRiskScanCronConfig](https://www.tencentcloud.com/search/?wd=DescribeRiskScanCronConfig&type=document&lang=en)
  - [ModifyRiskScanCronConfig](https://www.tencentcloud.com/search/?wd=ModifyRiskScanCronConfig&type=document&lang=en)

## Import

CSIP risk scan cron configuration can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_risk_scan_cron_config.example csip-risk-scan-cron-config
```

