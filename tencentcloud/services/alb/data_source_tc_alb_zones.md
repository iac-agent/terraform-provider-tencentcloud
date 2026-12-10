Use this data source to query the availability zone list of the current region.

Example Usage

Query all availability zones

```hcl
data "tencentcloud_alb_zones" "example" {
}
```

Query availability zones by status

```hcl
data "tencentcloud_alb_zones" "example" {
  zone_status = "available"
}
```
