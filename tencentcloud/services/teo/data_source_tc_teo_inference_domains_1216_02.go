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

var _ datasource.DataSourceWithConfigure = &TeoInferenceDomains121602DataSource{}

// NewTeoInferenceDomains121602DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoInferenceDomains121602DataSource() datasource.DataSource {
	return &TeoInferenceDomains121602DataSource{}
}

// TeoInferenceDomains121602DataSource implements datasource.DataSource for
// tencentcloud_teo_inference_domains_1216_02.
type TeoInferenceDomains121602DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoInferenceDomains121602DataSourceModel maps the schema attributes.
type TeoInferenceDomains121602DataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	ZoneId    types.String `tfsdk:"zone_id"`
	ServiceId types.String `tfsdk:"service_id"`
	SortBy    types.String `tfsdk:"sort_by"`
	SortOrder types.String `tfsdk:"sort_order"`
	Domains   types.List   `tfsdk:"domains"`
}

// TeoInferenceDomains121602HostCertInfoModel is the element type of
// domains[].certificate.host_cert_info.
type TeoInferenceDomains121602HostCertInfoModel struct {
	CertId     types.String `tfsdk:"cert_id"`
	Alias      types.String `tfsdk:"alias"`
	Type       types.String `tfsdk:"type"`
	ExpireTime types.String `tfsdk:"expire_time"`
	DeployTime types.String `tfsdk:"deploy_time"`
	SignAlgo   types.String `tfsdk:"sign_algo"`
	Status     types.String `tfsdk:"status"`
}

// TeoInferenceDomains121602HostCertInfoAttrTypes is the object type of the
// host_cert_info elements.
var TeoInferenceDomains121602HostCertInfoAttrTypes = map[string]attr.Type{
	"cert_id":     types.StringType,
	"alias":       types.StringType,
	"type":        types.StringType,
	"expire_time": types.StringType,
	"deploy_time": types.StringType,
	"sign_algo":   types.StringType,
	"status":      types.StringType,
}

// TeoInferenceDomains121602CertificateModel is the shape of
// domains[].certificate.
type TeoInferenceDomains121602CertificateModel struct {
	Host         types.String `tfsdk:"host"`
	Mode         types.String `tfsdk:"mode"`
	HostCertInfo types.List   `tfsdk:"host_cert_info"`
	ApplyType    types.String `tfsdk:"apply_type"`
}

// TeoInferenceDomains121602CertificateAttrTypes is the object type of
// domains[].certificate.
var TeoInferenceDomains121602CertificateAttrTypes = map[string]attr.Type{
	"host":           types.StringType,
	"mode":           types.StringType,
	"host_cert_info": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoInferenceDomains121602HostCertInfoAttrTypes}},
	"apply_type":     types.StringType,
}

// TeoInferenceDomains121602DnsVerificationModel is the shape of
// domains[].ownership_verification.dns_verification.
type TeoInferenceDomains121602DnsVerificationModel struct {
	Subdomain   types.String `tfsdk:"subdomain"`
	RecordType  types.String `tfsdk:"record_type"`
	RecordValue types.String `tfsdk:"record_value"`
}

// TeoInferenceDomains121602DnsVerificationAttrTypes is the object type of
// dns_verification.
var TeoInferenceDomains121602DnsVerificationAttrTypes = map[string]attr.Type{
	"subdomain":    types.StringType,
	"record_type":  types.StringType,
	"record_value": types.StringType,
}

// TeoInferenceDomains121602FileVerificationModel is the shape of
// domains[].ownership_verification.file_verification.
type TeoInferenceDomains121602FileVerificationModel struct {
	Path    types.String `tfsdk:"path"`
	Content types.String `tfsdk:"content"`
}

// TeoInferenceDomains121602FileVerificationAttrTypes is the object type of
// file_verification.
var TeoInferenceDomains121602FileVerificationAttrTypes = map[string]attr.Type{
	"path":    types.StringType,
	"content": types.StringType,
}

// TeoInferenceDomains121602NsVerificationModel is the shape of
// domains[].ownership_verification.ns_verification.
type TeoInferenceDomains121602NsVerificationModel struct {
	NameServers types.List `tfsdk:"name_servers"`
}

// TeoInferenceDomains121602NsVerificationAttrTypes is the object type of
// ns_verification.
var TeoInferenceDomains121602NsVerificationAttrTypes = map[string]attr.Type{
	"name_servers": types.ListType{ElemType: types.StringType},
}

// TeoInferenceDomains121602OwnershipVerificationModel is the shape of
// domains[].ownership_verification.
type TeoInferenceDomains121602OwnershipVerificationModel struct {
	DnsVerification  types.Object `tfsdk:"dns_verification"`
	FileVerification types.Object `tfsdk:"file_verification"`
	NsVerification   types.Object `tfsdk:"ns_verification"`
}

// TeoInferenceDomains121602OwnershipVerificationAttrTypes is the object type of
// ownership_verification.
var TeoInferenceDomains121602OwnershipVerificationAttrTypes = map[string]attr.Type{
	"dns_verification":  types.ObjectType{AttrTypes: TeoInferenceDomains121602DnsVerificationAttrTypes},
	"file_verification": types.ObjectType{AttrTypes: TeoInferenceDomains121602FileVerificationAttrTypes},
	"ns_verification":   types.ObjectType{AttrTypes: TeoInferenceDomains121602NsVerificationAttrTypes},
}

// TeoInferenceDomains121602DomainModel is the element type of domains.
type TeoInferenceDomains121602DomainModel struct {
	Domain                types.String `tfsdk:"domain"`
	Status                types.String `tfsdk:"status"`
	AuthSwitch            types.String `tfsdk:"auth_switch"`
	Cname                 types.String `tfsdk:"cname"`
	OwnershipVerification types.Object `tfsdk:"ownership_verification"`
	Certificate           types.Object `tfsdk:"certificate"`
	CreateTime            types.String `tfsdk:"create_time"`
	UpdateTime            types.String `tfsdk:"update_time"`
}

// TeoInferenceDomains121602DomainAttrTypes is the object type of the domains
// elements.
var TeoInferenceDomains121602DomainAttrTypes = map[string]attr.Type{
	"domain":                 types.StringType,
	"status":                 types.StringType,
	"auth_switch":            types.StringType,
	"cname":                  types.StringType,
	"ownership_verification": types.ObjectType{AttrTypes: TeoInferenceDomains121602OwnershipVerificationAttrTypes},
	"certificate":            types.ObjectType{AttrTypes: TeoInferenceDomains121602CertificateAttrTypes},
	"create_time":            types.StringType,
	"update_time":            types.StringType,
}

func (d *TeoInferenceDomains121602DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_inference_domains_1216_02"
}

func (d *TeoInferenceDomains121602DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of inference service domains.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Zone ID.",
			},
			"service_id": schema.StringAttribute{
				Required:    true,
				Description: "Inference service ID.",
			},
			"sort_by": schema.StringAttribute{
				Optional:    true,
				Description: "Sort field. Valid values: CreateTime (domain creation time); UpdateTime (domain modification time). Default value: CreateTime.",
			},
			"sort_order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort order. Valid values: Asc (ascending); Desc (descending). Default value: Desc.",
			},
			"domains": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Inference service domain list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"domain": schema.StringAttribute{
							Computed:    true,
							Description: "Domain name.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Domain status. Valid values: Online (effective); Process (deploying); Offline (disabled); Init (not effective, waiting for site activation); Forbidden (domain is forbidden).",
						},
						"auth_switch": schema.StringAttribute{
							Computed:    true,
							Description: "Inference task request authentication switch. Valid values: Off (disable authentication); On (enable authentication). Default value: On.",
						},
						"cname": schema.StringAttribute{
							Computed:    true,
							Description: "CNAME address. To check the CNAME configuration status of the domain, refer to the CheckCnameStatus API.",
						},
						"ownership_verification": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "When the domain needs ownership verification before it can continue to provide services, this object carries the information required by the corresponding verification method. To verify ownership, refer to the VerifyOwnership API.",
							Attributes: map[string]schema.Attribute{
								"dns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required when using DNS resolution verification for CNAME or no-domain access. For details, refer to Site/Domain Ownership Verification. Note: this field may return null, indicating that no valid value can be obtained.",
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
									Description: "Information required when using file verification for CNAME or no-domain access. For details, refer to Site/Domain Ownership Verification. Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"path": schema.StringAttribute{
											Computed:    true,
											Description: "The EdgeOne backend server will obtain the file verification information in the format of http://{Host}{URL Path} (for example http://www.example.com/.well-known/teo-verification/z12h416twn.txt). This field is the URL Path part you need to create, and Host is the current acceleration domain.",
										},
										"content": schema.StringAttribute{
											Computed:    true,
											Description: "Content of the verification file. The content of this field needs to be filled into the txt file returned by the Path field.",
										},
									},
								},
								"ns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for NS access and switching DNS servers. For details, refer to Modify DNS Servers. Note: this field may return null, indicating that no valid value can be obtained.",
									Attributes: map[string]schema.Attribute{
										"name_servers": schema.ListAttribute{
											Computed:    true,
											ElementType: types.StringType,
											Description: "DNS server addresses assigned to the user for NS access; the domain's NameServer needs to be switched to this address.",
										},
									},
								},
							},
						},
						"certificate": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Domain certificate information. To apply for a free certificate, refer to the ApplyFreeCertificate API; to check the free certificate application result, refer to the CheckFreeCertificateVerification API; to configure the domain certificate, refer to the ModifyHostsCertificate API.",
							Attributes: map[string]schema.Attribute{
								"host": schema.StringAttribute{
									Computed:    true,
									Description: "Domain. Note: this field may return null, indicating that no valid value can be obtained.",
								},
								"mode": schema.StringAttribute{
									Computed:    true,
									Description: "Certificate configuration mode. Valid values: disable (do not configure certificate); eofreecert (configure EdgeOne free certificate); sslcert (configure SSL certificate);",
								},
								"host_cert_info": schema.ListNestedAttribute{
									Computed:    true,
									Description: "Server certificate configuration. Note: this field may return null, indicating that no valid value can be obtained.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"cert_id": schema.StringAttribute{
												Computed:    true,
												Description: "Server certificate ID. Note: this field may return null, indicating that no valid value can be obtained.",
											},
											"alias": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate remark name. Note: this field may return null, indicating that no valid value can be obtained.",
											},
											"type": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate type. Valid values: default (default certificate); upload (user uploaded); managed (Tencent Cloud managed). Note: this field may return null, indicating that no valid value can be obtained.",
											},
											"expire_time": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate expiration time. Note: this field may return null, indicating that no valid value can be obtained.",
											},
											"deploy_time": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate deployment time. Note: this field may return null, indicating that no valid value can be obtained.",
											},
											"sign_algo": schema.StringAttribute{
												Computed:    true,
												Description: "Signature algorithm. Note: this field may return null, indicating that no valid value can be obtained.",
											},
											"status": schema.StringAttribute{
												Computed:    true,
												Description: "Certificate status. Valid values: deployed (deployed); processing (deploying); applying (applying); failed (application failed); issued (binding failed). Note: this field may return null, indicating that no valid value can be obtained.",
											},
										},
									},
								},
								"apply_type": schema.StringAttribute{
									Computed:    true,
									Description: "Application type. Valid values: apply (managed by EdgeOne); none (not managed by EdgeOne). If not specified, the default value is none. Note: this field may return null, indicating that no valid value can be obtained.",
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Modification time.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoInferenceDomains121602DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoInferenceDomains121602DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeInferenceDomainsRequest := teov20220901.NewDescribeInferenceDomainsRequest()
	describeInferenceDomainsRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)
	describeInferenceDomainsRequest.ServiceId = fwHelper.StringPointerFromValue(config.ServiceId)
	describeInferenceDomainsRequest.SortBy = fwHelper.StringPointerFromValue(config.SortBy)
	describeInferenceDomainsRequest.SortOrder = fwHelper.StringPointerFromValue(config.SortOrder)

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// domain list; the total count stays an internal paging detail.
	domains, err := service.DescribeTeoInferenceDomains(ctx, describeInferenceDomainsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO inference domains",
			fmt.Sprintf("DescribeInferenceDomains failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoInferenceDomains121602DomainModel, 0, len(domains))
	for _, item := range domains {
		if item == nil {
			continue
		}

		domain, diags := flattenTeoInferenceDomains121602Domain(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, domain)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoInferenceDomains121602DomainAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Domains = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoInferenceDomains121602Domain maps one SDK inference domain into its
// model.
func flattenTeoInferenceDomains121602Domain(ctx context.Context, domain *teov20220901.InferenceDomain) (model TeoInferenceDomains121602DomainModel, diags diag.Diagnostics) {
	model = TeoInferenceDomains121602DomainModel{
		Domain:     fwHelper.StringPointerValueOrNull(domain.Domain),
		Status:     fwHelper.StringPointerValueOrNull(domain.Status),
		AuthSwitch: fwHelper.StringPointerValueOrNull(domain.AuthSwitch),
		Cname:      fwHelper.StringPointerValueOrNull(domain.Cname),
		CreateTime: fwHelper.StringPointerValueOrNull(domain.CreateTime),
		UpdateTime: fwHelper.StringPointerValueOrNull(domain.UpdateTime),
	}

	model.OwnershipVerification = flattenTeoInferenceDomains121602OwnershipVerification(ctx, domain.OwnershipVerification, &diags)
	if diags.HasError() {
		return
	}

	model.Certificate = flattenTeoInferenceDomains121602Certificate(ctx, domain.Certificate, &diags)

	return
}

// flattenTeoInferenceDomains121602OwnershipVerification maps the optional
// ownership verification block; a nil cloud value maps to a null object.
func flattenTeoInferenceDomains121602OwnershipVerification(ctx context.Context, ownershipVerification *teov20220901.OwnershipVerification, diags *diag.Diagnostics) types.Object {
	if ownershipVerification == nil {
		return types.ObjectNull(TeoInferenceDomains121602OwnershipVerificationAttrTypes)
	}

	model := TeoInferenceDomains121602OwnershipVerificationModel{
		DnsVerification:  flattenTeoInferenceDomains121602DnsVerification(ctx, ownershipVerification.DnsVerification, diags),
		FileVerification: flattenTeoInferenceDomains121602FileVerification(ctx, ownershipVerification.FileVerification, diags),
		NsVerification:   flattenTeoInferenceDomains121602NsVerification(ctx, ownershipVerification.NsVerification, diags),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoInferenceDomains121602OwnershipVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value
}

// flattenTeoInferenceDomains121602DnsVerification maps the optional DNS
// verification block; a nil cloud value maps to a null object.
func flattenTeoInferenceDomains121602DnsVerification(ctx context.Context, dnsVerification *teov20220901.DnsVerification, diags *diag.Diagnostics) types.Object {
	if dnsVerification == nil {
		return types.ObjectNull(TeoInferenceDomains121602DnsVerificationAttrTypes)
	}

	model := TeoInferenceDomains121602DnsVerificationModel{
		Subdomain:   fwHelper.StringPointerValueOrNull(dnsVerification.Subdomain),
		RecordType:  fwHelper.StringPointerValueOrNull(dnsVerification.RecordType),
		RecordValue: fwHelper.StringPointerValueOrNull(dnsVerification.RecordValue),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoInferenceDomains121602DnsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value
}

// flattenTeoInferenceDomains121602FileVerification maps the optional file
// verification block; a nil cloud value maps to a null object.
func flattenTeoInferenceDomains121602FileVerification(ctx context.Context, fileVerification *teov20220901.FileVerification, diags *diag.Diagnostics) types.Object {
	if fileVerification == nil {
		return types.ObjectNull(TeoInferenceDomains121602FileVerificationAttrTypes)
	}

	model := TeoInferenceDomains121602FileVerificationModel{
		Path:    fwHelper.StringPointerValueOrNull(fileVerification.Path),
		Content: fwHelper.StringPointerValueOrNull(fileVerification.Content),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoInferenceDomains121602FileVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value
}

// flattenTeoInferenceDomains121602NsVerification maps the optional NS
// verification block; a nil cloud value maps to a null object.
func flattenTeoInferenceDomains121602NsVerification(ctx context.Context, nsVerification *teov20220901.NsVerification, diags *diag.Diagnostics) types.Object {
	if nsVerification == nil {
		return types.ObjectNull(TeoInferenceDomains121602NsVerificationAttrTypes)
	}

	model := TeoInferenceDomains121602NsVerificationModel{
		NameServers: fwHelper.ListFromPointers(ctx, types.StringType, nsVerification.NameServers, diags),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoInferenceDomains121602NsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value
}

// flattenTeoInferenceDomains121602Certificate maps the optional domain
// certificate block; a nil cloud value maps to a null object.
func flattenTeoInferenceDomains121602Certificate(ctx context.Context, certificate *teov20220901.HostsCertificate, diags *diag.Diagnostics) types.Object {
	if certificate == nil {
		return types.ObjectNull(TeoInferenceDomains121602CertificateAttrTypes)
	}

	hostCertInfos := make([]TeoInferenceDomains121602HostCertInfoModel, 0, len(certificate.HostCertInfo))
	for _, hostCertInfo := range certificate.HostCertInfo {
		if hostCertInfo == nil {
			continue
		}

		hostCertInfos = append(hostCertInfos, TeoInferenceDomains121602HostCertInfoModel{
			CertId:     fwHelper.StringPointerValueOrNull(hostCertInfo.CertId),
			Alias:      fwHelper.StringPointerValueOrNull(hostCertInfo.Alias),
			Type:       fwHelper.StringPointerValueOrNull(hostCertInfo.Type),
			ExpireTime: fwHelper.StringPointerValueOrNull(hostCertInfo.ExpireTime),
			DeployTime: fwHelper.StringPointerValueOrNull(hostCertInfo.DeployTime),
			SignAlgo:   fwHelper.StringPointerValueOrNull(hostCertInfo.SignAlgo),
			Status:     fwHelper.StringPointerValueOrNull(hostCertInfo.Status),
		})
	}

	hostCertInfoList, hostCertInfoDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoInferenceDomains121602HostCertInfoAttrTypes}, hostCertInfos)
	diags.Append(hostCertInfoDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoInferenceDomains121602CertificateAttrTypes)
	}

	model := TeoInferenceDomains121602CertificateModel{
		Host:         fwHelper.StringPointerValueOrNull(certificate.Host),
		Mode:         fwHelper.StringPointerValueOrNull(certificate.Mode),
		HostCertInfo: hostCertInfoList,
		ApplyType:    fwHelper.StringPointerValueOrNull(certificate.ApplyType),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoInferenceDomains121602CertificateAttrTypes, model)
	diags.Append(valueDiags...)

	return value
}
