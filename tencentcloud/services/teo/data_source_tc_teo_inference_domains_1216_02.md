Use this data source to query the list of inference service domains.

Example Usage

```hcl
data "tencentcloud_teo_inference_domains_1216_02" "example" {
  zone_id    = "zone-2qtuhspy7cr6"
  service_id = "inference-svc-12345"
}
```
