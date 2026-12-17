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

// TeoAccelerationDomains121603FilterAttrTypes is the object type of the filters
// elements.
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

// TeoAccelerationDomains121603OwnershipVerificationAttrTypes is the object type
// of ownership_verification.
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
	OriginType            types.String `tfsdk:"origin_type"`
	Origin                types.String `tfsdk:"origin"`
	BackupOrigin          types.String `tfsdk:"backup_origin"`
	OriginGroupName       types.String `tfsdk:"origin_group_name"`
	BackOriginGroupName   types.String `tfsdk:"back_origin_group_name"`
	PrivateAccess         types.String `tfsdk:"private_access"`
	PrivateParameters     types.List   `tfsdk:"private_parameters"`
	HostHeader            types.String `tfsdk:"host_header"`
	VodeoSubAppId         types.Int64  `tfsdk:"vodeo_sub_app_id"`
	VodeoDistributionRang types.String `tfsdk:"vodeo_distribution_range"`
	VodeoBucketId         types.String `tfsdk:"vodeo_bucket_id"`
	VodOriginScope        types.String `tfsdk:"vod_origin_scope"`
	VodBucketId           types.String `tfsdk:"vod_bucket_id"`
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

// TeoAccelerationDomains121603CertificateInfoModel is the element type of
// acceleration_domains[].certificate.list.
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
// certificate info elements.
var TeoAccelerationDomains121603CertificateInfoAttrTypes = map[string]attr.Type{
	"cert_id":     types.StringType,
	"alias":       types.StringType,
	"type":        types.StringType,
	"expire_time": types.StringType,
	"deploy_time": types.StringType,
	"sign_algo":   types.StringType,
	"status":      types.StringType,
}

// TeoAccelerationDomains121603MutualTLSModel is the shape of
// acceleration_domains[].certificate.client_cert_info.
type TeoAccelerationDomains121603MutualTLSModel struct {
	Switch    types.String `tfsdk:"switch"`
	CertInfos types.List   `tfsdk:"cert_infos"`
}

// TeoAccelerationDomains121603MutualTLSAttrTypes is the object type of the
// mutual TLS objects.
var TeoAccelerationDomains121603MutualTLSAttrTypes = map[string]attr.Type{
	"switch":     types.StringType,
	"cert_infos": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertificateInfoAttrTypes}},
}

// TeoAccelerationDomains121603OriginCertificateVerifyModel is the shape of
// acceleration_domains[].certificate.upstream_cert_info.upstream_certificate_verify.
type TeoAccelerationDomains121603OriginCertificateVerifyModel struct {
	VerificationMode types.String `tfsdk:"verification_mode"`
	CustomCaCerts    types.List   `tfsdk:"custom_ca_certs"`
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
	UpstreamMutualTls         types.Object `tfsdk:"upstream_mutual_tls"`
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

// TeoAccelerationDomains121603ComplianceRestrictionModel is the element type of
// acceleration_domains[].compliance_restrictions.
type TeoAccelerationDomains121603ComplianceRestrictionModel struct {
	Reason types.String `tfsdk:"reason"`
	Region types.String `tfsdk:"region"`
}

// TeoAccelerationDomains121603ComplianceRestrictionAttrTypes is the object type
// of compliance_restrictions elements.
var TeoAccelerationDomains121603ComplianceRestrictionAttrTypes = map[string]attr.Type{
	"reason": types.StringType,
	"region": types.StringType,
}

// TeoAccelerationDomains121603AccelerationDomainModel is the element type of
// acceleration_domains.
type TeoAccelerationDomains121603AccelerationDomainModel struct {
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

// TeoAccelerationDomains121603AccelerationDomainAttrTypes is the object type of
// acceleration_domains elements.
var TeoAccelerationDomains121603AccelerationDomainAttrTypes = map[string]attr.Type{
	"zone_id":                 types.StringType,
	"domain_name":             types.StringType,
	"domain_status":           types.StringType,
	"cname":                   types.StringType,
	"ipv6_status":             types.StringType,
	"identification_status":   types.StringType,
	"ownership_verification":  types.ObjectType{AttrTypes: TeoAccelerationDomains121603OwnershipVerificationAttrTypes},
	"origin_detail":           types.ObjectType{AttrTypes: TeoAccelerationDomains121603OriginDetailAttrTypes},
	"origin_protocol":         types.StringType,
	"http_origin_port":        types.Int64Type,
	"https_origin_port":       types.Int64Type,
	"certificate":             types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertificateAttrTypes},
	"created_on":              types.StringType,
	"modified_on":             types.StringType,
	"compliance_restrictions": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603ComplianceRestrictionAttrTypes}},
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
				Description: "ID of the site to which the acceleration domain belongs.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. The maximum value of Filters.Values is 20. If this parameter is not filled in, all domain information under the current zone-id is returned. Detailed filter conditions: domain-name: filter by acceleration domain name; origin-type: filter by origin type; origin: filter by primary origin address; backup-origin: filter by secondary origin address; domain-cname: filter by CNAME; share-cname: filter by shared CNAME.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Field to be filtered.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter values of the field.",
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
				Description: "Sort the returned results by this field. Valid values: created_on: acceleration domain creation time; domain-name: acceleration domain. If not filled in, the returned results are sorted by domain-name by default.",
			},
			"direction": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting direction. If the field value is numeric, sort by numeric size; if the field value is text, sort by ASCII code size. Valid values: asc: ascending order; desc: descending order. The default value asc is used if not filled in.",
			},
			"match": schema.StringAttribute{
				Optional:    true,
				Description: "Matching mode. Valid values: all: return acceleration domains matching all query conditions; any: return acceleration domains matching any query condition. The default value is all when not filled in.",
			},
			"acceleration_domains": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Information of all acceleration domains that meet the query conditions.",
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
							Description: "Acceleration domain status. Enum values: online: effective; process: deploying; offline: disabled; init: not effective, site pending activation.",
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
									Description: "Information required for DNS resolution verification in CNAME or domain-less access scenarios. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.",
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
									Description: "Information required for file verification in CNAME or domain-less access scenarios. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"path": schema.StringAttribute{
											Computed:    true,
											Description: "The EdgeOne backend server obtains file verification information in the format of http://{Host}{URL Path} (for example, http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part that you need to create, and Host is the current acceleration domain.",
										},
										"content": schema.StringAttribute{
											Computed:    true,
											Description: "Content of the verification file. The content of this field needs to be filled in the txt file returned by the Path field.",
										},
									},
								},
								"ns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required to switch DNS servers in NS access mode. For details, see [Modify DNS Servers](https://cloud.tencent.com/document/product/1552/90452). Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"name_servers": schema.ListAttribute{
											Computed:    true,
											ElementType: types.StringType,
											Description: "DNS server addresses assigned to users in NS access mode; the domain NameServer needs to be switched to these addresses.",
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
									Description: "Origin type. Valid values: IP_DOMAIN: IPv4, IPv6 or domain name type origin; COS: Tencent Cloud COS object storage origin; AWS_S3: AWS S3 object storage origin; ORIGIN_GROUP: origin group type origin; VOD: Video on Demand; SPACE: origin offload, currently only open to the allowlist; LB: load balancing, currently only open to the allowlist.",
								},
								"origin": schema.StringAttribute{
									Computed:    true,
									Description: "Origin address, which varies according to the value of OriginType: when OriginType = IP_DOMAIN, this parameter is an IPv4 address, IPv6 address or domain name; when OriginType = COS, this parameter is the access domain name of the COS bucket; when OriginType = AWS_S3, this parameter is the access domain name of the S3 bucket; when OriginType = ORIGIN_GROUP, this parameter is the origin group ID; if an origin group of another site is referenced, the format is {origin group ID}@{ZoneID}, for example: og-testorigin@zone-38moq1z10wwwy; when OriginType = VOD, fill in the VOD application ID; when OriginType = LB, fill in the load balancing instance ID, this feature is currently only open to the allowlist; if the load balancing of another site is referenced, the format is {load balancing ID}@{ZoneID}, for example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy; when OriginType = SPACE, fill in the origin offload space ID, this feature is currently only open to the allowlist.",
								},
								"backup_origin": schema.StringAttribute{
									Computed:    true,
									Description: "Secondary origin group ID. This parameter takes effect only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.",
								},
								"origin_group_name": schema.StringAttribute{
									Computed:    true,
									Description: "Primary origin group name. This parameter returns a value when OriginType = ORIGIN_GROUP.",
								},
								"back_origin_group_name": schema.StringAttribute{
									Computed:    true,
									Description: "Secondary origin group name. This parameter takes effect only when OriginType = ORIGIN_GROUP and a secondary origin group is configured.",
								},
								"private_access": schema.StringAttribute{
									Computed:    true,
									Description: "Specifies whether access to private object storage origins is allowed. This parameter takes effect only when OriginType = COS or AWS_S3. Valid values: on: use private authentication; off: do not use private authentication. If not filled in, the default value is off.",
								},
								"private_parameters": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Private authentication parameters. This parameter takes effect only when OriginType PrivateAccess = on. Note: this field may return null, indicating that no valid value can be obtained.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Computed:    true,
												Description: "Private authentication parameter name. Valid values: AccessKeyId: authentication parameter Access Key ID; SecretAccessKey: authentication parameter Secret Access Key; SignatureVersion: authentication version, v2 or v4; Region: bucket region.",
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
									Description: "Currently configured origin Host header.",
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
									Description: "MO bucket ID. Required when distribution range (DistributionRange) is Bucket.",
								},
								"vod_origin_scope": schema.StringAttribute{
									Computed:    true,
									Description: "VOD origin scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the VOD application corresponding to the current origin, the default value is all; bucket: files in a specified bucket under the VOD application corresponding to the current origin. The bucket is specified by the parameter VodBucketId.",
								},
								"vod_bucket_id": schema.StringAttribute{
									Computed:    true,
									Description: "VOD bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: the storage ID of the bucket under the VOD professional edition application.",
								},
							},
						},
						"origin_protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Origin protocol. Valid values: FOLLOW: protocol follow; HTTP: HTTP protocol origin; HTTPS: HTTPS protocol origin. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"http_origin_port": schema.Int64Attribute{
							Computed:    true,
							Description: "HTTP origin port. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"https_origin_port": schema.Int64Attribute{
							Computed:    true,
							Description: "HTTPS origin port. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"certificate": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Acceleration domain certificate information. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"mode": schema.StringAttribute{
									Computed:    true,
									Description: "Mode of configuring the server certificate. Valid values: disable: do not configure a server certificate; eofreecert: apply for and deploy a free certificate through automatic verification. For details of the verification methods, see [Verification Methods Supported by Free Certificate Application](https://cloud.tencent.com/document/product/1552/90437). In NS or DNSPod hosted access mode, only automatic verification is supported for applying for a free certificate. If the free certificate application fails, the certificate deployment will fail. You can obtain the failure reason through the Check Free Certificate Application Result API. eofreecert_manual: deploy a free certificate applied for through DNS delegation verification or file verification. Before deploying the free certificate, you need to call the Apply for Free Certificate API to apply for a free certificate. After the free certificate is successfully applied for, you can deploy the free certificate with this enumeration value. Note: when deploying a free certificate, make sure that a successfully applied free certificate already exists. You can check whether a successfully applied free certificate exists through the Check Free Certificate Application Result API. sslcert: configure an SSL managed server certificate.",
								},
								"list": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Server certificate list. Related certificates are deployed on the EO entry side. Note: this field may return null, indicating that no valid value can be obtained.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"cert_id": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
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
									Description: "In the edge mutual authentication scenario, this field is the client CA certificate, deployed in EO nodes and used by EO nodes to authenticate client certificates.",
									Attributes: map[string]schema.Attribute{
										"switch": schema.StringAttribute{
											Computed:    true,
											Description: "Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.",
										},
										"cert_infos": schema.ListNestedAttribute{
											Computed:    true,
											Description: "Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"cert_id": schema.StringAttribute{
														Computed:    true,
														Description: "Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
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
									Description: "Used to enable or disable upstream mutual authentication and origin certificate verification respectively. The certificate for upstream mutual authentication is carried by EO when pulling from the origin, and the origin can choose to verify this certificate to ensure that the request comes from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used by EO nodes to verify whether the origin certificate is trusted.",
									Attributes: map[string]schema.Attribute{
										"upstream_mutual_tls": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "In the upstream mutual authentication scenario, this field is the certificate (including public key and private key) carried by EO nodes when pulling from the origin, deployed in EO nodes and used by the origin to authenticate EO nodes. When used as an input parameter, leaving it blank means keeping the original configuration.",
											Attributes: map[string]schema.Attribute{
												"switch": schema.StringAttribute{
													Computed:    true,
													Description: "Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.",
												},
												"cert_infos": schema.ListNestedAttribute{
													Computed:    true,
													Description: "Mutual authentication certificate list. Note: when MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"cert_id": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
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
											Description: "In the origin certificate verification scenario, this field is the CA certificate used by EO nodes for verification when pulling from the origin, deployed in EO nodes and used by EO nodes to authenticate server certificates. When used as an input parameter, leaving it blank means keeping the original configuration.",
											Attributes: map[string]schema.Attribute{
												"verification_mode": schema.StringAttribute{
													Computed:    true,
													Description: "Origin certificate verification mode. Valid values: disable: disable origin certificate verification; custom_ca: use the specified trusted CA certificate for verification.",
												},
												"custom_ca_certs": schema.ListNestedAttribute{
													Computed:    true,
													Description: "List of specified trusted CA certificates. The origin certificate needs to be issued by this CA to pass verification. Note: this parameter needs to be passed only when VerificationMode is custom_ca, specifying the trusted CA certificate information. When OriginCertificateVerify is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"cert_id": schema.StringAttribute{
																Computed:    true,
																Description: "Certificate ID. It comes from the SSL side. You can view CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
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
										Description: "Reason for issuing the access restriction. Enum values: ICP_RECORD_REQUIRED: ICP record not filed; GOVERNMENT_ORDER: government order.",
									},
									"region": schema.StringAttribute{
										Computed:    true,
										Description: "Specific country/region code of the restricted area, using the ISO 3166 country/region code standard. Parameter format: see the link: https://www.iso.org/iso-3166-country-codes.html.",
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

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoAccelerationDomains121603FilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		advancedFilters := make([]*teov20220901.AdvancedFilter, 0, len(filters))
		for i := range filters {
			advancedFilter := &teov20220901.AdvancedFilter{}
			if !filters[i].Name.IsNull() && !filters[i].Name.IsUnknown() {
				advancedFilter.Name = filters[i].Name.ValueStringPointer()
			}

			advancedFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			if !filters[i].Fuzzy.IsNull() && !filters[i].Fuzzy.IsUnknown() {
				advancedFilter.Fuzzy = filters[i].Fuzzy.ValueBoolPointer()
			}

			advancedFilters = append(advancedFilters, advancedFilter)
		}

		describeAccelerationDomainsRequest.Filters = advancedFilters
	}

	describeAccelerationDomainsRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeAccelerationDomainsRequest.Direction = fwHelper.StringPointerFromValue(config.Direction)
	describeAccelerationDomainsRequest.Match = fwHelper.StringPointerFromValue(config.Match)

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// acceleration domain list; the total count stays an internal paging detail.
	domains, err := service.DescribeTeoAccelerationDomains(ctx, describeAccelerationDomainsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO acceleration domains",
			fmt.Sprintf("DescribeAccelerationDomains failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoAccelerationDomains121603AccelerationDomainModel, 0, len(domains))
	var diags diag.Diagnostics
	for _, item := range domains {
		if item == nil {
			continue
		}

		model := TeoAccelerationDomains121603AccelerationDomainModel{
			ZoneId:               fwHelper.StringPointerValueOrNull(item.ZoneId),
			DomainName:           fwHelper.StringPointerValueOrNull(item.DomainName),
			DomainStatus:         fwHelper.StringPointerValueOrNull(item.DomainStatus),
			Cname:                fwHelper.StringPointerValueOrNull(item.Cname),
			IPv6Status:           fwHelper.StringPointerValueOrNull(item.IPv6Status),
			IdentificationStatus: fwHelper.StringPointerValueOrNull(item.IdentificationStatus),
			OriginProtocol:       fwHelper.StringPointerValueOrNull(item.OriginProtocol),
			HttpOriginPort:       fwHelper.Int64ValueFromUint(item.HttpOriginPort),
			HttpsOriginPort:      fwHelper.Int64ValueFromUint(item.HttpsOriginPort),
			CreatedOn:            fwHelper.StringPointerValueOrNull(item.CreatedOn),
			ModifiedOn:           fwHelper.StringPointerValueOrNull(item.ModifiedOn),
		}

		model.OwnershipVerification, diags = flattenTeoAccelerationDomains121603OwnershipVerification(ctx, item.OwnershipVerification, diags)
		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}

		model.OriginDetail, diags = flattenTeoAccelerationDomains121603OriginDetail(ctx, item.OriginDetail, diags)
		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}

		model.Certificate, diags = flattenTeoAccelerationDomains121603Certificate(ctx, item.Certificate, diags)
		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}

		restrictions := make([]TeoAccelerationDomains121603ComplianceRestrictionModel, 0, len(item.ComplianceRestrictions))
		for _, restriction := range item.ComplianceRestrictions {
			if restriction == nil {
				continue
			}

			restrictions = append(restrictions, TeoAccelerationDomains121603ComplianceRestrictionModel{
				Reason: fwHelper.StringPointerValueOrNull(restriction.Reason),
				Region: fwHelper.StringPointerValueOrNull(restriction.Region),
			})
		}

		restrictionList, restrictionDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603ComplianceRestrictionAttrTypes}, restrictions)
		diags.Append(restrictionDiags...)
		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}
		model.ComplianceRestrictions = restrictionList

		items = append(items, model)
	}
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603AccelerationDomainAttrTypes}, items)
	resp.Diagnostics.Append(listDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.AccelerationDomains = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoAccelerationDomains121603OwnershipVerification maps the optional
// ownership verification object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OwnershipVerification(ctx context.Context, ownershipVerification *teov20220901.OwnershipVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if ownershipVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
	}

	dnsVerification, dnsDiags := flattenTeoAccelerationDomains121603DnsVerification(ctx, ownershipVerification.DnsVerification, diags)
	diags = dnsDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
	}

	fileVerification, fileDiags := flattenTeoAccelerationDomains121603FileVerification(ctx, ownershipVerification.FileVerification, diags)
	diags = fileDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
	}

	nsVerification, nsDiags := flattenTeoAccelerationDomains121603NsVerification(ctx, ownershipVerification.NsVerification, diags)
	diags = nsDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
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

// flattenTeoAccelerationDomains121603DnsVerification maps the optional DNS
// verification object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603DnsVerification(ctx context.Context, dnsVerification *teov20220901.DnsVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if dnsVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121603DnsVerificationAttrTypes), diags
	}

	model := TeoAccelerationDomains121603DnsVerificationModel{
		Subdomain:   fwHelper.StringPointerValueOrNull(dnsVerification.Subdomain),
		RecordType:  fwHelper.StringPointerValueOrNull(dnsVerification.RecordType),
		RecordValue: fwHelper.StringPointerValueOrNull(dnsVerification.RecordValue),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603DnsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603FileVerification maps the optional file
// verification object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603FileVerification(ctx context.Context, fileVerification *teov20220901.FileVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if fileVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121603FileVerificationAttrTypes), diags
	}

	model := TeoAccelerationDomains121603FileVerificationModel{
		Path:    fwHelper.StringPointerValueOrNull(fileVerification.Path),
		Content: fwHelper.StringPointerValueOrNull(fileVerification.Content),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603FileVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603NsVerification maps the optional NS
// verification object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603NsVerification(ctx context.Context, nsVerification *teov20220901.NsVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if nsVerification == nil {
		return types.ObjectNull(TeoAccelerationDomains121603NsVerificationAttrTypes), diags
	}

	model := TeoAccelerationDomains121603NsVerificationModel{
		NameServers: fwHelper.ListFromPointers(ctx, types.StringType, nsVerification.NameServers, &diags),
	}
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603NsVerificationAttrTypes), diags
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603NsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603OriginDetail maps the optional origin
// detail object; a nil cloud value maps to a null object.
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
		OriginType:            fwHelper.StringPointerValueOrNull(originDetail.OriginType),
		Origin:                fwHelper.StringPointerValueOrNull(originDetail.Origin),
		BackupOrigin:          fwHelper.StringPointerValueOrNull(originDetail.BackupOrigin),
		OriginGroupName:       fwHelper.StringPointerValueOrNull(originDetail.OriginGroupName),
		BackOriginGroupName:   fwHelper.StringPointerValueOrNull(originDetail.BackOriginGroupName),
		PrivateAccess:         fwHelper.StringPointerValueOrNull(originDetail.PrivateAccess),
		PrivateParameters:     privateParameterList,
		HostHeader:            fwHelper.StringPointerValueOrNull(originDetail.HostHeader),
		VodeoSubAppId:         fwHelper.Int64ValueOrNull(originDetail.VodeoSubAppId),
		VodeoDistributionRang: fwHelper.StringPointerValueOrNull(originDetail.VodeoDistributionRange),
		VodeoBucketId:         fwHelper.StringPointerValueOrNull(originDetail.VodeoBucketId),
		VodOriginScope:        fwHelper.StringPointerValueOrNull(originDetail.VodOriginScope),
		VodBucketId:           fwHelper.StringPointerValueOrNull(originDetail.VodBucketId),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603OriginDetailAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603Certificate maps the optional certificate
// object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603Certificate(ctx context.Context, certificate *teov20220901.AccelerationDomainCertificate, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if certificate == nil {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	certificateList, listDiags := flattenTeoAccelerationDomains121603CertificateInfoList(ctx, certificate.List, diags)
	diags = listDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	clientCertInfo, clientCertDiags := flattenTeoAccelerationDomains121603MutualTLS(ctx, certificate.ClientCertInfo, diags)
	diags = clientCertDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	upstreamCertInfo, upstreamCertDiags := flattenTeoAccelerationDomains121603UpstreamCertInfo(ctx, certificate.UpstreamCertInfo, diags)
	diags = upstreamCertDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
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
// info slice to a list of objects.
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

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertificateInfoAttrTypes}, items)
	diags.Append(listDiags...)

	return list, diags
}

// flattenTeoAccelerationDomains121603MutualTLS maps the optional mutual TLS
// object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603MutualTLS(ctx context.Context, mutualTLS *teov20220901.MutualTLS, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if mutualTLS == nil {
		return types.ObjectNull(TeoAccelerationDomains121603MutualTLSAttrTypes), diags
	}

	certInfos, certInfoDiags := flattenTeoAccelerationDomains121603CertificateInfoList(ctx, mutualTLS.CertInfos, diags)
	diags = certInfoDiags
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

// flattenTeoAccelerationDomains121603UpstreamCertInfo maps the optional upstream
// certificate info object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603UpstreamCertInfo(ctx context.Context, upstreamCertInfo *teov20220901.UpstreamCertInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if upstreamCertInfo == nil {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	upstreamMutualTLS, upstreamMutualTLSDiags := flattenTeoAccelerationDomains121603MutualTLS(ctx, upstreamCertInfo.UpstreamMutualTLS, diags)
	diags = upstreamMutualTLSDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	upstreamCertificateVerify, upstreamCertificateVerifyDiags := flattenTeoAccelerationDomains121603OriginCertificateVerify(ctx, upstreamCertInfo.UpstreamCertificateVerify, diags)
	diags = upstreamCertificateVerifyDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	model := TeoAccelerationDomains121603UpstreamCertInfoModel{
		UpstreamMutualTls:         upstreamMutualTLS,
		UpstreamCertificateVerify: upstreamCertificateVerify,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603UpstreamCertInfoAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603OriginCertificateVerify maps the optional
// origin certificate verify object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OriginCertificateVerify(ctx context.Context, originCertificateVerify *teov20220901.OriginCertificateVerify, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if originCertificateVerify == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes), diags
	}

	customCaCerts, customCaCertsDiags := flattenTeoAccelerationDomains121603CertificateInfoList(ctx, originCertificateVerify.CustomCACerts, diags)
	diags = customCaCertsDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes), diags
	}

	model := TeoAccelerationDomains121603OriginCertificateVerifyModel{
		VerificationMode: fwHelper.StringPointerValueOrNull(originCertificateVerify.VerificationMode),
		CustomCaCerts:    customCaCerts,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}
