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
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) Zone ID of the acceleration domain name.
* `direction` - (Optional, String) Sorting order. If the field value is a number, sort by its size. If the field value is text, sort by ASCII code size. Valid values: asc: ascending order; desc: descending order. Use default value asc if not specified.
* `filters` - (Optional, List) Filter criteria. The maximum number of Filters.Values is 20. If this parameter is left empty, all domain information under the current zone-id is returned. The detailed filter criteria are as follows:; domain-name: Filter by acceleration domain name; origin-type: Filter by origin server type; origin: Filter by primary origin server address; backup-origin: Filter by secondary origin server address; domain-cname: Filter by CNAME; share-cname: Filter by shared CNAME;.
* `match` - (Optional, String) Match mode. Valid values: all: return acceleration domain names that match all query conditions; any: return acceleration domain names that match any query condition. If left empty, the default value is all.
* `order` - (Optional, String) Sort returned results by this field. Valid values: created_on: acceleration domain name creation time; domain-name: acceleration domain name. If left empty, returned results are sorted by domain-name by default.

The `filters` object supports the following:

* `name` - (Required, String) Fields to be filtered.
* `values` - (Required, List) Filter value of the field.
* `fuzzy` - (Optional, Bool) Whether to enable fuzzy query.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `acceleration_domains` - Information of all acceleration domain names that meet the search criteria.
  * `certificate` - Acceleration domain name certificate information. Note: this field may return null, indicating that no valid value can be obtained.
    * `client_cert_info` - In the edge mutual authentication scenario, this field represents the client's CA certificate, which is deployed inside the EO node and used for EO node authentication of the client certificate.
      * `cert_infos` - List of mutual authentication certificates. Note: When using MutualTLS as an input parameter in ModifyHostsCertificate, you only need to provide the CertId of the corresponding certificate. You can check the CertId from the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
        * `alias` - Certificate remark name.
        * `cert_id` - Certificate ID, which originates from the SSL side. You can check the CertId from the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
        * `deploy_time` - Deployment time of the certificate.
        * `expire_time` - Certificate expiration time.
        * `sign_algo` - Signature algorithm.
        * `status` - Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress.; failed: Application failed; issued: failed to bind.
        * `type` - Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.
      * `switch` - Mutual authentication configuration switch. Valid values: `on`: Enable; off: Disable.
    * `list` - List of server certificates. The related certificates are deployed at the EO entry side. Note: this field may return null, indicating that no valid value can be obtained.
      * `alias` - Certificate remark name.
      * `cert_id` - Certificate ID, which originates from the SSL side. You can check the CertId from the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
      * `deploy_time` - Deployment time of the certificate.
      * `expire_time` - Certificate expiration time.
      * `sign_algo` - Signature algorithm.
      * `status` - Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress.; failed: Application failed; issued: failed to bind.
      * `type` - Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.
    * `mode` - Mode for configuring the server certificate. Valid values: disable: Do not configure a server certificate.; eofreecert: Apply for a free certificate through automatic verification and deploy it. For details on the verification method, see [Supported Verification Methods for Free Certificate Application](https://www.tencentcloud.com/document/product/1552/90437?from_cn_redirect=1). - In NS or DNSPod hosting access mode, free certificates can only be applied for through automatic verification. - If the free certificate application fails, the certificate deployment will fail. You can obtain the failure reason through the Check Free Certificate Application Result API.; eofreecert_manual: Deploy a free certificate applied for through DNS delegated verification or file verification. Before deploying a free certificate, you need to trigger the Apply for Free Certificate API to apply for a free certificate. After the free certificate application succeeds, you can use this enumeration value to deploy the free certificate.; Note: When deploying a free certificate, ensure that a successfully applied free certificate already exists. You can check whether a successfully applied free certificate already exists through the Check Free Certificate Application Result API.; sslcert: Configure an SSL managed server certificate.
    * `upstream_cert_info` - Used to enable or disable origin-pull mutual authentication and origin certificate verification. The certificate for origin-pull mutual authentication is carried during EO origin-pull. The origin server can choose to verify this certificate to ensure the request originates from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used for EO nodes to verify whether the origin certificate is trustworthy.
      * `upstream_certificate_verify` - In the origin certificate verification scenario, this field is the CA certificate used by the EO node to verify the origin. It is deployed in the EO node and used for the EO node to authenticate the server certificate. As an input parameter, leave it blank to indicate retaining the original configuration.
        * `custom_ca_certs` - Specify the trusted CA certificate list. The origin certificate must be issued by this CA to pass verification. Note: This parameter is required only when VerificationMode is custom_ca. Specify the trusted CA certificate information. When OriginCertificateVerify is used as an input parameter in ModifyHostsCertificate, just pass in the CertId of the corresponding certificate. You can go to the [SSL certificate list](https://console.cloud.tencent.com/ssl) to check the CertId.
          * `alias` - Certificate remark name.
          * `cert_id` - Certificate ID, which originates from the SSL side. You can check the CertId from the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Deployment time of the certificate.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress.; failed: Application failed; issued: failed to bind.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.
        * `verification_mode` - Origin certificate verification mode. Valid values: disable: Disable origin certificate verification.; custom_ca: Use a specified trusted CA certificate for verification.
      * `upstream_mutual_tls` - In the origin-pull mutual authentication scenario, this field represents the certificate (including the public and private keys) carried during EO node origin-pull, which is deployed in the EO node for the origin server to authenticate the EO node. When used as an input parameter, it is left blank to indicate retaining the original configuration.
        * `cert_infos` - List of mutual authentication certificates. Note: When using MutualTLS as an input parameter in ModifyHostsCertificate, you only need to provide the CertId of the corresponding certificate. You can check the CertId from the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `alias` - Certificate remark name.
          * `cert_id` - Certificate ID, which originates from the SSL side. You can check the CertId from the [SSL Certificate List](https://console.cloud.tencent.com/ssl).
          * `deploy_time` - Deployment time of the certificate.
          * `expire_time` - Certificate expiration time.
          * `sign_algo` - Signature algorithm.
          * `status` - Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress.; failed: Application failed; issued: failed to bind.
          * `type` - Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.
        * `switch` - Mutual authentication configuration switch. Valid values: `on`: Enable; off: Disable.
  * `cname` - CNAME address.
  * `compliance_restrictions` - List of region access restrictions on a domain name due to compliance issues.
    * `reason` - The causes for access restriction. Enumeration values: ICP_RECORD_REQUIRED: unlicensed (no ICP filing); GOVERNMENT_ORDER: government directive.
    * `region` - Restrict access to specific country/region codes using the "ISO 3166 country/region code standard". Parameter format: view link: https://www.iso.org/iso-3166-country-codes.html.
  * `created_on` - Creation time.
  * `domain_name` - Acceleration domain name.
  * `domain_status` - Acceleration domain name status Enumeration values: online: effective; process: deploying; offline: disabled; init: not applied, site to be activated.
  * `http_origin_port` - HTTP origin port. Note: this field may return null, indicating that no valid value can be obtained.
  * `https_origin_port` - HTTPS origin port. Note: this field may return null, indicating that no valid value can be obtained.
  * `identification_status` - Acceleration domain ownership verification status. Valid values: pending: to be verified; finished: verified. Note: this field may return null, indicating that no valid value can be obtained.
  * `ipv6_status` - IPv6 status. Valid values: follow: Follow the site IPv6 configuration; on: Enabled; off: Disabled. Note: this field may return null, indicating that no valid value can be obtained.
  * `modified_on` - Last modified.
  * `origin_detail` - Origin server information. Note: this field may return null, indicating that no valid value can be obtained.
    * `back_origin_group_name` - Secondary origin group name. This parameter is valid only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.
    * `backup_origin` - Secondary origin group ID. This parameter is valid only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.
    * `host_header` - Origin-pull HOST header of the current configuration.
    * `origin` - Origin server address, which varies according to the value of OriginType:; When OriginType = IP_DOMAIN, this parameter should be an IPv4 address, an IPv6 address, or a domain name; When OriginType = COS, this parameter is the access domain name of the COS bucket; When OriginType = AWS_S3, this parameter should be the access domain name of the S3 bucket; When OriginType = ORIGIN_GROUP, this parameter should be the origin server group ID; if referencing an origin server group from another site, the format is {origin server group ID}@{ZoneID}. For example: og-testorigin@zone-38moq1z10wwwy; When OriginType = VOD, this parameter is the VOD application ID.; When OriginType = LB, fill in the Cloud Load Balancer instance ID. This feature is currently only available to the allowlist. If you reference a load balancer from another site, the format is {load balancer ID}@{ZoneID}. For example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy; When OriginType = SPACE, fill in the origin server uninstallation space ID. This feature is currently only available to the allowlist.
    * `origin_group_name` - Primary origin group name. This parameter returns a value when OriginType = ORIGIN_GROUP.
    * `origin_type` - Origin server type. Valid values: IP_DOMAIN: IPV4, IPV6, or DOMAIN type origin server; COS: Tencent Cloud COS origin server; AWS_S3: AWS S3 COS origin server; ORIGIN_GROUP: origin server group type origin server; VOD: Video on Demand; SPACE: origin server uninstallation. Currently only available to the allowlist; LB: load balancing. Currently only available to the allowlist.
    * `private_access` - Whether access to the private object storage origin server is allowed. This parameter is valid only when the origin server type OriginType is COS or AWS_S3. Valid values: on: Enable private authentication; off: Disable private authentication. If this field is not specified, the default value 'off' will be used.
    * `private_parameters` - Private authentication parameter. This parameter is valid only when the origin server type is PrivateAccess = on. Note: this field may return null, indicating that no valid value can be obtained.
      * `name` - Private authentication parameter name. Valid values: AccessKeyId: Access Key ID for authentication; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: Authentication version, v2 or v4; Region: bucket region.
      * `value` - Private authentication parameter value.
    * `vod_bucket_id` - VOD bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: storage ID of the bucket under the VOD professional application.
    * `vod_origin_scope` - VOD origin-pull scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the VOD application corresponding to the current origin server. Default value: all; bucket: files in a specified bucket under the VOD application corresponding to the current origin server. Specify the bucket with the parameter VodBucketId.
    * `vodeo_bucket_id` - MO bucket ID. Required when the distribution scope (DistributionRange) is Bucket.
    * `vodeo_distribution_range` - MO distribution range. Valid values: All: all; Bucket: bucket.
    * `vodeo_sub_app_id` - MO sub-application ID.
  * `origin_protocol` - Origin-pull protocol. Valid values: FOLLOW: follow protocol; HTTP: origin-pull over HTTP protocol; HTTPS: origin-pull over HTTPS protocol. Note: this field may return null, indicating that no valid value can be obtained.
  * `ownership_verification` - When the acceleration domain name needs to perform ownership verification to continue providing services, this object will carry the information required for the corresponding verification method. Note: this field may return null, indicating that no valid value can be obtained.
    * `dns_verification` - Information required for CNAME and domainless access when using DNS resolution verification. For details, see [Site/Domain Ownership Verification]. ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `record_type` - Record type.
      * `record_value` - Record value.
      * `subdomain` - Host record.
    * `file_verification` - CNAME, when there is no domain name access, the information required for file verification is used. For details, see [Site/Domain Ownership Verification ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.
      * `content` - Verify the content of the file. You need to fill in the content of this field into the txt file returned by the Path field.
      * `path` - The EdgeOne backend server will get the file verification information via http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current accelerated domain.
    * `ns_verification` - Information required for access via NS and switching DNS servers. For details, see [Modify DNS Server](https://www.tencentcloud.com/document/product/1552/90452?from_cn_redirect=1). Note: this field may return null, indicating that no valid value can be obtained.
      * `name_servers` - DNS server address assigned to the user for NS access. Switch the domain's NameServer to this address.
  * `zone_id` - Site ID.
* `id` - ID of the data source, a random token.


