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
// the dns_verification object.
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
// the file_verification object.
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
// the ns_verification object.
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
// type of the ownership_verification object.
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
// the private_parameters elements.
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

// TeoAccelerationDomains121603OriginDetailAttrTypes is the object type of the
// origin_detail object.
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

// TeoAccelerationDomains121603CertInfoModel is the element type of the
// server certificate lists and mutual TLS certificate lists.
type TeoAccelerationDomains121603CertInfoModel struct {
	CertId     types.String `tfsdk:"cert_id"`
	Alias      types.String `tfsdk:"alias"`
	Type       types.String `tfsdk:"type"`
	ExpireTime types.String `tfsdk:"expire_time"`
	DeployTime types.String `tfsdk:"deploy_time"`
	SignAlgo   types.String `tfsdk:"sign_algo"`
	Status     types.String `tfsdk:"status"`
}

// TeoAccelerationDomains121603CertInfoAttrTypes is the object type of the
// certificate list elements.
var TeoAccelerationDomains121603CertInfoAttrTypes = map[string]attr.Type{
	"cert_id":     types.StringType,
	"alias":       types.StringType,
	"type":        types.StringType,
	"expire_time": types.StringType,
	"deploy_time": types.StringType,
	"sign_algo":   types.StringType,
	"status":      types.StringType,
}

// TeoAccelerationDomains121603MutualTlsModel is the shape of
// acceleration_domains[].certificate.client_cert_info and
// acceleration_domains[].certificate.upstream_cert_info.upstream_mutual_tls.
type TeoAccelerationDomains121603MutualTlsModel struct {
	Switch    types.String `tfsdk:"switch"`
	CertInfos types.List   `tfsdk:"cert_infos"`
}

// TeoAccelerationDomains121603MutualTlsAttrTypes is the object type of the
// mutual TLS objects.
var TeoAccelerationDomains121603MutualTlsAttrTypes = map[string]attr.Type{
	"switch":     types.StringType,
	"cert_infos": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertInfoAttrTypes}},
}

// TeoAccelerationDomains121603OriginCertificateVerifyModel is the shape of
// acceleration_domains[].certificate.upstream_cert_info.upstream_certificate_verify.
type TeoAccelerationDomains121603OriginCertificateVerifyModel struct {
	VerificationMode types.String `tfsdk:"verification_mode"`
	CustomCaCerts    types.List   `tfsdk:"custom_ca_certs"`
}

// TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes is the object
// type of the upstream_certificate_verify object.
var TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes = map[string]attr.Type{
	"verification_mode": types.StringType,
	"custom_ca_certs":   types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertInfoAttrTypes}},
}

// TeoAccelerationDomains121603UpstreamCertInfoModel is the shape of
// acceleration_domains[].certificate.upstream_cert_info.
type TeoAccelerationDomains121603UpstreamCertInfoModel struct {
	UpstreamMutualTls         types.Object `tfsdk:"upstream_mutual_tls"`
	UpstreamCertificateVerify types.Object `tfsdk:"upstream_certificate_verify"`
}

// TeoAccelerationDomains121603UpstreamCertInfoAttrTypes is the object type of
// the upstream_cert_info object.
var TeoAccelerationDomains121603UpstreamCertInfoAttrTypes = map[string]attr.Type{
	"upstream_mutual_tls":         types.ObjectType{AttrTypes: TeoAccelerationDomains121603MutualTlsAttrTypes},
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

// TeoAccelerationDomains121603CertificateAttrTypes is the object type of the
// certificate object.
var TeoAccelerationDomains121603CertificateAttrTypes = map[string]attr.Type{
	"mode":               types.StringType,
	"list":               types.ListType{ElemType: types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertInfoAttrTypes}},
	"client_cert_info":   types.ObjectType{AttrTypes: TeoAccelerationDomains121603MutualTlsAttrTypes},
	"upstream_cert_info": types.ObjectType{AttrTypes: TeoAccelerationDomains121603UpstreamCertInfoAttrTypes},
}

// TeoAccelerationDomains121603ComplianceRestrictionModel is the element type
// of acceleration_domains[].compliance_restrictions.
type TeoAccelerationDomains121603ComplianceRestrictionModel struct {
	Reason types.String `tfsdk:"reason"`
	Region types.String `tfsdk:"region"`
}

// TeoAccelerationDomains121603ComplianceRestrictionAttrTypes is the object
// type of the compliance_restrictions elements.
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

// TeoAccelerationDomains121603AccelerationDomainAttrTypes is the object type
// of the acceleration_domains elements.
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

// teoAccelerationDomains121603CertInfoSchema builds the schema of one
// certificate info element shared by all certificate lists.
func teoAccelerationDomains121603CertInfoSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cert_id": schema.StringAttribute{
			Computed:    true,
			Description: "Certificate ID. It comes from the SSL side; you can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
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
	}
}

// teoAccelerationDomains121603MutualTlsSchema builds the schema of a mutual
// TLS object (client_cert_info / upstream_mutual_tls).
func teoAccelerationDomains121603MutualTlsSchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:    true,
		Description: description,
		Attributes: map[string]schema.Attribute{
			"switch": schema.StringAttribute{
				Computed:    true,
				Description: "Mutual authentication configuration switch. Valid values: on: enabled; off: disabled.",
			},
			"cert_infos": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Mutual authentication certificate list. Note: When MutualTLS is used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: teoAccelerationDomains121603CertInfoSchema(),
				},
			},
		},
	}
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
				Description: "Filter conditions. The upper limit of Filters.Values is 20. When this parameter is not filled in, all domain information under the current zone-id is returned. The detailed filter conditions are as follows: domain-name: filter by acceleration domain; origin-type: filter by origin type; origin: filter by primary origin address; backup-origin: filter by backup origin address; domain-cname: filter by CNAME; share-cname: filter by shared CNAME.",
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
				Description: "Sort the returned results by this field. Valid values: created_on: acceleration domain creation time; domain-name: acceleration domain. If not filled in, the returned results are sorted by domain-name by default.",
			},
			"direction": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting direction. If the field value is numeric, sort by numeric value; if the field value is text, sort by ASCII code. Valid values: asc: ascending order; desc: descending order. Defaults to asc if not filled in.",
			},
			"match": schema.StringAttribute{
				Optional:    true,
				Description: "Match mode. Valid values: all: return acceleration domains matching all query conditions; any: return acceleration domains matching any query condition. Defaults to all if not filled in.",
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
							Description: "When the acceleration domain needs ownership verification before it can continue to provide services, this object carries the information required by the corresponding verification method. Note: this field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"dns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for DNS resolution verification when accessing via CNAME or without a domain. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.",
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
									Description: "Information required for file verification when accessing via CNAME or without a domain. For details, see [Site/Domain Ownership Verification](https://cloud.tencent.com/document/product/1552/70789#7af6ecf8-afca-4e35-8811-b5797ed1bde5). Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"path": schema.StringAttribute{
											Computed:    true,
											Description: "The EdgeOne backend server will obtain the verification file in the format http://{Host}{URL Path} (for example http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current acceleration domain.",
										},
										"content": schema.StringAttribute{
											Computed:    true,
											Description: "Content of the verification file. The content of this field needs to be filled into the txt file returned by the Path field.",
										},
									},
								},
								"ns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for switching DNS servers when accessing via NS. For details, see [Modify DNS Servers](https://cloud.tencent.com/document/product/1552/90452). Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"name_servers": schema.ListAttribute{
											Computed:    true,
											ElementType: types.StringType,
											Description: "DNS server addresses assigned to the user when accessing via NS; the domain's NameServer needs to be switched to this address.",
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
									Description: "Origin type. Valid values: IP_DOMAIN: IPv4, IPv6 or domain name type origin; COS: Tencent Cloud COS object storage origin; AWS_S3: AWS S3 object storage origin; ORIGIN_GROUP: origin group type origin; VOD: Cloud Video on Demand; SPACE: origin uninstallation, currently only available to the allowlist; LB: load balancing, currently only available to the allowlist.",
								},
								"origin": schema.StringAttribute{
									Computed:    true,
									Description: "Origin address, which is divided into the following cases according to the value of OriginType: when OriginType = IP_DOMAIN, this parameter is an IPv4, IPv6 address or domain name; when OriginType = COS, this parameter is the access domain name of the COS bucket; when OriginType = AWS_S3, this parameter is the access domain name of the S3 bucket; when OriginType = ORIGIN_GROUP, this parameter is the origin group ID; if an origin group of another site is referenced, the format is {origin group ID}@{ZoneID}. For example: og-testorigin@zone-38moq1z10wwwy; when OriginType = VOD, this parameter is the Cloud Video on Demand application ID; when OriginType = LB, this parameter is the load balancer instance ID, and this feature is currently only available to the allowlist; if a load balancer of another site is referenced, the format is {load balancer ID}@{ZoneID}. For example: lb-2rxpamcyqfzg@zone-38moq1z10wwwy; when OriginType = SPACE, this parameter is the origin uninstallation space ID, and this feature is currently only available to the allowlist.",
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
									Description: "Specifies whether to allow access to private object storage origins. This parameter takes effect only when OriginType = COS or AWS_S3. Valid values: on: use private authentication; off: do not use private authentication. Defaults to off if not filled in.",
								},
								"private_parameters": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Parameters used for private authentication. This parameter takes effect only when OriginType = COS or AWS_S3 and PrivateAccess = on. Note: this field may return null, indicating that no valid value can be obtained.",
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
									Description: "Currently configured origin HOST header.",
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
									Description: "Cloud Video on Demand origin scope. This parameter returns a value when OriginType = VOD. Valid values: all: all files in the Cloud Video on Demand application corresponding to the current origin, default value is all; bucket: files in a specified bucket under the Cloud Video on Demand application corresponding to the current origin. Use the parameter VodBucketId to specify the bucket.",
								},
								"vod_bucket_id": schema.StringAttribute{
									Computed:    true,
									Description: "Cloud Video on Demand bucket ID. This parameter is required when OriginType = VOD and VodOriginScope = bucket. Data source: storage ID of the bucket under the Cloud Video on Demand professional application.",
								},
							},
						},
						"origin_protocol": schema.StringAttribute{
							Computed:    true,
							Description: "Origin protocol. Valid values: FOLLOW: protocol follow; HTTP: HTTP origin; HTTPS: HTTPS origin. Note: this field may return null, indicating that no valid value can be obtained.",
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
									Description: "Mode for configuring the server certificate. Valid values: disable: do not configure a server certificate; eofreecert: apply for and deploy a free certificate through automatic verification. For details about the verification methods, see [Verification Methods Supported by Free Certificate Application](https://cloud.tencent.com/document/product/1552/90437). In NS or DNSPod hosted access mode, only automatic verification is supported for free certificate application. When free certificate application fails, certificate deployment will fail; you can obtain the failure reason through the [Check Free Certificate Application Result](https://cloud.tencent.com/document/product/1552/124806) API; eofreecert_manual: deploy a free certificate applied through DNS delegation verification or file verification. Before deploying the free certificate, you need to trigger the [Apply for Free Certificate](https://cloud.tencent.com/document/product/1552/124807) API to apply for a free certificate. After the free certificate application succeeds, you can deploy the free certificate through this enum value. Note: When deploying a free certificate, you need to ensure that a successfully applied free certificate already exists. You can check whether a successfully applied free certificate exists through the [Check Free Certificate Application Result](https://cloud.tencent.com/document/product/1552/124806) API; sslcert: configure an SSL managed server certificate.",
								},
								"list": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Server certificate list; related certificates are deployed on the EO ingress side. Note: this field may return null, indicating that no valid value can be obtained.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: teoAccelerationDomains121603CertInfoSchema(),
									},
								},
								"client_cert_info": teoAccelerationDomains121603MutualTlsSchema("In the edge mutual authentication scenario, this field is the client CA certificate, deployed in EO nodes to authenticate client certificates."),
								"upstream_cert_info": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Used to respectively enable/disable origin mutual authentication and origin certificate verification. The origin mutual authentication certificate is carried by EO when going back to the origin, and the origin can choose to verify this certificate to ensure that the request comes from a trusted EO node. When origin certificate verification is enabled, the certificate configuration is used by EO nodes to verify whether the origin certificate is trusted.",
									Attributes: map[string]schema.Attribute{
										"upstream_mutual_tls": teoAccelerationDomains121603MutualTlsSchema("In the origin mutual authentication scenario, this field is the certificate carried by EO nodes when going back to the origin (only the public key and private key are required), deployed in EO nodes for origin authentication of EO nodes. When used as an input parameter, not filling it in means keeping the original configuration."),
										"upstream_certificate_verify": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "In the origin certificate verification scenario, this field is the CA certificate used by EO nodes to verify the origin certificate when going back to the origin, deployed in EO nodes for EO nodes to authenticate the server certificate. When used as an input parameter, not filling it in means keeping the original configuration.",
											Attributes: map[string]schema.Attribute{
												"verification_mode": schema.StringAttribute{
													Computed:    true,
													Description: "Origin certificate verification mode. Valid values: disable: disable origin certificate verification; custom_ca: use the specified trusted CA certificate for verification.",
												},
												"custom_ca_certs": schema.ListNestedAttribute{
													Computed:    true,
													Description: "List of specified trusted CA certificates; the origin certificate must be issued by this CA to pass verification. Note: This parameter is required only when VerificationMode is custom_ca. When used as an input parameter in ModifyHostsCertificate, this parameter only needs to pass the CertId of the corresponding certificate. You can view the CertId in the [SSL Certificate List](https://console.cloud.tencent.com/ssl).",
													NestedObject: schema.NestedAttributeObject{
														Attributes: teoAccelerationDomains121603CertInfoSchema(),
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
							Description: "List of regional access restrictions caused by compliance issues of the domain.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"reason": schema.StringAttribute{
										Computed:    true,
										Description: "Reason for issuing the access restriction. Enum values: ICP_RECORD_REQUIRED: ICP filing not completed; GOVERNMENT_ORDER: government order.",
									},
									"region": schema.StringAttribute{
										Computed:    true,
										Description: "Specific country/region code of the restricted access region, using the \"ISO 3166 country/region code standard\". Parameter format: see link: https://www.iso.org/iso-3166-country-codes.html.",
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
	for _, item := range domains {
		if item == nil {
			continue
		}

		domain, diags := flattenTeoAccelerationDomains121603AccelerationDomain(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, domain)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603AccelerationDomainAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.AccelerationDomains = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoAccelerationDomains121603AccelerationDomain maps one SDK
// acceleration domain into its model.
func flattenTeoAccelerationDomains121603AccelerationDomain(ctx context.Context, domain *teov20220901.AccelerationDomain) (model TeoAccelerationDomains121603AccelerationDomainModel, diags diag.Diagnostics) {
	model = TeoAccelerationDomains121603AccelerationDomainModel{
		ZoneId:               fwHelper.StringPointerValueOrNull(domain.ZoneId),
		DomainName:           fwHelper.StringPointerValueOrNull(domain.DomainName),
		DomainStatus:         fwHelper.StringPointerValueOrNull(domain.DomainStatus),
		Cname:                fwHelper.StringPointerValueOrNull(domain.Cname),
		IPv6Status:           fwHelper.StringPointerValueOrNull(domain.IPv6Status),
		IdentificationStatus: fwHelper.StringPointerValueOrNull(domain.IdentificationStatus),
		OriginProtocol:       fwHelper.StringPointerValueOrNull(domain.OriginProtocol),
		HttpOriginPort:       fwHelper.Int64ValueFromUint(domain.HttpOriginPort),
		HttpsOriginPort:      fwHelper.Int64ValueFromUint(domain.HttpsOriginPort),
		CreatedOn:            fwHelper.StringPointerValueOrNull(domain.CreatedOn),
		ModifiedOn:           fwHelper.StringPointerValueOrNull(domain.ModifiedOn),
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
	if diags.HasError() {
		return
	}

	restrictions := make([]TeoAccelerationDomains121603ComplianceRestrictionModel, 0, len(domain.ComplianceRestrictions))
	for _, restriction := range domain.ComplianceRestrictions {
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
	model.ComplianceRestrictions = restrictionList

	return
}

// flattenTeoAccelerationDomains121603OwnershipVerification maps the optional
// ownership verification block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OwnershipVerification(ctx context.Context, ownership *teov20220901.OwnershipVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if ownership == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
	}

	dnsVerification, dnsDiags := flattenTeoAccelerationDomains121603DnsVerification(ctx, ownership.DnsVerification)
	diags.Append(dnsDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
	}

	fileVerification, fileDiags := flattenTeoAccelerationDomains121603FileVerification(ctx, ownership.FileVerification)
	diags.Append(fileDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
	}

	var nameServers types.List
	if ownership.NsVerification == nil {
		nameServers = types.ListNull(types.StringType)
	} else {
		nameServers = fwHelper.ListFromPointers[string](ctx, types.StringType, ownership.NsVerification.NameServers, &diags)
		if diags.HasError() {
			return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
		}
	}

	var nsVerification types.Object
	if ownership.NsVerification == nil {
		nsVerification = types.ObjectNull(TeoAccelerationDomains121603NsVerificationAttrTypes)
	} else {
		nsValue, nsDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603NsVerificationAttrTypes, TeoAccelerationDomains121603NsVerificationModel{
			NameServers: nameServers,
		})
		diags.Append(nsDiags...)
		if diags.HasError() {
			return types.ObjectNull(TeoAccelerationDomains121603OwnershipVerificationAttrTypes), diags
		}
		nsVerification = nsValue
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
func flattenTeoAccelerationDomains121603DnsVerification(ctx context.Context, dns *teov20220901.DnsVerification) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	if dns == nil {
		return types.ObjectNull(TeoAccelerationDomains121603DnsVerificationAttrTypes), diags
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603DnsVerificationAttrTypes, TeoAccelerationDomains121603DnsVerificationModel{
		Subdomain:   fwHelper.StringPointerValueOrNull(dns.Subdomain),
		RecordType:  fwHelper.StringPointerValueOrNull(dns.RecordType),
		RecordValue: fwHelper.StringPointerValueOrNull(dns.RecordValue),
	})
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603FileVerification maps the optional file
// verification object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603FileVerification(ctx context.Context, file *teov20220901.FileVerification) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	if file == nil {
		return types.ObjectNull(TeoAccelerationDomains121603FileVerificationAttrTypes), diags
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603FileVerificationAttrTypes, TeoAccelerationDomains121603FileVerificationModel{
		Path:    fwHelper.StringPointerValueOrNull(file.Path),
		Content: fwHelper.StringPointerValueOrNull(file.Content),
	})
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603OriginDetail maps the optional origin
// detail block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OriginDetail(ctx context.Context, origin *teov20220901.OriginDetail, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if origin == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OriginDetailAttrTypes), diags
	}

	privateParameters := make([]TeoAccelerationDomains121603PrivateParameterModel, 0, len(origin.PrivateParameters))
	for _, parameter := range origin.PrivateParameters {
		if parameter == nil {
			continue
		}

		privateParameters = append(privateParameters, TeoAccelerationDomains121603PrivateParameterModel{
			Name:  fwHelper.StringPointerValueOrNull(parameter.Name),
			Value: fwHelper.StringPointerValueOrNull(parameter.Value),
		})
	}

	privateParameterList, parameterDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603PrivateParameterAttrTypes}, privateParameters)
	diags.Append(parameterDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OriginDetailAttrTypes), diags
	}

	model := TeoAccelerationDomains121603OriginDetailModel{
		OriginType:             fwHelper.StringPointerValueOrNull(origin.OriginType),
		Origin:                 fwHelper.StringPointerValueOrNull(origin.Origin),
		BackupOrigin:           fwHelper.StringPointerValueOrNull(origin.BackupOrigin),
		OriginGroupName:        fwHelper.StringPointerValueOrNull(origin.OriginGroupName),
		BackOriginGroupName:    fwHelper.StringPointerValueOrNull(origin.BackOriginGroupName),
		PrivateAccess:          fwHelper.StringPointerValueOrNull(origin.PrivateAccess),
		PrivateParameters:      privateParameterList,
		HostHeader:             fwHelper.StringPointerValueOrNull(origin.HostHeader),
		VodeoSubAppId:          fwHelper.Int64ValueOrNull(origin.VodeoSubAppId),
		VodeoDistributionRange: fwHelper.StringPointerValueOrNull(origin.VodeoDistributionRange),
		VodeoBucketId:          fwHelper.StringPointerValueOrNull(origin.VodeoBucketId),
		VodOriginScope:         fwHelper.StringPointerValueOrNull(origin.VodOriginScope),
		VodBucketId:            fwHelper.StringPointerValueOrNull(origin.VodBucketId),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603OriginDetailAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603CertInfos maps a certificate info list.
func flattenTeoAccelerationDomains121603CertInfos(ctx context.Context, certInfos []*teov20220901.CertificateInfo, diags diag.Diagnostics) (types.List, diag.Diagnostics) {
	items := make([]TeoAccelerationDomains121603CertInfoModel, 0, len(certInfos))
	for _, certInfo := range certInfos {
		if certInfo == nil {
			continue
		}

		items = append(items, TeoAccelerationDomains121603CertInfoModel{
			CertId:     fwHelper.StringPointerValueOrNull(certInfo.CertId),
			Alias:      fwHelper.StringPointerValueOrNull(certInfo.Alias),
			Type:       fwHelper.StringPointerValueOrNull(certInfo.Type),
			ExpireTime: fwHelper.StringPointerValueOrNull(certInfo.ExpireTime),
			DeployTime: fwHelper.StringPointerValueOrNull(certInfo.DeployTime),
			SignAlgo:   fwHelper.StringPointerValueOrNull(certInfo.SignAlgo),
			Status:     fwHelper.StringPointerValueOrNull(certInfo.Status),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoAccelerationDomains121603CertInfoAttrTypes}, items)
	diags.Append(listDiags...)

	return list, diags
}

// flattenTeoAccelerationDomains121603MutualTls maps an optional mutual TLS
// object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603MutualTls(ctx context.Context, mutualTls *teov20220901.MutualTLS, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if mutualTls == nil {
		return types.ObjectNull(TeoAccelerationDomains121603MutualTlsAttrTypes), diags
	}

	certInfos, certDiags := flattenTeoAccelerationDomains121603CertInfos(ctx, mutualTls.CertInfos, diags)
	diags = certDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603MutualTlsAttrTypes), diags
	}

	model := TeoAccelerationDomains121603MutualTlsModel{
		Switch:    fwHelper.StringPointerValueOrNull(mutualTls.Switch),
		CertInfos: certInfos,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603MutualTlsAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603UpstreamCertInfo maps the optional
// upstream certificate info object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603UpstreamCertInfo(ctx context.Context, upstream *teov20220901.UpstreamCertInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if upstream == nil {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	upstreamMutualTls, mutualDiags := flattenTeoAccelerationDomains121603MutualTls(ctx, upstream.UpstreamMutualTLS, diags)
	diags = mutualDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	upstreamCertificateVerify, verifyDiags := flattenTeoAccelerationDomains121603OriginCertificateVerify(ctx, upstream.UpstreamCertificateVerify, diags)
	diags = verifyDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603UpstreamCertInfoAttrTypes), diags
	}

	model := TeoAccelerationDomains121603UpstreamCertInfoModel{
		UpstreamMutualTls:         upstreamMutualTls,
		UpstreamCertificateVerify: upstreamCertificateVerify,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603UpstreamCertInfoAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603OriginCertificateVerify maps the optional
// origin certificate verify object; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603OriginCertificateVerify(ctx context.Context, verify *teov20220901.OriginCertificateVerify, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if verify == nil {
		return types.ObjectNull(TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes), diags
	}

	customCaCerts, certDiags := flattenTeoAccelerationDomains121603CertInfos(ctx, verify.CustomCACerts, diags)
	diags = certDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes), diags
	}

	model := TeoAccelerationDomains121603OriginCertificateVerifyModel{
		VerificationMode: fwHelper.StringPointerValueOrNull(verify.VerificationMode),
		CustomCaCerts:    customCaCerts,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603OriginCertificateVerifyAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoAccelerationDomains121603Certificate maps the optional certificate
// block; a nil cloud value maps to a null object.
func flattenTeoAccelerationDomains121603Certificate(ctx context.Context, certificate *teov20220901.AccelerationDomainCertificate, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if certificate == nil {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	certInfos, certDiags := flattenTeoAccelerationDomains121603CertInfos(ctx, certificate.List, diags)
	diags = certDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	clientCertInfo, clientDiags := flattenTeoAccelerationDomains121603MutualTls(ctx, certificate.ClientCertInfo, diags)
	diags = clientDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	upstreamCertInfo, upstreamDiags := flattenTeoAccelerationDomains121603UpstreamCertInfo(ctx, certificate.UpstreamCertInfo, diags)
	diags = upstreamDiags
	if diags.HasError() {
		return types.ObjectNull(TeoAccelerationDomains121603CertificateAttrTypes), diags
	}

	model := TeoAccelerationDomains121603CertificateModel{
		Mode:             fwHelper.StringPointerValueOrNull(certificate.Mode),
		List:             certInfos,
		ClientCertInfo:   clientCertInfo,
		UpstreamCertInfo: upstreamCertInfo,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoAccelerationDomains121603CertificateAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}
