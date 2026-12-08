---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_function_1208"
sidebar_current: "docs-tencentcloud-resource-teo_function_1208"
description: |-
  Provides a resource to manage a TEO edge function.
---

# tencentcloud_teo_function_1208

Provides a resource to manage a TEO edge function.

## Example Usage

```hcl
resource "tencentcloud_teo_function_1208" "example" {
  zone_id = "zone-3hzk0ndvnnyp"
  name    = "tf-example-function"
  content = "addEventListener('fetch', event => { event.respondWith(new Response('hello world')) })"
  remark  = "created by terraform"

  timeouts {
    create = "10m"
    update = "10m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `content` - (Required, String) Function content. Currently only JavaScript code is supported, with a maximum size of 5MB.
* `name` - (Required, String) Function name. It can only contain lowercase letters, numbers and hyphens, must start and end with a letter or a number, and supports a maximum of 30 characters.
* `zone_id` - (Required, String) Zone ID.
* `remark` - (Optional, String) Function description, supporting a maximum of 60 characters. If not specified, the original configuration is kept.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `zone_id#function_id`.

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

TEO function can be imported using the composite id `zone_id#function_id`, e.g.

```
terraform import tencentcloud_teo_function_1208.example zone-3hzk0ndvnnyp#ef-1a2b3c4d
```

