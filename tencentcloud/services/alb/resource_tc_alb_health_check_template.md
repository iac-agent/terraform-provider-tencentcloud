Provides a resource to manage an ALB health check template.

Example Usage

```hcl
resource "tencentcloud_alb_health_check_template" "example" {
  health_check_codes               = ["http_2xx"]
  health_check_healthy_threshold   = 2
  health_check_host                = "example.com"
  health_check_http_version        = "HTTP1.1"
  health_check_interval            = 5
  health_check_method              = "HEAD"
  health_check_path                = "/healthz"
  health_check_port                = 80
  health_check_protocol            = "HTTP"
  health_check_template_name       = "example-health-check-template"
  health_check_timeout             = 2
  health_check_unhealthy_threshold = 2
  tags = [
    {
      tag_key   = "env"
      tag_value = "test"
    },
  ]
}
```

Import

ALB health check template can be imported using the id, e.g.

```
terraform import tencentcloud_alb_health_check_template.example hct-12345678
```
