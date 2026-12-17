Provides a resource to manage an EdgeOne function.

Example Usage

```hcl
resource "tencentcloud_teo_function_1217_01" "example" {
  zone_id = "zone-12345"
  name    = "tf-example-function"
  content = "addEventListener('fetch', e => { e.respondWith(new Response('hello')); });"
  remark  = "created by terraform"
}
```

Import

TEO function 1217 01 can be imported using the composite id `zone_id#function_id`, e.g.

```
terraform import tencentcloud_teo_function_1217_01.example zone-12345#ef-12345
```
