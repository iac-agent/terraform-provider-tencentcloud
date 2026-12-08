---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_inference_domain"
sidebar_current: "docs-tencentcloud-resource-teo_inference_domain"
description: |-
  Provides a resource to create a TEO inference domain
---

# tencentcloud_teo_inference_domain

Provides a resource to create a TEO inference domain

## Example Usage

```hcl
resource "tencentcloud_teo_inference_domain" "example" {
  zone_id     = "zone-3v0yhgt4m1z9"
  service_id  = "inf-vs06pb1cdz61"
  domain      = "test-ai.eo.cn"
  auth_switch = "On"
}
```

## Argument Reference

The following arguments are supported:

* `domain` - (Required, String, ForceNew) Inference service domain.
* `service_id` - (Required, String, ForceNew) Inference service ID.
* `zone_id` - (Required, String, ForceNew) Zone ID.
* `auth_switch` - (Optional, String) Inference task request authentication switch. Valid values: `Off`, `On`. Default value: `On`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `cname` - CNAME address.
* `create_time` - Creation time.
* `status` - Domain status. Valid values: `Online`, `Process`, `Offline`, `Init`, `Forbidden`.
* `update_time` - Modification time.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create: [CreateInferenceDomain](https://www.tencentcloud.com/document/api/1145/86372)
* Read: [DescribeInferenceDomains](https://www.tencentcloud.com/document/api/1145/86371)
* Update: [CreateInferenceDomain](https://www.tencentcloud.com/document/api/1145/86372)
* Delete: [OperateInferenceDomain](https://www.tencentcloud.com/document/api/1145/86370)

## Import

teo inference domain can be imported using the id, e.g.

```hcl
terraform import tencentcloud_teo_inference_domain.example zone-3v0yhgt4m1z9#inf-vs06pb1cdz61#test-ai.eo.cn
```

