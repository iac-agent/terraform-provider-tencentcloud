Use this data source to query the list of edge function replicas.

Example Usage

```hcl
data "tencentcloud_teo_function_replicas_1216_02" "example" {
  zone_id     = "zone-3exa7oergn0l"
  function_id = "ef-crkwnfy0"
  sort_by     = "created-on"
  sort_order  = "desc"
  filters = [
    {
      name   = "replica-name"
      values = ["Hello-World-Replica"]
      fuzzy  = true
    },
  ]
}
```
