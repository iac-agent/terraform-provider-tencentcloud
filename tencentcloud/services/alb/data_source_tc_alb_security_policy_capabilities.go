package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbSecurityPolicyCapabilitiesDataSource{}

// NewAlbSecurityPolicyCapabilitiesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbSecurityPolicyCapabilitiesDataSource() datasource.DataSource {
	return &AlbSecurityPolicyCapabilitiesDataSource{}
}

// AlbSecurityPolicyCapabilitiesDataSource implements datasource.DataSource for
// the tencentcloud_alb_security_policy_capabilities data source.
type AlbSecurityPolicyCapabilitiesDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbSecurityPolicyCapabilitiesDataSourceModel maps the schema attributes.
type AlbSecurityPolicyCapabilitiesDataSourceModel struct {
	Id                         types.String `tfsdk:"id"`
	SecurityPolicyCapabilities types.List   `tfsdk:"security_policy_capabilities"`
}

// AlbSecurityPolicyCapabilitiesItemModel is the element type of
// security_policy_capabilities.
type AlbSecurityPolicyCapabilitiesItemModel struct {
	TLSVersion types.String `tfsdk:"tls_version"`
	Ciphers    types.List   `tfsdk:"ciphers"`
}

// AlbSecurityPolicyCapabilitiesItemAttrTypes is the object type of the
// security_policy_capabilities elements.
var AlbSecurityPolicyCapabilitiesItemAttrTypes = map[string]attr.Type{
	"tls_version": types.StringType,
	"ciphers":     types.ListType{ElemType: types.StringType},
}

func (d *AlbSecurityPolicyCapabilitiesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_security_policy_capabilities"
}

func (d *AlbSecurityPolicyCapabilitiesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the security policy capabilities supported by the current region, including the supported TLS protocol versions and their cipher suites.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"security_policy_capabilities": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of security policy capabilities. Returns all TLS versions supported by the current region and the cipher suites each version supports.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tls_version": schema.StringAttribute{
							Computed:    true,
							Description: "Supported TLS protocol version. Valid values: TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3.",
						},
						"ciphers": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "List of supported cipher suites.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbSecurityPolicyCapabilitiesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbSecurityPolicyCapabilitiesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeSecurityPolicyCapabilitiesRequest := albv20251030.NewDescribeSecurityPolicyCapabilitiesRequest()

	service := NewAlbService(d.Client())

	capabilities, err := service.DescribeSecurityPolicyCapabilities(ctx, describeSecurityPolicyCapabilitiesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB security policy capabilities",
			fmt.Sprintf("DescribeSecurityPolicyCapabilities failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbSecurityPolicyCapabilitiesItemModel, 0, len(capabilities))
	for _, item := range capabilities {
		if item == nil {
			continue
		}

		items = append(items, AlbSecurityPolicyCapabilitiesItemModel{
			TLSVersion: types.StringPointerValue(item.TLSVersion),
			Ciphers:    fwHelper.ListFromPointers(ctx, types.StringType, item.Ciphers, &resp.Diagnostics),
		})
	}
	if resp.Diagnostics.HasError() {
		return
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbSecurityPolicyCapabilitiesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.SecurityPolicyCapabilities = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
