---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_rules_1208"
sidebar_current: "docs-tencentcloud-data_source-alb_rules_1208"
description: |-
  Use this data source to query the list of ALB forwarding rules.
---

# tencentcloud_alb_rules_1208

Use this data source to query the list of ALB forwarding rules.

## Example Usage

```hcl
data "tencentcloud_alb_rules_1208" "example" {
  listener_id      = "lst-rf3w1234"
  load_balancer_id = "alb-8nx2k1qa"
}
```

## Argument Reference

The following arguments are supported:

* `listener_id` - (Required, String) Listener ID, in the format of lst- followed by 8 alphanumeric characters.
* `load_balancer_id` - (Required, String) Load balancer instance ID, in the format of alb- followed by 8 alphanumeric characters.
* `filters` - (Optional, List) Supported filter conditions.
* `rule_ids` - (Optional, List) List of forwarding rule IDs, in the format of rule- followed by 8 alphanumeric characters.

The `filters` object supports the following:

* `name` - (Required, String) Name of the filter.
* `values` - (Required, List) Values of the filter.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

        * `enabled` - Whether to enable session persistence. Disabled by default.
        * `target_group_id` - Target group ID, in the format of lbtg- followed by 8 alphanumeric characters.
        * `timeout` - Timeout in seconds. Value range: 1 to 86400. Default value: 1000.
        * `weight` - Weight. Value range: [0, 100]. Default value: 10.
      * `content_type` - Format of the returned fixed content. Valid values: text/plain, text/css, text/html, application/javascript or application/json.
      * `content` - Fixed content returned. Only ASCII characters are supported, up to 1KB.
      * `host` - Host address of the redirect, default value ${host}. Length: 3 to 128 characters. The supported character set is: a-z 0-9 _ . -.
      * `host` - Host address of the rewrite, default value ${host}. Length: 3 to 128 characters. The supported character set is: a-z 0-9 _ . -.
      * `http_code` - HTTP code of the redirect; 301, 302, 303, 307 and 308 are supported.
      * `http_code` - HTTP response code returned; 2xx, 4xx and 5xx are supported.
      * `key` - Key of the Cookie, 1 to 64 characters. Letters, digits and underscores are supported.
      * `key` - Key of the HTTP header to be removed, 1 to 40 characters. The supported character set is: a-z A-Z 0-9 - _ . Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host, x-forwarded-port and server are not supported.
      * `key` - Key of the HTTP header, 1 to 40 characters. The supported character set is: a-z A-Z 0-9 - _ . Chinese is not supported, and Host and Cookie are not supported.
      * `key` - Key of the inserted HTTP header, 1 to 40 characters. The supported character set is: a-z A-Z 0-9 - _ . Chinese is not supported, and Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host and x-forwarded-port are not supported.
      * `key` - Key of the query string, 1 to 16 characters. Printable characters are supported, and spaces and #[]{}\|<>& are not supported. * matches multiple characters and ? matches a single character.
      * `path` - Path of the redirect, default value ${path}. Length: 1 to 128 characters. The supported character set is: a-z A-Z 0-9 ? = _ . - / :.
      * `path` - Path of the rewrite, default value ${path}. Length: 1 to 128 characters. The supported character set is: a-z A-Z 0-9 ? = _ . - / :.
      * `port` - Port of the redirect, default value ${port}. Value range: 1 to 65535.
      * `protocol` - Protocol of the redirect. Valid values: HTTP, HTTPS. Default value ${protocol}.
      * `query` - Query string of the redirect, default value ${query}. Length: 1 to 128 characters. Printable characters are supported, and #[]{}|<>& and spaces are not supported.
      * `query` - Query string of the rewrite, default value ${query}. Length: 1 to 128 characters. Printable characters are supported, and #[]{}|<>& and spaces are not supported.
      * `target_group_sticky_session` - Session persistence between target groups.
      * `target_groups` - List of target groups.
      * `value_type` - Type of the HTTP header value. Valid values: SystemDefined (system-defined header), UserDefined (user-defined header), ReferenceHeader (reference a header of the request).
      * `value` - Type of the HTTP header value. When ValueType is SystemDefined, valid values are ClientPort (client port), ClientIp (client IP address), Protocol (protocol of the client request) and CLBPort (listening port of the load balancer instance). When ValueType is UserDefined, 1 to 128 printable characters are allowed; double quotes are not supported, spaces are not allowed at the beginning or the end, and the value cannot end with a backslash. When ValueType is ReferenceHeader, it references a header of the request; 1 to 128 printable characters are allowed, double quotes are not supported, spaces are not allowed at the beginning or the end, and the value cannot end with a backslash.
      * `value` - Value of the Cookie, 1 to 128 characters. Printable characters are supported.
      * `value` - Value of the query string, 1 to 128 characters. Printable characters are supported, and spaces and #[]{}\|<>& are not supported. * matches multiple characters and ? matches a single character.
      * `values` - Value of the HTTP header, 1 to 128 characters. Printable characters are supported. Double quotes are not supported, spaces are not allowed at the beginning or the end, and the value cannot end with a backslash.
    * `cookie_config` - Cookie configuration.
    * `fixed_response_config` - Configuration of the fixed response content.
    * `header_config` - HTTP header configuration.
    * `host_config` - Host name. The host configuration can appear only once in a rule. Length: 3 to 128 characters. Exact match, regular expression match and wildcard match are supported. It cannot start or end with a half-width period (.) or underscore (_). For exact match, the supported character set is: a-z 0-9 . - _ . For regular expression match, a leading tilde (~) indicates a regular expression match, and the supported character set is: a-z 0-9 . - ? = ~ _ - + \ ^ * ! $ & | ( ) [ ] . For wildcard match, the asterisk (*) matches multiple characters and the half-width question mark (?) matches a single character, and the supported character set is: a-z 0-9 . - _ * ?.
    * `insert_header_config` - Configuration of the inserted HTTP header.
    * `method_config` - Request method. Valid values: HEAD, GET, POST, OPTIONS, PUT, PATCH, DELETE.
    * `order` - Execution order of the forwarding action; it must be unique and actions are executed in ascending order. Value range: 1 to 50000.
    * `path_config` - Forwarding path. Length: 1 to 128 characters. Exact match, regular expression match and wildcard match are supported. For exact match, the supported character set is: a-z A-Z 0-9 . - _ / = :. For regular expression match, the path must start with ~; ~ indicates a case-sensitive match and ~* indicates a case-insensitive match, and the supported character set is: a-z A-Z 0-9 . - _ / = ? ~ ^ * $ : ( ) [ ] + |. For wildcard match, * matches multiple characters and ? matches a single character, and the supported character set is: a-z A-Z 0-9 . - _ / = :.
    * `query_string_config` - Query string configuration.
    * `redirect_config` - Configuration of the redirect. Except for HttpCode, the other configurations cannot all use the default values.
    * `remove_header_config` - Configuration of the removed HTTP header.
    * `rewrite_config` - Configuration of the rewrite.
    * `source_ip_config` - Source IP match configuration, in CIDR format. IP address x.x.x.x/32, IP range x.x.x.x/24.
    * `tag_key` - Tag key.
    * `tag_value` - Tag value.
    * `target_group_config` - Configuration of the forwarding target group.
    * `type` - Type of the forwarding action. A forwarding action must contain one of TargetGroup, Redirect or FixedResponse, and it must be placed last in the execution order. Valid values: TargetGroup (forward to target group), Redirect (redirect), FixedResponse (return fixed content), Rewrite (rewrite), InsertHeader (insert HTTP header), RemoveHeader (remove HTTP header), Cors (CORS).
    * `type` - Type of the forwarding condition. Valid values: Host (host), Path (path), Header (HTTP header field), QueryString (HTTP query string), Method (request method), Cookie (Cookie), SourceIp (source IP).
  * `actions` - List of forwarding rule actions.
  * `conditions` - List of forwarding rule conditions.
  * `create_time` - Creation time.
  * `direction` - Direction of the forwarding rule. Request: the request direction from the client to the load balancer; Response: the response direction from the backend server to the load balancer.
  * `modify_time` - Last modification time.
  * `priority` - Priority. A smaller value indicates a higher priority. Value range: 1 to 10000.
  * `rule_id` - Forwarding rule ID, in the format of rule- followed by 8 alphanumeric characters.
  * `rule_name` - Forwarding rule name.
  * `status` - Forwarding rule status. Provisioning: being created; Active: running; Configuring: being configured.
  * `tags` - List of tags.
* `id` - ID of the data source, a random token.
* `rules` - List of forwarding rules.


