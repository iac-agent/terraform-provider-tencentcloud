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
  zone_id = "zone-2qtuhspy7cr6"
  filters = [
    {
      name   = "domain-name"
      values = ["www.example.com"]
      fuzzy  = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) ID of the site to which the acceleration domain belongs.
* `direction` - (Optional, String) Sorting direction. If the field value is numeric, sort by numeric size; if the field value is text, sort by ASCII code size. Valid values: asc: ascending order; desc: descending order. The default value asc is used if not filled in.
* `filters` - (Optional, List) Filter conditions. The maximum value of Filters.Values is 20. If this parameter is not filled in, all domain information under the current zone-id is returned. Detailed filter conditions: domain-name: filter by acceleration domain name; origin-type: filter by origin type; origin: filter by primary origin address; backup-origin: filter by secondary origin address; domain-cname: filter by CNAME; share-cname: filter by shared CNAME.
* `match` - (Optional, String) Matching mode. Valid values: all: return acceleration domains matching all query conditions; any: return acceleration domains matching any query condition. The default value is all when not filled in.
* `order` - (Optional, String) Sort the returned results by this field. Valid values: created_on: acceleration domain creation time; domain-name: acceleration domain. If not filled in, the returned results are sorted by domain-name by default.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter values of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `acceleration_domains` - Information of all acceleration domains that meet the query conditions.
  * `certificate` - Acceleration domain certificate information. Note: this field may return null, indicating that no valid value can be obtained.
    * `client_cert_info` - In the edge mutual authentication scenario, this field is the client CA certificate, deployed in EO nodes and used by EO nodes to authenticate client certificates.
      * `cert_infos` - Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
        * `alias` - Certificate alias.
        * `cert_id` - Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
        * `deploy_time` - Certificate deployment time.
        * `expire_time` - Certificate expiration time.
        * `sign_algo` - Signature algorithm.
        * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
        * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
      * `switch` - Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.
    * `list` - Server certificate list. Related certificates are deployed on the EO entry side. Note: this field may return null, indicating that no valid value can be obtained.
      * `alias` - Certificate alias.
      * `cert_id` - Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
      * `deploy_time` - Certificate deployment time.
      * `expire_time` - Certificate expiration time.
      * `sign_algo` - Signature algorithm.
      * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
      * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
    * `mode` - Mode of configuring the server certificate. Valid values: disable: do not configure a server certificate; eofreecert: apply for and deploy a free certificate through automatic verification. For details of the verification methods, see [Verification Methods Supported by Free Certificate Application](https://cloud.tencent.com/document/product/1552/90437). In NS or DNSPod hosted access mode, only automatic verification is supported for applying for a free certificate. If the free certificate application fails, the certificate deployment will fail. You can obtain the failure reason through the Check Free Certificate Application Result API. eofreecert_manual: deploy a free certificate applied for through DNS delegation verification or file verification. Before deploying the free certificate, you need to call the Apply for Free Certificate API to apply for a free certificate. After the free certificate is successfully applied for, you can deploy the free certificate with this enumeration value. Note: when deploying a free certificate, make sure that a successfully applied free certificate already exists. You can check whether a successfully applied free certificate exists through the Check Free Certificate Application Result API. sslcert: configure an SSL managed server certificate.
    * `upstream_cert_info` - Used to enable or disable upstream mutual authentication and origin certificate verification respectively. The certificate for upstream mutual authentication is carried by EO when pulling from the origin, and the origin can choose to verify this certificate to ensure that the request comes from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used by EO nodes to verify whether the origin certificate is trusted.
      * `upstream_certificate_verify` - In the origin certificate verification scenario, this field is the CA certificate used by EO nodes for verification when pulling from the origin, deployed in EO nodes and used by EO nodes to authenticate server certificates. When used as an input parameter, leaving it blank means keeping the original configuration.
        * `custom_ca_certs` - List of specified trusted CA certificates. The origin certificate needs to be issued by this CA to pass verification. Note: this parameter needs to be passed only when VerificationMode is custom_ca, specifying the trusted CA certificate information. When OriginCertificateVerify is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `alias` - Certificate alias.
          * `cert_id` - Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Certificate deployment time.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
        * `verification_mode` - Origin certificate verification mode. Valid values: disable: disable origin certificate verification; custom_ca: use the specified trusted CA certificate for verification.
      * `upstream_mutual_tls` - In the upstream mutual authentication scenario, this field is the certificate (including public key and private key) carried by EO nodes when pulling from the origin, deployed in EO nodes and used by the origin to authenticate EO nodes. When used as an input parameter, leaving it blank means keeping the original configuration.
        * `cert_infos` - Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `alias` - Certificate alias.
          * `cert_id` - Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Certificate deployment time.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
        * `switch` - Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.
  * `cname` - CNAME address.
  * `compliance_restrictions` - List of regional access restrictions generated for the domain due to compliance issues.
    * `reason` - Reason for issuing the access restriction. Enum values: ICP_RECORD_REQUIRED: ICP record not filed; GOVERNMENT_ORDER: government order.
    * `region` - Specific country/region code of the restricted area, using the ISO 3166 country/region code standard. Parameter format: see the link: https://www.iso.org/iso-3166-country-codes.html.
  * `created_on` - Creation time.
  * `domain_name` - Acceleration domain name.
  * `domain_status` - Acceleration domain status. Enum values: online: effective; process: deploying; offline: disabled; init: not effective, site pending activation.
  * `http_origin_port` - HTTP origin port. Note: this field may return null, indicating that no valid value can be obtained.
  * `https_origin_port` - HTTPS origin port. Note: this field may return null, indicating that no valid value can be obtained.
  * `identification_status` - Acceleration domain ownership verification status. Valid values: pending: pending verification; finished: verification completed. Note: this field may return null, indicating that no valid value can be obtained.
  * `ipv6_status` - IPv6 status. Valid values: follow: follow the site IPv6 configuration; on: enabled; off: disabled. Note: this field may return null, indicating that no valid value can be obtained.
  * `modified_on` - Modification time.
  * `origin_detail` - Origin information. Note: this field may return null, indicating that no valid value can be obtained.
    * `back_origin_group_name` - Secondary origin group name. This parameter takes effect only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.
    * `backup_origin` - Secondary origin group ID. This parameter takes effect only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.
    * `host_header` - Currently configured origin Host header.
    * `origin` - Origin address, which varies according to the value of OriginType: when OriginType = IP_DOMAIN, this parameter is an IPv4 address, IPv6 address or domain name; when OriginType = COS, this parameter is the access domain name of the COS bucket; when OriginType = AWS_S3, this parameter is the access domain name of the S3 bucket; when OriginType = ORIGIN_GROUP, this parameter is the origin group ID; if an origin group of another site is referenced, the format is {origin group ID}@{ZoneID}, for example: og-testorigin@zone-38moq1z10wwwy; when OriginType = VOD, fill in the VOD application ID; when OriginType = LB, fill in the load balancing instance ID, this feature is currently only open to the allowlist; if the load balancing of another site is referenced, the format is {load balancing ID}@{ZoneID}, for example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy; when OriginType = SPACE, fill in the origin offload space ID, this feature is currently only open to the allowlist.
    * `origin_group_name` - Primary origin group name. This parameter returns a value when OriginType = ORIGIN_GROUP.
    * `origin_type` - Origin type. Valid values: IP_DOMAIN: IPv4, IPv6 or domain name type origin; COS: Tencent Cloud COS object storage origin; AWS_S3: AWS S3 object storage origin; ORIGIN_GROUP: origin group type origin; VOD: Video on Demand; SPACE: origin offload, currently only open to the allowlist; LB: load balancing, currently only open to the allowlist.
    * `private_access` - Specifies whether access to private object storage origins is allowed. This parameter takes effect only when OriginType = COS or AWS_S3. Valid values: on: use private authentication; off: do not use private authentication. If not filled in, the default value is off.
    * `private_parameters` - Private authentication parameters. This parameter takes effect only when OriginType PrivateAccess = on. Note: this field may return null, indicating that no valid value can be obtained.
      * `name` - Private authentication parameter name. Valid values: AccessKeyId: authentication parameter Access Key ID; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: authentication version, v2 or v4; Region: bucket region.
      * `value` - Private authentication parameter value.
    * `vod_bucket_id` - VOD bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: the storage ID of the bucket under the VOD professional edition application.
    * `vod_origin_scope` - VOD origin scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the VOD application corresponding to the current origin, the default value is all; bucket: files in a specified bucket under the VOD application corresponding to the current origin. The bucket is specified by the parameter VodBucketId.
    * `vodeo_bucket_id` - MO bucket ID. Required when distribution range (DistributionRange) is Bucket.
    * `vodeo_distribution_range` - MO distribution range. Valid values: All: all; Bucket: bucket.
    * `vodeo_sub_app_id` - MO sub-application ID.
  * `origin_protocol` - Origin protocol. Valid values: FOLLOW: protocol follow; HTTP: HTTP protocol origin; HTTPS: HTTPS protocol origin. Note: this field may return null, indicating that no valid value can be obtained.
  * `ownership_verification` - When the acceleration domain needs ownership verification before it can continue to provide services, this object carries the information required for the corresponding verification method. Note: this field may return null, indicating that no valid value can be obtained.
    * `dns_verification` - Information required for DNS resolution verification in CNAME or domain-less access scenarios. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `record_type` - Record type.
      * `record_value` - Record value.
      * `subdomain` - Host record.
    * `file_verification` - Information required for file verification in CNAME or domain-less access scenarios. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `content` - Content of the verification file. The content of this field needs to be filled in the txt file returned by the Path field.
      * `path` - The EdgeOne backend server obtains file verification information in the format of http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part that you need to create, and Host is the current acceleration domain.
    * `ns_verification` - Information required to switch DNS servers in NS access mode. For details, see [Modify DNS Servers](https://cloud.tencent.com/document/product/1552/90452). Note: this field may return null, indicating that no valid value can be obtained.
      * `name_servers` - DNS server addresses assigned to users in NS access mode; the domain NameServer needs to be switched to these addresses.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


