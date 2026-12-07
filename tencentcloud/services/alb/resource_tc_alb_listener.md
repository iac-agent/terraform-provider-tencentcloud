Provides a resource to manage an ALB listener.

Example Usage

```hcl
resource "tencentcloud_alb_listener" "example" {
  load_balancer_id  = "alb-AbCd1234"
  listener_port     = 443
  listener_protocol = "HTTPS"
  listener_name     = "tf-example-listener"

  default_actions = [
    {
      type = "TargetGroup"
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-AbCd1234"
            weight          = 10
          }
        ]
        target_group_sticky_session = {
          enabled = true
          timeout = 1000
        }
      }
    }
  ]

  ca_enabled         = false
  certificate_ids    = ["cert-AbCd1234"]
  security_policy_id = "tls-AbCd1234"
  http2_enabled      = true
  gzip_enabled       = true
  # idle_timeout is the connection idle timeout in seconds, it must be between 1 and 600.
  idle_timeout    = 15
  request_timeout = 60

  x_forwarded_for_config = {
    x_forwarded_for_host_enabled = true
    x_forwarded_for_mode         = "append"
  }

  tags = [
    {
      tag_key   = "tf-example-key"
      tag_value = "tf-example-value"
    }
  ]
}

# idle_timeout is the connection idle timeout in seconds. It must be between 1
# and 600; the cloud default is 15.
resource "tencentcloud_alb_listener" "example_idle_timeout" {
  load_balancer_id  = "alb-AbCd1234"
  listener_port     = 80
  listener_protocol = "HTTP"
  idle_timeout      = 60

  default_actions = [
    {
      type = "TargetGroup"
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-AbCd1234"
            weight          = 10
          }
        ]
      }
    }
  ]
}
```

Import

ALB listener can be imported using the composite id load_balancer_id#listener_id, e.g.

```
terraform import tencentcloud_alb_listener.example alb-AbCd1234#lst-AbCd1234
```
