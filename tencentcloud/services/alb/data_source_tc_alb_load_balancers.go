package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbLoadBalancersDataSource{}

// NewAlbLoadBalancersDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbLoadBalancersDataSource() datasource.DataSource {
	return &AlbLoadBalancersDataSource{}
}

// AlbLoadBalancersDataSource implements datasource.DataSource for
// tencentcloud_alb_load_balancers.
type AlbLoadBalancersDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbLoadBalancersDataSourceModel maps the schema attributes.
type AlbLoadBalancersDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	Filters       types.List   `tfsdk:"filters"`
	LoadBalancers types.List   `tfsdk:"load_balancers"`
}

// AlbLoadBalancersFilterModel is the element type of filters.
type AlbLoadBalancersFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// AlbLoadBalancersDeletionProtectionModel maps the load_balancers[].deletion_protection object.
type AlbLoadBalancersDeletionProtectionModel struct {
	DeletionProtectionEnabled types.Bool   `tfsdk:"deletion_protection_enabled"`
	Reason                    types.String `tfsdk:"reason"`
}

// AlbLoadBalancersDeletionProtectionAttrTypes is the object type of the
// load_balancers[].deletion_protection object.
var AlbLoadBalancersDeletionProtectionAttrTypes = map[string]attr.Type{
	"deletion_protection_enabled": types.BoolType,
	"reason":                      types.StringType,
}

// AlbLoadBalancersBillingConfigModel maps the load_balancers[].load_balancer_billing_config object.
type AlbLoadBalancersBillingConfigModel struct {
	ChargeType         types.String `tfsdk:"charge_type"`
	BandwidthPackageId types.String `tfsdk:"bandwidth_package_id"`
}

// AlbLoadBalancersBillingConfigAttrTypes is the object type of the
// load_balancers[].load_balancer_billing_config object.
var AlbLoadBalancersBillingConfigAttrTypes = map[string]attr.Type{
	"charge_type":          types.StringType,
	"bandwidth_package_id": types.StringType,
}

// AlbLoadBalancersOperationLocksItemModel is the element type of
// load_balancers[].load_balancer_operation_locks.
type AlbLoadBalancersOperationLocksItemModel struct {
	LockReason types.String `tfsdk:"lock_reason"`
	LockType   types.String `tfsdk:"lock_type"`
}

// AlbLoadBalancersOperationLocksItemAttrTypes is the object type of the
// load_balancers[].load_balancer_operation_locks elements.
var AlbLoadBalancersOperationLocksItemAttrTypes = map[string]attr.Type{
	"lock_reason": types.StringType,
	"lock_type":   types.StringType,
}

// AlbLoadBalancersModificationProtectionModel maps the
// load_balancers[].modification_protection object.
type AlbLoadBalancersModificationProtectionModel struct {
	ModificationProtectionEnabled types.Bool   `tfsdk:"modification_protection_enabled"`
	OperatorUin                   types.String `tfsdk:"operator_uin"`
	Reason                        types.String `tfsdk:"reason"`
}

// AlbLoadBalancersModificationProtectionAttrTypes is the object type of the
// load_balancers[].modification_protection object.
var AlbLoadBalancersModificationProtectionAttrTypes = map[string]attr.Type{
	"modification_protection_enabled": types.BoolType,
	"operator_uin":                    types.StringType,
	"reason":                          types.StringType,
}

// AlbLoadBalancersTagModel is the element type of load_balancers[].tags.
type AlbLoadBalancersTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbLoadBalancersTagAttrTypes is the object type of the load_balancers[].tags elements.
var AlbLoadBalancersTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// AlbLoadBalancersItemModel is the element type of load_balancers.
type AlbLoadBalancersItemModel struct {
	AddressIpVersion           types.String `tfsdk:"address_ip_version"`
	AddressType                types.String `tfsdk:"address_type"`
	CreateTime                 types.String `tfsdk:"create_time"`
	DeletionProtection         types.Object `tfsdk:"deletion_protection"`
	Domain                     types.String `tfsdk:"domain"`
	LoadBalancerBillingConfig  types.Object `tfsdk:"load_balancer_billing_config"`
	LoadBalancerId             types.String `tfsdk:"load_balancer_id"`
	LoadBalancerName           types.String `tfsdk:"load_balancer_name"`
	LoadBalancerOperationLocks types.List   `tfsdk:"load_balancer_operation_locks"`
	LoadBalancerStatus         types.String `tfsdk:"load_balancer_status"`
	ModificationProtection     types.Object `tfsdk:"modification_protection"`
	Tags                       types.List   `tfsdk:"tags"`
	VpcId                      types.String `tfsdk:"vpc_id"`
}

// AlbLoadBalancersItemAttrTypes is the object type of the load_balancers elements.
var AlbLoadBalancersItemAttrTypes = map[string]attr.Type{
	"address_ip_version":            types.StringType,
	"address_type":                  types.StringType,
	"create_time":                   types.StringType,
	"deletion_protection":           types.ObjectType{AttrTypes: AlbLoadBalancersDeletionProtectionAttrTypes},
	"domain":                        types.StringType,
	"load_balancer_billing_config":  types.ObjectType{AttrTypes: AlbLoadBalancersBillingConfigAttrTypes},
	"load_balancer_id":              types.StringType,
	"load_balancer_name":            types.StringType,
	"load_balancer_operation_locks": types.ListType{ElemType: types.ObjectType{AttrTypes: AlbLoadBalancersOperationLocksItemAttrTypes}},
	"load_balancer_status":          types.StringType,
	"modification_protection":       types.ObjectType{AttrTypes: AlbLoadBalancersModificationProtectionAttrTypes},
	"tags":                          types.ListType{ElemType: types.ObjectType{AttrTypes: AlbLoadBalancersTagAttrTypes}},
	"vpc_id":                        types.StringType,
}

func (d *AlbLoadBalancersDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_load_balancers"
}

func (d *AlbLoadBalancersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the application load balancer list.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Query filter conditions. Supported filter fields: LoadBalancerId (load balancer instance ID), LoadBalancerName (load balancer name), LoadBalancerStatus (load balancer status), VpcId (VPC ID), tag:tag-key (filter by tag key/value pair, replace tag-key with the actual tag key), AddressType (network type: Intranet or Internet), AddressIpVersion (IP version: IPv4 or IPv6), and SecurityGroupId (security group ID).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Values of the filter.",
						},
					},
				},
			},
			// ---- Query outputs: Computed ----
			"load_balancers": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Application load balancer instance list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"address_ip_version": schema.StringAttribute{
							Computed:    true,
							Description: "IP address version, IPv4 or IPv6. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"address_type": schema.StringAttribute{
							Computed:    true,
							Description: "Address type of the load balancer. Valid values: Internet (the load balancer has a public IP address and its DNS domain name is resolved to the public IP, so it can be accessed from the public network) and Intranet (the load balancer has only a private IP address and its DNS domain name is resolved to the private IP, so it can only be accessed from the internal network of the VPC where the load balancer resides). Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Resource creation time. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"deletion_protection": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Deletion protection settings.",
							Attributes: map[string]schema.Attribute{
								"deletion_protection_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether deletion protection is enabled. When enabled, the instance can be prevented from being accidentally deleted. true: enabled; false: disabled.",
								},
								"reason": schema.StringAttribute{
									Computed:    true,
									Description: "Reason for enabling deletion protection. It contains 1 to 255 characters, must be Chinese characters and characters from harmless strings, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).",
								},
							},
						},
						"domain": schema.StringAttribute{
							Computed:    true,
							Description: "DNS domain name. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"load_balancer_billing_config": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Billing configuration of the load balancer instance.",
							Attributes: map[string]schema.Attribute{
								"charge_type": schema.StringAttribute{
									Computed:    true,
									Description: "Billing type of the instance. Valid value: POSTPAID_BY_HOUR, which means pay-as-you-go. Note: this field may return null, indicating that no valid value can be obtained.",
								},
								"bandwidth_package_id": schema.StringAttribute{
									Computed:    true,
									Description: "ID of the shared bandwidth package.",
								},
							},
						},
						"load_balancer_id": schema.StringAttribute{
							Computed:    true,
							Description: "Load balancer instance ID. The format is alb- followed by 8 letters or digits. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"load_balancer_name": schema.StringAttribute{
							Computed:    true,
							Description: "Load balancer instance name. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"load_balancer_operation_locks": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Operation lock configuration of the load balancer. Note: this field may return null, indicating that no valid value can be obtained.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"lock_reason": schema.StringAttribute{
										Computed:    true,
										Description: "Reason for the lock. It is valid only when LoadBalancerStatus is Abnormal. Note: this field may return null, indicating that no valid value can be obtained.",
									},
									"lock_type": schema.StringAttribute{
										Computed:    true,
										Description: "Type of the lock. Valid values: SecurityLocked (security lock), RelatedResourceLocked (associated resource lock), FinancialLocked (arrears lock), and ResidualLocked (residual lock). Note: this field may return null, indicating that no valid value can be obtained.",
									},
								},
							},
						},
						"load_balancer_status": schema.StringAttribute{
							Computed:    true,
							Description: "Status of the application load balancer instance. Valid values: Provisioning (creating), Active (running), Configuring (configuration changing), Deleting (deleting), ProvisionFailed (creation failed), ConfigureFailed (configuration change failed), DeletionFailed (deletion failed), and Abnormal (abnormal state; see the LoadBalancerOperationLocks field for the specific reason). Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"modification_protection": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Modification protection settings.",
							Attributes: map[string]schema.Attribute{
								"modification_protection_enabled": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether modification protection is enabled. When enabled, the instance can be prevented from being accidentally modified or deleted. true: enabled; false: disabled.",
								},
								"operator_uin": schema.StringAttribute{
									Computed:    true,
									Description: "Sub-account UIN that sets modification protection.",
								},
								"reason": schema.StringAttribute{
									Computed:    true,
									Description: "Reason for enabling modification protection. It contains 1 to 255 characters, must be Chinese characters and characters from harmless strings, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).",
								},
							},
						},
						"tags": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Tag list. Note: this field may return null, indicating that no valid value can be obtained.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag_key": schema.StringAttribute{
										Computed:    true,
										Description: "Key of the tag.",
									},
									"tag_value": schema.StringAttribute{
										Computed:    true,
										Description: "Value of the tag.",
									},
								},
							},
						},
						"vpc_id": schema.StringAttribute{
							Computed:    true,
							Description: "VPC ID. Note: this field may return null, indicating that no valid value can be obtained.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbLoadBalancersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbLoadBalancersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLoadBalancersRequest := albv20251030.NewDescribeLoadBalancersRequest()

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []AlbLoadBalancersFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*albv20251030.Filter, 0, len(filterModels))
		for _, filterModel := range filterModels {
			filter := &albv20251030.Filter{
				Name: fwHelper.StringPointerFromValue(filterModel.Name),
			}

			filter.Values = fwHelper.PointersFromList[string](ctx, filterModel.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			filters = append(filters, filter)
		}

		describeLoadBalancersRequest.Filters = filters
	}

	service := NewAlbService(d.Client())

	// The service method pages internally (NextToken) and returns the full
	// load balancer list; the total count stays an internal paging detail.
	loadBalancers, err := service.DescribeLoadBalancers(ctx, describeLoadBalancersRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB load balancers",
			fmt.Sprintf("DescribeLoadBalancers failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbLoadBalancersItemModel, 0, len(loadBalancers))
	for _, item := range loadBalancers {
		if item == nil {
			continue
		}

		deletionProtection, dDiags := flattenAlbLoadBalancersDeletionProtection(ctx, item.DeletionProtection)
		resp.Diagnostics.Append(dDiags...)
		billingConfig, bDiags := flattenAlbLoadBalancersBillingConfig(ctx, item.LoadBalancerBillingConfig)
		resp.Diagnostics.Append(bDiags...)
		modificationProtection, mDiags := flattenAlbLoadBalancersModificationProtection(ctx, item.ModificationProtection)
		resp.Diagnostics.Append(mDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		operationLocks := make([]AlbLoadBalancersOperationLocksItemModel, 0, len(item.LoadBalancerOperationLocks))
		for _, lock := range item.LoadBalancerOperationLocks {
			if lock == nil {
				continue
			}

			operationLocks = append(operationLocks, AlbLoadBalancersOperationLocksItemModel{
				LockReason: fwHelper.StringPointerValueOrNull(lock.LockReason),
				LockType:   fwHelper.StringPointerValueOrNull(lock.LockType),
			})
		}

		operationLockList, lockDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbLoadBalancersOperationLocksItemAttrTypes}, operationLocks)
		resp.Diagnostics.Append(lockDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		tags := make([]AlbLoadBalancersTagModel, 0, len(item.Tags))
		for _, tag := range item.Tags {
			if tag == nil {
				continue
			}

			tags = append(tags, AlbLoadBalancersTagModel{
				TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
				TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
			})
		}

		tagList, tagDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbLoadBalancersTagAttrTypes}, tags)
		resp.Diagnostics.Append(tagDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, AlbLoadBalancersItemModel{
			AddressIpVersion:           fwHelper.StringPointerValueOrNull(item.AddressIpVersion),
			AddressType:                fwHelper.StringPointerValueOrNull(item.AddressType),
			CreateTime:                 fwHelper.StringPointerValueOrNull(item.CreateTime),
			DeletionProtection:         deletionProtection,
			Domain:                     fwHelper.StringPointerValueOrNull(item.Domain),
			LoadBalancerBillingConfig:  billingConfig,
			LoadBalancerId:             fwHelper.StringPointerValueOrNull(item.LoadBalancerId),
			LoadBalancerName:           fwHelper.StringPointerValueOrNull(item.LoadBalancerName),
			LoadBalancerOperationLocks: operationLockList,
			LoadBalancerStatus:         fwHelper.StringPointerValueOrNull(item.LoadBalancerStatus),
			ModificationProtection:     modificationProtection,
			Tags:                       tagList,
			VpcId:                      fwHelper.StringPointerValueOrNull(item.VpcId),
		})
	}
	if resp.Diagnostics.HasError() {
		return
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbLoadBalancersItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.LoadBalancers = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenAlbLoadBalancersDeletionProtection maps the deletion protection
// object; a nil cloud value maps to a null object.
func flattenAlbLoadBalancersDeletionProtection(ctx context.Context, config *albv20251030.DeletionProtectionConfig) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbLoadBalancersDeletionProtectionAttrTypes), diag.Diagnostics{}
	}

	model := AlbLoadBalancersDeletionProtectionModel{
		DeletionProtectionEnabled: types.BoolPointerValue(config.DeletionProtectionEnabled),
		Reason:                    fwHelper.StringPointerValueOrNull(config.Reason),
	}

	value, diags := types.ObjectValueFrom(ctx, AlbLoadBalancersDeletionProtectionAttrTypes, model)

	return value, diags
}

// flattenAlbLoadBalancersBillingConfig maps the billing config object; a nil
// cloud value maps to a null object.
func flattenAlbLoadBalancersBillingConfig(ctx context.Context, config *albv20251030.LoadBalancerBillingConfig) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbLoadBalancersBillingConfigAttrTypes), diag.Diagnostics{}
	}

	model := AlbLoadBalancersBillingConfigModel{
		ChargeType:         fwHelper.StringPointerValueOrNull(config.ChargeType),
		BandwidthPackageId: fwHelper.StringPointerValueOrNull(config.BandwidthPackageId),
	}

	value, diags := types.ObjectValueFrom(ctx, AlbLoadBalancersBillingConfigAttrTypes, model)

	return value, diags
}

// flattenAlbLoadBalancersModificationProtection maps the modification
// protection object; a nil cloud value maps to a null object.
func flattenAlbLoadBalancersModificationProtection(ctx context.Context, config *albv20251030.ModificationProtectionInfo) (types.Object, diag.Diagnostics) {
	if config == nil {
		return types.ObjectNull(AlbLoadBalancersModificationProtectionAttrTypes), diag.Diagnostics{}
	}

	model := AlbLoadBalancersModificationProtectionModel{
		ModificationProtectionEnabled: types.BoolPointerValue(config.ModificationProtectionEnabled),
		OperatorUin:                   fwHelper.StringPointerValueOrNull(config.OperatorUin),
		Reason:                        fwHelper.StringPointerValueOrNull(config.Reason),
	}

	value, diags := types.ObjectValueFrom(ctx, AlbLoadBalancersModificationProtectionAttrTypes, model)

	return value, diags
}
