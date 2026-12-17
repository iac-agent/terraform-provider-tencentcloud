---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_zones_1217_01"
sidebar_current: "docs-tencentcloud-data_source-teo_zones_1217_01"
description: |-
  Use this data source to query the list of zones.
---

# tencentcloud_teo_zones_1217_01

Use this data source to query the list of zones.

## Example Usage

```hcl
data "tencentcloud_teo_zones_1217_01" "example" {
  filters = [
    {
      name   = "zone-name"
      values = ["example.com"]
    },
  ]
  order     = "zone-name"
  direction = "desc"
}
```

## Argument Reference

The following arguments are supported:

* `direction` - (Optional, String) Sorting order. If the field value is a number, sort by number size. If the field value is text, sort by ASCII code size. Valid values: asc: sort in ascending order; desc: in descending order. Use default value desc if not specified.
* `filters` - (Optional, List) Filter criteria. The maximum number of Filters.Values is 20. If this parameter is left empty, all site information authorized under the current appid will be returned. The detailed filter criteria are as follows: zone-name: Filter by site name. zone-type: Filter by site type. Options: full: NS access type partial: CNAME access type partialComposite: domainless access dnsPodAccess: DNSPod managed access pages: Pages access type ai: edge reasoning access type. zone-id: Filter by site ID in the format like zone-2noz78a8ev6k. status: Filter by site status. Options: active: NS switched pending: NS to be switched deleted: deleted. tag-key: Filter by tag key. tag-value: Filter by tag value. alias-zone-name: Filter by identical site identifier. Fuzzy query supports filtering fields named zone-name or alias-zone-name.
* `order` - (Optional, String) Sort returned results based on this field. Valid values: type: access type; area: acceleration region; create-time: creation time; zone-name: site name; use-time: last used time; active-status: effective status. If left empty, the returned results are sorted by create-time by default.

The `filters` object supports the following:

* `name` - (Required, String) Fields to be filtered.
* `values` - (Required, List) Filter value of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `zones` - Site list details.
  * `active_status` - Display status. Valid values: active: enabled; inactive: Not effective; paused: disabled.
  * `alias_zone_name` - Identical site identifier. It can contain digits, letters, ".", "-", and "_", up to 200 characters.
  * `area` - Site acceleration region. Valid values: global: global availability zone; mainland: Chinese mainland availability zone; overseas: global availability zone (excluding the Chinese mainland).
  * `cname_detail` - Site detail of CNAME type. This value is returned only when Type is partial.
    * `is_fake` - Whether it is a fake site. Valid values: 0: non-fake site 1: Fake site.
    * `ownership_verification` - Ownership verification information. For details, see [Site/Domain Ownership Verification](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1).
      * `dns_verification` - Information required for CNAME and domainless access when using DNS resolution verification. For details, see [Site/Domain Ownership Verification].
        * `record_type` - Record type.
        * `record_value` - Record value.
        * `subdomain` - Host record.
      * `file_verification` - CNAME, when there is no domain name access, the information required for file verification is used. For details, see [Site/Domain Ownership Verification ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5).
        * `content` - Verify the content of the file. You need to fill in the content of this field into the txt file returned by the Path field.
        * `path` - The EdgeOne backend server will get the file verification information via http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current accelerated domain.
      * `ns_verification` - Information required for access via NS and switching DNS servers. For details, see [Modify DNS Server](https://www.tencentcloud.com/document/product/1552/90452?from_cn_redirect=1).
        * `name_servers` - DNS server address assigned to the user for NS access. Switch the domain's NameServer to this address.
  * `cname_speed_up` - Whether CNAME acceleration is enabled (this is a historic reserved field and no longer maintained. For the corresponding field, see the website type). Valid values: enabled: Enable; disabled: Disable.
  * `cname_status` - CNAME access status. Valid values: finished: site verified; pending: verifying site.
  * `created_on` - Site creation time.
  * `dnspod_detail` - DNSPod managed type site detail. This return value is only available when Type = dnsPodAccess.
    * `is_fake` - Whether it is a fake site, with values: 0: non-fake site 1: Fake site.
  * `is_fake` - Whether it is a fake site (this field is a reserved field for history and is no longer maintained. According to the website type, see the corresponding field). Valid values: 0: non-fake site 1: Fake site.
  * `lock_status` - Lock status. Valid values: enable: normal. Modifications are allowed; disable: locked. Modifications are not allowed; plan_migrate: package migrating. Modifications are not allowed.
  * `modified_on` - Site modification time.
  * `name_servers` - List of NS assigned by Tencent Cloud. (This field is a reserved field for history and no longer maintained. For reference, see the corresponding field based on the website type.).
  * `ns_detail` - Site detail of the NS type. This value is returned only when Type is full.
    * `cname_speed_up` - Whether CNAME acceleration is enabled. Valid values: enabled: Enable; disabled: Disable.
    * `is_fake` - Existence of a site with the same name. Valid values: 0: No site with the same name exists; 1: A site with the same name already exists.
    * `name_servers` - List of NS servers assigned by Tencent Cloud EdgeOne. Point the NS server of the current site to this address for the site to take effect.
    * `original_name_servers` - List of NS servers currently in use by the site detected by EdgeOne.
    * `ownership_verification` - Ownership verification information. For sites with NS access type, switching the current NS server to the NS server designated by Tencent Cloud EdgeOne is deemed as passing ownership verification. For details, see [Site/Domain Ownership Verification](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1).
      * `dns_verification` - Information required for CNAME and domainless access when using DNS resolution verification. For details, see [Site/Domain Ownership Verification].
        * `record_type` - Record type.
        * `record_value` - Record value.
        * `subdomain` - Host record.
      * `file_verification` - CNAME, when there is no domain name access, the information required for file verification is used. For details, see [Site/Domain Ownership Verification ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5).
        * `content` - Verify the content of the file. You need to fill in the content of this field into the txt file returned by the Path field.
        * `path` - The EdgeOne backend server will get the file verification information via http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current accelerated domain.
      * `ns_verification` - Information required for access via NS and switching DNS servers. For details, see [Modify DNS Server](https://www.tencentcloud.com/document/product/1552/90452?from_cn_redirect=1).
        * `name_servers` - DNS server address assigned to the user for NS access. Switch the domain's NameServer to this address.
    * `vanity_name_servers` - User-customized NS server domain info. If the custom NS service is enabled, the NS need to be pointed to this address at the domain name registered vendor.
      * `servers` - List of custom namespaces.
      * `switch` - Custom ns switch. Valid values: on: enabled off: Disable.
    * `vanity_name_servers_ips` - IP address information corresponding to the user-customized NS server.
      * `ipv4` - Custom IPv4 address of the name server.
      * `name` - Custom name server name.
  * `original_name_servers` - List of NS currently used by the site. (This field is a reserved field for history and is no longer maintained. According to the website type, see the corresponding field for reference.).
  * `ownership_verification` - Ownership verification information. (This field is a historic reserved field and is no longer maintained. For the corresponding field, see the website type.).
    * `dns_verification` - Information required for CNAME and domainless access when using DNS resolution verification. For details, see [Site/Domain Ownership Verification].
      * `record_type` - Record type.
      * `record_value` - Record value.
      * `subdomain` - Host record.
    * `file_verification` - CNAME, when there is no domain name access, the information required for file verification is used. For details, see [Site/Domain Ownership Verification ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5).
      * `content` - Verify the content of the file. You need to fill in the content of this field into the txt file returned by the Path field.
      * `path` - The EdgeOne backend server will get the file verification information via http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current accelerated domain.
    * `ns_verification` - Information required for access via NS and switching DNS servers. For details, see [Modify DNS Server](https://www.tencentcloud.com/document/product/1552/90452?from_cn_redirect=1).
      * `name_servers` - DNS server address assigned to the user for NS access. Switch the domain's NameServer to this address.
  * `paused` - Whether to close the site.
  * `resources` - List of billable resources.
    * `area` - Region. Valid values: mainland: within the Chinese mainland; overseas: outside the Chinese mainland. global: global.
    * `auto_renew_flag` - Whether it is automatically renewed. Valid values: 0: default state; `1`: auto-renewal; `2`: no auto-renewal.
    * `create_time` - Creation time.
    * `enable_time` - Effective time.
    * `expire_time` - Expiration time.
    * `group` - Resource type. Valid values: plan: package type; pay-as-you-go: postpaid mode. value-added: value-added service type.
    * `id` - Resource ID.
    * `pay_mode` - Payment mode. Valid values: 0: postpaid.
    * `plan_id` - ID of the associated resource in the package.
    * `status` - Package status. Valid values: normal: Normal; isolated: Isolated; destroyed: Terminated.
    * `sv` - Price inquiry parameters.
      * `instance_id` - L4 proxy instance Id mapped to the price inquiry parameter.
      * `key` - Price inquiry parameter key.
      * `pack` - Quota for inquiry parameter mapping. Valid values: zone: sites; custom-rule: number of custom rules; rate-limiting-rule: rate limiting rule; l4-proxy-instance: number of L4 proxy instances.
      * `protection_specs` - Inquiry parameter corresponding to the protection level.
      * `value` - Quotation parameter value.
    * `type` - Resource tag type, with values: vodeo: vodeo resource.
    * `zone_number` - Number of sites bound to the current resource.
  * `status` - Site status. Valid values: active: NS switched; pending: NS not switched. moved: The NS has been moved away; `deactivated`: The name server is blocked. initializing: Package to be bound.
  * `tags` - Tag associated with the site.
    * `tag_key` - Tag key.
    * `tag_value` - Tag value.
  * `type` - Site access type. Valid values: full: NS access type; partial: CNAME access type; noDomainAccess: domainless access type. dnsPodAccess: DNSPod managed type. This type requires your domain name to be hosted on Tencent Cloud DNSPod; pages: Pages type; ai: Edge reasoning access type.
  * `vanity_name_servers` - User-customized NS information. (This is a reserved field for history and is no longer maintained. Refer to the corresponding field based on the website type.).
    * `servers` - List of custom namespaces.
    * `switch` - Custom ns switch. Valid values: on: enabled off: Disable.
  * `vanity_name_servers_ips` - User-customized NS IP information. (This is a reserved field for historical purposes and is no longer maintained. Refer to the corresponding field based on the website type.).
    * `ipv4` - Custom IPv4 address of the name server.
    * `name` - Custom name server name.
  * `work_mode_infos` - Version management configuration group working mode. Each configuration module of a site can enable "version management mode" or "immediate effect mode" by configuration group dimension. For details, see [Version Management](https://www.tencentcloud.com/document/product/1552/113690?from_cn_redirect=1).
    * `config_group_type` - Configuration group type. Options are as follows: l7_acceleration: layer-7 acceleration configuration group; edge_functions: edge function configuration group. web_security: web protection configuration group.
    * `work_mode` - Working mode. Options are as follows: immediate_effect: immediate effect mode; version_control: version management mode.
  * `zone_id` - Zone ID.
  * `zone_name` - Site name.


