Use this data source to query the list of edge functions.

Example Usage

```hcl
data "tencentcloud_teo_functions_1215" "example" {
  zone_id      = "zone-293e7s5jne1"
  function_ids = ["ef-jjhvk7ec"]
  filters = [
    {
      name   = "name"
      values = ["example-function"]
    },
  ]
}
```
