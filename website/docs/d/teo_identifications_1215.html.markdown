---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_identifications_1215"
sidebar_current: "docs-tencentcloud-data_source-teo_identifications_1215"
description: |-
  Use this data source to query the list of site verification information.
---

# tencentcloud_teo_identifications_1215

Use this data source to query the list of site verification information.

## Example Usage

```hcl
data "tencentcloud_teo_identifications_1215" "example" {
  filters = [
    {
      name   = "zone-name"
      values = ["example.com"]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Required, List) Filter conditions. The upper limit of Filters.Values is 20. Detailed filter conditions are as follows: <li>zone-name: filter by site name.</li>.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter values of the field.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `identifications` - List of site verification information.
  * `ascription` - Site ownership verification: DNS verification information.
    * `record_type` - Record type.
    * `record_value` - Record value.
    * `subdomain` - Host record.
  * `domain` - Verification subdomain. When verifying a site, this value is empty. When verifying a subdomain, it is a specific subdomain.
  * `file_ascription` - Site ownership verification: file verification information.
    * `identify_content` - File verification content.
    * `identify_path` - File verification path.
  * `original_name_servers` - Current NS records of the domain name.
  * `status` - Verification status. Valid values: <li>pending: verifying;</li><li>finished: verification completed.</li>.
  * `zone_name` - Site name.


