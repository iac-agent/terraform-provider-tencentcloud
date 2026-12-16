---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_inference_domains_1216_02"
sidebar_current: "docs-tencentcloud-data_source-teo_inference_domains_1216_02"
description: |-
  Use this data source to query the list of inference service domains.
---

# tencentcloud_teo_inference_domains_1216_02

Use this data source to query the list of inference service domains.

## Example Usage

```hcl
data "tencentcloud_teo_inference_domains_1216_02" "example" {
  zone_id    = "zone-2qtuhspy7cr6"
  service_id = "inference-svc-12345"
}
```

## Argument Reference

The following arguments are supported:

* `service_id` - (Required, String) Inference service ID.
* `zone_id` - (Required, String) Zone ID.
* `sort_by` - (Optional, String) Sort field. Valid values: CreateTime (domain creation time); UpdateTime (domain modification time). Default value: CreateTime.
* `sort_order` - (Optional, String) Sort order. Valid values: Asc (ascending); Desc (descending). Default value: Desc.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `domains` - Inference service domain list.
  * `auth_switch` - Inference task request authentication switch. Valid values: Off (disable authentication); On (enable authentication). Default value: On.
  * `certificate` - Domain certificate information. To apply for a free certificate, refer to the ApplyFreeCertificate API; to check the free certificate application result, refer to the CheckFreeCertificateVerification API; to configure the domain certificate, refer to the ModifyHostsCertificate API.
    * `apply_type` - Application type. Valid values: apply (managed by EdgeOne); none (not managed by EdgeOne). If not specified, the default value is none. Note: this field may return null, indicating that no valid value can be obtained.
    * `host` - Domain. Note: this field may return null, indicating that no valid value can be obtained.
    * `host_cert_info` - Server certificate configuration. Note: this field may return null, indicating that no valid value can be obtained.
      * `alias` - Certificate remark name. Note: this field may return null, indicating that no valid value can be obtained.
      * `cert_id` - Server certificate ID. Note: this field may return null, indicating that no valid value can be obtained.
      * `deploy_time` - Certificate deployment time. Note: this field may return null, indicating that no valid value can be obtained.
      * `expire_time` - Certificate expiration time. Note: this field may return null, indicating that no valid value can be obtained.
      * `sign_algo` - Signature algorithm. Note: this field may return null, indicating that no valid value can be obtained.
      * `status` - Certificate status. Valid values: deployed (deployed); processing (deploying); applying (applying); failed (application failed); issued (binding failed). Note: this field may return null, indicating that no valid value can be obtained.
      * `type` - Certificate type. Valid values: default (default certificate); upload (user uploaded); managed (Tencent Cloud managed). Note: this field may return null, indicating that no valid value can be obtained.
    * `mode` - Certificate configuration mode. Valid values: disable (do not configure certificate); eofreecert (configure EdgeOne free certificate); sslcert (configure SSL certificate);.
  * `cname` - CNAME address. To check the CNAME configuration status of the domain, refer to the CheckCnameStatus API.
  * `create_time` - Creation time.
  * `domain` - Domain name.
  * `ownership_verification` - When the domain needs ownership verification before it can continue to provide services, this object carries the information required by the corresponding verification method. To verify ownership, refer to the VerifyOwnership API.
    * `dns_verification` - Information required when using DNS resolution verification for CNAME or no-domain access. For details, refer to Site/Domain Ownership Verification. Note: this field may return null, indicating that no valid value can be obtained.
      * `record_type` - Record type.
      * `record_value` - Record value.
      * `subdomain` - Host record.
    * `file_verification` - Information required when using file verification for CNAME or no-domain access. For details, refer to Site/Domain Ownership Verification. Note: this field may return null, indicating that no valid value can be obtained.
      * `content` - Content of the verification file. The content of this field needs to be filled into the txt file returned by the Path field.
      * `path` - The EdgeOne backend server will obtain the file verification information in the format of http://{Host}{URL Path} (for example http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current acceleration domain.
    * `ns_verification` - Information required for NS access and switching DNS servers. For details, refer to Modify DNS Servers. Note: this field may return null, indicating that no valid value can be obtained.
      * `name_servers` - DNS server addresses assigned to the user for NS access; the domain's NameServer needs to be switched to this address.
  * `status` - Domain status. Valid values: Online (effective); Process (deploying); Offline (disabled); Init (not effective, waiting for site activation); Forbidden (domain is forbidden).
  * `update_time` - Modification time.
* `id` - ID of the data source, a random token.


