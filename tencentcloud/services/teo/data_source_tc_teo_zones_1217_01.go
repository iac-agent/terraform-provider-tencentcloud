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

var _ datasource.DataSourceWithConfigure = &TeoZones121701DataSource{}

// NewTeoZones121701DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoZones121701DataSource() datasource.DataSource {
	return &TeoZones121701DataSource{}
}

// TeoZones121701DataSource implements datasource.DataSource for
// tencentcloud_teo_zones_1217_01.
type TeoZones121701DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoZones121701DataSourceModel maps the schema attributes.
type TeoZones121701DataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	Filters   types.List   `tfsdk:"filters"`
	Order     types.String `tfsdk:"order"`
	Direction types.String `tfsdk:"direction"`
	Zones     types.List   `tfsdk:"zones"`
}

// TeoZones121701FilterModel is the element type of filters.
type TeoZones121701FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoZones121701FilterAttrTypes is the object type of the filters elements.
var TeoZones121701FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoZones121701TagModel is the element type of zones[].tags.
type TeoZones121701TagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// TeoZones121701TagAttrTypes is the object type of the tags elements.
var TeoZones121701TagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// TeoZones121701SvModel is the element type of zones[].resources[].sv.
type TeoZones121701SvModel struct {
	Key             types.String `tfsdk:"key"`
	Value           types.String `tfsdk:"value"`
	Pack            types.String `tfsdk:"pack"`
	InstanceId      types.String `tfsdk:"instance_id"`
	ProtectionSpecs types.String `tfsdk:"protection_specs"`
}

// TeoZones121701SvAttrTypes is the object type of the sv elements.
var TeoZones121701SvAttrTypes = map[string]attr.Type{
	"key":              types.StringType,
	"value":            types.StringType,
	"pack":             types.StringType,
	"instance_id":      types.StringType,
	"protection_specs": types.StringType,
}

// TeoZones121701ResourceModel is the element type of zones[].resources.
type TeoZones121701ResourceModel struct {
	Id            types.String `tfsdk:"id"`
	PayMode       types.Int64  `tfsdk:"pay_mode"`
	CreateTime    types.String `tfsdk:"create_time"`
	EnableTime    types.String `tfsdk:"enable_time"`
	ExpireTime    types.String `tfsdk:"expire_time"`
	Status        types.String `tfsdk:"status"`
	Sv            types.List   `tfsdk:"sv"`
	AutoRenewFlag types.Int64  `tfsdk:"auto_renew_flag"`
	PlanId        types.String `tfsdk:"plan_id"`
	Area          types.String `tfsdk:"area"`
	Group         types.String `tfsdk:"group"`
	ZoneNumber    types.Int64  `tfsdk:"zone_number"`
	Type          types.String `tfsdk:"type"`
}

// TeoZones121701ResourceAttrTypes is the object type of the resources elements.
var TeoZones121701ResourceAttrTypes = map[string]attr.Type{
	"id":              types.StringType,
	"pay_mode":        types.Int64Type,
	"create_time":     types.StringType,
	"enable_time":     types.StringType,
	"expire_time":     types.StringType,
	"status":          types.StringType,
	"sv":              types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones121701SvAttrTypes}},
	"auto_renew_flag": types.Int64Type,
	"plan_id":         types.StringType,
	"area":            types.StringType,
	"group":           types.StringType,
	"zone_number":     types.Int64Type,
	"type":            types.StringType,
}

// TeoZones121701DnsVerificationModel is the shape of
// zones[].ns_detail.ownership_verification.dns_verification.
type TeoZones121701DnsVerificationModel struct {
	Subdomain   types.String `tfsdk:"subdomain"`
	RecordType  types.String `tfsdk:"record_type"`
	RecordValue types.String `tfsdk:"record_value"`
}

// TeoZones121701DnsVerificationAttrTypes is the object type of dns_verification.
var TeoZones121701DnsVerificationAttrTypes = map[string]attr.Type{
	"subdomain":    types.StringType,
	"record_type":  types.StringType,
	"record_value": types.StringType,
}

// TeoZones121701FileVerificationModel is the shape of
// zones[].ns_detail.ownership_verification.file_verification.
type TeoZones121701FileVerificationModel struct {
	Path    types.String `tfsdk:"path"`
	Content types.String `tfsdk:"content"`
}

// TeoZones121701FileVerificationAttrTypes is the object type of
// file_verification.
var TeoZones121701FileVerificationAttrTypes = map[string]attr.Type{
	"path":    types.StringType,
	"content": types.StringType,
}

// TeoZones121701NsVerificationModel is the shape of
// zones[].ns_detail.ownership_verification.ns_verification.
type TeoZones121701NsVerificationModel struct {
	NameServers types.List `tfsdk:"name_servers"`
}

// TeoZones121701NsVerificationAttrTypes is the object type of ns_verification.
var TeoZones121701NsVerificationAttrTypes = map[string]attr.Type{
	"name_servers": types.ListType{ElemType: types.StringType},
}

// TeoZones121701OwnershipVerificationModel is the shape of
// zones[].ns_detail.ownership_verification.
type TeoZones121701OwnershipVerificationModel struct {
	DnsVerification  types.Object `tfsdk:"dns_verification"`
	FileVerification types.Object `tfsdk:"file_verification"`
	NsVerification   types.Object `tfsdk:"ns_verification"`
}

// TeoZones121701OwnershipVerificationAttrTypes is the object type of
// ownership_verification.
var TeoZones121701OwnershipVerificationAttrTypes = map[string]attr.Type{
	"dns_verification":  types.ObjectType{AttrTypes: TeoZones121701DnsVerificationAttrTypes},
	"file_verification": types.ObjectType{AttrTypes: TeoZones121701FileVerificationAttrTypes},
	"ns_verification":   types.ObjectType{AttrTypes: TeoZones121701NsVerificationAttrTypes},
}

// TeoZones121701VanityNameServersModel is the shape of
// zones[].ns_detail.vanity_name_servers.
type TeoZones121701VanityNameServersModel struct {
	Switch  types.String `tfsdk:"switch"`
	Servers types.List   `tfsdk:"servers"`
}

// TeoZones121701VanityNameServersAttrTypes is the object type of
// vanity_name_servers.
var TeoZones121701VanityNameServersAttrTypes = map[string]attr.Type{
	"switch":  types.StringType,
	"servers": types.ListType{ElemType: types.StringType},
}

// TeoZones121701VanityNameServersIpsModel is the element type of
// zones[].ns_detail.vanity_name_servers_ips.
type TeoZones121701VanityNameServersIpsModel struct {
	Name types.String `tfsdk:"name"`
	IPv4 types.String `tfsdk:"ipv4"`
}

// TeoZones121701VanityNameServersIpsAttrTypes is the object type of the
// vanity_name_servers_ips elements.
var TeoZones121701VanityNameServersIpsAttrTypes = map[string]attr.Type{
	"name": types.StringType,
	"ipv4": types.StringType,
}

// TeoZones121701NSDetailModel is the shape of zones[].ns_detail.
type TeoZones121701NSDetailModel struct {
	CnameSpeedUp          types.String `tfsdk:"cname_speed_up"`
	IsFake                types.Int64  `tfsdk:"is_fake"`
	OwnershipVerification types.Object `tfsdk:"ownership_verification"`
	OriginalNameServers   types.List   `tfsdk:"original_name_servers"`
	NameServers           types.List   `tfsdk:"name_servers"`
	VanityNameServers     types.Object `tfsdk:"vanity_name_servers"`
	VanityNameServersIps  types.List   `tfsdk:"vanity_name_servers_ips"`
}

// TeoZones121701NSDetailAttrTypes is the object type of ns_detail.
var TeoZones121701NSDetailAttrTypes = map[string]attr.Type{
	"cname_speed_up":          types.StringType,
	"is_fake":                 types.Int64Type,
	"ownership_verification":  types.ObjectType{AttrTypes: TeoZones121701OwnershipVerificationAttrTypes},
	"original_name_servers":   types.ListType{ElemType: types.StringType},
	"name_servers":            types.ListType{ElemType: types.StringType},
	"vanity_name_servers":     types.ObjectType{AttrTypes: TeoZones121701VanityNameServersAttrTypes},
	"vanity_name_servers_ips": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones121701VanityNameServersIpsAttrTypes}},
}

// TeoZones121701CNAMEDetailModel is the shape of zones[].cname_detail.
type TeoZones121701CNAMEDetailModel struct {
	IsFake                types.Int64  `tfsdk:"is_fake"`
	OwnershipVerification types.Object `tfsdk:"ownership_verification"`
}

// TeoZones121701CNAMEDetailAttrTypes is the object type of cname_detail.
var TeoZones121701CNAMEDetailAttrTypes = map[string]attr.Type{
	"is_fake":                types.Int64Type,
	"ownership_verification": types.ObjectType{AttrTypes: TeoZones121701OwnershipVerificationAttrTypes},
}

// TeoZones121701DNSPodDetailModel is the shape of zones[].dnspod_detail.
type TeoZones121701DNSPodDetailModel struct {
	IsFake types.Int64 `tfsdk:"is_fake"`
}

// TeoZones121701DNSPodDetailAttrTypes is the object type of dnspod_detail.
var TeoZones121701DNSPodDetailAttrTypes = map[string]attr.Type{
	"is_fake": types.Int64Type,
}

// TeoZones121701WorkModeInfoModel is the element type of
// zones[].work_mode_infos.
type TeoZones121701WorkModeInfoModel struct {
	ConfigGroupType types.String `tfsdk:"config_group_type"`
	WorkMode        types.String `tfsdk:"work_mode"`
}

// TeoZones121701WorkModeInfoAttrTypes is the object type of the
// work_mode_infos elements.
var TeoZones121701WorkModeInfoAttrTypes = map[string]attr.Type{
	"config_group_type": types.StringType,
	"work_mode":         types.StringType,
}

// TeoZones121701ZoneModel is the element type of zones.
type TeoZones121701ZoneModel struct {
	ZoneId                types.String `tfsdk:"zone_id"`
	ZoneName              types.String `tfsdk:"zone_name"`
	AliasZoneName         types.String `tfsdk:"alias_zone_name"`
	Area                  types.String `tfsdk:"area"`
	Type                  types.String `tfsdk:"type"`
	Tags                  types.List   `tfsdk:"tags"`
	Resources             types.List   `tfsdk:"resources"`
	NSDetail              types.Object `tfsdk:"ns_detail"`
	CNAMEDetail           types.Object `tfsdk:"cname_detail"`
	DNSPodDetail          types.Object `tfsdk:"dnspod_detail"`
	CreatedOn             types.String `tfsdk:"created_on"`
	ModifiedOn            types.String `tfsdk:"modified_on"`
	Status                types.String `tfsdk:"status"`
	CnameStatus           types.String `tfsdk:"cname_status"`
	ActiveStatus          types.String `tfsdk:"active_status"`
	LockStatus            types.String `tfsdk:"lock_status"`
	Paused                types.Bool   `tfsdk:"paused"`
	IsFake                types.Int64  `tfsdk:"is_fake"`
	CnameSpeedUp          types.String `tfsdk:"cname_speed_up"`
	OwnershipVerification types.Object `tfsdk:"ownership_verification"`
	OriginalNameServers   types.List   `tfsdk:"original_name_servers"`
	NameServers           types.List   `tfsdk:"name_servers"`
	VanityNameServers     types.Object `tfsdk:"vanity_name_servers"`
	VanityNameServersIps  types.List   `tfsdk:"vanity_name_servers_ips"`
	WorkModeInfos         types.List   `tfsdk:"work_mode_infos"`
}

// TeoZones121701ZoneAttrTypes is the object type of the zones elements.
var TeoZones121701ZoneAttrTypes = map[string]attr.Type{
	"zone_id":                 types.StringType,
	"zone_name":               types.StringType,
	"alias_zone_name":         types.StringType,
	"area":                    types.StringType,
	"type":                    types.StringType,
	"tags":                    types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones121701TagAttrTypes}},
	"resources":               types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones121701ResourceAttrTypes}},
	"ns_detail":               types.ObjectType{AttrTypes: TeoZones121701NSDetailAttrTypes},
	"cname_detail":            types.ObjectType{AttrTypes: TeoZones121701CNAMEDetailAttrTypes},
	"dnspod_detail":           types.ObjectType{AttrTypes: TeoZones121701DNSPodDetailAttrTypes},
	"created_on":              types.StringType,
	"modified_on":             types.StringType,
	"status":                  types.StringType,
	"cname_status":            types.StringType,
	"active_status":           types.StringType,
	"lock_status":             types.StringType,
	"paused":                  types.BoolType,
	"is_fake":                 types.Int64Type,
	"cname_speed_up":          types.StringType,
	"ownership_verification":  types.ObjectType{AttrTypes: TeoZones121701OwnershipVerificationAttrTypes},
	"original_name_servers":   types.ListType{ElemType: types.StringType},
	"name_servers":            types.ListType{ElemType: types.StringType},
	"vanity_name_servers":     types.ObjectType{AttrTypes: TeoZones121701VanityNameServersAttrTypes},
	"vanity_name_servers_ips": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones121701VanityNameServersIpsAttrTypes}},
	"work_mode_infos":         types.ListType{ElemType: types.ObjectType{AttrTypes: TeoZones121701WorkModeInfoAttrTypes}},
}

func (d *TeoZones121701DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_zones_1217_01"
}

func (d *TeoZones121701DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of zones.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter criteria. The maximum number of Filters.Values is 20. If this parameter is left empty, all site information authorized under the current appid will be returned. The detailed filter criteria are as follows: zone-name: Filter by site name. zone-type: Filter by site type. Options: full: NS access type partial: CNAME access type partialComposite: domainless access dnsPodAccess: DNSPod managed access pages: Pages access type ai: edge reasoning access type. zone-id: Filter by site ID in the format like zone-2noz78a8ev6k. status: Filter by site status. Options: active: NS switched pending: NS to be switched deleted: deleted. tag-key: Filter by tag key. tag-value: Filter by tag value. alias-zone-name: Filter by identical site identifier. Fuzzy query supports filtering fields named zone-name or alias-zone-name.",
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
				Description: "Sort returned results based on this field. Valid values: type: access type; area: acceleration region; create-time: creation time; zone-name: site name; use-time: last used time; active-status: effective status. If left empty, the returned results are sorted by create-time by default.",
			},
			"direction": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting order. If the field value is a number, sort by number size. If the field value is text, sort by ASCII code size. Valid values: asc: sort in ascending order; desc: in descending order. Use default value desc if not specified.",
			},
			"zones": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Site list details.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "Zone ID.",
						},
						"zone_name": schema.StringAttribute{
							Computed:    true,
							Description: "Site name.",
						},
						"alias_zone_name": schema.StringAttribute{
							Computed:    true,
							Description: "Identical site identifier. It can contain digits, letters, \".\", \"-\", and \"_\", up to 200 characters.",
						},
						"area": schema.StringAttribute{
							Computed:    true,
							Description: "Site acceleration region. Valid values: global: global availability zone; mainland: Chinese mainland availability zone; overseas: global availability zone (excluding the Chinese mainland).",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "Site access type. Valid values: full: NS access type; partial: CNAME access type; noDomainAccess: domainless access type. dnsPodAccess: DNSPod managed type. This type requires your domain name to be hosted on Tencent Cloud DNSPod; pages: Pages type; ai: Edge reasoning access type.",
						},
						"tags": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Tag associated with the site.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag_key": schema.StringAttribute{
										Computed:    true,
										Description: "Tag key.",
									},
									"tag_value": schema.StringAttribute{
										Computed:    true,
										Description: "Tag value.",
									},
								},
							},
						},
						"resources": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of billable resources.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Computed:    true,
										Description: "Resource ID.",
									},
									"pay_mode": schema.Int64Attribute{
										Computed:    true,
										Description: "Payment mode. Valid values: 0: postpaid.",
									},
									"create_time": schema.StringAttribute{
										Computed:    true,
										Description: "Creation time.",
									},
									"enable_time": schema.StringAttribute{
										Computed:    true,
										Description: "Effective time.",
									},
									"expire_time": schema.StringAttribute{
										Computed:    true,
										Description: "Expiration time.",
									},
									"status": schema.StringAttribute{
										Computed:    true,
										Description: "Package status. Valid values: normal: Normal; isolated: Isolated; destroyed: Terminated.",
									},
									"sv": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Price inquiry parameters.",
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"key": schema.StringAttribute{
													Computed:    true,
													Description: "Price inquiry parameter key.",
												},
												"value": schema.StringAttribute{
													Computed:    true,
													Description: "Quotation parameter value.",
												},
												"pack": schema.StringAttribute{
													Computed:    true,
													Description: "Quota for inquiry parameter mapping. Valid values: zone: sites; custom-rule: number of custom rules; rate-limiting-rule: rate limiting rule; l4-proxy-instance: number of L4 proxy instances.",
												},
												"instance_id": schema.StringAttribute{
													Computed:    true,
													Description: "L4 proxy instance Id mapped to the price inquiry parameter.",
												},
												"protection_specs": schema.StringAttribute{
													Computed:    true,
													Description: "Inquiry parameter corresponding to the protection level.",
												},
											},
										},
									},
									"auto_renew_flag": schema.Int64Attribute{
										Computed:    true,
										Description: "Whether it is automatically renewed. Valid values: 0: default state; `1`: auto-renewal; `2`: no auto-renewal.",
									},
									"plan_id": schema.StringAttribute{
										Computed:    true,
										Description: "ID of the associated resource in the package.",
									},
									"area": schema.StringAttribute{
										Computed:    true,
										Description: "Region. Valid values: mainland: within the Chinese mainland; overseas: outside the Chinese mainland. global: global.",
									},
									"group": schema.StringAttribute{
										Computed:    true,
										Description: "Resource type. Valid values: plan: package type; pay-as-you-go: postpaid mode. value-added: value-added service type.",
									},
									"zone_number": schema.Int64Attribute{
										Computed:    true,
										Description: "Number of sites bound to the current resource.",
									},
									"type": schema.StringAttribute{
										Computed:    true,
										Description: "Resource tag type, with values: vodeo: vodeo resource.",
									},
								},
							},
						},
						"ns_detail": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Site detail of the NS type. This value is returned only when Type is full.",
							Attributes: map[string]schema.Attribute{
								"cname_speed_up": schema.StringAttribute{
									Computed:    true,
									Description: "Whether CNAME acceleration is enabled. Valid values: enabled: Enable; disabled: Disable.",
								},
								"is_fake": schema.Int64Attribute{
									Computed:    true,
									Description: "Existence of a site with the same name. Valid values: 0: No site with the same name exists; 1: A site with the same name already exists.",
								},
								"ownership_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Ownership verification information. For sites with NS access type, switching the current NS server to the NS server designated by Tencent Cloud EdgeOne is deemed as passing ownership verification. For details, see [Site/Domain Ownership Verification](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1).",
									Attributes: map[string]schema.Attribute{
										"dns_verification": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "Information required for CNAME and domainless access when using DNS resolution verification. For details, see [Site/Domain Ownership Verification].",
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
											Description: "CNAME, when there is no domain name access, the information required for file verification is used. For details, see [Site/Domain Ownership Verification ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5).",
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
											Description: "Information required for access via NS and switching DNS servers. For details, see [Modify DNS Server](https://www.tencentcloud.com/document/product/1552/90452?from_cn_redirect=1).",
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
								"original_name_servers": schema.ListAttribute{
									Computed:    true,
									ElementType: types.StringType,
									Description: "List of NS servers currently in use by the site detected by EdgeOne.",
								},
								"name_servers": schema.ListAttribute{
									Computed:    true,
									ElementType: types.StringType,
									Description: "List of NS servers assigned by Tencent Cloud EdgeOne. Point the NS server of the current site to this address for the site to take effect.",
								},
								"vanity_name_servers": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "User-customized NS server domain info. If the custom NS service is enabled, the NS need to be pointed to this address at the domain name registered vendor.",
									Attributes: map[string]schema.Attribute{
										"switch": schema.StringAttribute{
											Computed:    true,
											Description: "Custom ns switch. Valid values: on: enabled off: Disable.",
										},
										"servers": schema.ListAttribute{
											Computed:    true,
											ElementType: types.StringType,
											Description: "List of custom namespaces.",
										},
									},
								},
								"vanity_name_servers_ips": schema.ListNestedAttribute{
									Computed:    true,
									Description: "IP address information corresponding to the user-customized NS server.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Computed:    true,
												Description: "Custom name server name.",
											},
											"ipv4": schema.StringAttribute{
												Computed:    true,
												Description: "Custom IPv4 address of the name server.",
											},
										},
									},
								},
							},
						},
						"cname_detail": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Site detail of CNAME type. This value is returned only when Type is partial.",
							Attributes: map[string]schema.Attribute{
								"is_fake": schema.Int64Attribute{
									Computed:    true,
									Description: "Whether it is a fake site. Valid values: 0: non-fake site 1: Fake site.",
								},
								"ownership_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Ownership verification information. For details, see [Site/Domain Ownership Verification](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1).",
									Attributes: map[string]schema.Attribute{
										"dns_verification": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "Information required for CNAME and domainless access when using DNS resolution verification. For details, see [Site/Domain Ownership Verification].",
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
											Description: "CNAME, when there is no domain name access, the information required for file verification is used. For details, see [Site/Domain Ownership Verification ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5).",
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
											Description: "Information required for access via NS and switching DNS servers. For details, see [Modify DNS Server](https://www.tencentcloud.com/document/product/1552/90452?from_cn_redirect=1).",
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
							},
						},
						"dnspod_detail": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "DNSPod managed type site detail. This return value is only available when Type = dnsPodAccess.",
							Attributes: map[string]schema.Attribute{
								"is_fake": schema.Int64Attribute{
									Computed:    true,
									Description: "Whether it is a fake site, with values: 0: non-fake site 1: Fake site.",
								},
							},
						},
						"created_on": schema.StringAttribute{
							Computed:    true,
							Description: "Site creation time.",
						},
						"modified_on": schema.StringAttribute{
							Computed:    true,
							Description: "Site modification time.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Site status. Valid values: active: NS switched; pending: NS not switched. moved: The NS has been moved away; `deactivated`: The name server is blocked. initializing: Package to be bound.",
						},
						"cname_status": schema.StringAttribute{
							Computed:    true,
							Description: "CNAME access status. Valid values: finished: site verified; pending: verifying site.",
						},
						"active_status": schema.StringAttribute{
							Computed:    true,
							Description: "Display status. Valid values: active: enabled; inactive: Not effective; paused: disabled.",
						},
						"lock_status": schema.StringAttribute{
							Computed:    true,
							Description: "Lock status. Valid values: enable: normal. Modifications are allowed; disable: locked. Modifications are not allowed; plan_migrate: package migrating. Modifications are not allowed.",
						},
						"paused": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether to close the site.",
						},
						"is_fake": schema.Int64Attribute{
							Computed:    true,
							Description: "Whether it is a fake site (this field is a reserved field for history and is no longer maintained. According to the website type, see the corresponding field). Valid values: 0: non-fake site 1: Fake site.",
						},
						"cname_speed_up": schema.StringAttribute{
							Computed:    true,
							Description: "Whether CNAME acceleration is enabled (this is a historic reserved field and no longer maintained. For the corresponding field, see the website type). Valid values: enabled: Enable; disabled: Disable.",
						},
						"ownership_verification": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Ownership verification information. (This field is a historic reserved field and is no longer maintained. For the corresponding field, see the website type.)",
							Attributes: map[string]schema.Attribute{
								"dns_verification": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Information required for CNAME and domainless access when using DNS resolution verification. For details, see [Site/Domain Ownership Verification].",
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
									Description: "CNAME, when there is no domain name access, the information required for file verification is used. For details, see [Site/Domain Ownership Verification ](https://www.tencentcloud.com/document/product/1552/70789?from_cn_redirect=1#7af6ecf8-afca-4e35-8811-b5797ed1bde5).",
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
									Description: "Information required for access via NS and switching DNS servers. For details, see [Modify DNS Server](https://www.tencentcloud.com/document/product/1552/90452?from_cn_redirect=1).",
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
						"original_name_servers": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "List of NS currently used by the site. (This field is a reserved field for history and is no longer maintained. According to the website type, see the corresponding field for reference.)",
						},
						"name_servers": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "List of NS assigned by Tencent Cloud. (This field is a reserved field for history and no longer maintained. For reference, see the corresponding field based on the website type.)",
						},
						"vanity_name_servers": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "User-customized NS information. (This is a reserved field for history and is no longer maintained. Refer to the corresponding field based on the website type.)",
							Attributes: map[string]schema.Attribute{
								"switch": schema.StringAttribute{
									Computed:    true,
									Description: "Custom ns switch. Valid values: on: enabled off: Disable.",
								},
								"servers": schema.ListAttribute{
									Computed:    true,
									ElementType: types.StringType,
									Description: "List of custom namespaces.",
								},
							},
						},
						"vanity_name_servers_ips": schema.ListNestedAttribute{
							Computed:    true,
							Description: "User-customized NS IP information. (This is a reserved field for historical purposes and is no longer maintained. Refer to the corresponding field based on the website type.)",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Computed:    true,
										Description: "Custom name server name.",
									},
									"ipv4": schema.StringAttribute{
										Computed:    true,
										Description: "Custom IPv4 address of the name server.",
									},
								},
							},
						},
						"work_mode_infos": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Version management configuration group working mode. Each configuration module of a site can enable \"version management mode\" or \"immediate effect mode\" by configuration group dimension. For details, see [Version Management](https://www.tencentcloud.com/document/product/1552/113690?from_cn_redirect=1).",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"config_group_type": schema.StringAttribute{
										Computed:    true,
										Description: "Configuration group type. Options are as follows: l7_acceleration: layer-7 acceleration configuration group; edge_functions: edge function configuration group. web_security: web protection configuration group.",
									},
									"work_mode": schema.StringAttribute{
										Computed:    true,
										Description: "Working mode. Options are as follows: immediate_effect: immediate effect mode; version_control: version management mode.",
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
func (d *TeoZones121701DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoZones121701DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeZonesRequest := teov20220901.NewDescribeZonesRequest()

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoZones121701FilterModel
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

		describeZonesRequest.Filters = advancedFilters
	}

	describeZonesRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeZonesRequest.Direction = fwHelper.StringPointerFromValue(config.Direction)

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// zone list; the total count stays an internal paging detail.
	zones, err := service.DescribeTeoZones(ctx, describeZonesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO zones",
			fmt.Sprintf("DescribeZones failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoZones121701ZoneModel, 0, len(zones))
	for _, item := range zones {
		if item == nil {
			continue
		}

		zone, diags := flattenTeoZones121701Zone(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, zone)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones121701ZoneAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Zones = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoZones121701Zone maps one SDK zone into its model.
func flattenTeoZones121701Zone(ctx context.Context, zone *teov20220901.Zone) (model TeoZones121701ZoneModel, diags diag.Diagnostics) {
	tags := make([]TeoZones121701TagModel, 0, len(zone.Tags))
	for _, tag := range zone.Tags {
		if tag == nil {
			continue
		}

		tags = append(tags, TeoZones121701TagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
	}

	tagList, tagDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones121701TagAttrTypes}, tags)
	diags.Append(tagDiags...)
	if diags.HasError() {
		return
	}

	resources := make([]TeoZones121701ResourceModel, 0, len(zone.Resources))
	for _, resource := range zone.Resources {
		if resource == nil {
			continue
		}

		svs := make([]TeoZones121701SvModel, 0, len(resource.Sv))
		for _, sv := range resource.Sv {
			if sv == nil {
				continue
			}

			svs = append(svs, TeoZones121701SvModel{
				Key:             fwHelper.StringPointerValueOrNull(sv.Key),
				Value:           fwHelper.StringPointerValueOrNull(sv.Value),
				Pack:            fwHelper.StringPointerValueOrNull(sv.Pack),
				InstanceId:      fwHelper.StringPointerValueOrNull(sv.InstanceId),
				ProtectionSpecs: fwHelper.StringPointerValueOrNull(sv.ProtectionSpecs),
			})
		}

		svList, svDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones121701SvAttrTypes}, svs)
		diags.Append(svDiags...)
		if diags.HasError() {
			return
		}

		resources = append(resources, TeoZones121701ResourceModel{
			Id:            fwHelper.StringPointerValueOrNull(resource.Id),
			PayMode:       fwHelper.Int64ValueOrNull(resource.PayMode),
			CreateTime:    fwHelper.StringPointerValueOrNull(resource.CreateTime),
			EnableTime:    fwHelper.StringPointerValueOrNull(resource.EnableTime),
			ExpireTime:    fwHelper.StringPointerValueOrNull(resource.ExpireTime),
			Status:        fwHelper.StringPointerValueOrNull(resource.Status),
			Sv:            svList,
			AutoRenewFlag: fwHelper.Int64ValueOrNull(resource.AutoRenewFlag),
			PlanId:        fwHelper.StringPointerValueOrNull(resource.PlanId),
			Area:          fwHelper.StringPointerValueOrNull(resource.Area),
			Group:         fwHelper.StringPointerValueOrNull(resource.Group),
			ZoneNumber:    fwHelper.Int64ValueOrNull(resource.ZoneNumber),
			Type:          fwHelper.StringPointerValueOrNull(resource.Type),
		})
	}

	resourceList, resourceDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones121701ResourceAttrTypes}, resources)
	diags.Append(resourceDiags...)
	if diags.HasError() {
		return
	}

	vanityNameServersIps := make([]TeoZones121701VanityNameServersIpsModel, 0, len(zone.VanityNameServersIps))
	for _, vanityNameServersIp := range zone.VanityNameServersIps {
		if vanityNameServersIp == nil {
			continue
		}

		vanityNameServersIps = append(vanityNameServersIps, TeoZones121701VanityNameServersIpsModel{
			Name: fwHelper.StringPointerValueOrNull(vanityNameServersIp.Name),
			IPv4: fwHelper.StringPointerValueOrNull(vanityNameServersIp.IPv4),
		})
	}

	vanityNameServersIpList, vanityNameServersIpDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones121701VanityNameServersIpsAttrTypes}, vanityNameServersIps)
	diags.Append(vanityNameServersIpDiags...)
	if diags.HasError() {
		return
	}

	workModeInfos := make([]TeoZones121701WorkModeInfoModel, 0, len(zone.WorkModeInfos))
	for _, workModeInfo := range zone.WorkModeInfos {
		if workModeInfo == nil {
			continue
		}

		workModeInfos = append(workModeInfos, TeoZones121701WorkModeInfoModel{
			ConfigGroupType: fwHelper.StringPointerValueOrNull(workModeInfo.ConfigGroupType),
			WorkMode:        fwHelper.StringPointerValueOrNull(workModeInfo.WorkMode),
		})
	}

	workModeInfoList, workModeInfoDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones121701WorkModeInfoAttrTypes}, workModeInfos)
	diags.Append(workModeInfoDiags...)
	if diags.HasError() {
		return
	}

	model = TeoZones121701ZoneModel{
		ZoneId:               fwHelper.StringPointerValueOrNull(zone.ZoneId),
		ZoneName:             fwHelper.StringPointerValueOrNull(zone.ZoneName),
		AliasZoneName:        fwHelper.StringPointerValueOrNull(zone.AliasZoneName),
		Area:                 fwHelper.StringPointerValueOrNull(zone.Area),
		Type:                 fwHelper.StringPointerValueOrNull(zone.Type),
		Tags:                 tagList,
		Resources:            resourceList,
		CreatedOn:            fwHelper.StringPointerValueOrNull(zone.CreatedOn),
		ModifiedOn:           fwHelper.StringPointerValueOrNull(zone.ModifiedOn),
		Status:               fwHelper.StringPointerValueOrNull(zone.Status),
		CnameStatus:          fwHelper.StringPointerValueOrNull(zone.CnameStatus),
		ActiveStatus:         fwHelper.StringPointerValueOrNull(zone.ActiveStatus),
		LockStatus:           fwHelper.StringPointerValueOrNull(zone.LockStatus),
		Paused:               fwHelper.BoolValueOrNull(zone.Paused),
		IsFake:               fwHelper.Int64ValueOrNull(zone.IsFake),
		CnameSpeedUp:         fwHelper.StringPointerValueOrNull(zone.CnameSpeedUp),
		OriginalNameServers:  fwHelper.ListFromPointers(ctx, types.StringType, zone.OriginalNameServers, &diags),
		NameServers:          fwHelper.ListFromPointers(ctx, types.StringType, zone.NameServers, &diags),
		VanityNameServersIps: vanityNameServersIpList,
		WorkModeInfos:        workModeInfoList,
	}
	if diags.HasError() {
		return
	}

	model.NSDetail, diags = flattenTeoZones121701NSDetail(ctx, zone.NSDetail, diags)
	if diags.HasError() {
		return
	}

	model.CNAMEDetail, diags = flattenTeoZones121701CNAMEDetail(ctx, zone.CNAMEDetail, diags)
	if diags.HasError() {
		return
	}

	model.DNSPodDetail, diags = flattenTeoZones121701DNSPodDetail(ctx, zone.DNSPodDetail, diags)
	if diags.HasError() {
		return
	}

	model.OwnershipVerification, diags = flattenTeoZones121701OwnershipVerification(ctx, zone.OwnershipVerification, diags)
	if diags.HasError() {
		return
	}

	model.VanityNameServers, diags = flattenTeoZones121701VanityNameServers(ctx, zone.VanityNameServers, diags)

	return
}

// flattenTeoZones121701OwnershipVerification maps the ownership verification
// block; a nil cloud value maps to a null object.
func flattenTeoZones121701OwnershipVerification(ctx context.Context, ownershipVerification *teov20220901.OwnershipVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if ownershipVerification == nil {
		return types.ObjectNull(TeoZones121701OwnershipVerificationAttrTypes), diags
	}

	dnsVerification, dnsVerificationDiags := flattenTeoZones121701DnsVerification(ctx, ownershipVerification.DnsVerification, diags)
	diags = dnsVerificationDiags
	if diags.HasError() {
		return types.ObjectNull(TeoZones121701OwnershipVerificationAttrTypes), diags
	}

	fileVerification, fileVerificationDiags := flattenTeoZones121701FileVerification(ctx, ownershipVerification.FileVerification, diags)
	diags = fileVerificationDiags
	if diags.HasError() {
		return types.ObjectNull(TeoZones121701OwnershipVerificationAttrTypes), diags
	}

	nsVerification, nsVerificationDiags := flattenTeoZones121701NsVerification(ctx, ownershipVerification.NsVerification, diags)
	diags = nsVerificationDiags
	if diags.HasError() {
		return types.ObjectNull(TeoZones121701OwnershipVerificationAttrTypes), diags
	}

	model := TeoZones121701OwnershipVerificationModel{
		DnsVerification:  dnsVerification,
		FileVerification: fileVerification,
		NsVerification:   nsVerification,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701OwnershipVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoZones121701DnsVerification maps the DNS verification block; a nil
// cloud value maps to a null object.
func flattenTeoZones121701DnsVerification(ctx context.Context, dnsVerification *teov20220901.DnsVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if dnsVerification == nil {
		return types.ObjectNull(TeoZones121701DnsVerificationAttrTypes), diags
	}

	model := TeoZones121701DnsVerificationModel{
		Subdomain:   fwHelper.StringPointerValueOrNull(dnsVerification.Subdomain),
		RecordType:  fwHelper.StringPointerValueOrNull(dnsVerification.RecordType),
		RecordValue: fwHelper.StringPointerValueOrNull(dnsVerification.RecordValue),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701DnsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoZones121701FileVerification maps the file verification block; a
// nil cloud value maps to a null object.
func flattenTeoZones121701FileVerification(ctx context.Context, fileVerification *teov20220901.FileVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if fileVerification == nil {
		return types.ObjectNull(TeoZones121701FileVerificationAttrTypes), diags
	}

	model := TeoZones121701FileVerificationModel{
		Path:    fwHelper.StringPointerValueOrNull(fileVerification.Path),
		Content: fwHelper.StringPointerValueOrNull(fileVerification.Content),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701FileVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoZones121701NsVerification maps the NS verification block; a nil
// cloud value maps to a null object.
func flattenTeoZones121701NsVerification(ctx context.Context, nsVerification *teov20220901.NsVerification, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if nsVerification == nil {
		return types.ObjectNull(TeoZones121701NsVerificationAttrTypes), diags
	}

	model := TeoZones121701NsVerificationModel{
		NameServers: fwHelper.ListFromPointers(ctx, types.StringType, nsVerification.NameServers, &diags),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701NsVerificationAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoZones121701VanityNameServers maps the vanity name servers block; a
// nil cloud value maps to a null object.
func flattenTeoZones121701VanityNameServers(ctx context.Context, vanityNameServers *teov20220901.VanityNameServers, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if vanityNameServers == nil {
		return types.ObjectNull(TeoZones121701VanityNameServersAttrTypes), diags
	}

	model := TeoZones121701VanityNameServersModel{
		Switch:  fwHelper.StringPointerValueOrNull(vanityNameServers.Switch),
		Servers: fwHelper.ListFromPointers(ctx, types.StringType, vanityNameServers.Servers, &diags),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701VanityNameServersAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoZones121701NSDetail maps the NS detail block; a nil cloud value
// maps to a null object.
func flattenTeoZones121701NSDetail(ctx context.Context, nsDetail *teov20220901.NSDetail, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if nsDetail == nil {
		return types.ObjectNull(TeoZones121701NSDetailAttrTypes), diags
	}

	vanityNameServersIps := make([]TeoZones121701VanityNameServersIpsModel, 0, len(nsDetail.VanityNameServersIps))
	for _, vanityNameServersIp := range nsDetail.VanityNameServersIps {
		if vanityNameServersIp == nil {
			continue
		}

		vanityNameServersIps = append(vanityNameServersIps, TeoZones121701VanityNameServersIpsModel{
			Name: fwHelper.StringPointerValueOrNull(vanityNameServersIp.Name),
			IPv4: fwHelper.StringPointerValueOrNull(vanityNameServersIp.IPv4),
		})
	}

	vanityNameServersIpList, vanityNameServersIpDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoZones121701VanityNameServersIpsAttrTypes}, vanityNameServersIps)
	diags.Append(vanityNameServersIpDiags...)
	if diags.HasError() {
		return types.ObjectNull(TeoZones121701NSDetailAttrTypes), diags
	}

	ownershipVerification, ownershipVerificationDiags := flattenTeoZones121701OwnershipVerification(ctx, nsDetail.OwnershipVerification, diags)
	diags = ownershipVerificationDiags
	if diags.HasError() {
		return types.ObjectNull(TeoZones121701NSDetailAttrTypes), diags
	}

	vanityNameServers, vanityNameServersDiags := flattenTeoZones121701VanityNameServers(ctx, nsDetail.VanityNameServers, diags)
	diags = vanityNameServersDiags
	if diags.HasError() {
		return types.ObjectNull(TeoZones121701NSDetailAttrTypes), diags
	}

	model := TeoZones121701NSDetailModel{
		CnameSpeedUp:          fwHelper.StringPointerValueOrNull(nsDetail.CnameSpeedUp),
		IsFake:                fwHelper.Int64ValueOrNull(nsDetail.IsFake),
		OwnershipVerification: ownershipVerification,
		OriginalNameServers:   fwHelper.ListFromPointers(ctx, types.StringType, nsDetail.OriginalNameServers, &diags),
		NameServers:           fwHelper.ListFromPointers(ctx, types.StringType, nsDetail.NameServers, &diags),
		VanityNameServers:     vanityNameServers,
		VanityNameServersIps:  vanityNameServersIpList,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701NSDetailAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoZones121701CNAMEDetail maps the CNAME detail block; a nil cloud
// value maps to a null object.
func flattenTeoZones121701CNAMEDetail(ctx context.Context, cnameDetail *teov20220901.CNAMEDetail, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if cnameDetail == nil {
		return types.ObjectNull(TeoZones121701CNAMEDetailAttrTypes), diags
	}

	ownershipVerification, ownershipVerificationDiags := flattenTeoZones121701OwnershipVerification(ctx, cnameDetail.OwnershipVerification, diags)
	diags = ownershipVerificationDiags
	if diags.HasError() {
		return types.ObjectNull(TeoZones121701CNAMEDetailAttrTypes), diags
	}

	model := TeoZones121701CNAMEDetailModel{
		IsFake:                fwHelper.Int64ValueOrNull(cnameDetail.IsFake),
		OwnershipVerification: ownershipVerification,
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701CNAMEDetailAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoZones121701DNSPodDetail maps the DNSPod detail block; a nil cloud
// value maps to a null object.
func flattenTeoZones121701DNSPodDetail(ctx context.Context, dnspodDetail *teov20220901.DNSPodDetail, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if dnspodDetail == nil {
		return types.ObjectNull(TeoZones121701DNSPodDetailAttrTypes), diags
	}

	model := TeoZones121701DNSPodDetailModel{
		IsFake: fwHelper.Int64ValueOrNull(dnspodDetail.IsFake),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoZones121701DNSPodDetailAttrTypes, model)
	diags.Append(valueDiags...)

	return value, diags
}
