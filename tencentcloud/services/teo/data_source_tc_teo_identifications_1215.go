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

var _ datasource.DataSourceWithConfigure = &TeoIdentifications1215DataSource{}

// NewTeoIdentifications1215DataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoIdentifications1215DataSource() datasource.DataSource {
	return &TeoIdentifications1215DataSource{}
}

// TeoIdentifications1215DataSource implements datasource.DataSource for
// tencentcloud_teo_identifications_1215.
type TeoIdentifications1215DataSource struct {
	fw.DataSourceWithConfigure
}

// TeoIdentifications1215DataSourceModel maps the schema attributes.
type TeoIdentifications1215DataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	Filters         types.List   `tfsdk:"filters"`
	Identifications types.List   `tfsdk:"identifications"`
}

// TeoIdentifications1215FilterModel is the element type of filters.
type TeoIdentifications1215FilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// TeoIdentifications1215FilterAttrTypes is the object type of the filters
// elements.
var TeoIdentifications1215FilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// TeoIdentifications1215AscriptionModel is the shape of
// identifications[].ascription.
type TeoIdentifications1215AscriptionModel struct {
	Subdomain   types.String `tfsdk:"subdomain"`
	RecordType  types.String `tfsdk:"record_type"`
	RecordValue types.String `tfsdk:"record_value"`
}

// TeoIdentifications1215AscriptionAttrTypes is the object type of ascription.
var TeoIdentifications1215AscriptionAttrTypes = map[string]attr.Type{
	"subdomain":    types.StringType,
	"record_type":  types.StringType,
	"record_value": types.StringType,
}

// TeoIdentifications1215FileAscriptionModel is the shape of
// identifications[].file_ascription.
type TeoIdentifications1215FileAscriptionModel struct {
	IdentifyPath    types.String `tfsdk:"identify_path"`
	IdentifyContent types.String `tfsdk:"identify_content"`
}

// TeoIdentifications1215FileAscriptionAttrTypes is the object type of
// file_ascription.
var TeoIdentifications1215FileAscriptionAttrTypes = map[string]attr.Type{
	"identify_path":    types.StringType,
	"identify_content": types.StringType,
}

// TeoIdentifications1215IdentificationModel is the element type of
// identifications.
type TeoIdentifications1215IdentificationModel struct {
	ZoneName            types.String `tfsdk:"zone_name"`
	Domain              types.String `tfsdk:"domain"`
	Status              types.String `tfsdk:"status"`
	Ascription          types.Object `tfsdk:"ascription"`
	OriginalNameServers types.List   `tfsdk:"original_name_servers"`
	FileAscription      types.Object `tfsdk:"file_ascription"`
}

// TeoIdentifications1215IdentificationAttrTypes is the object type of the
// identifications elements.
var TeoIdentifications1215IdentificationAttrTypes = map[string]attr.Type{
	"zone_name":             types.StringType,
	"domain":                types.StringType,
	"status":                types.StringType,
	"ascription":            types.ObjectType{AttrTypes: TeoIdentifications1215AscriptionAttrTypes},
	"original_name_servers": types.ListType{ElemType: types.StringType},
	"file_ascription":       types.ObjectType{AttrTypes: TeoIdentifications1215FileAscriptionAttrTypes},
}

func (d *TeoIdentifications1215DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_identifications_1215"
}

func (d *TeoIdentifications1215DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of site verification information.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"filters": schema.ListNestedAttribute{
				Required:    true,
				Description: "Filter conditions. The upper limit of Filters.Values is 20. Detailed filter conditions are as follows: <li>zone-name: filter by site name.</li>",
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
					},
				},
			},
			"identifications": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of site verification information.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"zone_name": schema.StringAttribute{
							Computed:    true,
							Description: "Site name.",
						},
						"domain": schema.StringAttribute{
							Computed:    true,
							Description: "Verification subdomain. When verifying a site, this value is empty. When verifying a subdomain, it is a specific subdomain.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Verification status. Valid values: <li>pending: verifying;</li><li>finished: verification completed.</li>",
						},
						"ascription": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Site ownership verification: DNS verification information.",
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
						"original_name_servers": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Current NS records of the domain name.",
						},
						"file_ascription": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Site ownership verification: file verification information.",
							Attributes: map[string]schema.Attribute{
								"identify_path": schema.StringAttribute{
									Computed:    true,
									Description: "File verification path.",
								},
								"identify_content": schema.StringAttribute{
									Computed:    true,
									Description: "File verification content.",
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
func (d *TeoIdentifications1215DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoIdentifications1215DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeIdentificationsRequest := teov20220901.NewDescribeIdentificationsRequest()

	var filters []TeoIdentifications1215FilterModel
	resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filters, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	requestFilters := make([]*teov20220901.Filter, 0, len(filters))
	for i := range filters {
		requestFilter := &teov20220901.Filter{}
		requestFilter.Name = fwHelper.StringPointerFromValue(filters[i].Name)
		requestFilter.Values = fwHelper.PointersFromList[string](ctx, filters[i].Values, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		requestFilters = append(requestFilters, requestFilter)
	}

	describeIdentificationsRequest.Filters = requestFilters

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// list; the total count stays an internal paging detail.
	identifications, err := service.DescribeTeoIdentifications(ctx, describeIdentificationsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO identifications",
			fmt.Sprintf("DescribeIdentifications failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoIdentifications1215IdentificationModel, 0, len(identifications))
	for _, item := range identifications {
		if item == nil {
			continue
		}

		identification, diags := flattenTeoIdentifications1215Identification(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, identification)
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoIdentifications1215IdentificationAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Identifications = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTeoIdentifications1215Identification maps one SDK identification into
// its model.
func flattenTeoIdentifications1215Identification(ctx context.Context, identification *teov20220901.Identification) (model TeoIdentifications1215IdentificationModel, diags diag.Diagnostics) {
	model = TeoIdentifications1215IdentificationModel{
		ZoneName:            fwHelper.StringPointerValueOrNull(identification.ZoneName),
		Domain:              fwHelper.StringPointerValueOrNull(identification.Domain),
		Status:              fwHelper.StringPointerValueOrNull(identification.Status),
		OriginalNameServers: fwHelper.ListFromPointers(ctx, types.StringType, identification.OriginalNameServers, &diags),
	}
	if diags.HasError() {
		return
	}

	model.Ascription, diags = flattenTeoIdentifications1215Ascription(ctx, identification.Ascription, diags)
	if diags.HasError() {
		return
	}

	model.FileAscription, diags = flattenTeoIdentifications1215FileAscription(ctx, identification.FileAscription, diags)

	return
}

// flattenTeoIdentifications1215Ascription maps the optional DNS verification
// block; a nil cloud value maps to a null object.
func flattenTeoIdentifications1215Ascription(ctx context.Context, ascription *teov20220901.AscriptionInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if ascription == nil {
		return types.ObjectNull(TeoIdentifications1215AscriptionAttrTypes), diags
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoIdentifications1215AscriptionAttrTypes, TeoIdentifications1215AscriptionModel{
		Subdomain:   fwHelper.StringPointerValueOrNull(ascription.Subdomain),
		RecordType:  fwHelper.StringPointerValueOrNull(ascription.RecordType),
		RecordValue: fwHelper.StringPointerValueOrNull(ascription.RecordValue),
	})
	diags.Append(valueDiags...)

	return value, diags
}

// flattenTeoIdentifications1215FileAscription maps the optional file
// verification block; a nil cloud value maps to a null object.
func flattenTeoIdentifications1215FileAscription(ctx context.Context, fileAscription *teov20220901.FileAscriptionInfo, diags diag.Diagnostics) (types.Object, diag.Diagnostics) {
	if fileAscription == nil {
		return types.ObjectNull(TeoIdentifications1215FileAscriptionAttrTypes), diags
	}

	value, valueDiags := types.ObjectValueFrom(ctx, TeoIdentifications1215FileAscriptionAttrTypes, TeoIdentifications1215FileAscriptionModel{
		IdentifyPath:    fwHelper.StringPointerValueOrNull(fileAscription.IdentifyPath),
		IdentifyContent: fwHelper.StringPointerValueOrNull(fileAscription.IdentifyContent),
	})
	diags.Append(valueDiags...)

	return value, diags
}
