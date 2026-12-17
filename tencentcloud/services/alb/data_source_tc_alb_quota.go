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

// AlbQuotaDataSource implements datasource.DataSource for
// tencentcloud_alb_quota.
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

// AlbQuotaInfoItemModel is the element type of quotas.
type AlbQuotaInfoItemModel struct {
	QuotaType  types.String `tfsdk:"quota_type"`
	Limit      types.Int64  `tfsdk:"limit"`
	Used       types.Int64  `tfsdk:"used"`
	Available  types.Int64  `tfsdk:"available"`
	ResourceId types.String `tfsdk:"resource_id"`
}

// AlbQuotaInfoItemAttrTypes is the object type of the quotas elements.
var AlbQuotaInfoItemAttrTypes = map[string]attr.Type{
	"quota_type":  types.StringType,
	"limit":       types.Int64Type,
	"used":        types.Int64Type,
	"available":   types.Int64Type,
	"resource_id": types.StringType,
}

func (d *AlbQuotaDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_quota"
}

func (d *AlbQuotaDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the ALB quota configuration and usage for the specified quota types.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"quota_types": schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "List of quota types. Supports inputting multiple quota types at the same time. When querying resource-level quotas, can be used in conjunction with ResourceIds to input the corresponding resource IDs. To return the used amount and available amount, input used and available in DisplayFields. Enumeration description: - alb_quota_loadbalancers_num: Number of ALB instances creatable per region. - alb_quota_targetgroups_num: Number of ALB target groups creatable per region. -alb_quota_loadbalancer_listeners_num: Number of listeners creatable for each ALB instance. For ResourceIds, fill in the ALB instance ID. -alb_quota_loadbalancer_rules_num: Number of forwarding rules that can be added to each ALB instance, excluding the default rule. For ResourceIds, fill in the ALB instance ID. -alb_quota_loadbalancer_certificates_num: Number of additional certificates that can be added to each ALB instance, excluding the default certificate. For ResourceIds, fill in the ALB instance ID. -alb_quota_loadbalancer_targetgroup_num: The number of target groups that can be bound to each ALB instance. Fill in the ALB instance ID in ResourceIds. -alb_quota_loadbalancer_servers_num: Number of real servers that can be added to each ALB instance. For ResourceIds, fill in the ALB instance ID. -alb_quota_server_added_num: Number of times one real server IP can be added to an ALB backend target group. -alb_quota_targetgroup_attached_num: The number of times each target group can be associated with ALB forwarding rules. Fill in the target group ID in ResourceIds. -alb_quota_targetgroup_targets_num: Number of real servers supported by each target group. It is applicable to IP and port type backends. For ResourceIds, fill in the target group ID. -alb_quota_targetgroup_targets_num_scf: Number of SCF function backends supported by each target group. For ResourceIds, fill in the target group ID. -alb_quota_max_request_timeout: Maximum timeout time configurable for a connection request when a listener is created. -alb_quota_max_idle_timeout: Maximum idle timeout that can be configured for a connection when a listener is created. -alb_quota_listener_certificates_num: Number of certificates that can be added to each listener. For ResourceIds, fill in the listener ID. -alb_quota_rule_targetgroups_num: Number of target groups that can be bound to a forwarding rule. -alb_quota_rule_conditions_num: Number of match conditions that can be added to a forwarding rule. -alb_quota_rule_wildcards_num: Number of match entries containing wildcards that can be added to a single forwarding rule. -alb_quota_rule_actions_num: Number of action entries that can be added to a single forwarding rule. -alb_quota_cipher_template_listeners_num: Number of listeners that can be associated with each encryption suite template. -alb_quota_healthcheck_templates_num: Number of health check templates that can be created per region. -alb_quota_securitygroup_templates_num: Number of security groups that can be bound to one ALB instance. -alb_quota_securitygroup_rules_per_sg_num: Number of rule entries supported by one security group in one ALB instance. -alb_quota_security_policies_num: Number of custom security policies creatable per region.",
			},
			"display_fields": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Field display list used to control whether to additionally return usage information. Supports used and available: used means to return the currently used amount, and available means to return the current remaining available amount. QuotaType and Limit are always returned. ResourceId will be returned when ResourceIds are input in the request.",
			},
			"resource_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Resource ID list. Used for querying the quota and amount at the specific resource dimension. If not specified, the default quota configuration at the account or region level is queried. The type of resource ID is determined by QuotaTypes. For example, for ALB instance-level quotas, fill in the ALB instance ID; for listener-level quotas, fill in the listener ID; for target group-level quotas, fill in the target group ID.",
			},
			"quotas": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Quota list. Each element represents the query result of a quota type. When ResourceIds is input in the request, each element represents the query result of a composite of a quota type and a resource ID.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"quota_type": schema.StringAttribute{
							Computed:    true,
							Description: "Quota type, corresponding to the values in the request parameter QuotaTypes. For the meaning of each quota type, see the QuotaTypes parameter description.",
						},
						"limit": schema.Int64Attribute{
							Computed:    true,
							Description: "Quota upper limit. Different quota types have different units. It usually represents the number of resources. For timeout-related quotas, it represents seconds.",
						},
						"used": schema.Int64Attribute{
							Computed:    true,
							Description: "Currently used amount. A valid value is returned only when the request parameter DisplayFields includes used. If not requested, it is not returned or is empty.",
						},
						"available": schema.Int64Attribute{
							Computed:    true,
							Description: "Current remaining available amount. Calculation method: Limit - Used. A valid value is returned only when the request parameter DisplayFields includes available. If not requested, it is not returned or is empty.",
						},
						"resource_id": schema.StringAttribute{
							Computed:    true,
							Description: "Resource ID.",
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
	if resp.Diagnostics.HasError() {
		return
	}
	describeQuotaRequest.DisplayFields = fwHelper.PointersFromList[string](ctx, config.DisplayFields, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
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
	items := make([]AlbQuotaInfoItemModel, 0, len(quotas))
	for _, item := range quotas {
		if item == nil {
			continue
		}

		items = append(items, AlbQuotaInfoItemModel{
			QuotaType:  fwHelper.StringPointerValueOrNull(item.QuotaType),
			Limit:      fwHelper.Int64ValueFromUint(item.Limit),
			Used:       fwHelper.Int64ValueFromUint(item.Used),
			Available:  fwHelper.Int64ValueOrNull(item.Available),
			ResourceId: fwHelper.StringPointerValueOrNull(item.ResourceId),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbQuotaInfoItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Quotas = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
