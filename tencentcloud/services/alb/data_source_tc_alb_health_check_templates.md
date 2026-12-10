Use this data source to query the health check template list.

Example Usage

```hcl
data "tencentcloud_alb_health_check_templates" "example" {
  filters = [
    {
      name   = "HealthCheckTemplateName"
      values = ["tf-example-hct"]
    },
  ]
  health_check_template_ids = ["hct-m4x8q2pa"]
}
```
