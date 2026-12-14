Use this data source to query the port ACL policy list of AntiDDoS.

Example Usage

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgpip-0000011x"
  filter_ip          = "117.175.94.230"
}
```
