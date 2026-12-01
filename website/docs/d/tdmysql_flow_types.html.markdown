---
subcategory: "TDSQL Boundless(tdmysql)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tdmysql_flow_types"
sidebar_current: "docs-tencentcloud-data_source-tdmysql_flow_types"
description: |-
  Use this data source to query the list of TDSQL Boundless task flow types, which can be used for frontend dropdown filtering.
---

# tencentcloud_tdmysql_flow_types

Use this data source to query the list of TDSQL Boundless task flow types, which can be used for frontend dropdown filtering.

## Example Usage

```hcl
data "tencentcloud_tdmysql_flow_types" "example" {}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `flow_desc` - Chinese description of the task flow type. Note: this field may return null, indicating that no valid value is obtained.
  * `flow_name` - Task flow type name, which can be used to filter the FlowName output of DescribeFlows. Note: this field may return null, indicating that no valid value is obtained.
* `flow_types` - Task flow type list, used for frontend dropdown filtering.
* `id` - ID of the data source, a random token.


