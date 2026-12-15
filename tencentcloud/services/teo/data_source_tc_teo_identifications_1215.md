Use this data source to query the list of site verification information.

Example Usage

```hcl
data "tencentcloud_teo_identifications_1215" "example" {
  filters = [
    {
      name   = "zone-name"
      values = ["example.com"]
    },
  ]
}
```
