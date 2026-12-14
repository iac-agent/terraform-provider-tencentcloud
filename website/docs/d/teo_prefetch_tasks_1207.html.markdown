---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_prefetch_tasks_1207"
sidebar_current: "docs-tencentcloud-data_source-teo_prefetch_tasks_1207"
description: |-
  Use this data source to query the list of TEO prefetch tasks.
---

# tencentcloud_teo_prefetch_tasks_1207

Use this data source to query the list of TEO prefetch tasks.

## Example Usage

```hcl
data "tencentcloud_teo_prefetch_tasks_1207" "example" {
  zone_id    = "zone-2qtuhspy7cr6"
  start_time = "2024-01-01T00:00:00+08:00"
  end_time   = "2024-01-02T00:00:00+08:00"

  filters = [
    {
      name   = "statuses"
      values = ["success"]
      fuzzy  = false
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `end_time` - (Optional, String) Query end time. Either the time or job-id is required.
* `filters` - (Optional, List) Filter conditions. The maximum value of Filters.Values is 20. Detailed filter conditions: job-id (filter by task ID, of the form 1379afjk91u32h; multiple values and fuzzy query are not supported), target (filter by target resource information, of the form http://www.qq.com/1.txt; multiple values and fuzzy query are not supported), domains (filter by domain name, of the form www.qq.com; fuzzy query is not supported), statuses (filter by task status; fuzzy query is not supported. Valid values: processing (processing), success (success), failed (failed), timeout (timeout), canceled (canceled), invalid (invalid, that is, the origin responds with a non-2xx status code, please check the origin service)).
* `start_time` - (Optional, String) Query start time. Either the time or job-id is required.
* `zone_id` - (Optional, String) Site ID. This parameter will change from optional to required after May 30, 2024, see the announcement: Tencent Cloud EdgeOne API change notice.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.
* `name` - (Optional, String) Field to be filtered.
* `values` - (Optional, List) Value of the field to be filtered.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `tasks` - Task result list.
  * `create_time` - Task creation time.
  * `fail_message` - Description of the failure reason of the cache purge or prefetch.
  * `fail_type` - Failure type of the purge or prefetch. Valid values: taskFailed (task failed), quotaExceeded (quota exceeded), downloadManifestFailed (failed to download the manifest file), accessDenied (access denied), originPullFailed (origin pull failed).
  * `job_id` - Task ID.
  * `method` - Node cache purge method. Valid values: invalidate (mark as expired, the origin verification is triggered when a user requests the resource, that is, an HTTP conditional request carrying the If-None-Match and If-Modified-Since headers is sent. If the origin responds with 200, the node pulls the new resource from the origin and updates the cache; if the origin responds with 304, the node does not update the cache), delete (directly delete the node cache, and the resource is pulled from the origin when a user requests it).
  * `status` - Status. Valid values: processing (processing), success (success), failed (failed), timeout (timeout), canceled (canceled).
  * `target` - Resource.
  * `type` - Task type.
  * `update_time` - Task completion time.


