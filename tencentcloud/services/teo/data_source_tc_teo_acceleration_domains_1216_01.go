package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TeoAccelerationDomains121601DataSource{}

// NewTeoAccelerationDomains121601DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoAccelerationDomains121601DataSource() datasource.DataSource {
	return &TeoAccelerationDomains121601DataSource{}
}

// TeoAccelerationDomains121601DataSource implements datasource.DataSource for
// tencentcloud_teo_acceleration_domains_1216_01.
type TeoAccelerationDomains121601DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoAccelerationDomains121601DataSourceModel maps the schema attributes.
type TeoAccelerationDomains121601DataSourceModel struct {
	Id                  types.String `tfsdk:"id"`
	ZoneId              types.String `tfsdk:"zone_id"`
	Filters             types.List   `tfsdk:"filters"`
	Order               types.String `tfsdk:"order"`
	Direction           types.String `tfsdk:"direction"`
	Match               types.String `tfsdk:"match"`
	AccelerationDomains types.List   `tfsdk:"acceleration_domains"`
}

// TeoAccelerationDomains121601FilterModel is the element type of filters.
type TeoAccelerationDomains121601FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoAccelerationDomains121601FilterAttrTypes is the object type of the
// filters elements.
var TeoAccelerationDomains121601FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoAccelerationDomains121601DnsVerificationModel is the shape of
// acceleration_domains[].ownership_verification.dns_verification.
type TeoAccelerationDomains121601DnsVerificationModel struct {
	Subdomain   types.String `tfsdk:"subdomain"`
	RecordType  types.String `tfsdk:"record_type"`
	RecordValue types.String `tfsdk:"record_value"`
}

// TeoAccelerationDomains121601DnsVerificationAttrTypes is the object type of
// dns_verification.
var TeoAccelerationDomains121601DnsVerificationAttrTypes = map[string]attr.Type{
	"subdomain":    types.StringType,
	"record_type":  types.StringType,
	"record_value": types.StringType,
}

// TeoAccelerationDomains121601FileVerificationModel is the shape of
// acceleration_domains[].ownership_verification.file_verification.
type TeoAccelerationDomains121601FileVerificationModel struct {
	Path    types.String `tfsdk:"path"`
	Content types.String `tfsdk:"content"`
}

// TeoAccelerationDomains121601FileVerificationAttrTypes is the object type of
// file_verification.
var TeoAccelerationDomains121601FileVerificationAttrTypes = map[string]attr.Type{
	"path":    types.StringType,
	"content": types.StringType,
}

// TeoAccelerationDomains121601NsVerificationModel is the shape of
// acceleration_domains[].ownership_verification.ns_verification.
type TeoAccelerationDomains121601NsVerificationModel struct {
	NameServers types.List `tfsdk:"name_servers"`
}

// TeoAccelerationDomains121601NsVerificationAttrTypes is the object type of
// ns_verification.
var TeoAccelerationDomains121601NsVerificationAttrTypes = map[string]attr.Type{
	"name_servers": types.ListType{ElemType: types.StringType},
}

// TeoAccelerationDomains121601OwnershipVerificationModel is the shape of
// acceleration_domains[].ownership_verification.
type TeoAccelerationDomains121601OwnershipVerificationModel struct {
	DnsVerification  types.Object `tfsdk:"dns_verification"`
	FileVerification types.Object `tfsdk:"file_verification"`
	NsVerification   types.Object `tfsdk:"ns_verification"`
}

// TeoAccelerationDomains121601OwnershipVerificationAttrTypes is the object
// type of ownership_verification.
var TeoAccelerationDomains121601OwnershipVerificationAttrTypes = map[string]attr.Type{
	"dns_verification":  types.ObjectType{AttrTypes: TeoAccelerationDomains121601DnsVerificationAttrTypes},
	"file_verification": types.ObjectType{AttrTypes: TeoAccelerationDomains121601FileVerificationAttrTypes},
	"ns_verification":   types.ObjectType{AttrTypes: TeoAccelerationDomains121601NsVerificationAttrTypes},
}

// TeoAccelerationDomains121601PrivateParameterModel is the element type of
// acceleration_domains[].origin_detail.private_parameters.
type TeoAccelerationDomains121601PrivateParameterModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// TeoAccelerationDomains121601PrivateParameterAttrTypes is the object type of
// the private_parameters elements.
var TeoAccelerationDomains121601PrivateParameterAttrTypes = map[string]attr.Type{
	"name":  types.StringType,
	"value": types.StringType,
}

// TeoAccelerationDomains121601OriginDetailModel is the shape of
// acceleration_domains[].origin_detail.
type TeoAccelerationDomains121601OriginDetailModel struct {
	OriginType             types.String `tfsdk:"origin_type"`
	Origin                 types.String `tfsdk:"origin"`
	BackupOrigin           types.String `tfsdk:"backup_origin"`
	OriginGroupName        types.String `tfsdk:"origin_group_name"`
	BackOriginGroupName    types.String `tfsdk:"back_origin_group_name"`
	PrivateAccess          types.String `tfsdk:"private_access"`
	PrivateParameters      types.List   `tfsdk:"private_parameters"`
	HostHeader             types.String `tfsdk:"host_header"`
	VodeoSubAppId          types.Int64  `tfsdk:"vodeo_sub_app_id"`
	VodeoDistributionRange types.String `tfsdk:"vodeo_distribution_range"`
	VodeoBucketId          types.String `tfsdk:"vodeo_bucket_id"`
	VodOriginScope         types.String `tfsdk:"vod_origin_scope"`
	VodBucketId            types.String `tfsdk:"vod_bucket_id"`
}

// TeoAccelerationDomains121601OriginDetailAttrTypes is the object type of
// origin_detail.
var TeoAccelerationDomains121601OriginDetailAttrTypes = map[string]attr.Type{
	"origin_type":              types.StringType,
	"origin":                   types.StringType,
	"backup_origin":            types.StringType,
	"origin_group_name":        types.StringType,
	"back_origin_group_name":   types.StringType,
	"private_access":           types.StringType,
	"private_parameters":       types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121601PrivateParameterAttrTypes}},
	"host_header":              types.StringType,
	"vodeo_sub_app_id":         types.Int64Type,
	"vodeo_distribution_range": types.StringType,
	"vodeo_bucket_id":          types.StringType,
	"vod_origin_scope":         types.StringType,
	"vod_bucket_id":            types.StringType,
}

// TeoAccelerationDomains121601CertificateInfoModel is the element type of
// acceleration_domains[].certificate.list and of the certificate lists nested
// in client_cert_info / upstream_cert_info.
type TeoAccelerationDomains121601CertificateInfoModel struct {
	CertId     types.String `tfsdk:"cert_id"`
	Alias      types.String `tfsdk:"alias"`
	Type       types.String `tfsdk:"type"`
	ExpireTime types.String `tfsdk:"expire_time"`
	DeployTime types.String `tfsdk:"deploy_time"`
	SignAlgo   types.String `tfsdk:"sign_algo"`
	Status     types.String `tfsdk:"status"`
}

// TeoAccelerationDomains121601CertificateInfoAttrTypes is the object type of
// the certificate info elements.
var TeoAccelerationDomains121601CertificateInfoAttrTypes = map[string]attr.Type{
	"cert_id":     types.StringType,
	"alias":       types.StringType,
	"type":        types.StringType,
	"expire_time": types.StringType,
	"deploy_time": types.StringType,
	"sign_algo":   types.StringType,
	"status":      types.StringType,
}

// TeoAccelerationDomains121601MutualTLSModel is the shape of
// acceleration_domains[].certificate.client_cert_info and of
// upstream_cert_info.upstream_mutual_tls.
type TeoAccelerationDomains121601MutualTLSModel struct {
	Switch    types.String `tfsdk:"switch"`
	CertInfos types.List   `tfsdk:"cert_infos"`
}

// TeoAccelerationDomains121601MutualTLSAttrTypes is the object type of
// client_cert_info.
var TeoAccelerationDomains121601MutualTLSAttrTypes = map[string]attr.Type{
	"switch":     types.StringType,
	"cert_infos": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121601CertificateInfoAttrTypes}},
}

// TeoAccelerationDomains121601OriginCertificateVerifyModel is the shape of
// acceleration_domains[].certificate.upstream_cert_info.upstream_certificate_verify.
type TeoAccelerationDomains121601OriginCertificateVerifyModel struct {
	VerificationMode types.String `tfsdk:"verification_mode"`
	CustomCACerts    types.List   `tfsdk:"custom_ca_certs"`
}

// TeoAccelerationDomains121601OriginCertificateVerifyAttrTypes is the object
// type of upstream_certificate_verify.
var TeoAccelerationDomains121601OriginCertificateVerifyAttrTypes = map[string]attr.Type{
	"verification_mode": types.StringType,
	"custom_ca_certs":   types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121601CertificateInfoAttrTypes}},
}

// TeoAccelerationDomains121601UpstreamCertInfoModel is the shape of
// acceleration_domains[].certificate.upstream_cert_info.
type TeoAccelerationDomains121601UpstreamCertInfoModel struct {
	UpstreamMutualTLS         types.Object `tfsdk:"upstream_mutual_tls"`
	UpstreamCertificateVerify types.Object `tfsdk:"upstream_certificate_verify"`
}

// TeoAccelerationDomains121601UpstreamCertInfoAttrTypes is the object type of
// upstream_cert_info.
var TeoAccelerationDomains121601UpstreamCertInfoAttrTypes = map[string]attr.Type{
	"upstream_mutual_tls":         types.ObjectType{AttrTypes: TeoAccelerationDomains121601MutualTLSAttrTypes},
	"upstream_certificate_verify": types.ObjectType{AttrTypes: TeoAccelerationDomains121601OriginCertificateVerifyAttrTypes},
}

// TeoAccelerationDomains121601CertificateModel is the shape of
// acceleration_domains[].certificate.
type TeoAccelerationDomains121601CertificateModel struct {
	Mode             types.String `tfsdk:"mode"`
	List             types.List   `tfsdk:"list"`
	ClientCertInfo   types.Object `tfsdk:"client_cert_info"`
	UpstreamCertInfo types.Object `tfsdk:"upstream_cert_info"`
}

// TeoAccelerationDomains121601CertificateAttrTypes is the object type of
// certificate.
var TeoAccelerationDomains121601CertificateAttrTypes = map[string]attr.Type{
	"mode":               types.StringType,
	"list":               types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121601CertificateInfoAttrTypes}},
	"client_cert_info":   types.ObjectType{AttrTypes: TeoAccelerationDomains121601MutualTLSAttrTypes},
	"upstream_cert_info": types.ObjectType{AttrTypes: TeoAccelerationDomains121601UpstreamCertInfoAttrTypes},
}

// TeoAccelerationDomains121601ComplianceRestrictionModel is the element type
// of acceleration_domains[].compliance_restrictions.
type TeoAccelerationDomains121601ComplianceRestrictionModel struct {
	Reason types.String `tfsdk:"reason"`
	Region types.String `tfsdk:"region"`
}

// TeoAccelerationDomains121601ComplianceRestrictionAttrTypes is the object
// type of the compliance_restrictions elements.
var TeoAccelerationDomains121601ComplianceRestrictionAttrTypes = map[string]attr.Type{
	"reason": types.StringType,
	"region": types.StringType,
}

// TeoAccelerationDomains121601AccelerationDomainModel is the element type of
// acceleration_domains.
type TeoAccelerationDomains121601AccelerationDomainModel struct {
	ZoneId                 types.String `tfsdk:"zone_id"`
	DomainName             types.String `tfsdk:"domain_name"`
	DomainStatus           types.String `tfsdk:"domain_status"`
	Cname                  types.String `tfsdk:"cname"`
	IPv6Status             types.String `tfsdk:"ipv6_status"`
	IdentificationStatus   types.String `tfsdk:"identification_status"`
	OwnershipVerification  types.Object `tfsdk:"ownership_verification"`
	OriginDetail           types.Object `tfsdk:"origin_detail"`
	OriginProtocol         types.String `tfsdk:"origin_protocol"`
	HttpOriginPort         types.Int64  `tfsdk:"http_origin_port"`
	HttpsOriginPort        types.Int64  `tfsdk:"https_origin_port"`
	Certificate            types.Object `tfsdk:"certificate"`
	CreatedOn              types.String `tfsdk:"created_on"`
	ModifiedOn             types.String `tfsdk:"modified_on"`
	ComplianceRestrictions types.List   `tfsdk:"compliance_restrictions"`
}

// TeoAccelerationDomains121601AccelerationDomainAttrTypes is the object type
// of the acceleration_domains elements.
var TeoAccelerationDomains121601AccelerationDomainAttrTypes = map[string]attr.Type{
	"zone_id":                 types.StringType,
	"domain_name":             types.StringType,
	"domain_status":           types.StringType,
	"cname":                   types.StringType,
	"ipv6_status":             types.StringType,
	"identification_status":   types.StringType,
	"ownership_verification":  types.ObjectType{AttrTypes: TeoAccelerationDomains121601OwnershipVerificationAttrTypes},
	"origin_detail":           types.ObjectType{AttrTypes: TeoAccelerationDomains121601OriginDetailAttrTypes},
	"origin_protocol":         types.StringType,
	"http_origin_port":        types.Int64Type,
	"https_origin_port":       types.Int64Type,
	"certificate":             types.ObjectType{AttrTypes: TeoAccelerationDomains121601CertificateAttrTypes},
	"created_on":              types.StringType,
	"modified_on":             types.StringType,
	"compliance_restrictions": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121601ComplianceRestrictionAttrTypes}},
}

func (d *TeoAccelerationDomains121601DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_acceleration_domains_1216_01"
}

func (d *TeoAccelerationDomains121601DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of acceleration domains.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Zone ID of the acceleration domain name.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter criteria. The maximum number of Filters.Values is 20. If this parameter is left empty, all domain information under the current zone-id is returned. The detailed filter criteria are as follows: domain-name: filter by acceleration domain name; origin-type: filter by origin server type; origin: filter by primary origin server address; backup-origin: filter by secondary origin server address; domain-cname: filter by CNAME; share-cname: filter by shared CNAME.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Fields to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter value of the field.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable fuzzy query.",
						},
					},
				},
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort returned results by this field. Valid values: created_on: acceleration domain name creation time; domain-name: acceleration domain name. If left empty, returned results are sorted by domain-name by default.",
			},
			"direction": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting order. If the field value is a number, sort by its size. If the field value is text, sort by ASCII code size. Valid values: asc: ascending order; desc: descending order. Use default value asc if not specified.",
			},
			"match": schema.StringAttribute{
				Optional:    true,
				Description: "Match mode. Valid values: all: return acceleration domain names that match all query conditions; any: return acceleration domain names that match any query condition. If left empty, the default value is all.",
			},
			"acceleration_domains": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Information of all acceleration domain names that meet the search criteria.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Site ID.",
						},
						"domain_name": schema.StringAttribute{
							Computed:    true,
							Description: "Acceleration domain name.",
						},
						"domain_status": schema.StringAttribute{
							Computed:    true,
							Description: "Acceleration domain name status. Enumeration values: online: effective; process: deploying; offline: disabled; init: not applied, site to be activated.",
						},
						"cname": schema.StringAttribute{
							Computed:    true,
							Description: "CNAME address.",
						},
						"ipv6_status": schema.StringAttribute{
							Computed:    true,
							Description: "IPv6 status. Valid values: follow: Follow the site IPv6 configuration; on: Enabled; off: Disabled.",
						},
						"identification_status": schema.StringAttribute{
							Computed:    true,
							Description: "Acceleration domain ownership verification status. Valid values: pending: to be verified; finished: verified.",
						},
						"ownership_verification": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "When the acceleration domain name needs to perform ownership verification to continue providing services, this object will carry the information required for the corresponding verification method.",
							Attributes: map[string]schema.Attribute{
								"dns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for CNAME and domainless access when using DNS resolution verification.",
									Attributes: map[string]schema.Attribute{
										"subdomain": schema.StringAttribute{
											Computed:    true,
											Description: "Host record.",
										},
										"record_type": schema.StringAttribute{
											Computed:    true,
											Description: "Record type.",
										},
										"record_value": schema.StringAttribute{
											Computed:    true,
											Description: "Record value.",
										},
									},
								},
								"file_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for file verification when using CNAME and domainless access.",
									Attributes: map[string]schema.Attribute{
										"path": schema.StringAttribute{
											Computed:    true,
											Description: "The EdgeOne backend server will get the file verification information via http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current accelerated domain.",
										},
										"content": schema.StringAttribute{
											Computed:    true,
											Description: "Verify the content of the file. You need to fill in the content of this field into the txt file returned by the Path field.",
										},
									},
								},
								"ns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for access via NS and switching DNS servers.",
									Attributes: map[string]schema.Attribute{
										"name_servers": schema.ListAttribute{
											Computed:    true,
											ElementType: types.StringType,
											Description: "DNS server address assigned to the user for NS access. Switch the domain's NameServer to this address.",
										},
									},
								},
							},
						},
						"origin_detail": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Origin server information.",
							Attributes: map[string]schema.Attribute{
								"origin_type": schema.StringAttribute{
									Computed:    true,
									Description: "Origin server type. Valid values: IP_DOMAIN: IPV4, IPV6, or DOMAIN type origin server; COS: Tencent Cloud COS origin server; AWS_S3: AWS S3 COS origin server; ORIGIN_GROUP: origin server group type origin server; VOD: Video on Demand; SPACE: origin server uninstallation, currently only available to the allowlist; LB: load balancing, currently only available to the allowlist.",
								},
								"origin": schema.StringAttribute{
									Computed:    true,
									Description: "Origin server address, which varies according to the value of OriginType. When OriginType = IP_DOMAIN, this parameter should be an IPv4 address, an IPv6 address, or a domain name. When OriginType = COS, this parameter is the access domain name of the COS bucket. When OriginType = AWS_S3, this parameter should be the access domain name of the S3 bucket. When OriginType = ORIGIN_GROUP, this parameter is the origin server group ID; if referencing an origin server group from another site, the format is {origin server group ID}@{ZoneID}. When OriginType = VOD, this parameter is the VOD application ID. When OriginType = LB, fill in the Cloud Load Balancer instance ID; if you reference a load balancer from another site, the format is {load balancer ID}@{ZoneID}. When OriginType = SPACE, fill in the origin server uninstallation space ID.",
								},
								"backup_origin": schema.StringAttribute{
									Computed:    true,
									Description: "Secondary origin group ID. This parameter is valid only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.",
								},
								"origin_group_name": schema.StringAttribute{
									Computed:    true,
									Description: "Primary origin group name. This parameter returns a value when OriginType = ORIGIN_GROUP.",
								},
								"back_origin_group_name": schema.StringAttribute{
									Computed:    true,
									Description: "Secondary origin group name. This parameter is valid only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.",
								},
								"private_access": schema.StringAttribute{
									Computed:    true,
									Description: "Whether access to the private object storage origin server is allowed. This parameter is valid only when the origin server type OriginType is COS or AWS_S3. Valid values: on: Enable private authentication; off: Disable private authentication. If this field is not specified, the default value 'off' will be used.",
								},
								"private_parameters": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Private authentication parameter. This parameter is valid only when the origin server type is PrivateAccess = on.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Computed:    true,
												Description: "Private authentication parameter name. Valid values: AccessKeyId: Access Key ID for authentication; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: Authentication version, v2 or v4; Region: bucket region.",
											},
											"value": schema.StringAttribute{
												Computed:    true,
												Description: "Private authentication parameter value.",
											},
										},
									},
								},
								"host_header": schema.StringAttribute{
									Computed:    true,
									Description: "Origin-pull HOST header of the current configuration.",
								},
								"vodeo_sub_app_id": schema.Int64Attribute{
									Computed:    true,
									Description: "MO sub-application ID.",
								},
								"vodeo_distribution_range": schema.StringAttribute{
									Computed:    true,
									Description: "MO distribution range. Valid values: All: all; Bucket: bucket.",
								},
								"vodeo_bucket_id": schema.StringAttribute{
									Computed:    true,
									Description: "MO bucket ID. Required when the distribution scope (DistributionRange) is Bucket.",
								},
								"vod_origin_scope": schema.StringAttribute{
									Computed:    true,
									Description: "VOD origin-pull scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the VOD application corresponding to the current origin server, default value: all; bucket: files in a specified bucket under the VOD application corresponding to the current origin server. Specify the bucket with the parameter VodBucketId.",
								},
								"vod_bucket_id": schema.StringAttribute{
									Computed:    true,
									Description: "VOD bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: storage ID of the bucket under the VOD professional application.",
								},
							},
						},
						"origin_protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Origin-pull protocol. Valid values: FOLLOW: follow protocol; HTTP: origin-pull over HTTP protocol; HTTPS: origin-pull over HTTPS protocol.",
						},
						"http_origin_port": schema.Int64Attribute{
							Computed:    true,
							Description: "HTTP origin port.",
						},
						"https_origin_port": schema.Int64Attribute{
							Computed:    true,
							Description: "HTTPS origin port.",
						},
						"certificate": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Acceleration domain name certificate information.",
							Attributes: map[string]schema.Attribute{
								"mode": schema.StringAttribute{
									Computed:    true,
									Description: "Mode for configuring the server certificate. Valid values: disable: Do not configure a server certificate; eofreecert: Apply for a free certificate through automatic verification and deploy it; eofreecert_manual: Deploy a free certificate applied for through DNS delegated verification or file verification; sslcert: Configure an SSL managed server certificate.",
								},
								"list": schema.ListNestedAttribute{
									Computed:    true,
									Description: "List of server certificates. The related certificates are deployed at the EO entry side.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"cert_id": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate ID, which originates from the SSL side.",
											},
											"alias": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate remark name.",
											},
											"type": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.",
											},
											"expire_time": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate expiration time.",
											},
											"deploy_time": schema.StringAttribute{
												Computed:    true,
												Description: "Deployment time of the certificate.",
											},
											"sign_algo": schema.StringAttribute{
												Computed:    true,
												Description: "Signature algorithm.",
											},
											"status": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress; failed: Application failed; issued: failed to bind.",
											},
										},
									},
								},
								"client_cert_info": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "In the edge mutual authentication scenario, this field represents the client's CA certificate, which is deployed inside the EO node and used for EO node authentication of the client certificate.",
									Attributes: map[string]schema.Attribute{
										"switch": schema.StringAttribute{
											Computed:    true,
											Description: "Mutual authentication configuration switch. Valid values: on: Enable; off: Disable.",
										},
										"cert_infos": schema.ListNestedAttribute{
											Computed:    true,
											Description: "List of mutual authentication certificates.",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"cert_id": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate ID, which originates from the SSL side.",
													},
													"alias": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate remark name.",
													},
													"type": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.",
													},
													"expire_time": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate expiration time.",
													},
													"deploy_time": schema.StringAttribute{
														Computed:    true,
														Description: "Deployment time of the certificate.",
													},
													"sign_algo": schema.StringAttribute{
														Computed:    true,
														Description: "Signature algorithm.",
													},
													"status": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress; failed: Application failed; issued: failed to bind.",
													},
												},
											},
										},
									},
								},
								"upstream_cert_info": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Used to enable or disable origin-pull mutual authentication and origin certificate verification. The certificate for origin-pull mutual authentication is carried during EO origin-pull. The origin server can choose to verify this certificate to ensure the request originates from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used for EO nodes to verify whether the origin certificate is trustworthy.",
									Attributes: map[string]schema.Attribute{
										"upstream_mutual_tls": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "In the origin-pull mutual authentication scenario, this field represents the certificate (including the public and private keys) carried during EO node origin-pull, which is deployed in the EO node for the origin server to authenticate the EO node.",
											Attributes: map[string]schema.Attribute{
												"switch": schema.StringAttribute{
													Computed:    true,
													Description: "Mutual authentication configuration switch. Valid values: on: Enable; off: Disable.",
												},
												"cert_infos": schema.ListNestedAttribute{
													Computed:    true,
													Description: "List of mutual authentication certificates.",
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"cert_id": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate ID, which originates from the SSL side.",
															},
															"alias": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate remark name.",
															},
															"type": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.",
															},
															"expire_time": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate expiration time.",
															},
															"deploy_time": schema.StringAttribute{
																Computed:    true,
																Description: "Deployment time of the certificate.",
															},
															"sign_algo": schema.StringAttribute{
																Computed:    true,
																Description: "Signature algorithm.",
															},
															"status": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress; failed: Application failed; issued: failed to bind.",
															},
														},
													},
												},
											},
										},
										"upstream_certificate_verify": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "In the origin certificate verification scenario, this field is the CA certificate used by the EO node to verify the origin. It is deployed in the EO node and used for the EO node to authenticate the server certificate.",
											Attributes: map[string]schema.Attribute{
												"verification_mode": schema.StringAttribute{
													Computed:    true,
													Description: "Origin certificate verification mode. Valid values: disable: Disable origin certificate verification; custom_ca: Use a specified trusted CA certificate for verification.",
												},
												"custom_ca_certs": schema.ListNestedAttribute{
													Computed:    true,
													Description: "Specify the trusted CA certificate list. The origin certificate must be issued by this CA to pass verification. This parameter is required only when VerificationMode is custom_ca.",
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"cert_id": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate ID, which originates from the SSL side.",
															},
															"alias": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate remark name.",
															},
															"type": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate type. Valid values: default: default certificate; upload: user upload; managed: Tencent Cloud hosted.",
															},
															"expire_time": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate expiration time.",
															},
															"deploy_time": schema.StringAttribute{
																Computed:    true,
																Description: "Deployment time of the certificate.",
															},
															"sign_algo": schema.StringAttribute{
																Computed:    true,
																Description: "Signature algorithm.",
															},
															"status": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate status. Valid values: deployed: Deployed; processing: deploying; applying: application in progress; failed: Application failed; issued: failed to bind.",
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
						"created_on": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"modified_on": schema.StringAttribute{
							Computed:    true,
							Description: "Last modified.",
						},
						"compliance_restrictions": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of region access restrictions on a domain name due to compliance issues.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"reason": schema.StringAttribute{
										Computed:    true,
										Description: "The causes for access restriction. Enumeration values: ICP_RECORD_REQUIRED: unlicensed (no ICP filing); GOVERNMENT_ORDER: government directive.",
									},
									"region": schema.StringAttribute{
										Computed:    true,
										Description: "Restrict access to specific country/region codes using the ISO 3166 country/region code standard.",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoAccelerationDomains121601DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoAccelerationDomains121601DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeAccelerationDomainsRequest := teov20220901.NewDescribeAccelerationDomainsRequest()
	describeAccelerationDomainsRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)
	describeAccelerationDomainsRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeAccelerationDomainsRequest.Direction = fwHelper.StringPointerFromValue(config.Direction)
	describeAccelerationDomainsRequest.Match = fwHelper.StringPointerFromValue(config.Match)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoAccelerationDomains121601FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		advancedFilters := make([]*teov20220901.AdvancedFilter, 0, len(filters))
		for i := range filters {
			advancedFilter := &teov20220901.AdvancedFilter{}
			advancedFilter.Name = fwHelper.StringPointerFromValue(filters[i].Name)

			advancedFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			advancedFilter.Fuzzy = fwHelper.BoolPointerFromValue(filters[i].Fuzzy)

			advancedFilters = append(advancedFilters, advancedFilter)
		}

		describeAccelerationDomainsRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// domain list; the total count stays an internal paging detail.
	domains, err := service.DescribeTeoAccelerationDomains(ctx, describeAccelerationDomainsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO acceleration domains",
			fmt.Sprintf("DescribeAccelerationDomains failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoAccelerationDomains121601AccelerationDomainModel, 0, len(domains))
	for _, item := range domains {
		if item == nil {
			continue
		}

		domain, diags := flattenTeoAccelerationDomains121601Domain(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, domain)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121601AccelerationDomainAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.AccelerationDomains = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoAccelerationDomains121601Domain maps one SDK acceleration domain
// into its model.
func flattenTeoAccelerationDomains121601Domain(ctx context.Context, domain *teov20220901.AccelerationDomain) (model TeoAccelerationDomains121601AccelerationDomainModel, diags diag.Diagnostics) {
	ownershipVerification, diags := flattenTeoAccelerationDomains121601OwnershipVerification(ctx, domain.OwnershipVerification, diags)
	if diags.HasError() {
		return
	}

	originDetail, diags := flattenTeoAccelerationDomains121601OriginDetail(ctx, domain.OriginDetail, diags)
	if diags.HasError() {
		return
	}

	certificate, diags := flattenTeoAccelerationDomains121601Certificate(ctx, domain.Certificate, diags)
	if diags.HasError() {
		return
	}

	complianceRestrictions := make([]TeoAccelerationDomains121601ComplianceRestrictionModel, 0, len(domain.ComplianceRestrictions))
	for _, restriction := range domain.ComplianceRestrictions {
		if restriction == nil {
			continue
		}

		complianceRestrictions = append(complianceRestrictions, TeoAccelerationDomains121601ComplianceRestrictionModel{
			Reason: fwHelper.StringPointerValueOrNull(restriction.Reason),
			Region: fwHelper.StringPointerValueOrNull(restriction.Region),
		})
	}

	complianceRestrictionList, complianceRestrictionDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121601ComplianceRestrictionAttrTypes}, complianceRestrictions)
	diags.Append(complianceRestrictionDiags...)
	if diags.HasError() {
		return
	}

	model = TeoAccelerationDomains121601AccelerationDomainModel{
		ZoneId:                 fwHelper.StringPointerValueOrNull(domain.ZoneId),
		DomainName:             fwHelper.StringPointerValueOrNull(domain.DomainName),
		DomainStatus:           fwHelper.StringPointerValueOrNull(domain.DomainStatus),
		Cname:                  fwHelper.StringPointerValueOrNull(domain.Cname),
		IPv6Status:             fwHelper.StringPointerValueOrNull(domain.IPv6Status),
		IdentificationStatus:   fwHelper.StringPointerValueOrNull(domain.IdentificationStatus),
		OwnershipVerification:  ownershipVerification,
		OriginDetail:           originDetail,
		OriginProtocol:         fwHelper.StringPointerValueOrNull(domain.OriginProtocol),
		HttpOriginPort:         fwHelper.Int64ValueFromUint(domain.HttpOriginPort),
		HttpsOriginPort:        fwHelper.Int64ValueFromUint(domain.HttpsOriginPort),
		Certificate:            certificate,
		CreatedOn:              fwHelper.StringPointerValueOrNull(domain.CreatedOn),
		ModifiedOn:             fwHelper.StringPointerValueOrNull(domain.ModifiedOn),
		ComplianceRestrictions: complianceRestrictionList,
	}

	return
}

// flattenTeoAccelerationDomains121601OwnershipVerification maps the optional
// ownership verification block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601OwnershipVerification(ctx context.Context, ownershipVerification *teov20220901.OwnershipVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if ownershipVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121601OwnershipVerificationAttrTypes), diags
	}

	dnsVerification, dnsVerificationDiags := flattenTeoAccelerationDomains121601DnsVerification(ctx, ownershipVerification.DnsVerification, diags)
	diags.Append(dnsVerificationDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601OwnershipVerificationAttrTypes), diags
	}

	fileVerification, fileVerificationDiags := flattenTeoAccelerationDomains121601FileVerification(ctx, ownershipVerification.FileVerification, diags)
	diags.Append(fileVerificationDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601OwnershipVerificationAttrTypes), diags
	}

	nsVerification, nsVerificationDiags := flattenTeoAccelerationDomains121601NsVerification(ctx, ownershipVerification.NsVerification, diags)
	diags.Append(nsVerificationDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601OwnershipVerificationAttrTypes), diags
	}

	model := TeoAccelerationDomains121601OwnershipVerificationModel{
		DnsVerification:  dnsVerification,
		FileVerification: fileVerification,
		NsVerification:   nsVerification,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601OwnershipVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601DnsVerification maps the optional DNS
// verification block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601DnsVerification(ctx context.Context, dnsVerification *teov20220901.DnsVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if dnsVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121601DnsVerificationAttrTypes), diags
	}

	model := TeoAccelerationDomains121601DnsVerificationModel{
		Subdomain:   fwHelper.StringPointerValueOrNull(dnsVerification.Subdomain),
		RecordType:  fwHelper.StringPointerValueOrNull(dnsVerification.RecordType),
		RecordValue: fwHelper.StringPointerValueOrNull(dnsVerification.RecordValue),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601DnsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601FileVerification maps the optional file
// verification block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601FileVerification(ctx context.Context, fileVerification *teov20220901.FileVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if fileVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121601FileVerificationAttrTypes), diags
	}

	model := TeoAccelerationDomains121601FileVerificationModel{
		Path:    fwHelper.StringPointerValueOrNull(fileVerification.Path),
		Content: fwHelper.StringPointerValueOrNull(fileVerification.Content),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601FileVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601NsVerification maps the optional NS
// verification block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601NsVerification(ctx context.Context, nsVerification *teov20220901.NsVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if nsVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121601NsVerificationAttrTypes), diags
	}

	model := TeoAccelerationDomains121601NsVerificationModel{
		NameServers: fwHelper.ListFromPointers(ctx, types.StringType, nsVerification.NameServers, &diags),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601NsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601OriginDetail maps the optional origin
// detail block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601OriginDetail(ctx context.Context, originDetail *teov20220901.OriginDetail, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if originDetail == nil {
		return types.ObjectNull(TeoAccelerationDomains121601OriginDetailAttrTypes), diags
	}

	privateParameters := make([]TeoAccelerationDomains121601PrivateParameterModel, 0, len(originDetail.PrivateParameters))
	for _, privateParameter := range originDetail.PrivateParameters {
		if privateParameter == nil {
			continue
		}

		privateParameters = append(privateParameters, TeoAccelerationDomains121601PrivateParameterModel{
			Name:  fwHelper.StringPointerValueOrNull(privateParameter.Name),
			Value: fwHelper.StringPointerValueOrNull(privateParameter.Value),
		})
	}

	privateParameterList, privateParameterDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121601PrivateParameterAttrTypes}, privateParameters)
	diags.Append(privateParameterDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601OriginDetailAttrTypes), diags
	}

	model := TeoAccelerationDomains121601OriginDetailModel{
		OriginType:             fwHelper.StringPointerValueOrNull(originDetail.OriginType),
		Origin:                 fwHelper.StringPointerValueOrNull(originDetail.Origin),
		BackupOrigin:           fwHelper.StringPointerValueOrNull(originDetail.BackupOrigin),
		OriginGroupName:        fwHelper.StringPointerValueOrNull(originDetail.OriginGroupName),
		BackOriginGroupName:    fwHelper.StringPointerValueOrNull(originDetail.BackOriginGroupName),
		PrivateAccess:          fwHelper.StringPointerValueOrNull(originDetail.PrivateAccess),
		PrivateParameters:      privateParameterList,
		HostHeader:             fwHelper.StringPointerValueOrNull(originDetail.HostHeader),
		VodeoSubAppId:          fwHelper.Int64ValueOrNull(originDetail.VodeoSubAppId),
		VodeoDistributionRange: fwHelper.StringPointerValueOrNull(originDetail.VodeoDistributionRange),
		VodeoBucketId:          fwHelper.StringPointerValueOrNull(originDetail.VodeoBucketId),
		VodOriginScope:         fwHelper.StringPointerValueOrNull(originDetail.VodOriginScope),
		VodBucketId:            fwHelper.StringPointerValueOrNull(originDetail.VodBucketId),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601OriginDetailAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601Certificate maps the optional certificate
// block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601Certificate(ctx context.Context, certificate *teov20220901.AccelerationDomainCertificate, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if certificate == nil {
		return types.ObjectNull(TeoAccelerationDomains121601CertificateAttrTypes), diags
	}

	certificates := make([]TeoAccelerationDomains121601CertificateInfoModel, 0, len(certificate.List))
	for _, certificateInfo := range certificate.List {
		if certificateInfo == nil {
			continue
		}

		certificates = append(certificates, TeoAccelerationDomains121601CertificateInfoModel{
			CertId:     fwHelper.StringPointerValueOrNull(certificateInfo.CertId),
			Alias:      fwHelper.StringPointerValueOrNull(certificateInfo.Alias),
			Type:       fwHelper.StringPointerValueOrNull(certificateInfo.Type),
			ExpireTime: fwHelper.StringPointerValueOrNull(certificateInfo.ExpireTime),
			DeployTime: fwHelper.StringPointerValueOrNull(certificateInfo.DeployTime),
			SignAlgo:   fwHelper.StringPointerValueOrNull(certificateInfo.SignAlgo),
			Status:     fwHelper.StringPointerValueOrNull(certificateInfo.Status),
		})
	}

	certificateList, certificateListDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121601CertificateInfoAttrTypes}, certificates)
	diags.Append(certificateListDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601CertificateAttrTypes), diags
	}

	clientCertInfo, clientCertInfoDiags := flattenTeoAccelerationDomains121601MutualTLS(ctx, certificate.ClientCertInfo, diags)
	diags.Append(clientCertInfoDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601CertificateAttrTypes), diags
	}

	upstreamCertInfo, upstreamCertInfoDiags := flattenTeoAccelerationDomains121601UpstreamCertInfo(ctx, certificate.UpstreamCertInfo, diags)
	diags.Append(upstreamCertInfoDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601CertificateAttrTypes), diags
	}

	model := TeoAccelerationDomains121601CertificateModel{
		Mode:             fwHelper.StringPointerValueOrNull(certificate.Mode),
		List:             certificateList,
		ClientCertInfo:   clientCertInfo,
		UpstreamCertInfo: upstreamCertInfo,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601CertificateAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601MutualTLS maps the optional mutual TLS
// block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601MutualTLS(ctx context.Context, mutualTLS *teov20220901.MutualTLS, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if mutualTLS == nil {
		return types.ObjectNull(TeoAccelerationDomains121601MutualTLSAttrTypes), diags
	}

	certInfos := make([]TeoAccelerationDomains121601CertificateInfoModel, 0, len(mutualTLS.CertInfos))
	for _, certificateInfo := range mutualTLS.CertInfos {
		if certificateInfo == nil {
			continue
		}

		certInfos = append(certInfos, TeoAccelerationDomains121601CertificateInfoModel{
			CertId:     fwHelper.StringPointerValueOrNull(certificateInfo.CertId),
			Alias:      fwHelper.StringPointerValueOrNull(certificateInfo.Alias),
			Type:       fwHelper.StringPointerValueOrNull(certificateInfo.Type),
			ExpireTime: fwHelper.StringPointerValueOrNull(certificateInfo.ExpireTime),
			DeployTime: fwHelper.StringPointerValueOrNull(certificateInfo.DeployTime),
			SignAlgo:   fwHelper.StringPointerValueOrNull(certificateInfo.SignAlgo),
			Status:     fwHelper.StringPointerValueOrNull(certificateInfo.Status),
		})
	}

	certInfoList, certInfoDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121601CertificateInfoAttrTypes}, certInfos)
	diags.Append(certInfoDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601MutualTLSAttrTypes), diags
	}

	model := TeoAccelerationDomains121601MutualTLSModel{
		Switch:    fwHelper.StringPointerValueOrNull(mutualTLS.Switch),
		CertInfos: certInfoList,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601MutualTLSAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601UpstreamCertInfo maps the optional
// upstream certificate info block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601UpstreamCertInfo(ctx context.Context, upstreamCertInfo *teov20220901.UpstreamCertInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if upstreamCertInfo == nil {
		return types.ObjectNull(TeoAccelerationDomains121601UpstreamCertInfoAttrTypes), diags
	}

	upstreamMutualTLS, upstreamMutualTLSDiags := flattenTeoAccelerationDomains121601MutualTLS(ctx, upstreamCertInfo.UpstreamMutualTLS, diags)
	diags.Append(upstreamMutualTLSDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601UpstreamCertInfoAttrTypes), diags
	}

	upstreamCertificateVerify, upstreamCertificateVerifyDiags := flattenTeoAccelerationDomains121601OriginCertificateVerify(ctx, upstreamCertInfo.UpstreamCertificateVerify, diags)
	diags.Append(upstreamCertificateVerifyDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601UpstreamCertInfoAttrTypes), diags
	}

	model := TeoAccelerationDomains121601UpstreamCertInfoModel{
		UpstreamMutualTLS:         upstreamMutualTLS,
		UpstreamCertificateVerify: upstreamCertificateVerify,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601UpstreamCertInfoAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121601OriginCertificateVerify maps the optional
// origin certificate verify block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121601OriginCertificateVerify(ctx context.Context, certificateVerify *teov20220901.OriginCertificateVerify, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if certificateVerify == nil {
		return types.ObjectNull(TeoAccelerationDomains121601OriginCertificateVerifyAttrTypes), diags
	}

	customCACerts := make([]TeoAccelerationDomains121601CertificateInfoModel, 0, len(certificateVerify.CustomCACerts))
	for _, certificateInfo := range certificateVerify.CustomCACerts {
		if certificateInfo == nil {
			continue
		}

		customCACerts = append(customCACerts, TeoAccelerationDomains121601CertificateInfoModel{
			CertId:     fwHelper.StringPointerValueOrNull(certificateInfo.CertId),
			Alias:      fwHelper.StringPointerValueOrNull(certificateInfo.Alias),
			Type:       fwHelper.StringPointerValueOrNull(certificateInfo.Type),
			ExpireTime: fwHelper.StringPointerValueOrNull(certificateInfo.ExpireTime),
			DeployTime: fwHelper.StringPointerValueOrNull(certificateInfo.DeployTime),
			SignAlgo:   fwHelper.StringPointerValueOrNull(certificateInfo.SignAlgo),
			Status:     fwHelper.StringPointerValueOrNull(certificateInfo.Status),
		})
	}

	customCACertList, customCACertDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121601CertificateInfoAttrTypes}, customCACerts)
	diags.Append(customCACertDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121601OriginCertificateVerifyAttrTypes), diags
	}

	model := TeoAccelerationDomains121601OriginCertificateVerifyModel{
		VerificationMode: fwHelper.StringPointerValueOrNull(certificateVerify.VerificationMode),
		CustomCACerts:    customCACertList,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121601OriginCertificateVerifyAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}
