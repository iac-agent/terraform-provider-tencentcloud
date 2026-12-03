Provides a resource to manage an ALB security policy.

Example Usage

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

Import

ALB security policy can be imported using the id, e.g.

```
terraform import tencentcloud_alb_security_policy.example tls-t2ckydug
```
