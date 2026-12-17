---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_function_1217_01"
sidebar_current: "docs-tencentcloud-resource-teo_function_1217_01"
description: |-
  Provides a resource to manage an EdgeOne function.
---

# tencentcloud_teo_function_1217_01

Provides a resource to manage an EdgeOne function.

## Example Usage

```hcl
resource "tencentcloud_teo_function_1217_01" "example" {
  zone_id = "zone-12345"
  name    = "tf-example-function"
  content = "addEventListener('fetch', e => { e.respondWith(new Response('hello')); });"
  remark  = "created by terraform"
}
```

## Argument Reference

The following arguments are supported:

* `content` - (Required, String) Function content, which currently only supports JavaScript code. Its maximum size is 5 MB.
* `name` - (Required, String) Function name, which can contain up to 30 characters, including lowercase letters, digits, and hyphens. It should start and end with a digit or a letter.
* `zone_id` - (Required, String) Zone ID.
* `remark` - (Optional, String) Function description, which can contain up to 60 characters.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `function_id` - Function ID.
* `id` - ID of the resource, in the format `zone_id#function_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateFunction](https://www.tencentcloud.com/document/api/1145/64815)
  - [DescribeFunctions](https://www.tencentcloud.com/document/api/1145/64809)
* Read: [DescribeFunctions](https://www.tencentcloud.com/document/api/1145/64809)
* Update:
  - [DescribeFunctions](https://www.tencentcloud.com/document/api/1145/64809)
  - [ModifyFunction](https://www.tencentcloud.com/document/api/1145/64807)
* Delete: [DeleteFunction](https://www.tencentcloud.com/document/api/1145/64813)

## Import

TEO function 1217 01 can be imported using the composite id `zone_id#function_id`, e.g.

```
terraform import tencentcloud_teo_function_1217_01.example zone-12345#ef-12345
```

