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

var _ datasource.DataSourceWithConfigure = &AlbQuotaDataSource{}

// NewAlbQuotaDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbQuotaDataSource() datasource.DataSource {
	return &AlbQuotaDataSource{}
}

// AlbQuotaDataSource implements datasource.DataSource for the
// tencentcloud_alb_quota data source.
type AlbQuotaDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbQuotaDataSourceModel maps the schema attributes.
type AlbQuotaDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	QuotaTypes    types.List   `tfsdk:"quota_types"`
	DisplayFields types.List   `tfsdk:"display_fields"`
	ResourceIds   types.List   `tfsdk:"resource_ids"`
	Quotas        types.List   `tfsdk:"quotas"`
}

// AlbQuotaItemModel is the element type of quotas.
type AlbQuotaItemModel struct {
	Available  types.Int64  `tfsdk:"available"`
	Limit      types.Int64  `tfsdk:"limit"`
	QuotaType  types.String `tfsdk:"quota_type"`
	ResourceId types.String `tfsdk:"resource_id"`
	Used       types.Int64  `tfsdk:"used"`
}

// AlbQuotaItemAttrTypes is the object type of the quotas elements.
var AlbQuotaItemAttrTypes = map[string]attr.Type{
	"available":   types.Int64Type,
	"limit":       types.Int64Type,
	"quota_type":  types.StringType,
	"resource_id": types.StringType,
	"used":        types.Int64Type,
}

func (d *AlbQuotaDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_quota"
}

func (d *AlbQuotaDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the quotas of the current account or region, including the quota limit, used amount and available amount.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"quota_types": schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "List of quota types. Multiple quota types can be specified at the same time. When querying resource-level quotas, use ResourceIds to pass the corresponding resource IDs; to return the used and available amounts, pass used and available in DisplayFields. Valid values: alb_quota_loadbalancers_num (number of ALB instances per region), alb_quota_targetgroups_num (number of ALB target groups per region), alb_quota_loadbalancer_listeners_num (number of listeners per ALB instance, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_rules_num (number of forwarding rules per ALB instance, excluding default rules, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_certificates_num (number of extended certificates per ALB instance, excluding default certificates, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_targetgroup_num (number of target groups per ALB instance, ResourceIds is the ALB instance ID), alb_quota_loadbalancer_servers_num (number of backend servers per ALB instance, ResourceIds is the ALB instance ID), alb_quota_server_added_num (times a single backend server IP can be added to ALB backend target groups), alb_quota_targetgroup_attached_num (times a target group can be associated by ALB forwarding rules, ResourceIds is the target group ID), alb_quota_targetgroup_targets_num (number of backend servers per target group, for IP and port type backends, ResourceIds is the target group ID), alb_quota_targetgroup_targets_num_scf (number of SCF function backends per target group, ResourceIds is the target group ID), alb_quota_max_request_timeout (maximum connection request timeout that can be configured when creating a listener), alb_quota_max_idle_timeout (maximum connection idle timeout that can be configured when creating a listener), alb_quota_listener_certificates_num (number of certificates per listener, ResourceIds is the listener ID), alb_quota_rule_targetgroups_num (number of target groups per forwarding rule), alb_quota_rule_conditions_num (number of match condition entries per forwarding rule), alb_quota_rule_wildcards_num (number of wildcard match entries per forwarding rule), alb_quota_rule_actions_num (number of action entries per forwarding rule), alb_quota_cipher_template_listeners_num (number of listeners per cipher template), alb_quota_healthcheck_templates_num (number of health check templates per region), alb_quota_securitygroup_templates_num (number of security groups per ALB instance), alb_quota_securitygroup_rules_per_sg_num (number of rule entries per security group of an ALB instance), alb_quota_security_policies_num (number of custom security policies per region).",
			},
			"display_fields": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of display fields, used to control whether usage information is additionally returned. Supported values are used and available: used returns the current used amount, available returns the current remaining available amount. QuotaType and Limit are always returned; ResourceId is returned when ResourceIds is passed in the request.",
			},
			"resource_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of resource IDs. Used to query quotas and usage at the specific resource level; when not specified, the default quota configuration at the account or region level is queried. The type of the resource ID is determined by QuotaTypes, for example an ALB instance ID for instance-level quotas, a listener ID for listener-level quotas, or a target group ID for target group-level quotas.",
			},
			// ---- Query outputs: Computed ----
			"quotas": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Quota list. Each element represents the query result of one quota type; when ResourceIds is passed in the request, each element represents the query result of one quota type and one resource ID combination.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"available": schema.Int64Attribute{
							Computed:    true,
							Description: "Current remaining available amount, calculated as Limit - Used. A valid value is returned only when DisplayFields contains available; otherwise it is not returned or is empty.",
						},
						"limit": schema.Int64Attribute{
							Computed:    true,
							Description: "Quota limit. The unit varies by quota type, usually the number of resources; timeout quotas are expressed in seconds.",
						},
						"quota_type": schema.StringAttribute{
							Computed:    true,
							Description: "Quota type, corresponding to a value in the request parameter QuotaTypes. See the QuotaTypes parameter description for the meaning of each quota type.",
						},
						"resource_id": schema.StringAttribute{
							Computed:    true,
							Description: "Resource ID.",
						},
						"used": schema.Int64Attribute{
							Computed:    true,
							Description: "Current used amount. A valid value is returned only when DisplayFields contains used; otherwise it is not returned or is empty.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbQuotaDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbQuotaDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeQuotaRequest := albv20251030.NewDescribeQuotaRequest()
	describeQuotaRequest.QuotaTypes = fwHelper.PointersFromList[string](ctx, config.QuotaTypes, &resp.Diagnostics)
	describeQuotaRequest.DisplayFields = fwHelper.PointersFromList[string](ctx, config.DisplayFields, &resp.Diagnostics)
	describeQuotaRequest.ResourceIds = fwHelper.PointersFromList[string](ctx, config.ResourceIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(d.Client())

	quotas, err := service.DescribeQuota(ctx, describeQuotaRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB quotas",
			fmt.Sprintf("DescribeQuota failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbQuotaItemModel, 0, len(quotas))
	for _, item := range quotas {
		if item == nil {
			continue
		}

		items = append(items, AlbQuotaItemModel{
			Available:  fwHelper.Int64ValueOrNull(item.Available),
			Limit:      fwHelper.Int64ValueFromUint(item.Limit),
			QuotaType:  types.StringPointerValue(item.QuotaType),
			ResourceId: types.StringPointerValue(item.ResourceId),
			Used:       fwHelper.Int64ValueFromUint(item.Used),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbQuotaItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Quotas = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
