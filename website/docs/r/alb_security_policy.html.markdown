---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_security_policy"
sidebar_current: "docs-tencentcloud-resource-alb_security_policy"
description: |-
  Provides a resource to manage an ALB security policy.
---

# tencentcloud_alb_security_policy

Provides a resource to manage an ALB security policy.

## Example Usage

```hcl
resource "tencentcloud_alb_security_policy" "example" {
  security_policy_name = "tf-test-security-policy"
  tls_versions         = ["TLSv1.2", "TLSv1.3"]
  ciphers              = ["TLS_AES_128_GCM_SHA256", "ECDHE-RSA-AES128-GCM-SHA256"]

  tags = [
    {
      tag_key   = "env"
      tag_value = "test"
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `ciphers` - (Required, Set) List of cipher suites supported by the security policy. The available cipher suites depend on the selected TLS protocol versions (the tls_versions field). A cipher suite can be added as long as it is supported by any of the selected TLS versions. If tls_versions contains TLSv1.3, the TLSv1.3 exclusive cipher suites may be omitted (all of them are completed by the system automatically); if they are specified, all TLSv1.3 exclusive cipher suites must be included, partial specification is not supported. Use the tencentcloud_alb_security_policy_capabilities data source to query the cipher suites supported by each TLS version.
* `tls_versions` - (Required, Set) List of TLS protocol versions supported by the security policy. Valid values: TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3.
* `security_policy_name` - (Optional, String) Name of the security policy. The name must be 2 to 128 characters long, start with an English letter or a Chinese character, and may contain English letters, Chinese characters, digits, periods (.), underscores (_) and hyphens (-).
* `tags` - (Optional, Set) List of tags of the security policy. Each tag consists of a key-value pair, and tag keys must be unique within the resource. The modify API does not support tags, so a tags change forces a new security policy to be created.

The `tags` object supports the following:

* `tag_key` - (Optional, String) Key of the tag.
* `tag_value` - (Optional, String) Value of the tag.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the security policy, in the format of tls- followed by 8 alphanumeric characters.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateSecurityPolicy](https://www.tencentcloud.com/document/api/1311/84245)
  - [DescribeSecurityPolicies](https://www.tencentcloud.com/document/api/1311/84243)
* Read: [DescribeSecurityPolicies](https://www.tencentcloud.com/document/api/1311/84243)
* Update:
  - [DescribeSecurityPolicies](https://www.tencentcloud.com/document/api/1311/84243)
  - [ModifySecurityPolicyAttributes](https://www.tencentcloud.com/document/api/1311/84239)
* Delete: [DeleteSecurityPolicy](https://www.tencentcloud.com/document/api/1311/84244)

## Import

ALB security policy can be imported using the id, e.g.

```
terraform import tencentcloud_alb_security_policy.example tls-t2ckydug
```

