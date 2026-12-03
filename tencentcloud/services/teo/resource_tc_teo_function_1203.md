Provides a resource to manage an EdgeOne edge function.

Example Usage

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

Import

EdgeOne edge function can be imported using the composite id zone_id#function_id, e.g.

```
terraform import tencentcloud_teo_function_1203.example zone-2qtuhspy7cr6#ef-2vc5oe9mzqhm
```
