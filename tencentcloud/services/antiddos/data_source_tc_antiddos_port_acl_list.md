Use this data source to query the port ACL strategy list of Anti-DDoS resources.

Example Usage

Query the port ACL strategies of one Anti-DDoS instance

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgpip-0000011x"
}
```

Query the port ACL strategies of all BGP package instances by prefix wildcard and IP

```hcl
data "tencentcloud_antiddos_port_acl_list" "example" {
  filter_instance_id = "bgp-*"
  filter_ip          = "1.1.1.1"
}
```
