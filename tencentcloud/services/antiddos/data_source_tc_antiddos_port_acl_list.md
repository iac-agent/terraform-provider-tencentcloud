Use this data source to query the port ACL policy list of Anti-DDoS (DDoS protection) resources.

Example Usage

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgpip-0000011x"
  filter_ip          = "1.1.1.3"
}
```
