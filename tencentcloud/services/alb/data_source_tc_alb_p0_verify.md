Use this data source to query the backend services in an ALB target group.

Example Usage

```hcl
data "tencentcloud_alb_p0_verify" "example" {
  target_group_id = "lbtg-12345678"
}
```
