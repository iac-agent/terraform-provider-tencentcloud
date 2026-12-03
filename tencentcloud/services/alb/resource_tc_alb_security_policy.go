package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbSecurityPolicyResource{}
	_ resource.ResourceWithImportState = &AlbSecurityPolicyResource{}
)

// NewAlbSecurityPolicyResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbSecurityPolicyResource() resource.Resource {
	return &AlbSecurityPolicyResource{}
}

// AlbSecurityPolicyResource implements resource.Resource for
// tencentcloud_alb_security_policy.
type AlbSecurityPolicyResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// AlbSecurityPolicyResourceModel maps the schema attributes.
type AlbSecurityPolicyResourceModel struct {
	Id                 types.String `tfsdk:"id"`
	SecurityPolicyName types.String `tfsdk:"security_policy_name"`
	TlsVersions        types.Set    `tfsdk:"tls_versions"`
	Ciphers            types.Set    `tfsdk:"ciphers"`
	Tags               types.Set    `tfsdk:"tags"`
}

// AlbSecurityPolicyTagModel maps one element of the tags set.
type AlbSecurityPolicyTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// albSecurityPolicyTagObjectType is the object type of the tags elements.
var albSecurityPolicyTagObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	},
}

func (r *AlbSecurityPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_security_policy"
}

func (r *AlbSecurityPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an ALB security policy, which configures the TLS protocol versions and cipher suites of HTTPS listeners.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the security policy, in the format of tls- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"security_policy_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Name of the security policy. The name must be 2 to 128 characters long, start with an English letter or a Chinese character, and may contain English letters, Chinese characters, digits, periods (.), underscores (_) and hyphens (-).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tls_versions": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "List of TLS protocol versions supported by the security policy. Valid values: TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3.",
			},
			"ciphers": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "List of cipher suites supported by the security policy. The available cipher suites depend on the selected TLS protocol versions (the tls_versions field). A cipher suite can be added as long as it is supported by any of the selected TLS versions. If tls_versions contains TLSv1.3, the TLSv1.3 exclusive cipher suites may be omitted (all of them are completed by the system automatically); if they are specified, all TLSv1.3 exclusive cipher suites must be included, partial specification is not supported. Use the tencentcloud_alb_security_policy_capabilities data source to query the cipher suites supported by each TLS version.",
			},
			"tags": schema.SetNestedAttribute{
				Optional:     true,
				Computed:     true,
				Description:  "List of tags of the security policy. Each tag consists of a key-value pair, and tag keys must be unique within the resource. The modify API does not support tags, so a tags change forces a new security policy to be created.",
				NestedObject: schema.NestedAttributeObject{Attributes: albSecurityPolicyTagAttributes},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
					setplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

var albSecurityPolicyTagAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Optional:    true,
		Description: "Key of the tag.",
	},
	"tag_value": schema.StringAttribute{
		Optional:    true,
		Description: "Value of the tag.",
	},
}

// Create handles `terraform apply` for new security policies.
func (r *AlbSecurityPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbSecurityPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createSecurityPolicyRequest := albv20251030.NewCreateSecurityPolicyRequest()
	if !plan.SecurityPolicyName.IsNull() && !plan.SecurityPolicyName.IsUnknown() {
		createSecurityPolicyRequest.SecurityPolicyName = plan.SecurityPolicyName.ValueStringPointer()
	}

	createSecurityPolicyRequest.Ciphers = fwHelper.PointersFromSet[string](ctx, plan.Ciphers, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	createSecurityPolicyRequest.TLSVersions = fwHelper.PointersFromSet[string](ctx, plan.TlsVersions, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	tags, tagDiags := expandAlbSecurityPolicyTags(ctx, plan.Tags)
	resp.Diagnostics.Append(tagDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	createSecurityPolicyRequest.Tags = tags

	// client_token is generated once per apply as the idempotency key of the
	// create API, so a retried CreateSecurityPolicy call (see the retry loop
	// in the service layer) cannot create the same policy twice.
	createSecurityPolicyRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	securityPolicyId, err := service.CreateSecurityPolicy(ctx, createSecurityPolicyRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB security policy",
			fmt.Sprintf("CreateSecurityPolicy failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if securityPolicyId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB security policy",
			"CreateSecurityPolicy returned an empty security policy id.",
		)

		return
	}

	plan.Id = types.StringValue(securityPolicyId)

	// Computed values are still unknown at this point and a state cannot hold
	// unknown values — normalize them to null before the defensive persist.
	if plan.SecurityPolicyName.IsUnknown() {
		plan.SecurityPolicyName = types.StringNull()
	}

	if plan.Tags.IsUnknown() {
		plan.Tags = types.SetNull(albSecurityPolicyTagObjectType)
	}

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeSecurityPoliciesRequest := albv20251030.NewDescribeSecurityPoliciesRequest()
	describeSecurityPoliciesRequest.SecurityPolicyIds = []*string{fwHelper.String(securityPolicyId)}

	policies, err := service.DescribeSecurityPolicies(ctx, describeSecurityPoliciesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB security policy after create", err.Error())
		return
	}

	item := findAlbSecurityPolicy(policies, securityPolicyId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB security policy not readable after create",
			fmt.Sprintf("security policy %s was created but cannot be read back", securityPolicyId),
		)

		return
	}

	// Only values the practitioner left unknown adopt the cloud answer; the
	// values a known plan already carries are persisted verbatim (see the
	// refresh helpers), so Terraform's post-apply consistency check holds.
	if plan.SecurityPolicyName.IsNull() {
		plan.SecurityPolicyName = fwHelper.StringPointerValueOrNull(item.SecurityPolicyName)
	}

	if plan.Tags.IsNull() {
		flattenedTags, flattenDiags := flattenAlbSecurityPolicyTags(ctx, item.Tags)
		resp.Diagnostics.Append(flattenDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		plan.Tags = flattenedTags
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbSecurityPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbSecurityPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	securityPolicyId := state.Id.ValueString()

	describeSecurityPoliciesRequest := albv20251030.NewDescribeSecurityPoliciesRequest()
	describeSecurityPoliciesRequest.SecurityPolicyIds = []*string{fwHelper.String(securityPolicyId)}

	service := NewAlbService(r.Client())

	policies, err := service.DescribeSecurityPolicies(ctx, describeSecurityPoliciesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB security policy", err.Error())
		return
	}

	item := findAlbSecurityPolicy(policies, securityPolicyId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays inline: a later
	// unconditional State.Set would overwrite the removal.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB security policy %s not found, removing from state.", securityPolicyId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAlbSecurityPolicyModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications through
// ModifySecurityPolicyAttributes.
func (r *AlbSecurityPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbSecurityPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbSecurityPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	securityPolicyId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	// Only the attributes carried by ModifySecurityPolicyAttributes trigger
	// the write call; tags are not supported by it and force a replacement.
	if !plan.SecurityPolicyName.Equal(state.SecurityPolicyName) ||
		!plan.TlsVersions.Equal(state.TlsVersions) ||
		!plan.Ciphers.Equal(state.Ciphers) {

		modifySecurityPolicyAttributesRequest := albv20251030.NewModifySecurityPolicyAttributesRequest()
		modifySecurityPolicyAttributesRequest.SecurityPolicyId = fwHelper.String(securityPolicyId)

		if !plan.SecurityPolicyName.IsNull() && !plan.SecurityPolicyName.IsUnknown() {
			modifySecurityPolicyAttributesRequest.SecurityPolicyName = plan.SecurityPolicyName.ValueStringPointer()
		}

		modifySecurityPolicyAttributesRequest.Ciphers = fwHelper.PointersFromSet[string](ctx, plan.Ciphers, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		modifySecurityPolicyAttributesRequest.TLSVersions = fwHelper.PointersFromSet[string](ctx, plan.TlsVersions, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifySecurityPolicyAttributes(ctx, modifySecurityPolicyAttributesRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB security policy",
				fmt.Sprintf("ModifySecurityPolicyAttributes failed: %v", err),
			)

			return
		}
	}

	describeSecurityPoliciesRequest := albv20251030.NewDescribeSecurityPoliciesRequest()
	describeSecurityPoliciesRequest.SecurityPolicyIds = []*string{fwHelper.String(securityPolicyId)}

	policies, err := service.DescribeSecurityPolicies(ctx, describeSecurityPoliciesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB security policy after update", err.Error())
		return
	}

	if findAlbSecurityPolicy(policies, securityPolicyId) == nil {
		resp.Diagnostics.AddError(
			"ALB security policy not readable after update",
			fmt.Sprintf("security policy %s was updated but cannot be read back", securityPolicyId),
		)

		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles security policy deletion.
func (r *AlbSecurityPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbSecurityPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	securityPolicyId := state.Id.ValueString()

	deleteSecurityPolicyRequest := albv20251030.NewDeleteSecurityPolicyRequest()
	deleteSecurityPolicyRequest.SecurityPolicyIds = []*string{fwHelper.String(securityPolicyId)}

	service := NewAlbService(r.Client())

	if err := service.DeleteSecurityPolicy(ctx, deleteSecurityPolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB security policy",
			fmt.Sprintf("DeleteSecurityPolicy failed: %v", err),
		)

		return
	}
}

// refreshAlbSecurityPolicyModel copies the cloud-owned values into the model
// during a Read refresh, where a drift made outside Terraform must stay
// visible in the next plan.
func refreshAlbSecurityPolicyModel(ctx context.Context, m *AlbSecurityPolicyResourceModel, item *albv20251030.SecurityPolicyInfo) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.SecurityPolicyName = fwHelper.StringValueOrPrev(item.SecurityPolicyName, m.SecurityPolicyName)
	m.TlsVersions = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.TLSVersions, m.TlsVersions, &diags)
	m.Ciphers = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.Ciphers, m.Ciphers, &diags)

	tags, tagDiags := flattenAlbSecurityPolicyTags(ctx, item.Tags)
	diags.Append(tagDiags...)
	switch {
	case tags.IsNull():
		// The cloud omitted the tags: keep the previous value, an unknown
		// previous value becomes null because state cannot hold unknown.
		if m.Tags.IsUnknown() {
			m.Tags = types.SetNull(albSecurityPolicyTagObjectType)
		}
	case len(tags.Elements()) == 0 && (m.Tags.IsNull() || m.Tags.IsUnknown()):
		// The cloud returned no tag while the practitioner never set any:
		// keep null instead of turning it into an empty set.
		m.Tags = types.SetNull(albSecurityPolicyTagObjectType)
	default:
		m.Tags = tags
	}

	return diags
}

// findAlbSecurityPolicy picks this resource's own item from the describe list.
func findAlbSecurityPolicy(policies []*albv20251030.SecurityPolicyInfo, securityPolicyId string) *albv20251030.SecurityPolicyInfo {
	for _, policy := range policies {
		if policy != nil && policy.SecurityPolicyId != nil && *policy.SecurityPolicyId == securityPolicyId {
			return policy
		}
	}

	return nil
}

// expandAlbSecurityPolicyTags converts the tags set of the plan into the SDK
// tag list.
func expandAlbSecurityPolicyTags(ctx context.Context, set types.Set) ([]*albv20251030.TagInfo, diag.Diagnostics) {
	if set.IsNull() || set.IsUnknown() {
		return nil, nil
	}

	var models []AlbSecurityPolicyTagModel
	diags := set.ElementsAs(ctx, &models, false)
	if diags.HasError() {
		return nil, diags
	}

	if len(models) == 0 {
		return nil, diags
	}

	tags := make([]*albv20251030.TagInfo, 0, len(models))
	for _, model := range models {
		tag := &albv20251030.TagInfo{}
		if !model.TagKey.IsNull() && !model.TagKey.IsUnknown() {
			tag.TagKey = model.TagKey.ValueStringPointer()
		}
		if !model.TagValue.IsNull() && !model.TagValue.IsUnknown() {
			tag.TagValue = model.TagValue.ValueStringPointer()
		}

		tags = append(tags, tag)
	}

	return tags, diags
}

// flattenAlbSecurityPolicyTags converts the SDK tag list into the tags set.
//
// TODO(human): the describe API may also return tags injected by the cloud
// side (e.g. the CAM cost allocation tags with the "qcs:" key prefix). They
// are written into state as-is; decide whether this resource should filter
// them out instead.
func flattenAlbSecurityPolicyTags(ctx context.Context, items []*albv20251030.TagInfo) (types.Set, diag.Diagnostics) {
	if items == nil {
		return types.SetNull(albSecurityPolicyTagObjectType), nil
	}

	models := make([]AlbSecurityPolicyTagModel, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}

		models = append(models, AlbSecurityPolicyTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
		})
	}

	return types.SetValueFrom(ctx, albSecurityPolicyTagObjectType, models)
}
