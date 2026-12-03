---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_function_1203"
sidebar_current: "docs-tencentcloud-resource-teo_function_1203"
description: |-
  Provides a resource to manage an EdgeOne edge function.
---

# tencentcloud_teo_function_1203

Provides a resource to manage an EdgeOne edge function.

## Example Usage

```hcl
resource "tencentcloud_teo_function_1203" "example" {
  zone_id = "zone-2qtuhspy7cr6"
  name    = "tf-example-function"
  content = <<-EOT
    addEventListener('fetch', event => {
      const response = new Response('Hello World!!');
      event.respondWith(response);
    });
  EOT
  remark  = "created by terraform"
}
```

## Argument Reference

The following arguments are supported:

* `content` - (Required, String) Function content. Currently only JavaScript code is supported, with a maximum size of 5 MB.
* `name` - (Required, String) Function name. It can only contain lowercase letters, digits and hyphens, must start and end with a digit or a letter, and supports a maximum of 30 characters. It cannot be modified after creation.
* `zone_id` - (Required, String) Site ID.
* `remark` - (Optional, String) Function description, with a maximum of 60 characters.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `function_id` - Function ID.
* `id` - ID of the resource, in the form `zone_id#function_id`.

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

EdgeOne edge function can be imported using the composite id zone_id#function_id, e.g.

```
terraform import tencentcloud_teo_function_1203.example zone-2qtuhspy7cr6#ef-2vc5oe9mzqhm
```

