Use this data source to query the list of edge functions.

Example Usage

```hcl
data "tencentcloud_teo_functions_1215_01" "example" {
  zone_id      = "zone-293e7s5jne1i"
  function_ids = ["ef-jjhvk7ec", "ef-vwbhac60"]
  filters = [
    {
      name   = "name"
      values = ["my-function"]
    },
  ]
}
```
