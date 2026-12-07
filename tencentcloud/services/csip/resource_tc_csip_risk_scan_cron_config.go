package csip

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. The base resource.Resource interface is
// checked implicitly by the factory return value.
var (
	_ resource.ResourceWithConfigure   = &CsipRiskScanCronConfigResource{}
	_ resource.ResourceWithImportState = &CsipRiskScanCronConfigResource{}
)

// NewCsipRiskScanCronConfigResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCsipRiskScanCronConfigResource() resource.Resource {
	return &CsipRiskScanCronConfigResource{}
}

// CsipRiskScanCronConfigResource implements resource.Resource for
// tencentcloud_csip_risk_scan_cron_config.
//
// This is an account-wide singleton configuration resource: it never creates or
// deletes anything on the cloud side. Create and Update both call
// ModifyRiskScanCronConfig, Read calls DescribeRiskScanCronConfig, and Delete
// only drops the resource from state so that the cloud-side configuration stays
// untouched. The Describe API takes no locator at all, so the state id is an
// opaque token (fwHelper.BuildToken) instead of a cloud-side identifier.
type CsipRiskScanCronConfigResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// CsipRiskScanCronConfigResourceModel maps every top-level schema attribute;
// each one appears here exactly once.
type CsipRiskScanCronConfigResourceModel struct {
	Id                     types.String `tfsdk:"id"`
	MemberId               types.Set    `tfsdk:"member_id"`
	CronStatus             types.Int64  `tfsdk:"cron_status"`
	CronPlanContent        types.String `tfsdk:"cron_plan_content"`
	RuleAutoEnable         types.Bool   `tfsdk:"rule_auto_enable"`
	ScanPlanTimezone       types.String `tfsdk:"scan_plan_timezone"`
	IncrementAssetScanRisk types.Bool   `tfsdk:"increment_asset_scan_risk"`
}

// Metadata reports the Terraform type name.
func (r *CsipRiskScanCronConfigResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_risk_scan_cron_config"
}

// Schema declares the risk scan cron configuration.
func (r *CsipRiskScanCronConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the CSIP risk scan cron configuration. " +
			"Create and update both call the ModifyRiskScanCronConfig API, read calls DescribeRiskScanCronConfig. " +
			"Destroying this resource only removes it from state; the cloud-side configuration is left unchanged.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the risk scan cron configuration, an opaque value without cloud-side meaning.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"member_id": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Member IDs of the group account.",
			},
			"cron_status": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the plan is enabled.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"cron_plan_content": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Plan expression.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"rule_auto_enable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether newly added rules are executed automatically.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"scan_plan_timezone": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Time zone.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"increment_asset_scan_risk": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable risk scanning for incremental assets.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Create writes the configuration for the first time. It shares the write path
// with Update because the cloud API exposes a single write operation.
func (r *CsipRiskScanCronConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CsipRiskScanCronConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(r.Client())

	r.applyRiskScanCronConfig(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// The configuration has no cloud-side identifier: the state id is generated
	// once, after the write succeeded, and never recomputed afterwards (a
	// recomputed id would make every refresh look like a replacement).
	plan.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the configuration from the cloud.
func (r *CsipRiskScanCronConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CsipRiskScanCronConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(r.Client())

	describeRiskScanCronConfigRequest := csipv20221121.NewDescribeRiskScanCronConfigRequest()
	current, err := service.DescribeRiskScanCronConfig(ctx, describeRiskScanCronConfigRequest)
	if err != nil {
		// "Configuration gone" => drop it from state so Terraform plans a
		// recreation; transport errors still surface as errors.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("CSIP risk scan cron configuration %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)

			return
		}

		resp.Diagnostics.AddError("Error reading CSIP risk scan cron configuration", err.Error())

		return
	}

	// The refresh records the cloud truth (the *OrPrev family keeps the
	// previously configured value only when the API omits the field, so drift
	// shows up as a regular diff in the next plan). The id is never recomputed
	// here: import provides it and a refreshed token would break state stability.
	state.CronStatus = fwHelper.Int64ValueFromUintOrPrev(current.CronStatus, state.CronStatus)
	state.CronPlanContent = fwHelper.StringValueOrPrev(current.PlanContent, state.CronPlanContent)
	state.RuleAutoEnable = fwHelper.BoolValueOrPrev(current.AddRuleEnableStatus, state.RuleAutoEnable)
	state.ScanPlanTimezone = fwHelper.StringValueOrPrev(current.ScanPlanTimezone, state.ScanPlanTimezone)
	state.IncrementAssetScanRisk = fwHelper.BoolValueOrPrev(current.IncrementAssetScanRisk, state.IncrementAssetScanRisk)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the planned configuration. Shares the write path with Create.
func (r *CsipRiskScanCronConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CsipRiskScanCronConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CsipRiskScanCronConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Id = state.Id

	service := NewCsipService(r.Client())

	r.applyRiskScanCronConfig(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The configuration is a
// single account-wide object that always exists, so destroying the resource only
// removes it from state and leaves the cloud-side configuration unchanged.
func (r *CsipRiskScanCronConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyRiskScanCronConfig writes the planned configuration through
// ModifyRiskScanCronConfig and then reads it back, so every Optional+Computed
// value is known when the state is saved. Every KNOWN planned value is kept
// verbatim (the plan-equality invariant); only a leaf whose plan is unknown
// (create-time omission) adopts the cloud-reported value.
//
// The id is generated in Create and carried through Update; this helper never
// touches it.
func (r *CsipRiskScanCronConfigResource) applyRiskScanCronConfig(ctx context.Context, service CsipService, plan *CsipRiskScanCronConfigResourceModel, diags *diag.Diagnostics) {
	modifyRiskScanCronConfigRequest := csipv20221121.NewModifyRiskScanCronConfigRequest()
	modifyRiskScanCronConfigRequest.MemberId = fwHelper.PointersFromSet[string](ctx, plan.MemberId, diags)
	if diags.HasError() {
		return
	}

	modifyRiskScanCronConfigRequest.CronStatus = fwHelper.Uint64PointerFromValue(plan.CronStatus)
	modifyRiskScanCronConfigRequest.CronPlanContent = fwHelper.StringPointerFromValue(plan.CronPlanContent)
	modifyRiskScanCronConfigRequest.RuleAutoEnable = fwHelper.BoolPointerFromValue(plan.RuleAutoEnable)
	modifyRiskScanCronConfigRequest.ScanPlanTimezone = fwHelper.StringPointerFromValue(plan.ScanPlanTimezone)
	modifyRiskScanCronConfigRequest.IncrementAssetScanRisk = fwHelper.BoolPointerFromValue(plan.IncrementAssetScanRisk)

	if err := service.ModifyRiskScanCronConfig(ctx, modifyRiskScanCronConfigRequest); err != nil {
		diags.AddError("Error updating CSIP risk scan cron configuration", err.Error())

		return
	}

	describeRiskScanCronConfigRequest := csipv20221121.NewDescribeRiskScanCronConfigRequest()
	current, err := service.DescribeRiskScanCronConfig(ctx, describeRiskScanCronConfigRequest)
	if err != nil {
		diags.AddError("Error reading CSIP risk scan cron configuration after update", err.Error())

		return
	}

	// The Describe API returns the same settings under different key names
	// (PlanContent / AddRuleEnableStatus), so every leaf is mapped explicitly.
	// MemberId is a group-account targeting input that Describe never returns:
	// the planned value is kept as-is.
	if plan.CronStatus.IsUnknown() {
		plan.CronStatus = fwHelper.Int64ValueFromUint(current.CronStatus)
	}
	if plan.CronPlanContent.IsUnknown() {
		plan.CronPlanContent = fwHelper.StringPointerValueOrNull(current.PlanContent)
	}
	if plan.RuleAutoEnable.IsUnknown() {
		plan.RuleAutoEnable = fwHelper.BoolValueOrNull(current.AddRuleEnableStatus)
	}
	if plan.ScanPlanTimezone.IsUnknown() {
		plan.ScanPlanTimezone = fwHelper.StringPointerValueOrNull(current.ScanPlanTimezone)
	}
	if plan.IncrementAssetScanRisk.IsUnknown() {
		plan.IncrementAssetScanRisk = fwHelper.BoolValueOrNull(current.IncrementAssetScanRisk)
	}
}
