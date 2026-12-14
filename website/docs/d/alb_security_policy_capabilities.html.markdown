---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_security_policy_capabilities"
sidebar_current: "docs-tencentcloud-data_source-alb_security_policy_capabilities"
description: |-
  Use this data source to query the ALB security policy capabilities supported by the current region, including the supported TLS protocol versions and their cipher suites.
---

# tencentcloud_alb_security_policy_capabilities

Use this data source to query the ALB security policy capabilities supported by the current region, including the supported TLS protocol versions and their cipher suites.

## Example Usage

```hcl
data "tencentcloud_alb_security_policy_capabilities" "example" {}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `security_policy_capabilities` - List of security policy capabilities. Returns all TLS versions supported by the current region and the cipher suites each version supports.
  * `ciphers` - List of supported cipher suites.
  * `tls_version` - Supported TLS protocol version. Valid values: TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3.


