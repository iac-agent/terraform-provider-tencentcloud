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

var _ datasource.DataSourceWithConfigure = &TeoAccelerationDomains121603DataSource{}

// NewTeoAccelerationDomains121603DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoAccelerationDomains121603DataSource() datasource.DataSource {
	return &TeoAccelerationDomains121603DataSource{}
}

// TeoAccelerationDomains121603DataSource implements datasource.DataSource for
// tencentcloud_teo_acceleration_domains_1216_03.
type TeoAccelerationDomains121603DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoAccelerationDomains121603DataSourceModel maps the schema attributes.
type TeoAccelerationDomains121603DataSourceModel struct {
	Id                  types.String `tfsdk:"id"`
	ZoneId              types.String `tfsdk:"zone_id"`
	Filters             types.List   `tfsdk:"filters"`
	Order               types.String `tfsdk:"order"`
	Direction           types.String `tfsdk:"direction"`
	Match               types.String `tfsdk:"match"`
	AccelerationDomains types.List   `tfsdk:"acceleration_domains"`
}

// TeoAccelerationDomains121603FilterModel is the element type of filters.
type TeoAccelerationDomains121603FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoAccelerationDomains121603FilterAttrTypes is the object type of the
// filters elements.
var TeoAccelerationDomains121603FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoAccelerationDomains121603DnsVerificationModel is the shape of
// acceleration_domains[].ownership_verification.dns_verification.
type TeoAccelerationDomains121603DnsVerificationModel struct {
	Subdomain   types.String `tfsdk:"subdomain"`
	RecordType  types.String `tfsdk:"record_type"`
	RecordValue types.String `tfsdk:"record_value"`
}

// TeoAccelerationDomains121603DnsVerificationAttrTypes is the object type of
// dns_verification.
var TeoAccelerationDomains121603DnsVerificationAttrTypes = map[string]attr.Type{
	"subdomain":    types.StringType,
	"record_type":  types.StringType,
	"record_value": types.StringType,
}

// TeoAccelerationDomains121603FileVerificationModel is the shape of
// acceleration_domains[].ownership_verification.file_verification.
type TeoAccelerationDomains121603FileVerificationModel struct {
	Path    types.String `tfsdk:"path"`
	Content types.String `tfsdk:"content"`
}

// TeoAccelerationDomains121603FileVerificationAttrTypes is the object type of
// file_verification.
var TeoAccelerationDomains121603FileVerificationAttrTypes = map[string]attr.Type{
	"path":    types.StringType,
	"content": types.StringType,
}

// TeoAccelerationDomains121603NsVerificationModel is the shape of
// acceleration_domains[].ownership_verification.ns_verification.
type TeoAccelerationDomains121603NsVerificationModel struct {
	NameServers types.List `tfsdk:"name_servers"`
}

// TeoAccelerationDomains121603NsVerificationAttrTypes is the object type of
// ns_verification.
var TeoAccelerationDomains121603NsVerificationAttrTypes = map[string]attr.Type{
	"name_servers": types.ListType{ElemType: types.StringType},
}

// TeoAccelerationDomains121603OwnershipVerificationModel is the shape of
// acceleration_domains[].ownership_verification.
type TeoAccelerationDomains121603OwnershipVerificationModel struct {
	DnsVerification  types.Object `tfsdk:"dns_verification"`
	FileVerification types.Object `tfsdk:"file_verification"`
	NsVerification   types.Object `tfsdk:"ns_verification"`
}

// TeoAccelerationDomains121603OwnershipVerificationAttrTypes is the object
// type of ownership_verification.
var TeoAccelerationDomains121603OwnershipVerificationAttrTypes = map[string]attr.Type{
	"dns_verification":  types.ObjectType{AttrTypes: TeoAccelerationDomains121603DnsVerificationAttrTypes},
	"file_verification": types.ObjectType{AttrTypes: TeoAccelerationDomains121603FileVerificationAttrTypes},
	"ns_verification":   types.ObjectType{AttrTypes: TeoAccelerationDomains121603NsVerificationAttrTypes},
}

// TeoAccelerationDomains121603PrivateParameterModel is the element type of
// acceleration_domains[].origin_detail.private_parameters.
type TeoAccelerationDomains121603PrivateParameterModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// TeoAccelerationDomains121603PrivateParameterAttrTypes is the object type of
// private_parameters elements.
var TeoAccelerationDomains121603PrivateParameterAttrTypes = map[string]attr.Type{
	"name":  types.StringType,
	"value": types.StringType,
}

// TeoAccelerationDomains121603OriginDetailModel is the shape of
// acceleration_domains[].origin_detail.
type TeoAccelerationDomains121603OriginDetailModel struct {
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

// TeoAccelerationDomains121603OriginDetailAttrTypes is the object type of
// origin_detail.
var TeoAccelerationDomains121603OriginDetailAttrTypes = map[string]attr.Type{
	"origin_type":              types.StringType,
	"origin":                   types.StringType,
	"backup_origin":            types.StringType,
	"origin_group_name":        types.StringType,
	"back_origin_group_name":   types.StringType,
	"private_access":           types.StringType,
	"private_parameters":       types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603PrivateParameterAttrTypes}},
	"host_header":              types.StringType,
	"vodeo_sub_app_id":         types.Int64Type,
	"vodeo_distribution_range": types.StringType,
	"vodeo_bucket_id":          types.StringType,
	"vod_origin_scope":         types.StringType,
	"vod_bucket_id":            types.StringType,
}

// TeoAccelerationDomains121603CertificateInfoModel is the element type of the
// certificate info lists.
type TeoAccelerationDomains121603CertificateInfoModel struct {
	CertId     types.String `tfsdk:"cert_id"`
	Alias      types.String `tfsdk:"alias"`
	Type       types.String `tfsdk:"type"`
	ExpireTime types.String `tfsdk:"expire_time"`
	DeployTime types.String `tfsdk:"deploy_time"`
	SignAlgo   types.String `tfsdk:"sign_algo"`
	Status     types.String `tfsdk:"status"`
}

// TeoAccelerationDomains121603CertificateInfoAttrTypes is the object type of
// the certificate info elements.
var TeoAccelerationDomains121603CertificateInfoAttrTypes = map[string]attr.Type{
	"cert_id":     types.StringType,
	"alias":       types.StringType,
	"type":        types.StringType,
	"expire_time": types.StringType,
	"deploy_time": types.StringType,
	"sign_algo":   types.StringType,
	"status":      types.StringType,
}

// TeoAccelerationDomains121603MutualTLSModel is the shape of the mutual TLS
// blocks.
type TeoAccelerationDomains121603MutualTLSModel struct {
	Switch    types.String `tfsdk:"switch"`
	CertInfos types.List   `tfsdk:"cert_infos"`
}

// TeoAccelerationDomains121603MutualTLSAttrTypes is the object type of the
// mutual TLS blocks.
var TeoAccelerationDomains121603MutualTLSAttrTypes = map[string]attr.Type{
	"switch":     types.StringType,
	"cert_infos": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertificateInfoAttrTypes}},
}

// TeoAccelerationDomains121603OriginCertificateVerifyModel is the shape of
// acceleration_domains[].certificate.upstream_cert_info.upstream_certificate_verify.
type TeoAccelerationDomains121603OriginCertificateVerifyModel struct {
	VerificationMode types.String `tfsdk:"verification_mode"`
	CustomCACerts    types.List   `tfsdk:"custom_ca_certs"`
}

// TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes is the object
// type of upstream_certificate_verify.
var TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes = map[string]attr.Type{
	"verification_mode": types.StringType,
	"custom_ca_certs":   types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertificateInfoAttrTypes}},
}

// TeoAccelerationDomains121603UpstreamCertInfoModel is the shape of
// acceleration_domains[].certificate.upstream_cert_info.
type TeoAccelerationDomains121603UpstreamCertInfoModel struct {
	UpstreamMutualTLS         types.Object `tfsdk:"upstream_mutual_tls"`
	UpstreamCertificateVerify types.Object `tfsdk:"upstream_certificate_verify"`
}

// TeoAccelerationDomains121603UpstreamCertInfoAttrTypes is the object type of
// upstream_cert_info.
var TeoAccelerationDomains121603UpstreamCertInfoAttrTypes = map[string]attr.Type{
	"upstream_mutual_tls":         types.ObjectType{AttrTypes: TeoAccelerationDomains121603MutualTLSAttrTypes},
	"upstream_certificate_verify": types.ObjectType{AttrTypes: TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes},
}

// TeoAccelerationDomains121603CertificateModel is the shape of
// acceleration_domains[].certificate.
type TeoAccelerationDomains121603CertificateModel struct {
	Mode             types.String `tfsdk:"mode"`
	List             types.List   `tfsdk:"list"`
	ClientCertInfo   types.Object `tfsdk:"client_cert_info"`
	UpstreamCertInfo types.Object `tfsdk:"upstream_cert_info"`
}

// TeoAccelerationDomains121603CertificateAttrTypes is the object type of
// certificate.
var TeoAccelerationDomains121603CertificateAttrTypes = map[string]attr.Type{
	"mode":               types.StringType,
	"list":               types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertificateInfoAttrTypes}},
	"client_cert_info":   types.ObjectType{AttrTypes: TeoAccelerationDomains121603MutualTLSAttrTypes},
	"upstream_cert_info": types.ObjectType{AttrTypes: TeoAccelerationDomains121603UpstreamCertInfoAttrTypes},
}

// TeoAccelerationDomains121603ComplianceRestrictionModel is the element type
// of acceleration_domains[].compliance_restrictions.
type TeoAccelerationDomains121603ComplianceRestrictionModel struct {
	Reason types.String `tfsdk:"reason"`
	Region types.String `tfsdk:"region"`
}

// TeoAccelerationDomains121603ComplianceRestrictionAttrTypes is the object
// type of compliance_restrictions elements.
var TeoAccelerationDomains121603ComplianceRestrictionAttrTypes = map[string]attr.Type{
	"reason": types.StringType,
	"region": types.StringType,
}

// TeoAccelerationDomains121603DomainModel is the element type of
// acceleration_domains.
type TeoAccelerationDomains121603DomainModel struct {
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

// TeoAccelerationDomains121603DomainAttrTypes is the object type of the
// acceleration_domains elements.
var TeoAccelerationDomains121603DomainAttrTypes = map[string]attr.Type{
	"zone_id":               types.StringType,
	"domain_name":           types.StringType,
	"domain_status":         types.StringType,
	"cname":                 types.StringType,
	"ipv6_status":           types.StringType,
	"identification_status": types.StringType,
	"ownership_verification": types.ObjectType{
		AttrTypes: TeoAccelerationDomains121603OwnershipVerificationAttrTypes,
	},
	"origin_detail":     types.ObjectType{AttrTypes: TeoAccelerationDomains121603OriginDetailAttrTypes},
	"origin_protocol":   types.StringType,
	"http_origin_port":  types.Int64Type,
	"https_origin_port": types.Int64Type,
	"certificate": types.ObjectType{
		AttrTypes: TeoAccelerationDomains121603CertificateAttrTypes,
	},
	"created_on":  types.StringType,
	"modified_on": types.StringType,
	"compliance_restrictions": types.ListType{
		ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603ComplianceRestrictionAttrTypes},
	},
}

func (d *TeoAccelerationDomains121603DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_acceleration_domains_1216_03"
}

func (d *TeoAccelerationDomains121603DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of acceleration domains.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID to which the acceleration domain belongs.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. The upper limit of Filters.Values is 20. When this parameter is not specified, all domain information under the current zone-id is returned. The detailed filter conditions are as follows: domain-name: filter by acceleration domain; origin-type: filter by origin type; origin: filter by primary origin address; backup-origin: filter by backup origin address; domain-cname: filter by CNAME; share-cname: filter by shared CNAME.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Field to be filtered.",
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
				Description: "You can sort the returned results by this field. Valid values: created_on: acceleration domain creation time; domain-name: acceleration domain. If not specified, the returned results are sorted by domain-name by default.",
			},
			"direction": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting direction. If the field value is a number, sort by numeric value; if the field value is text, sort by ASCII value. Valid values: asc: ascending order; desc: descending order. If not specified, the default value asc is used.",
			},
			"match": schema.StringAttribute{
				Optional:    true,
				Description: "Matching method. Valid values: all: return acceleration domains that match all query conditions; any: return acceleration domains that match any query condition. If not specified, the default value is all.",
			},
			"acceleration_domains": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Information of all acceleration domains that match the query conditions.",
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
							Description: "Acceleration domain status. Enumerated values: online: effective; process: deploying; offline: disabled; init: ineffective, the site to be activated.",
						},
						"cname": schema.StringAttribute{
							Computed:    true,
							Description: "CNAME address.",
						},
						"ipv6_status": schema.StringAttribute{
							Computed:    true,
							Description: "IPv6 status. Valid values: follow: follow the site IPv6 configuration; on: enabled; off: disabled. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"identification_status": schema.StringAttribute{
							Computed:    true,
							Description: "Acceleration domain ownership verification status. Valid values: pending: pending verification; finished: verification completed. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"ownership_verification": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "When the acceleration domain needs ownership verification before it can continue to provide services, this object carries the information required for the corresponding verification method. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"dns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for DNS resolution verification when CNAME or no-domain access is used. For details, see [site/domain ownership verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.",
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
									Description: "Information required for file verification when CNAME or no-domain access is used. For details, see [site/domain ownership verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"path": schema.StringAttribute{
											Computed:    true,
											Description: "The EdgeOne backend server obtains file verification information in the format of http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current acceleration domain.",
										},
										"content": schema.StringAttribute{
											Computed:    true,
											Description: "Content of the verification file. The content of this field needs to be filled into the txt file returned by the Path field.",
										},
									},
								},
								"ns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for switching DNS servers in NS access. For details, see [modify DNS servers](https://cloud.tencent.com/document/product/1552/90452). Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"name_servers": schema.ListAttribute{
											Computed:    true,
											ElementType: types.StringType,
											Description: "DNS server addresses allocated to the user in NS access; the domain's NameServer needs to be switched to this address.",
										},
									},
								},
							},
						},
						"origin_detail": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Origin information. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"origin_type": schema.StringAttribute{
									Computed:    true,
									Description: "Origin type. Valid values: IP_DOMAIN: IPv4, IPv6 or domain name type origin; COS: Tencent Cloud COS object storage origin; AWS_S3: AWS S3 object storage origin; ORIGIN_GROUP: origin group type origin; VOD: Video on Demand; SPACE: origin uninstallation, currently only available to the allowlist; LB: load balancing, currently only available to the allowlist.",
								},
								"origin": schema.StringAttribute{
									Computed:    true,
									Description: "Origin address, which is divided into the following cases according to the value of OriginType: when OriginType = IP_DOMAIN, this parameter is an IPv4 or IPv6 address or a domain name; when OriginType = COS, this parameter is the access domain name of the COS bucket; when OriginType = AWS_S3, this parameter is the access domain name of the S3 bucket; when OriginType = ORIGIN_GROUP, this parameter is the origin group ID; if an origin group of another site is referenced, the format is {origin group ID}@{ZoneID}, for example: og-testorigin@zone-38moq1z10wwwy; when OriginType = VOD, this parameter is the VOD application ID; when OriginType = LB, this parameter is the load balancer instance ID, and this feature is currently only available to the allowlist; if a load balancer of another site is referenced, the format is {load balancer ID}@{ZoneID}, for example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy; when OriginType = SPACE, this parameter is the origin uninstallation space ID, and this feature is currently only available to the allowlist.",
								},
								"backup_origin": schema.StringAttribute{
									Computed:    true,
									Description: "Backup origin group ID. This parameter takes effect only when OriginType = ORIGIN_GROUP and a backup origin group is configured.",
								},
								"origin_group_name": schema.StringAttribute{
									Computed:    true,
									Description: "Primary origin group name. This parameter returns a value when OriginType = ORIGIN_GROUP.",
								},
								"back_origin_group_name": schema.StringAttribute{
									Computed:    true,
									Description: "Backup origin group name. This parameter takes effect only when OriginType = ORIGIN_GROUP and a backup origin group is configured.",
								},
								"private_access": schema.StringAttribute{
									Computed:    true,
									Description: "Specifies whether access to the private object storage origin is allowed. This parameter takes effect only when OriginType = COS or AWS_S3. Valid values: on: use private authentication; off: do not use private authentication. If not specified, the default value is off.",
								},
								"private_parameters": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Parameters used for private authentication. This parameter takes effect only when OriginType = PrivateAccess = on. Note: this field may return null, indicating that no valid value can be obtained.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Computed:    true,
												Description: "Private authentication parameter name. Valid values: AccessKeyId: authentication parameter Access Key ID; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: authentication version, v2 or v4; Region: bucket region.",
											},
											"value": schema.StringAttribute{
												Computed:    true,
												Sensitive:   true,
												Description: "Private authentication parameter value.",
											},
										},
									},
								},
								"host_header": schema.StringAttribute{
									Computed:    true,
									Description: "Currently configured origin-pull HOST header.",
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
									Description: "MO bucket ID. Required when the distribution range (DistributionRange) is bucket (Bucket).",
								},
								"vod_origin_scope": schema.StringAttribute{
									Computed:    true,
									Description: "VOD origin-pull scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the VOD application corresponding to the current origin, default value is all; bucket: files in a specified bucket under the VOD application corresponding to the current origin. The bucket is specified through the parameter VodBucketId.",
								},
								"vod_bucket_id": schema.StringAttribute{
									Computed:    true,
									Description: "VOD bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: the storage ID of the bucket in the VOD Professional Edition application.",
								},
							},
						},
						"origin_protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Origin-pull protocol. Valid values: FOLLOW: protocol follow; HTTP: HTTP protocol origin-pull; HTTPS: HTTPS protocol origin-pull. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"http_origin_port": schema.Int64Attribute{
							Computed:    true,
							Description: "HTTP origin-pull port. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"https_origin_port": schema.Int64Attribute{
							Computed:    true,
							Description: "HTTPS origin-pull port. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"certificate": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Acceleration domain certificate information. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"mode": schema.StringAttribute{
									Computed:    true,
									Description: "Mode for configuring the server certificate. Valid values: disable: do not configure a server certificate; eofreecert: apply for a free certificate through automatic verification and deploy it. For verification methods, see [verification methods supported by free certificate application](https://cloud.tencent.com/document/product/1552/90437). - In NS or DNSPod hosted access mode, only automatic verification is supported for applying for a free certificate. - If free certificate application fails, certificate deployment fails; you can obtain the failure reason through the check free certificate application result API. eofreecert_manual: deploy a free certificate applied for through DNS delegation verification or file verification. Before deploying the free certificate, you need to trigger the apply for free certificate API to apply for a free certificate. After the free certificate is successfully applied for, you can deploy the free certificate through this enumerated value. Note: when deploying a free certificate, make sure a successfully applied free certificate already exists. You can check whether a successfully applied free certificate currently exists through the check free certificate application result API. sslcert: configure an SSL hosted server certificate.",
								},
								"list": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Server certificate list; the related certificates are deployed on the EO access side. Note: this field may return null, indicating that no valid value can be obtained.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"cert_id": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).",
											},
											"alias": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate alias.",
											},
											"type": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.",
											},
											"expire_time": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate expiration time.",
											},
											"deploy_time": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate deployment time.",
											},
											"sign_algo": schema.StringAttribute{
												Computed:    true,
												Description: "Signature algorithm.",
											},
											"status": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.",
											},
										},
									},
								},
								"client_cert_info": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "In the edge mutual authentication scenario, this field is the client's CA certificate, deployed in the EO node and used by the EO node to authenticate the client certificate.",
									Attributes: map[string]schema.Attribute{
										"switch": schema.StringAttribute{
											Computed:    true,
											Description: "Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.",
										},
										"cert_infos": schema.ListNestedAttribute{
											Computed:    true,
											Description: "Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to be passed the CertId of the corresponding certificate. You can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"cert_id": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).",
													},
													"alias": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate alias.",
													},
													"type": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.",
													},
													"expire_time": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate expiration time.",
													},
													"deploy_time": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate deployment time.",
													},
													"sign_algo": schema.StringAttribute{
														Computed:    true,
														Description: "Signature algorithm.",
													},
													"status": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.",
													},
												},
											},
										},
									},
								},
								"upstream_cert_info": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Used to respectively enable/disable origin-pull mutual authentication and origin certificate verification. The certificate for origin-pull mutual authentication is carried by EO when pulling from the origin, and the origin can choose to verify this certificate to ensure the request comes from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used by the EO node to verify whether the origin certificate is trusted.",
									Attributes: map[string]schema.Attribute{
										"upstream_mutual_tls": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "In the origin-pull mutual authentication scenario, this field is the certificate carried by the EO node when pulling from the origin (public key and private key are sufficient), deployed in the EO node and used by the origin to authenticate the EO node. When used as an input parameter, not filling it in means keeping the original configuration.",
											Attributes: map[string]schema.Attribute{
												"switch": schema.StringAttribute{
													Computed:    true,
													Description: "Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.",
												},
												"cert_infos": schema.ListNestedAttribute{
													Computed:    true,
													Description: "Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to be passed the CertId of the corresponding certificate. You can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).",
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"cert_id": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).",
															},
															"alias": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate alias.",
															},
															"type": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.",
															},
															"expire_time": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate expiration time.",
															},
															"deploy_time": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate deployment time.",
															},
															"sign_algo": schema.StringAttribute{
																Computed:    true,
																Description: "Signature algorithm.",
															},
															"status": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.",
															},
														},
													},
												},
											},
										},
										"upstream_certificate_verify": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "In the origin certificate verification scenario, this field is the CA certificate used by the EO node to verify the server certificate when pulling from the origin, deployed in the EO node and used by the EO node to authenticate the origin certificate. When used as an input parameter, not filling it in means keeping the original configuration.",
											Attributes: map[string]schema.Attribute{
												"verification_mode": schema.StringAttribute{
													Computed:    true,
													Description: "Origin certificate verification mode. Valid values: disable: disable origin certificate verification. custom_ca: use a specified trusted CA certificate for verification.",
												},
												"custom_ca_certs": schema.ListNestedAttribute{
													Computed:    true,
													Description: "List of specified trusted CA certificates. The origin certificate must be signed by this CA to pass verification. Note: this parameter is required only when VerificationMode is custom_ca, specifying the trusted CA certificate information. When OriginCertificateVerify is used as an input parameter in ModifyHostsCertificate, this parameter only needs to be passed the CertId of the corresponding certificate. You can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).",
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"cert_id": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL certificate list](https://console.cloud.tencent.com/ssl).",
															},
															"alias": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate alias.",
															},
															"type": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate type. Valid values: default: default certificate; upload: user uploaded; managed: Tencent Cloud managed.",
															},
															"expire_time": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate expiration time.",
															},
															"deploy_time": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate deployment time.",
															},
															"sign_algo": schema.StringAttribute{
																Computed:    true,
																Description: "Signature algorithm.",
															},
															"status": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate status. Valid values: deployed: deployed; processing: deploying; applying: applying; failed: application failed; issued: binding failed.",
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
							Description: "Modification time.",
						},
						"compliance_restrictions": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of regional access restrictions generated for the domain due to compliance issues.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"reason": schema.StringAttribute{
										Computed:    true,
										Description: "Reason for issuing the access restriction. Enumerated values: ICP_RECORD_REQUIRED: ICP filing not completed; GOVERNMENT_ORDER: government order.",
									},
									"region": schema.StringAttribute{
										Computed:    true,
										Description: "Specific country/region code of the restricted access region, using the ISO 3166 country/region code standard. For the parameter format, see: https://www.iso.org/iso-3166-country-codes.html.",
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
func (d *TeoAccelerationDomains121603DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoAccelerationDomains121603DataSourceModel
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
		var filters []TeoAccelerationDomains121603FilterModel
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
	// acceleration domain list; the total count stays an internal paging detail.
	accelerationDomains, err := service.DescribeTeoAccelerationDomains(ctx, describeAccelerationDomainsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO acceleration domains",
			fmt.Sprintf("DescribeAccelerationDomains failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoAccelerationDomains121603DomainModel, 0, len(accelerationDomains))
	for _, item := range accelerationDomains {
		if item == nil {
			continue
		}

		domain, diags := flattenTeoAccelerationDomains121603Domain(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, domain)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603DomainAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.AccelerationDomains = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoAccelerationDomains121603Domain maps one SDK acceleration domain
// into its model.
func flattenTeoAccelerationDomains121603Domain(ctx context.Context, domain *teov20220901.AccelerationDomain) (model TeoAccelerationDomains121603DomainModel, diags diag.Diagnostics) {
	complianceRestrictions := make([]TeoAccelerationDomains121603ComplianceRestrictionModel, 0, len(domain.ComplianceRestrictions))
	for _, restriction := range domain.ComplianceRestrictions {
		if restriction == nil {
			continue
		}

		complianceRestrictions = append(complianceRestrictions, TeoAccelerationDomains121603ComplianceRestrictionModel{
			Reason: fwHelper.StringPointerValueOrNull(restriction.Reason),
			Region: fwHelper.StringPointerValueOrNull(restriction.Region),
		})
	}

	complianceRestrictionList, complianceRestrictionDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603ComplianceRestrictionAttrTypes}, complianceRestrictions)
	diags.Append(complianceRestrictionDiags...)
	if diags.HasError() {
		return
	}

	model = TeoAccelerationDomains121603DomainModel{
		ZoneId:                 fwHelper.StringPointerValueOrNull(domain.ZoneId),
		DomainName:             fwHelper.StringPointerValueOrNull(domain.DomainName),
		DomainStatus:           fwHelper.StringPointerValueOrNull(domain.DomainStatus),
		Cname:                  fwHelper.StringPointerValueOrNull(domain.Cname),
		IPv6Status:             fwHelper.StringPointerValueOrNull(domain.IPv6Status),
		IdentificationStatus:   fwHelper.StringPointerValueOrNull(domain.IdentificationStatus),
		OriginProtocol:         fwHelper.StringPointerValueOrNull(domain.OriginProtocol),
		HttpOriginPort:         fwHelper.Int64ValueFromUint(domain.HttpOriginPort),
		HttpsOriginPort:        fwHelper.Int64ValueFromUint(domain.HttpsOriginPort),
		CreatedOn:              fwHelper.StringPointerValueOrNull(domain.CreatedOn),
		ModifiedOn:             fwHelper.StringPointerValueOrNull(domain.ModifiedOn),
		ComplianceRestrictions: complianceRestrictionList,
	}

	model.OwnershipVerification, diags = flattenTeoAccelerationDomains121603OwnershipVerification(ctx, domain.OwnershipVerification, diags)
	if diags.HasError() {
		return
	}

	model.OriginDetail, diags = flattenTeoAccelerationDomains121603OriginDetail(ctx, domain.OriginDetail, diags)
	if diags.HasError() {
		return
	}

	model.Certificate, diags = flattenTeoAccelerationDomains121603Certificate(ctx, domain.Certificate, diags)

	return
}

// flattenTeoAccelerationDomains121603OwnershipVerification maps the optional
// ownership verification block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OwnershipVerification(ctx context.Context, ownershipVerification *teov20220901.OwnershipVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if ownershipVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
	}

	dnsVerification := types.ObjectNull(TeoAccelerationDomains121603DnsVerificationAttrTypes)
	if ownershipVerification.DnsVerification != nil {
		dnsVerificationModel := TeoAccelerationDomains121603DnsVerificationModel{
			Subdomain:   fwHelper.StringPointerValueOrNull(ownershipVerification.DnsVerification.Subdomain),
			RecordType:  fwHelper.StringPointerValueOrNull(ownershipVerification.DnsVerification.RecordType),
			RecordValue: fwHelper.StringPointerValueOrNull(ownershipVerification.DnsVerification.RecordValue),
		}

		value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603DnsVerificationAttrTypes, dnsVerificationModel)
		diags.Append(valueDiags...)
		if diags.HasError() {
			return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
		}

		dnsVerification = value
	}

	fileVerification := types.ObjectNull(TeoAccelerationDomains121603FileVerificationAttrTypes)
	if ownershipVerification.FileVerification != nil {
		fileVerificationModel := TeoAccelerationDomains121603FileVerificationModel{
			Path:    fwHelper.StringPointerValueOrNull(ownershipVerification.FileVerification.Path),
			Content: fwHelper.StringPointerValueOrNull(ownershipVerification.FileVerification.Content),
		}

		value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603FileVerificationAttrTypes, fileVerificationModel)
		diags.Append(valueDiags...)
		if diags.HasError() {
			return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
		}

		fileVerification = value
	}

	nsVerification := types.ObjectNull(TeoAccelerationDomains121603NsVerificationAttrTypes)
	if ownershipVerification.NsVerification != nil {
		nsVerificationModel := TeoAccelerationDomains121603NsVerificationModel{
			NameServers: fwHelper.ListFromPointers(ctx, types.StringType, ownershipVerification.NsVerification.NameServers, &diags),
		}
		if diags.HasError() {
			return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
		}

		value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603NsVerificationAttrTypes, nsVerificationModel)
		diags.Append(valueDiags...)
		if diags.HasError() {
			return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
		}

		nsVerification = value
	}

	model := TeoAccelerationDomains121603OwnershipVerificationModel{
		DnsVerification:  dnsVerification,
		FileVerification: fileVerification,
		NsVerification:   nsVerification,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603OwnershipVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603OriginDetail maps the optional origin
// detail block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OriginDetail(ctx context.Context, originDetail *teov20220901.OriginDetail, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if originDetail == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OriginDetailAttrTypes), diags
	}

	privateParameters := make([]TeoAccelerationDomains121603PrivateParameterModel, 0, len(originDetail.PrivateParameters))
	for _, privateParameter := range originDetail.PrivateParameters {
		if privateParameter == nil {
			continue
		}

		privateParameters = append(privateParameters, TeoAccelerationDomains121603PrivateParameterModel{
			Name:  fwHelper.StringPointerValueOrNull(privateParameter.Name),
			Value: fwHelper.StringPointerValueOrNull(privateParameter.Value),
		})
	}

	privateParameterList, privateParameterDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603PrivateParameterAttrTypes}, privateParameters)
	diags.Append(privateParameterDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OriginDetailAttrTypes), diags
	}

	model := TeoAccelerationDomains121603OriginDetailModel{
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

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603OriginDetailAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603Certificate maps the optional certificate
// block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603Certificate(ctx context.Context, certificate *teov20220901.AccelerationDomainCertificate, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if certificate == nil {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	certificateList, certificateListDiags := flattenTeoAccelerationDomains121603CertificateInfoList(ctx, certificate.List, diags)
	diags.Append(certificateListDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	clientCertInfo, clientCertInfoDiags := flattenTeoAccelerationDomains121603MutualTLS(ctx, certificate.ClientCertInfo, diags)
	if clientCertInfoDiags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), clientCertInfoDiags
	}

	upstreamCertInfo, upstreamCertInfoDiags := flattenTeoAccelerationDomains121603UpstreamCertInfo(ctx, certificate.UpstreamCertInfo, diags)
	if upstreamCertInfoDiags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), upstreamCertInfoDiags
	}

	model := TeoAccelerationDomains121603CertificateModel{
		Mode:             fwHelper.StringPointerValueOrNull(certificate.Mode),
		List:             certificateList,
		ClientCertInfo:   clientCertInfo,
		UpstreamCertInfo: upstreamCertInfo,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603CertificateAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603CertificateInfoList maps a certificate
// info list into its model list.
func flattenTeoAccelerationDomains121603CertificateInfoList(ctx context.Context, certificateInfos []*teov20220901.CertificateInfo, diags diag.Diagnostics) (types.List, diag.Diagnostics) {
	items := make([]TeoAccelerationDomains121603CertificateInfoModel, 0, len(certificateInfos))
	for _, certificateInfo := range certificateInfos {
		if certificateInfo == nil {
			continue
		}

		items = append(items, TeoAccelerationDomains121603CertificateInfoModel{
			CertId:     fwHelper.StringPointerValueOrNull(certificateInfo.CertId),
			Alias:      fwHelper.StringPointerValueOrNull(certificateInfo.Alias),
			Type:       fwHelper.StringPointerValueOrNull(certificateInfo.Type),
			ExpireTime: fwHelper.StringPointerValueOrNull(certificateInfo.ExpireTime),
			DeployTime: fwHelper.StringPointerValueOrNull(certificateInfo.DeployTime),
			SignAlgo:   fwHelper.StringPointerValueOrNull(certificateInfo.SignAlgo),
			Status:     fwHelper.StringPointerValueOrNull(certificateInfo.Status),
		})
	}

	return types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertificateInfoAttrTypes}, items)
}

// flattenTeoAccelerationDomains121603MutualTLS maps the optional mutual TLS
// block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603MutualTLS(ctx context.Context, mutualTLS *teov20220901.MutualTLS, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if mutualTLS == nil {
		return types.ObjectNull(TeoAccelerationDomains121603MutualTLSAttrTypes), diags
	}

	certInfos, certInfosDiags := flattenTeoAccelerationDomains121603CertificateInfoList(ctx, mutualTLS.CertInfos, diags)
	diags.Append(certInfosDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603MutualTLSAttrTypes), diags
	}

	model := TeoAccelerationDomains121603MutualTLSModel{
		Switch:    fwHelper.StringPointerValueOrNull(mutualTLS.Switch),
		CertInfos: certInfos,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603MutualTLSAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603UpstreamCertInfo maps the optional
// upstream certificate info block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603UpstreamCertInfo(ctx context.Context, upstreamCertInfo *teov20220901.UpstreamCertInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if upstreamCertInfo == nil {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	upstreamMutualTLS, upstreamMutualTLSDiags := flattenTeoAccelerationDomains121603MutualTLS(ctx, upstreamCertInfo.UpstreamMutualTLS, diags)
	diags.Append(upstreamMutualTLSDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	upstreamCertificateVerify, upstreamCertificateVerifyDiags := flattenTeoAccelerationDomains121603OriginCertificateVerify(ctx, upstreamCertInfo.UpstreamCertificateVerify, diags)
	diags.Append(upstreamCertificateVerifyDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	model := TeoAccelerationDomains121603UpstreamCertInfoModel{
		UpstreamMutualTLS:         upstreamMutualTLS,
		UpstreamCertificateVerify: upstreamCertificateVerify,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603UpstreamCertInfoAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603OriginCertificateVerify maps the optional
// origin certificate verify block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OriginCertificateVerify(ctx context.Context, certificateVerify *teov20220901.OriginCertificateVerify, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if certificateVerify == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes), diags
	}

	customCACerts, customCACertsDiags := flattenTeoAccelerationDomains121603CertificateInfoList(ctx, certificateVerify.CustomCACerts, diags)
	diags.Append(customCACertsDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes), diags
	}

	model := TeoAccelerationDomains121603OriginCertificateVerifyModel{
		VerificationMode: fwHelper.StringPointerValueOrNull(certificateVerify.VerificationMode),
		CustomCACerts:    customCACerts,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}
