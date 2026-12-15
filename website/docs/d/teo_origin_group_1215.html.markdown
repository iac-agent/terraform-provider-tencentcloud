---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_origin_group_1215"
sidebar_current: "docs-tencentcloud-data_source-teo_origin_group_1215"
description: |-
  Use this data source to query the list of origin groups.
---

# tencentcloud_teo_origin_group_1215

Use this data source to query the list of origin groups.

## Example Usage

```hcl
data "tencentcloud_teo_origin_group_1215" "example" {
  zone_id = "zone-123456"

  filters = [
    {
      name   = "origin-group-name"
      values = ["example-origin-group"]
      fuzzy  = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Filter conditions. The maximum value of Filters.Values is 20. Detailed filter conditions are as follows: origin-group-id: filter by origin group ID; fuzzy query is not supported. The origin group ID is in the form origin-2ccgtb24-7dc5-46s2-9r3e-95825d53dwe3a; origin-group-name: filter by origin group name; when using fuzzy query, only one origin group name can be filled.
* `zone_id` - (Optional, String) Site ID. This parameter is required.

The `filters` object supports the following:

* `name` - (Required, String) Name of the field to be filtered.
* `values` - (Required, List) Filter values of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `origin_groups` - Origin group information.
  * `create_time` - Origin group creation time.
  * `group_id` - Origin group ID.
  * `host_header` - Origin Host Header.
  * `name` - Origin group name.
  * `records` - Origin record information.
    * `private` - Whether to enable private authentication. This takes effect when the origin type RecordType is COS/AWS_S3. Valid values: true: use private authentication; false: do not use private authentication. If not filled in, the default value is false.
    * `private_parameters` - Private authentication parameters. This is valid when the origin type Private is true.
      * `name` - Private authentication parameter name. Valid values: AccessKeyId: authentication parameter Access Key ID; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: authentication version, v2 or v4; Region: bucket region.
      * `value` - Private authentication parameter value.
    * `record` - Origin record value, excluding the port information. It can be in IPv4, IPv6, or domain name format.
    * `record_id` - Origin record ID.
    * `type` - Origin type. Valid values: IP_DOMAIN: IPv4, IPv6, or domain name origin; COS: COS origin; AWS_S3: AWS S3 object storage origin.
    * `weight` - Origin weight: a parameter used to control the traffic allocation priority. Value range: 0-100 (integer): empty value: no weight is set, and the system schedules by the default policy; 0: the weight is explicitly set to 0, and no traffic will be allocated to this origin, note that at least one origin must have a weight greater than 0; normal value: the larger the value, the more traffic is allocated. Note: This field may return null, indicating that no valid value can be obtained.
  * `references` - List of instances that reference the origin group.
    * `alias_zone_name` - Referenced site alias.
    * `instance_id` - Instance ID of the referenced type.
    * `instance_name` - Instance name of the referenced type.
    * `instance_type` - Referenced service type. Valid values: acceleration-domain: acceleration domain; rule-engine: rule engine; load-balancer: load balancer; application-proxy: Layer-4 proxy.
    * `zone_id` - Referenced site ID.
    * `zone_name` - Referenced site name.
  * `type` - Origin group type. Valid values: GENERAL: general origin group; HTTP: HTTP dedicated origin group.
  * `update_time` - Origin group update time.


