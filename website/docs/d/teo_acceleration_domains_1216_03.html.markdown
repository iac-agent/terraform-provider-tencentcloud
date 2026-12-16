---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_acceleration_domains_1216_03"
sidebar_current: "docs-tencentcloud-data_source-teo_acceleration_domains_1216_03"
description: |-
  Use this data source to query the list of acceleration domains.
---

# tencentcloud_teo_acceleration_domains_1216_03

Use this data source to query the list of acceleration domains.

## Example Usage

```hcl
data "tencentcloud_teo_acceleration_domains_1216_03" "example" {
  zone_id = "zone-12345"
  filters = [
    {
      name   = "domain-name"
      values = ["example.com"]
      fuzzy  = true
    },
  ]
  order     = "created_on"
  direction = "desc"
  match     = "all"
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) ID of the site to which the acceleration domain belongs.
* `direction` - (Optional, String) Sorting direction. If the field value is numeric, sort by numeric value; if the field value is text, sort by ASCII code. Valid values: asc: ascending order; desc: descending order. Defaults to asc if not filled in.
* `filters` - (Optional, List) Filter conditions. The upper limit of Filters.Values is 20. When this parameter is not filled in, all domain information under the current zone-id is returned. The detailed filter conditions are as follows: domain-name: filter by acceleration domain; origin-type: filter by origin type; origin: filter by primary origin address; backup-origin: filter by backup origin address; domain-cname: filter by CNAME; share-cname: filter by shared CNAME.
* `match` - (Optional, String) Match mode. Valid values: all: return acceleration domains matching all query conditions; any: return acceleration domains matching any query condition. Defaults to all if not filled in.
* `order` - (Optional, String) Sort the returned results by this field. Valid values: created_on: acceleration domain creation time; domain-name: acceleration domain. If not filled in, the returned results are sorted by domain-name by default.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter value of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `acceleration_domains` - Information of all acceleration domains that meet the query conditions.
  * `certificate` - Acceleration domain certificate information. Note: this field may return null, indicating that no valid value can be obtained.
    * `client_cert_info` - In the edge mutual authentication scenario, this field is the client CA certificate, deployed in EO nodes to authenticate client certificates.
      * `cert_infos` - Mutual authentication certificate list. Note: When MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
        * `alias` - Certificate alias.
        * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
        * `deploy_time` - Certificate deployment time.
        * `expire_time` - Certificate expiration time.
        * `sign_algo` - Signature algorithm.
        * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
        * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
      * `switch` - Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.
    * `list` - Server certificate list; related certificates are deployed on the EO ingress side. Note: this field may return null, indicating that no valid value can be obtained.
      * `alias` - Certificate alias.
      * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
      * `deploy_time` - Certificate deployment time.
      * `expire_time` - Certificate expiration time.
      * `sign_algo` - Signature algorithm.
      * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
      * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
    * `mode` - Mode for configuring the server certificate. Valid values: disable: do not configure a server certificate; eofreecert: apply for and deploy a free certificate through automatic verification. For details about the verification methods, see [Verification Methods Supported by Free Certificate Application](https://cloud.tencent.com/document/product/1552/90437). In NS or DNSPod hosted access mode, only automatic verification is supported for free certificate application. When free certificate application fails, certificate deployment will fail; you can obtain the failure reason through the [Check Free Certificate Application Result](https://cloud.tencent.com/document/product/1552/124806) API; eofreecert_manual: deploy a free certificate applied through DNS delegation verification or file verification. Before deploying the free certificate, you need to trigger the [Apply for Free Certificate](https://cloud.tencent.com/document/product/1552/124807) API to apply for a free certificate. After the free certificate application succeeds, you can deploy the free certificate through this enum value. Note: When deploying a free certificate, you need to ensure that a successfully applied free certificate already exists. You can check whether a successfully applied free certificate exists through the [Check Free Certificate Application Result](https://cloud.tencent.com/document/product/1552/124806) API; sslcert: configure an SSL managed server certificate.
    * `upstream_cert_info` - Used to respectively enable/disable origin mutual authentication and origin certificate verification. The origin mutual authentication certificate is carried by EO when going back to the origin, and the origin can choose to verify this certificate to ensure that the request comes from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used by EO nodes to verify whether the origin certificate is trusted.
      * `upstream_certificate_verify` - In the origin certificate verification scenario, this field is the CA certificate used by EO nodes to verify the origin certificate when going back to the origin, deployed in EO nodes for EO nodes to authenticate the server certificate. When used as an input parameter, not filling it in means keeping the original configuration.
        * `custom_ca_certs` - List of specified trusted CA certificates; the origin certificate must be issued by this CA to pass verification. Note: This parameter is required only when VerificationMode is custom_ca. When used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `alias` - Certificate alias.
          * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Certificate deployment time.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
        * `verification_mode` - Origin certificate verification mode. Valid values: disable: disable origin certificate verification; custom_ca: use the specified trusted CA certificate for verification.
      * `upstream_mutual_tls` - In the origin mutual authentication scenario, this field is the certificate carried by EO nodes when going back to the origin (only the public key and private key are required), deployed in EO nodes for origin authentication of EO nodes. When used as an input parameter, not filling it in means keeping the original configuration.
        * `cert_infos` - Mutual authentication certificate list. Note: When MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `alias` - Certificate alias.
          * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Certificate deployment time.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
        * `switch` - Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.
  * `cname` - CNAME address.
  * `compliance_restrictions` - List of regional access restrictions caused by compliance issues of the domain.
    * `reason` - Reason for issuing the access restriction. Enum values: ICP_RECORD_REQUIRED: ICP filing not completed; GOVERNMENT_ORDER: government order.
    * `region` - Specific country/region code of the restricted access region, using the "ISO 3166 country/region code standard". Parameter format: see link: https://www.iso.org/iso-3166-country-codes.html.
  * `created_on` - Creation time.
  * `domain_name` - Acceleration domain name.
  * `domain_status` - Acceleration domain status. Enum values: online: effective; process: deploying; offline: disabled; init: not effective, site pending activation.
  * `http_origin_port` - HTTP origin port. Note: this field may return null, indicating that no valid value can be obtained.
  * `https_origin_port` - HTTPS origin port. Note: this field may return null, indicating that no valid value can be obtained.
  * `identification_status` - Acceleration domain ownership verification status. Valid values: pending: pending verification; finished: verification completed. Note: this field may return null, indicating that no valid value can be obtained.
  * `ipv6_status` - IPv6 status. Valid values: follow: follow the site IPv6 configuration; on: enabled; off: disabled. Note: this field may return null, indicating that no valid value can be obtained.
  * `modified_on` - Modification time.
  * `origin_detail` - Origin information. Note: this field may return null, indicating that no valid value can be obtained.
    * `back_origin_group_name` - Backup origin group name. This parameter takes effect only when OriginType = ORIGIN_GROUP and a backup origin group is configured.
    * `backup_origin` - Backup origin group ID. This parameter takes effect only when OriginType = ORIGIN_GROUP and a backup origin group is configured.
    * `host_header` - Currently configured origin HOST header.
    * `origin` - Origin address, which is divided into the following cases according to the value of OriginType: when OriginType = IP_DOMAIN, this parameter is an IPv4, IPv6 address or domain name; when OriginType = COS, this parameter is the access domain name of the COS bucket; when OriginType = AWS_S3, this parameter is the access domain name of the S3 bucket; when OriginType = ORIGIN_GROUP, this parameter is the origin group ID; if an origin group of another site is referenced, the format is {origin group ID}@{ZoneID}. For example: og-testorigin@zone-38moq1z10wwwy; when OriginType = VOD, this parameter is the Cloud Video on Demand application ID; when OriginType = LB, this parameter is the load balancer instance ID, and this feature is currently only available to the allowlist; if a load balancer of another site is referenced, the format is {load balancer ID}@{ZoneID}. For example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy; when OriginType = SPACE, this parameter is the origin uninstallation space ID, and this feature is currently only available to the allowlist.
    * `origin_group_name` - Primary origin group name. This parameter returns a value when OriginType = ORIGIN_GROUP.
    * `origin_type` - Origin type. Valid values: IP_DOMAIN: IPv4, IPv6 or domain name type origin; COS: Tencent Cloud COS object storage origin; AWS_S3: AWS S3 object storage origin; ORIGIN_GROUP: origin group type origin; VOD: Cloud Video on Demand; SPACE: origin uninstallation, currently only available to the allowlist; LB: load balancing, currently only available to the allowlist.
    * `private_access` - Specifies whether to allow access to private object storage origins. This parameter takes effect only when OriginType = COS or AWS_S3. Valid values: on: use private authentication; off: do not use private authentication. Defaults to off if not filled in.
    * `private_parameters` - Parameters used for private authentication. This parameter takes effect only when OriginType = COS or AWS_S3 and PrivateAccess = on. Note: this field may return null, indicating that no valid value can be obtained.
      * `name` - Private authentication parameter name. Valid values: AccessKeyId: authentication parameter Access Key ID; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: authentication version, v2 or v4; Region: bucket region.
      * `value` - Private authentication parameter value.
    * `vod_bucket_id` - Cloud Video on Demand bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: storage ID of the bucket under the Cloud Video on Demand professional application.
    * `vod_origin_scope` - Cloud Video on Demand origin scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the Cloud Video on Demand application corresponding to the current origin, default value is all; bucket: files in a specified bucket under the Cloud Video on Demand application corresponding to the current origin. Use the parameter VodBucketId to specify the bucket.
    * `vodeo_bucket_id` - MO bucket ID. Required when the distribution range (DistributionRange) is bucket (Bucket).
    * `vodeo_distribution_range` - MO distribution range. Valid values: All: all; Bucket: bucket.
    * `vodeo_sub_app_id` - MO sub-application ID.
  * `origin_protocol` - Origin protocol. Valid values: FOLLOW: protocol follow; HTTP: HTTP origin; HTTPS: HTTPS origin. Note: this field may return null, indicating that no valid value can be obtained.
  * `ownership_verification` - When the acceleration domain needs ownership verification before it can continue to provide services, this object carries the information required by the corresponding verification method. Note: this field may return null, indicating that no valid value can be obtained.
    * `dns_verification` - Information required for DNS resolution verification when accessing via CNAME or without a domain. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `record_type` - Record type.
      * `record_value` - Record value.
      * `subdomain` - Host record.
    * `file_verification` - Information required for file verification when accessing via CNAME or without a domain. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `content` - Content of the verification file. The content of this field needs to be filled into the txt file returned by the Path field.
      * `path` - The EdgeOne backend server will obtain the verification file in the format http://{Host}{URL Path} (for example http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current acceleration domain.
    * `ns_verification` - Information required for switching DNS servers when accessing via NS. For details, see [Modify DNS Servers](https://cloud.tencent.com/document/product/1552/90452). Note: this field may return null, indicating that no valid value can be obtained.
      * `name_servers` - DNS server addresses assigned to the user when accessing via NS; the domain's NameServer needs to be switched to this address.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


