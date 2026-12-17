Provides a resource to manage a TEO function.

Example Usage

```hcl
resource "tencentcloud_teo_function_1217_02" "example" {
  zone_id = "zone-2qtuhspy7cr6"
  name    = "test-function"
  content = "addEventListener('fetch', e => { const response = new Response('Hello World!'); e.respondWith(response); });"
  remark  = "test function"
}
```

Import

TEO function can be imported using the composite id `zone_id#function_id`, e.g.

```
terraform import tencentcloud_teo_function_1217_02.example zone-2qtuhspy7cr6#ef-jjhvk7ec
```
