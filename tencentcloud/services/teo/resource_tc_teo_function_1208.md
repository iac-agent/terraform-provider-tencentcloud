Provides a resource to manage a TEO edge function.

Example Usage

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

Import

TEO function can be imported using the composite id `zone_id#function_id`, e.g.

```
terraform import tencentcloud_teo_function_1208.example zone-3hzk0ndvnnyp#ef-1a2b3c4d
```
