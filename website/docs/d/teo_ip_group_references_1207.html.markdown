---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_ip_group_references_1207"
sidebar_current: "docs-tencentcloud-data_source-teo_ip_group_references_1207"
description: |-
  Use this data source to query the reference information of an IP group.
---

# tencentcloud_teo_ip_group_references_1207

Use this data source to query the reference information of an IP group.

## Example Usage

```hcl
data "tencentcloud_teo_ip_group_references_1207" "example" {
  zone_id  = "zone-12345"
  group_id = 38300
}
```

## Argument Reference

The following arguments are supported:

* `group_id` - (Required, Int) IP group ID.
* `zone_id` - (Required, String) Site ID.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `references` - Configuration information referencing the IP group.
  * `entity_id` - Entity identifier, whose meaning depends on EntityType: WebSec.ZonePolicy: site ID; WebSec.HostPolicy: domain name; WebSec.Template: template ID; DDoS.L4Proxy: instance ID; DDoS.L3Transit: instance ID.
  * `entity_name` - Entity identifier, whose meaning depends on EntityType: WebSec.ZonePolicy: empty; WebSec.HostPolicy: empty; WebSec.Template: template name; DDoS.L4Proxy: empty; DDoS.L3Transit: empty.
  * `entity_type` - Entity type. Enum values: WebSec.ZonePolicy: site-level protection policy; WebSec.HostPolicy: domain-level protection policy; WebSec.Template: policy template; DDoS.L4Proxy: Layer-4 proxy DDoS protection; DDoS.L3Transit: Layer-3 transit DDoS protection.
  * `sub_entity_id` - Sub-entity identifier, whose meaning depends on SubEntityType: WebSec.ExceptionRule: rule ID; WebSec.BasicAccessRule: rule ID; WebSec.PreciseMatchRule: rule ID; WebSec.RateLimitRule: rule ID; WebSec.BotCustomRule: rule ID; DDoS.L4Proxy.IpAccessControl: empty; DDoS.L3Transit.IpAccessControl: empty. EntityType and SubEntityType are in a corresponding relationship, and different EntityType supports different SubEntityType. WebSec.ZonePolicy, WebSec.HostPolicy and WebSec.Template support the following SubEntityType: WebSec.ExceptionRule; WebSec.BasicAccessRule; WebSec.PreciseMatchRule; WebSec.RateLimitRule; WebSec.BotCustomRule. DDoS.L4Proxy supports the following SubEntityType: DDoS.L4Proxy.IpAccessControl. DDoS.L3Transit supports the following SubEntityType: DDoS.L3Transit.IpAccessControl.
  * `sub_entity_name` - Sub-entity name, whose meaning depends on SubEntityType: WebSec.ExceptionRule: rule name; WebSec.BasicAccessRule: rule name; WebSec.PreciseMatchRule: rule name; WebSec.RateLimitRule: rule name; WebSec.BotCustomRule: rule name; DDoS.L4Proxy.IpAccessControl: rule name, where block means blocklist and allow means allowlist; DDoS.L3Transit.IpAccessControl: rule name, where block means blocklist and allow means allowlist.
  * `sub_entity_type` - Sub-entity type. Enum values: WebSec.ExceptionRule: protection exception rule; WebSec.BasicAccessRule: basic access control; WebSec.PreciseMatchRule: precise match rule; WebSec.RateLimitRule: precise rate limiting; WebSec.BotCustomRule: advanced bot management - custom rule; DDoS.L4Proxy.IpAccessControl: Layer-4 proxy DDoS protection - IP blocklist and allowlist; DDoS.L3Transit.IpAccessControl: Layer-3 transit DDoS protection - IP blocklist and allowlist.
  * `zone_id` - Site ID.


