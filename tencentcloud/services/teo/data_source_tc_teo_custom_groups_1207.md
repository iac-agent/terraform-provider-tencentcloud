Use this data source to query the list of TEO custom groups.

Example Usage

```hcl
data "tencentcloud_teo_custom_groups_1207" "example" {
  zone_id = "zone-2qtuhspy7cr6"

  group_types = ["TLSFingerprint"]
}
```
