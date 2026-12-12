Provides a resource to manage the CSIP risk scan cron configuration.

Example Usage

```hcl
resource "tencentcloud_csip_risk_scan_cron_config" "example" {
  cron_status               = 1
  cron_plan_content         = "0 0 17 * * 1,2,3,4,5,6,7 *"
  rule_auto_enable          = true
  scan_plan_timezone        = "Asia/Shanghai"
  increment_asset_scan_risk = true
}
```

Import

CSIP risk scan cron configuration can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_risk_scan_cron_config.example csip-risk-scan-cron-config
```
