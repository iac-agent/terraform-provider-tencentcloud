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
      values = ["example.com"]
      fuzzy  = false
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Site ID to which the acceleration domain belongs.
* `direction` - (Optional, String) Sorting direction. If the field value is a number, sort by numeric value; if the field value is text, sort by ASCII value. Valid values: asc: ascending order; desc: descending order. If not specified, the default value asc is used.
* `filters` - (Optional, List) Filter conditions. The upper limit of Filters.Values is 20. When this parameter is not specified, all domain information under the current zone-id is returned. The detailed filter conditions are as follows: domain-name: filter by acceleration domain; origin-type: filter by origin type; origin: filter by primary origin address; backup-origin: filter by backup origin address; domain-cname: filter by CNAME; share-cname: filter by shared CNAME.
* `match` - (Optional, String) Matching method. Valid values: all: return acceleration domains that match all query conditions; any: return acceleration domains that match any query condition. If not specified, the default value is all.
* `order` - (Optional, String) You can sort the returned results by this field. Valid values: created_on: acceleration domain creation time; domain-name: acceleration domain. If not specified, the returned results are sorted by domain-name by default.

The `filters` object supports the following:

* `name` - (Required, String) Field to be filtered.
* `values` - (Required, List) Filter value of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `acceleration_domains` - Information of all acceleration domains that match the query conditions.
  * `certificate` - Acceleration domain certificate information. Note: this field may return null, indicating that no valid value can be obtained.
    * `client_cert_info` - In the edge mutual authentication scenario, this field is the client's CA certificate, deployed in the EO node and used by the EO node to authenticate the client certificate.
      * `cert_infos` - Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to be passed the CertId of the corresponding certificate. You can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).
        * `alias` - Certificate alias.
        * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).
        * `deploy_time` - Certificate deployment time.
        * `expire_time` - Certificate expiration time.
        * `sign_algo` - Signature algorithm.
        * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
        * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
      * `switch` - Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.
    * `list` - Server certificate list; the related certificates are deployed on the EO access side. Note: this field may return null, indicating that no valid value can be obtained.
      * `alias` - Certificate alias.
      * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).
      * `deploy_time` - Certificate deployment time.
      * `expire_time` - Certificate expiration time.
      * `sign_algo` - Signature algorithm.
      * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
      * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
    * `mode` - Mode for configuring the server certificate. Valid values: disable: do not configure a server certificate; eofreecert: apply for a free certificate through automatic verification and deploy it. For verification methods, see [verification methods supported by free certificate application](https://cloud.tencent.com/document/product/1552/90437). - In NS or DNSPod hosted access mode, only automatic verification is supported for applying for a free certificate. - If free certificate application fails, certificate deployment fails; you can obtain the failure reason through the check free certificate application result API. eofreecert_manual: deploy a free certificate applied for through DNS delegation verification or file verification. Before deploying the free certificate, you need to trigger the apply for free certificate API to apply for a free certificate. After the free certificate is successfully applied for, you can deploy the free certificate through this enumerated value. Note: when deploying a free certificate, make sure a successfully applied free certificate already exists. You can check whether a successfully applied free certificate currently exists through the check free certificate application result API. sslcert: configure an SSL hosted server certificate.
    * `upstream_cert_info` - Used to respectively enable/disable origin-pull mutual authentication and origin certificate verification. The certificate for origin-pull mutual authentication is carried by EO when pulling from the origin, and the origin can choose to verify this certificate to ensure the request comes from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used by the EO node to verify whether the origin certificate is trusted.
      * `upstream_certificate_verify` - In the origin certificate verification scenario, this field is the CA certificate used by the EO node to verify the server certificate when pulling from the origin, deployed in the EO node and used by the EO node to authenticate the origin certificate. When used as an input parameter, not filling it in means keeping the original configuration.
        * `custom_ca_certs` - List of specified trusted CA certificates. The origin certificate must be signed by this CA to pass verification. Note: this parameter is required only when VerificationMode is custom_ca, specifying the trusted CA certificate information. When OriginCertificateVerify is used as an input parameter in ModifyHostsCertificate, this parameter only needs to be passed the CertId of the corresponding certificate. You can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).
          * `alias` - Certificate alias.
          * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Certificate deployment time.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
        * `verification_mode` - Origin certificate verification mode. Valid values: disable: disable origin certificate verification. custom_ca: use a specified trusted CA certificate for verification.
      * `upstream_mutual_tls` - In the origin-pull mutual authentication scenario, this field is the certificate carried by the EO node when pulling from the origin (public key and private key are sufficient), deployed in the EO node and used by the origin to authenticate the EO node. When used as an input parameter, not filling it in means keeping the original configuration.
        * `cert_infos` - Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to be passed the CertId of the corresponding certificate. You can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).
          * `alias` - Certificate alias.
          * `cert_id` - Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Certificate deployment time.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.
        * `switch` - Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.
  * `cname` - CNAME address.
  * `compliance_restrictions` - List of regional access restrictions generated for the domain due to compliance issues.
    * `reason` - Reason for issuing the access restriction. Enumerated values: ICP_RECORD_REQUIRED: ICP filing not completed; GOVERNMENT_ORDER: government order.
    * `region` - Specific country/region code of the restricted access region, using the ISO 3166 country/region code standard. For the parameter format, see: https://www.iso.org/iso-3166-country-codes.html.
  * `created_on` - Creation time.
  * `domain_name` - Acceleration domain name.
  * `domain_status` - Acceleration domain status. Enumerated values: online: effective; process: deploying; offline: disabled; init: ineffective, the site to be activated.
  * `http_origin_port` - HTTP origin-pull port. Note: this field may return null, indicating that no valid value can be obtained.
  * `https_origin_port` - HTTPS origin-pull port. Note: this field may return null, indicating that no valid value can be obtained.
  * `identification_status` - Acceleration domain ownership verification status. Valid values: pending: pending verification; finished: verification completed. Note: this field may return null, indicating that no valid value can be obtained.
  * `ipv6_status` - IPv6 status. Valid values: follow: follow the site IPv6 configuration; on: enabled; off: disabled. Note: this field may return null, indicating that no valid value can be obtained.
  * `modified_on` - Modification time.
  * `origin_detail` - Origin information. Note: this field may return null, indicating that no valid value can be obtained.
    * `back_origin_group_name` - Backup origin group name. This parameter takes effect only when OriginType = ORIGIN_GROUP and a backup origin group is configured.
    * `backup_origin` - Backup origin group ID. This parameter takes effect only when OriginType = ORIGIN_GROUP and a backup origin group is configured.
    * `host_header` - Currently configured origin-pull HOST header.
    * `origin` - Origin address, which is divided into the following cases according to the value of OriginType: when OriginType = IP_DOMAIN, this parameter is an IPv4 or IPv6 address or a domain name; when OriginType = COS, this parameter is the access domain name of the COS bucket; when OriginType = AWS_S3, this parameter is the access domain name of the S3 bucket; when OriginType = ORIGIN_GROUP, this parameter is the origin group ID; if an origin group of another site is referenced, the format is {origin group ID}@{ZoneID}, for example: og-testorigin@zone-38moq1z10wwwy; when OriginType = VOD, this parameter is the VOD application ID; when OriginType = LB, this parameter is the load balancer instance ID, and this feature is currently only available to the allowlist; if a load balancer of another site is referenced, the format is {load balancer ID}@{ZoneID}, for example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy; when OriginType = SPACE, this parameter is the origin uninstallation space ID, and this feature is currently only available to the allowlist.
    * `origin_group_name` - Primary origin group name. This parameter returns a value when OriginType = ORIGIN_GROUP.
    * `origin_type` - Origin type. Valid values: IP_DOMAIN: IPv4, IPv6 or domain name type origin; COS: Tencent Cloud COS object storage origin; AWS_S3: AWS S3 object storage origin; ORIGIN_GROUP: origin group type origin; VOD: Video on Demand; SPACE: origin uninstallation, currently only available to the allowlist; LB: load balancing, currently only available to the allowlist.
    * `private_access` - Specifies whether access to the private object storage origin is allowed. This parameter takes effect only when OriginType = COS or AWS_S3. Valid values: on: use private authentication; off: do not use private authentication. If not specified, the default value is off.
    * `private_parameters` - Parameters used for private authentication. This parameter takes effect only when OriginType = PrivateAccess = on. Note: this field may return null, indicating that no valid value can be obtained.
      * `name` - Private authentication parameter name. Valid values: AccessKeyId: authentication parameter Access Key ID; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: authentication version, v2 or v4; Region: bucket region.
      * `value` - Private authentication parameter value.
    * `vod_bucket_id` - VOD bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: the storage ID of the bucket in the VOD Professional Edition application.
    * `vod_origin_scope` - VOD origin-pull scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the VOD application corresponding to the current origin, default value is all; bucket: files in a specified bucket under the VOD application corresponding to the current origin. The bucket is specified through the parameter VodBucketId.
    * `vodeo_bucket_id` - MO bucket ID. Required when the distribution range (DistributionRange) is bucket (Bucket).
    * `vodeo_distribution_range` - MO distribution range. Valid values: All: all; Bucket: bucket.
    * `vodeo_sub_app_id` - MO sub-application ID.
  * `origin_protocol` - Origin-pull protocol. Valid values: FOLLOW: protocol follow; HTTP: HTTP protocol origin-pull; HTTPS: HTTPS protocol origin-pull. Note: this field may return null, indicating that no valid value can be obtained.
  * `ownership_verification` - When the acceleration domain needs ownership verification before it can continue to provide services, this object carries the information required for the corresponding verification method. Note: this field may return null, indicating that no valid value can be obtained.
    * `dns_verification` - Information required for DNS resolution verification when CNAME or no-domain access is used. For details, see [site/domain ownership verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `record_type` - Record type.
      * `record_value` - Record value.
      * `subdomain` - Host record.
    * `file_verification` - Information required for file verification when CNAME or no-domain access is used. For details, see [site/domain ownership verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `content` - Content of the verification file. The content of this field needs to be filled into the txt file returned by the Path field.
      * `path` - The EdgeOne backend server obtains file verification information in the format of http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current acceleration domain.
    * `ns_verification` - Information required for switching DNS servers in NS access. For details, see [modify DNS servers](https://cloud.tencent.com/document/product/1552/90452). Note: this field may return null, indicating that no valid value can be obtained.
      * `name_servers` - DNS server addresses allocated to the user in NS access; the domain's NameServer needs to be switched to this address.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


