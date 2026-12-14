package antiddos_test

import (
	"context"
	"errors"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	antiddosv20200309 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20200309"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
)

func ptrStringAntiddosPortAclList(s string) *string {
	return &s
}

func ptrUint64AntiddosPortAclList(v uint64) *uint64 {
	return &v
}

// newAntiddosPortAclListDataSource returns a configured data source. A real
// *connectivity.TencentCloudClient is injected so the implementation runs the
// same code path as inside the provider.
func newAntiddosPortAclListDataSource(t *testing.T) *antiddos.AntiddosPortAclListDataSource {
	t.Helper()
	ds := antiddos.NewAntiddosPortAclListDataSource().(*antiddos.AntiddosPortAclListDataSource)
	ds.Configure(context.Background(), datasource.ConfigureRequest{
		ProviderData: &sharedmeta.ProviderMeta{Client: &connectivity.TencentCloudClient{}},
	}, &datasource.ConfigureResponse{})
	return ds
}

func antiddosPortAclListSchema(t *testing.T) schema.Schema {
	t.Helper()
	schemaResp := &datasource.SchemaResponse{}
	antiddos.NewAntiddosPortAclListDataSource().Schema(context.Background(), datasource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", schemaResp.Diagnostics)
	}
	return schemaResp.Schema
}

func newAntiddosPortAclListReadRequest(t *testing.T, instanceId string, ip string) datasource.ReadRequest {
	t.Helper()

	ipValue := tftypes.NewValue(tftypes.String, nil)
	if ip != "" {
		ipValue = tftypes.NewValue(tftypes.String, ip)
	}
	raw := tftypes.NewValue(tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"filter_instance_id": tftypes.String,
			"filter_ip":          tftypes.String,
			"total":              tftypes.Number,
			"acl_list": tftypes.List{ElementType: tftypes.Object{
				AttributeTypes: map[string]tftypes.Type{
					"acl_config": tftypes.List{ElementType: tftypes.Object{
						AttributeTypes: map[string]tftypes.Type{
							"forward_protocol": tftypes.String,
							"d_port_start":     tftypes.Number,
							"d_port_end":       tftypes.Number,
							"s_port_start":     tftypes.Number,
							"s_port_end":       tftypes.Number,
							"action":           tftypes.String,
							"priority":         tftypes.Number,
						},
					}},
					"instance_detail_list": tftypes.List{ElementType: tftypes.Object{
						AttributeTypes: map[string]tftypes.Type{
							"instance_id": tftypes.String,
							"eip_list":    tftypes.Set{ElementType: tftypes.String},
						},
					}},
				},
			}},
		},
	}, map[string]tftypes.Value{
		"filter_instance_id": tftypes.NewValue(tftypes.String, instanceId),
		"filter_ip":          ipValue,
		// Computed attributes are null in the config object, exactly like
		// Terraform provides it at read time.
		"total":    tftypes.NewValue(tftypes.Number, nil),
		"acl_list": tftypes.NewValue(tftypes.List{ElementType: tftypes.Object{AttributeTypes: map[string]tftypes.Type{
			"acl_config": tftypes.List{ElementType: tftypes.Object{AttributeTypes: map[string]tftypes.Type{
				"forward_protocol": tftypes.String,
				"d_port_start":     tftypes.Number,
				"d_port_end":       tftypes.Number,
				"s_port_start":     tftypes.Number,
				"s_port_end":       tftypes.Number,
				"action":           tftypes.String,
				"priority":         tftypes.Number,
			}}},
			"instance_detail_list": tftypes.List{ElementType: tftypes.Object{AttributeTypes: map[string]tftypes.Type{
				"instance_id": tftypes.String,
				"eip_list":    tftypes.Set{ElementType: tftypes.String},
			}}},
		}}}, nil),
	})

	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = antiddosPortAclListSchema(t)
	return req
}

func runAntiddosPortAclListRead(t *testing.T, ds *antiddos.AntiddosPortAclListDataSource, req datasource.ReadRequest) *datasource.ReadResponse {
	t.Helper()
	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: antiddosPortAclListSchema(t),
		},
	}
	ds.Read(context.Background(), req, resp)
	return resp
}

// patchAntiddosPortAclListService stubs the service layer method consumed by
// the data source Read. gomonkey only allows patching methods whose receiver
// type is exported, which is the case here.
func patchAntiddosPortAclListService(patches *gomonkey.Patches, result []*antiddosv20200309.AclConfigRelation, total uint64, err error) {
	service := &antiddos.AntiddosService{}
	patches.ApplyMethodFunc(service, "DescribeListPortAclListByFilter",
		func(ctx context.Context, instanceId string, ip string) ([]*antiddosv20200309.AclConfigRelation, uint64, error) {
			return result, total, err
		})
}

func TestAntiddosPortAclList_Read_Success(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patchAntiddosPortAclListService(patches, []*antiddosv20200309.AclConfigRelation{
		{
			AclConfig: &antiddosv20200309.AclConfig{
				ForwardProtocol: ptrStringAntiddosPortAclList("tcp"),
				DPortStart:      ptrUint64AntiddosPortAclList(80),
				DPortEnd:        ptrUint64AntiddosPortAclList(8080),
				SPortStart:      ptrUint64AntiddosPortAclList(0),
				SPortEnd:        ptrUint64AntiddosPortAclList(65535),
				Action:          ptrStringAntiddosPortAclList("drop"),
				Priority:        ptrUint64AntiddosPortAclList(1),
			},
			InstanceDetailList: []*antiddosv20200309.InstanceRelation{
				{
					InstanceId: ptrStringAntiddosPortAclList("bgpip-0000011x"),
					EipList: []*string{
						ptrStringAntiddosPortAclList("1.1.1.1"),
						ptrStringAntiddosPortAclList("2.2.2.2"),
					},
				},
			},
		},
		{
			AclConfig: &antiddosv20200309.AclConfig{
				ForwardProtocol: ptrStringAntiddosPortAclList("udp"),
				DPortStart:      ptrUint64AntiddosPortAclList(443),
				DPortEnd:        ptrUint64AntiddosPortAclList(443),
				SPortStart:      ptrUint64AntiddosPortAclList(1024),
				SPortEnd:        ptrUint64AntiddosPortAclList(2048),
				Action:          ptrStringAntiddosPortAclList("transmit"),
				Priority:        ptrUint64AntiddosPortAclList(1000),
			},
			InstanceDetailList: []*antiddosv20200309.InstanceRelation{},
		},
	}, 2, nil)

	ds := newAntiddosPortAclListDataSource(t)
	req := newAntiddosPortAclListReadRequest(t, "bgpip-0000011x", "1.1.1.1")
	resp := runAntiddosPortAclListRead(t, ds, req)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error diagnostics: %v", resp.Diagnostics)
	}

	var state antiddos.AntiddosPortAclListDataSourceModel
	if err := resp.State.Get(context.Background(), &state); err != nil {
		t.Fatalf("failed to get state: %v", err)
	}

	if state.FilterInstanceId.IsNull() || state.FilterInstanceId.ValueString() != "bgpip-0000011x" {
		t.Errorf("filter_instance_id = %v, want bgpip-0000011x", state.FilterInstanceId)
	}
	if state.FilterIp.IsNull() || state.FilterIp.ValueString() != "1.1.1.1" {
		t.Errorf("filter_ip = %v, want 1.1.1.1", state.FilterIp)
	}
	if state.Total.IsNull() || state.Total.IsUnknown() || state.Total.ValueInt64() != 2 {
		t.Errorf("total = %v, want 2", state.Total)
	}
	if state.AclList.IsNull() || state.AclList.IsUnknown() {
		t.Fatal("acl_list should not be null or unknown")
	}

	var acls []antiddos.AntiddosPortAclListAclModel
	if diags := state.AclList.ElementsAs(context.Background(), &acls, false); diags.HasError() {
		t.Fatalf("failed to decode acl_list: %v", diags)
	}
	if len(acls) != 2 {
		t.Fatalf("acl_list length = %d, want 2", len(acls))
	}

	var configs []antiddos.AntiddosPortAclListAclConfigModel
	if diags := acls[0].AclConfig.ElementsAs(context.Background(), &configs, false); diags.HasError() {
		t.Fatalf("failed to decode acl_list.acl_config: %v", diags)
	}
	if len(configs) != 1 {
		t.Fatalf("acl_list[0].acl_config length = %d, want 1", len(configs))
	}
	if got := configs[0].ForwardProtocol.ValueString(); got != "tcp" {
		t.Errorf("forward_protocol = %s, want tcp", got)
	}
	if got := configs[0].DPortStart.ValueInt64(); got != 80 {
		t.Errorf("d_port_start = %d, want 80", got)
	}
	if got := configs[0].DPortEnd.ValueInt64(); got != 8080 {
		t.Errorf("d_port_end = %d, want 8080", got)
	}
	if got := configs[0].SPortStart.ValueInt64(); got != 0 {
		t.Errorf("s_port_start = %d, want 0", got)
	}
	if got := configs[0].SPortEnd.ValueInt64(); got != 65535 {
		t.Errorf("s_port_end = %d, want 65535", got)
	}
	if got := configs[0].Action.ValueString(); got != "drop" {
		t.Errorf("action = %s, want drop", got)
	}
	if got := configs[0].Priority.ValueInt64(); got != 1 {
		t.Errorf("priority = %d, want 1", got)
	}

	var details []antiddos.AntiddosPortAclListInstanceDetailModel
	if diags := acls[0].InstanceDetailList.ElementsAs(context.Background(), &details, false); diags.HasError() {
		t.Fatalf("failed to decode acl_list.instance_detail_list: %v", diags)
	}
	if len(details) != 1 {
		t.Fatalf("acl_list[0].instance_detail_list length = %d, want 1", len(details))
	}
	if got := details[0].InstanceId.ValueString(); got != "bgpip-0000011x" {
		t.Errorf("instance_id = %s, want bgpip-0000011x", got)
	}
	if details[0].EipList.IsNull() {
		t.Fatal("eip_list should not be null")
	}
	eips := make([]string, 0, len(details[0].EipList.Elements()))
	for _, element := range details[0].EipList.Elements() {
		value, ok := element.(types.String)
		if !ok {
			t.Fatalf("unexpected eip_list element type: %T", element)
		}
		eips = append(eips, value.ValueString())
	}
	if len(eips) != 2 {
		t.Fatalf("eip_list length = %d, want 2", len(eips))
	}
	seen := map[string]bool{}
	for _, eip := range eips {
		seen[eip] = true
	}
	if !seen["1.1.1.1"] || !seen["2.2.2.2"] {
		t.Errorf("eip_list = %v, want [1.1.1.1 2.2.2.2]", eips)
	}

	var secondConfigs []antiddos.AntiddosPortAclListAclConfigModel
	if diags := acls[1].AclConfig.ElementsAs(context.Background(), &secondConfigs, false); diags.HasError() {
		t.Fatalf("failed to decode acl_list[1].acl_config: %v", diags)
	}
	if len(secondConfigs) != 1 {
		t.Fatalf("acl_list[1].acl_config length = %d, want 1", len(secondConfigs))
	}
	if got := secondConfigs[0].Action.ValueString(); got != "transmit" {
		t.Errorf("acl_list[1] action = %s, want transmit", got)
	}
	if got := secondConfigs[0].Priority.ValueInt64(); got != 1000 {
		t.Errorf("acl_list[1] priority = %d, want 1000", got)
	}
	var secondDetails []antiddos.AntiddosPortAclListInstanceDetailModel
	if diags := acls[1].InstanceDetailList.ElementsAs(context.Background(), &secondDetails, false); diags.HasError() {
		t.Fatalf("failed to decode acl_list[1].instance_detail_list: %v", diags)
	}
	if len(secondDetails) != 0 {
		t.Errorf("acl_list[1].instance_detail_list length = %d, want 0", len(secondDetails))
	}
}

func TestAntiddosPortAclList_Read_EmptyResult(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patchAntiddosPortAclListService(patches, []*antiddosv20200309.AclConfigRelation{}, 0, nil)

	ds := newAntiddosPortAclListDataSource(t)
	req := newAntiddosPortAclListReadRequest(t, "bgp-*", "")
	resp := runAntiddosPortAclListRead(t, ds, req)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error diagnostics: %v", resp.Diagnostics)
	}

	var state antiddos.AntiddosPortAclListDataSourceModel
	if err := resp.State.Get(context.Background(), &state); err != nil {
		t.Fatalf("failed to get state: %v", err)
	}
	if state.FilterIp.IsNull() || state.FilterIp.IsUnknown() {
		t.Error("filter_ip should stay null when it is not configured")
	}
	if state.Total.IsNull() || state.Total.ValueInt64() != 0 {
		t.Errorf("total = %v, want 0", state.Total)
	}
	if state.AclList.IsNull() || state.AclList.IsUnknown() {
		t.Fatal("acl_list should be an empty list, not null or unknown")
	}
	if got := len(state.AclList.Elements()); got != 0 {
		t.Errorf("acl_list length = %d, want 0", got)
	}
}

func TestAntiddosPortAclList_Read_NilEntryAndMissingConfig(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patchAntiddosPortAclListService(patches, []*antiddosv20200309.AclConfigRelation{
		nil,
		{
			AclConfig: nil,
			InstanceDetailList: []*antiddosv20200309.InstanceRelation{
				nil,
				{
					InstanceId: ptrStringAntiddosPortAclList("bgpip-0000011x"),
					EipList:    nil,
				},
			},
		},
	}, 1, nil)

	ds := newAntiddosPortAclListDataSource(t)
	req := newAntiddosPortAclListReadRequest(t, "bgpip-0000011x", "")
	resp := runAntiddosPortAclListRead(t, ds, req)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error diagnostics: %v", resp.Diagnostics)
	}

	var state antiddos.AntiddosPortAclListDataSourceModel
	if err := resp.State.Get(context.Background(), &state); err != nil {
		t.Fatalf("failed to get state: %v", err)
	}

	var acls []antiddos.AntiddosPortAclListAclModel
	if diags := state.AclList.ElementsAs(context.Background(), &acls, false); diags.HasError() {
		t.Fatalf("failed to decode acl_list: %v", diags)
	}
	if len(acls) != 1 {
		t.Fatalf("acl_list length = %d, want 1", len(acls))
	}
	if got := len(acls[0].AclConfig.Elements()); got != 0 {
		t.Errorf("acl_list[0].acl_config length = %d, want 0", got)
	}

	var details []antiddos.AntiddosPortAclListInstanceDetailModel
	if diags := acls[0].InstanceDetailList.ElementsAs(context.Background(), &details, false); diags.HasError() {
		t.Fatalf("failed to decode acl_list.instance_detail_list: %v", diags)
	}
	if len(details) != 1 {
		t.Fatalf("acl_list[0].instance_detail_list length = %d, want 1", len(details))
	}
	if got := details[0].InstanceId.ValueString(); got != "bgpip-0000011x" {
		t.Errorf("instance_id = %s, want bgpip-0000011x", got)
	}
	if details[0].EipList.IsNull() {
		t.Fatal("eip_list should be an empty set, not null")
	}
	if got := len(details[0].EipList.Elements()); got != 0 {
		t.Errorf("eip_list length = %d, want 0", got)
	}
}

func TestAntiddosPortAclList_Read_ApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patchAntiddosPortAclListService(patches, nil, 0, errors.New("DescribeListPortAclList returned an empty response"))

	ds := newAntiddosPortAclListDataSource(t)
	req := newAntiddosPortAclListReadRequest(t, "bgpip-0000011x", "")
	resp := runAntiddosPortAclListRead(t, ds, req)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostics when the API call fails")
	}
}

func TestAntiddosPortAclList_Schema(t *testing.T) {
	ds := antiddosPortAclListSchema(t)

	instanceId, ok := ds.Attributes["filter_instance_id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("filter_instance_id should be a string attribute")
	}
	if !instanceId.Required {
		t.Error("filter_instance_id should be required")
	}

	filterIp, ok := ds.Attributes["filter_ip"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("filter_ip should be a string attribute")
	}
	if !filterIp.Optional || filterIp.Required {
		t.Error("filter_ip should be optional and not required")
	}

	total, ok := ds.Attributes["total"].(schema.Int64Attribute)
	if !ok {
		t.Fatalf("total should be an int64 attribute")
	}
	if !total.Computed || total.Optional || total.Required {
		t.Error("total should be computed only")
	}

	aclList, ok := ds.Attributes["acl_list"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("acl_list should be a list nested attribute")
	}
	if !aclList.Computed || aclList.Optional || aclList.Required {
		t.Error("acl_list should be computed only")
	}

	aclConfig, ok := aclList.NestedObject.Attributes["acl_config"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("acl_list.acl_config should be a list nested attribute")
	}
	if !aclConfig.Computed {
		t.Error("acl_list.acl_config should be computed")
	}
	for _, name := range []string{"forward_protocol", "d_port_start", "d_port_end", "s_port_start", "s_port_end", "action", "priority"} {
		if _, ok := aclConfig.NestedObject.Attributes[name]; !ok {
			t.Errorf("acl_list.acl_config.%s is missing", name)
		}
	}

	instanceDetailList, ok := aclList.NestedObject.Attributes["instance_detail_list"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("acl_list.instance_detail_list should be a list nested attribute")
	}
	if !instanceDetailList.Computed {
		t.Error("acl_list.instance_detail_list should be computed")
	}
	if _, ok := instanceDetailList.NestedObject.Attributes["instance_id"]; !ok {
		t.Error("acl_list.instance_detail_list.instance_id is missing")
	}
	eipList, ok := instanceDetailList.NestedObject.Attributes["eip_list"].(schema.SetAttribute)
	if !ok {
		t.Fatalf("acl_list.instance_detail_list.eip_list should be a set attribute")
	}
	if eipList.ElementType != types.StringType {
		t.Errorf("eip_list element type = %v, want string", eipList.ElementType)
	}

	// The object types used to build the state values must match the schema
	// attribute names exactly.
	if got := len(antiddos.AntiddosPortAclListAttrTypes); got != len(aclList.NestedObject.Attributes) {
		t.Errorf("acl_list attr types = %d, schema attributes = %d", got, len(aclList.NestedObject.Attributes))
	}
	if got := len(antiddos.AntiddosPortAclListAclConfigAttrTypes); got != len(aclConfig.NestedObject.Attributes) {
		t.Errorf("acl_config attr types = %d, schema attributes = %d", got, len(aclConfig.NestedObject.Attributes))
	}
	if got := len(antiddos.AntiddosPortAclListInstanceDetailAttrTypes); got != len(instanceDetailList.NestedObject.Attributes) {
		t.Errorf("instance_detail_list attr types = %d, schema attributes = %d", got, len(instanceDetailList.NestedObject.Attributes))
	}
}
