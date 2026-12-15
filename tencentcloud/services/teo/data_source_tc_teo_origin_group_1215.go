package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TeoOriginGroup1215DataSource{}

// NewTeoOriginGroup1215DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoOriginGroup1215DataSource() datasource.DataSource {
	return &TeoOriginGroup1215DataSource{}
}

// TeoOriginGroup1215DataSource implements datasource.DataSource for
// tencentcloud_teo_origin_group_1215.
type TeoOriginGroup1215DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoOriginGroup1215DataSourceModel maps the schema attributes.
type TeoOriginGroup1215DataSourceModel struct {
	Id           types.String `tfsdk:"id"`
	ZoneId       types.String `tfsdk:"zone_id"`
	Filters      types.List   `tfsdk:"filters"`
	OriginGroups types.List   `tfsdk:"origin_groups"`
}

// TeoOriginGroup1215FilterModel is the element type of filters.
type TeoOriginGroup1215FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
	Fuzzy  types.Bool   `tfsdk:"fuzzy"`
}

// TeoOriginGroup1215FilterAttrTypes is the object type of the filters
// elements.
var TeoOriginGroup1215FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
	"fuzzy":  types.BoolType,
}

// TeoOriginGroup1215PrivateParameterModel is the element type of
// origin_groups[].records[].private_parameters.
type TeoOriginGroup1215PrivateParameterModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// TeoOriginGroup1215PrivateParameterAttrTypes is the object type of the
// private_parameters elements.
var TeoOriginGroup1215PrivateParameterAttrTypes = map[string]attr.Type{
	"name":  types.StringType,
	"value": types.StringType,
}

// TeoOriginGroup1215RecordModel is the element type of
// origin_groups[].records.
type TeoOriginGroup1215RecordModel struct {
	Record            types.String `tfsdk:"record"`
	Type              types.String `tfsdk:"type"`
	RecordId          types.String `tfsdk:"record_id"`
	Weight            types.Int64  `tfsdk:"weight"`
	Private           types.Bool   `tfsdk:"private"`
	PrivateParameters types.List   `tfsdk:"private_parameters"`
}

// TeoOriginGroup1215RecordAttrTypes is the object type of the records
// elements.
var TeoOriginGroup1215RecordAttrTypes = map[string]attr.Type{
	"record":             types.StringType,
	"type":               types.StringType,
	"record_id":          types.StringType,
	"weight":             types.Int64Type,
	"private":            types.BoolType,
	"private_parameters": types.ListType{ElemType: types.ObjectType{AttrTypes: TeoOriginGroup1215PrivateParameterAttrTypes}},
}

// TeoOriginGroup1215ReferenceModel is the element type of
// origin_groups[].references.
type TeoOriginGroup1215ReferenceModel struct {
	InstanceType  types.String `tfsdk:"instance_type"`
	InstanceId    types.String `tfsdk:"instance_id"`
	InstanceName  types.String `tfsdk:"instance_name"`
	ZoneId        types.String `tfsdk:"zone_id"`
	ZoneName      types.String `tfsdk:"zone_name"`
	AliasZoneName types.String `tfsdk:"alias_zone_name"`
}

// TeoOriginGroup1215ReferenceAttrTypes is the object type of the references
// elements.
var TeoOriginGroup1215ReferenceAttrTypes = map[string]attr.Type{
	"instance_type":   types.StringType,
	"instance_id":     types.StringType,
	"instance_name":   types.StringType,
	"zone_id":         types.StringType,
	"zone_name":       types.StringType,
	"alias_zone_name": types.StringType,
}

// TeoOriginGroup1215OriginGroupModel is the element type of origin_groups.
type TeoOriginGroup1215OriginGroupModel struct {
	GroupId    types.String `tfsdk:"group_id"`
	Name       types.String `tfsdk:"name"`
	Type       types.String `tfsdk:"type"`
	Records    types.List   `tfsdk:"records"`
	References types.List   `tfsdk:"references"`
	CreateTime types.String `tfsdk:"create_time"`
	UpdateTime types.String `tfsdk:"update_time"`
	HostHeader types.String `tfsdk:"host_header"`
}

// TeoOriginGroup1215OriginGroupAttrTypes is the object type of the
// origin_groups elements.
var TeoOriginGroup1215OriginGroupAttrTypes = map[string]attr.Type{
	"group_id":    types.StringType,
	"name":        types.StringType,
	"type":        types.StringType,
	"records":     types.ListType{ElemType: types.ObjectType{AttrTypes: TeoOriginGroup1215RecordAttrTypes}},
	"references":  types.ListType{ElemType: types.ObjectType{AttrTypes: TeoOriginGroup1215ReferenceAttrTypes}},
	"create_time": types.StringType,
	"update_time": types.StringType,
	"host_header": types.StringType,
}

func (d *TeoOriginGroup1215DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_origin_group_1215"
}

func (d *TeoOriginGroup1215DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of origin groups.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning - it is a random token
			// generated at read time.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"zone_id": schema.StringAttribute{
				Optional:    true,
				Description: "Site ID. This parameter is required.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. The maximum value of Filters.Values is 20. Detailed filter conditions are as follows: origin-group-id: filter by origin group ID; fuzzy query is not supported. The origin group ID is in the form origin-2ccgtb24-7dc5-46s2-9r3e-95825d53dwe3a; origin-group-name: filter by origin group name; when using fuzzy query, only one origin group name can be filled.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the field to be filtered.",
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
			// ---- Query outputs ----
			"origin_groups": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Origin group information.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"group_id": schema.StringAttribute{
							Computed:    true,
							Description: "Origin group ID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Origin group name.",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "Origin group type. Valid values: GENERAL: general origin group; HTTP: HTTP dedicated origin group.",
						},
						"records": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Origin record information.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"record": schema.StringAttribute{
										Computed:    true,
										Description: "Origin record value, excluding the port information. It can be in IPv4, IPv6, or domain name format.",
									},
									"type": schema.StringAttribute{
										Computed:    true,
										Description: "Origin type. Valid values: IP_DOMAIN: IPv4, IPv6, or domain name origin; COS: COS origin; AWS_S3: AWS S3 object storage origin.",
									},
									"record_id": schema.StringAttribute{
										Computed:    true,
										Description: "Origin record ID.",
									},
									"weight": schema.Int64Attribute{
										Computed:    true,
										Description: "Origin weight: a parameter used to control the traffic allocation priority. Value range: 0-100 (integer): empty value: no weight is set, and the system schedules by the default policy; 0: the weight is explicitly set to 0, and no traffic will be allocated to this origin, note that at least one origin must have a weight greater than 0; normal value: the larger the value, the more traffic is allocated. Note: This field may return null, indicating that no valid value can be obtained.",
									},
									"private": schema.BoolAttribute{
										Computed:    true,
										Description: "Whether to enable private authentication. This takes effect when the origin type RecordType is COS/AWS_S3. Valid values: true: use private authentication; false: do not use private authentication. If not filled in, the default value is false.",
									},
									"private_parameters": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Private authentication parameters. This is valid when the origin type Private is true.",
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
								},
							},
						},
						"references": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of instances that reference the origin group.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"instance_type": schema.StringAttribute{
										Computed:    true,
										Description: "Referenced service type. Valid values: acceleration-domain: acceleration domain; rule-engine: rule engine; load-balancer: load balancer; application-proxy: Layer-4 proxy.",
									},
									"instance_id": schema.StringAttribute{
										Computed:    true,
										Description: "Instance ID of the referenced type.",
									},
									"instance_name": schema.StringAttribute{
										Computed:    true,
										Description: "Instance name of the referenced type.",
									},
									"zone_id": schema.StringAttribute{
										Computed:    true,
										Description: "Referenced site ID.",
									},
									"zone_name": schema.StringAttribute{
										Computed:    true,
										Description: "Referenced site name.",
									},
									"alias_zone_name": schema.StringAttribute{
										Computed:    true,
										Description: "Referenced site alias.",
									},
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Origin group creation time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Origin group update time.",
						},
						"host_header": schema.StringAttribute{
							Computed:    true,
							Description: "Origin Host Header.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoOriginGroup1215DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoOriginGroup1215DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeOriginGroupRequest := teov20220901.NewDescribeOriginGroupRequest()
	if !config.ZoneId.IsNull() && !config.ZoneId.IsUnknown() {
		describeOriginGroupRequest.ZoneId = config.ZoneId.ValueStringPointer()
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filters []TeoOriginGroup1215FilterModel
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

		describeOriginGroupRequest.Filters = advancedFilters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// origin group list; the total count stays an internal paging detail.
	originGroups, err := service.DescribeTeoOriginGroup1215(ctx, describeOriginGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO origin groups",
			fmt.Sprintf("DescribeOriginGroup failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoOriginGroup1215OriginGroupModel, 0, len(originGroups))
	for _, item := range originGroups {
		if item == nil {
			continue
		}

		records := make([]TeoOriginGroup1215RecordModel, 0, len(item.Records))
		for _, record := range item.Records {
			if record == nil {
				continue
			}

			privateParameters := make([]TeoOriginGroup1215PrivateParameterModel, 0, len(record.PrivateParameters))
			for _, privateParameter := range record.PrivateParameters {
				if privateParameter == nil {
					continue
				}

				privateParameters = append(privateParameters, TeoOriginGroup1215PrivateParameterModel{
					Name:  fwHelper.StringPointerValueOrNull(privateParameter.Name),
					Value: fwHelper.StringPointerValueOrNull(privateParameter.Value),
				})
			}

			privateParameterList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoOriginGroup1215PrivateParameterAttrTypes}, privateParameters)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}

			records = append(records, TeoOriginGroup1215RecordModel{
				Record:            fwHelper.StringPointerValueOrNull(record.Record),
				Type:              fwHelper.StringPointerValueOrNull(record.Type),
				RecordId:          fwHelper.StringPointerValueOrNull(record.RecordId),
				Weight:            fwHelper.Int64ValueFromUint(record.Weight),
				Private:           fwHelper.BoolValueOrNull(record.Private),
				PrivateParameters: privateParameterList,
			})
		}

		recordList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoOriginGroup1215RecordAttrTypes}, records)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		references := make([]TeoOriginGroup1215ReferenceModel, 0, len(item.References))
		for _, reference := range item.References {
			if reference == nil {
				continue
			}

			references = append(references, TeoOriginGroup1215ReferenceModel{
				InstanceType:  fwHelper.StringPointerValueOrNull(reference.InstanceType),
				InstanceId:    fwHelper.StringPointerValueOrNull(reference.InstanceId),
				InstanceName:  fwHelper.StringPointerValueOrNull(reference.InstanceName),
				ZoneId:        fwHelper.StringPointerValueOrNull(reference.ZoneId),
				ZoneName:      fwHelper.StringPointerValueOrNull(reference.ZoneName),
				AliasZoneName: fwHelper.StringPointerValueOrNull(reference.AliasZoneName),
			})
		}

		referenceList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoOriginGroup1215ReferenceAttrTypes}, references)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, TeoOriginGroup1215OriginGroupModel{
			GroupId:    fwHelper.StringPointerValueOrNull(item.GroupId),
			Name:       fwHelper.StringPointerValueOrNull(item.Name),
			Type:       fwHelper.StringPointerValueOrNull(item.Type),
			Records:    recordList,
			References: referenceList,
			CreateTime: fwHelper.StringPointerValueOrNull(item.CreateTime),
			UpdateTime: fwHelper.StringPointerValueOrNull(item.UpdateTime),
			HostHeader: fwHelper.StringPointerValueOrNull(item.HostHeader),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoOriginGroup1215OriginGroupAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.OriginGroups = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
