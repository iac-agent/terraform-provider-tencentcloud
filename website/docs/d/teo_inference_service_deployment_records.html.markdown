---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_inference_service_deployment_records"
sidebar_current: "docs-tencentcloud-datasource-teo_inference_service_deployment_records"
description: |-
  Use this data source to query detailed information of teo inference service deployment records
---

# tencentcloud_teo_inference_service_deployment_records

Use this data source to query detailed information of teo inference service deployment records

## Example Usage

```hcl
data "tencentcloud_teo_inference_service_deployment_records" "example" {
  zone_id    = "zone-2qtuhspy7cr6"
  service_id = "svc-2quhspyeq8r6"
}
```

## Argument Reference

The following arguments are supported:

* `service_id` - (Required, String) Inference service ID.
* `zone_id` - (Required, String) Zone ID.
* `limit` - (Optional, Int) Number of records returned. Default value: 20, maximum value: 100.
* `offset` - (Optional, Int) Pagination offset. Default value: 0.
* `result_output_file` - (Optional, String) Used to save results.
* `sort_by` - (Optional, String) Sort field. Valid values: `create-time` (deployment creation time). Default value: `create-time`.
* `sort_order` - (Optional, String) Sort order. Valid values: `asc` (ascending), `desc` (descending). Default value: `desc`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `record_set` - Inference service deployment history list.
  * `active_status` - Whether this deployment configuration is the currently effective configuration. Valid values: `active` (currently effective configuration), `inactive` (historical version or abnormal version configuration).
  * `create_time` - The time when the deployment was initiated, using the [ISO date format](https://cloud.tencent.com/document/product/266/11732#I).
  * `duration` - Deployment duration, in seconds.
  * `inference_service_config` - The configuration of this inference service deployment.
    * `affinity_config` - The affinity configuration of the inference service.
      * `affinity_mode` - The affinity mode of the inference service. Valid values: `SessionId` (achieve affinity based on the session ID). Default value: `SessionId`.
      * `session_id_affinity_config` - The session affinity configuration of the inference service. Required when `affinity_mode` is `SessionId`.
        * `header_name` - The name of the request header used to pass the session ID. Required when `source` is `Header`. If not specified, defaults to `EO-Infer-Session-Id`. Input restriction: the length is 1 to 64 characters, only letters, digits and hyphens are supported. Default value: `EO-Infer-Session-Id`.
        * `source` - The location where the session ID parameter is passed. If not specified, defaults to `Header`. Valid values: `Header` (pass parameters in the request header). Default value: `Header`.
      * `switch` - The master switch of inference service affinity. Valid values: `On` (enable inference service affinity), `Off` (disable inference service affinity).
    * `containers` - The container configuration of the inference service.
      * `environment_variables` - Environment variables at the container runtime. Supports up to 50 variables.
        * `key` - Variable name. Only uppercase/lowercase letters, digits and underscores are allowed, and it must start with a letter or underscore. The length limit is 64 characters.
        * `value` - Variable value. Supports any visible characters such as letters, digits and symbols. The length limit is 2048 characters.
      * `image_type` - Image type. Valid values: `TCR` (image of Tencent Cloud Container Registry).
      * `startup_command` - The command executed when the container starts. If not specified, the Entrypoint/CMD of the image is used by default. Supports up to 1024 characters.
      * `tcr_repository_config` - TCR image repository information. Required when `image_type` is `TCR`. Note: This field may return null, indicating that no valid value can be obtained.
        * `image` - Image address.
        * `region_name` - Region name.
        * `registry_id` - Image repository instance ID. Required when `tcr_type` is `Enterprise`.
        * `tcr_type` - TCR service type. Valid values: `Personal` (personal edition), `Enterprise` (enterprise edition).
    * `listen_port` - The port that the model service needs to listen on.
    * `request_paths` - The list of request paths of the inference service.
    * `resource_config` - The resource configuration of the inference service.
      * `auto_scaling_config` - The auto scaling configuration of the inference service. Required when `scaling_mode` is `Auto`. Note: This field may return null, indicating that no valid value can be obtained.
        * `min_instance_count` - The minimum number of instances. When scaling policies are configured and are within the validity period, this field will not take effect.
        * `scaling_policies` - The list of scaling policies. Supports up to 5 policies.
          * `policy_name` - Policy name. The length limit is 1 to 30 characters. Policy names must be unique within the same service.
          * `policy_type` - Policy type, which cannot be modified after creation. Valid values: `ScheduledScaling` (scheduled scaling).
          * `scheduled_scaling_policy` - Scheduled scaling configuration. Required when `policy_type` is `ScheduledScaling`.
            * `effective_range` - The validity period range, used to describe whether the scheduled scaling policy is valid for the long term or only within the specified date range.
              * `effective_type` - The validity period type. Valid values: `LongTerm` (valid for the long term), `Custom` (custom start and end dates).
              * `end_date` - The end date of the validity period. Required when `effective_type` is `Custom` and must not be earlier than `start_date`; not passed when `effective_type` is `LongTerm`.
              * `start_date` - The start date of the validity period. Required when `effective_type` is `Custom`; not passed when `effective_type` is `LongTerm`.
            * `scheduled_actions` - The list of scheduled scaling actions. Fill in at least 1, supports up to 10.
              * `cron_expression` - A Cron expression used to describe the trigger time of the scheduled scaling action. It adopts the 5-field standard Cron format: minute hour day-of-month month day-of-week. Second fields and year fields are not supported.
              * `min_instance_count` - After hitting the scheduled scaling action, the minimum number of instances that the inference service needs to adjust to. If multiple scheduled scaling actions are hit within the same evaluation window, the largest `min_instance_count` among them is used.
            * `time_zone` - The time zone, identified using an [IANA time zone](https://www.iana.org/time-zones), such as UTC, Asia/Shanghai, America/New_York, Europe/London, Asia/Kolkata, used for the trigger times in `scheduled_actions`. If not passed, UTC is used by default.
      * `concurrency` - The concurrency of a single instance. Default value: 1.
      * `hardware_config` - The hardware configuration of the inference service.
        * `cpu_num` - The number of CPU cores allocated to a single instance of the inference service. Currently only integer values are supported. If not filled in, the default `CPUNum` value corresponding to the selected `hardware_spec_id` specification is used.
        * `disk_size` - The temporary disk size allocated to a single instance of the inference service. Unit: MB. If not filled in, the default `DiskSize` value corresponding to the selected `hardware_spec_id` specification is used; if filled in, it must be an integer multiple of `1024`.
        * `gpu_num` - The number of GPU cards allocated to a single instance of the inference service. Currently only integer values are supported, and it must be one of the optional values in `AllowedGPUNums` corresponding to the `hardware_spec_id` specification. If not filled in, the default `GPUNum` value corresponding to the selected `hardware_spec_id` specification is used.
        * `mem_size` - The memory size allocated to a single instance of the inference service. Unit: MB. If not filled in, the default `MemSize` value corresponding to the selected `hardware_spec_id` specification is used; if filled in, it must be an integer multiple of `1024`.
      * `hardware_spec_id` - The unique identifier ID of the hardware specification, which can be obtained through the `DescribeInferenceHardwareSpecifications` API for the hardware specifications supported by the current zone. By default, the system configures the resources required by the inference service according to the hardware specification corresponding to the selected `hardware_spec_id`; if adjustment is needed, it can be customized via `hardware_config`.
      * `hardware_spec` - Hardware specification identifier. Deprecated, refer to using `hardware_spec_id`.
      * `manual_instance_config` - The manually set instance configuration of the inference service. Required when `scaling_mode` is `Manual`. Note: This field may return null, indicating that no valid value can be obtained.
        * `fixed_instance_count` - The fixed number of instances.
      * `scaling_mode` - The way of scaling out/in. Valid values: `Auto` (automatically adjust the number of instances according to request volume), `Manual` (manually set a fixed number of instances).
  * `operation` - Deployment operation type. Valid values: `create` (creation), `update` (update), `resume` (enable), `stop` (disable).
  * `record_id` - Deployment record ID.
  * `status` - Deployment status. Valid values: `processing` (deploying), `succeeded` (deployment succeeded), `failed` (deployment failed).

## API Reference

This data source queries the following TencentCloud APIs:

* Read: [DescribeInferenceServiceDeploymentRecords](https://www.tencentcloud.com/document/api/1145/82036)

