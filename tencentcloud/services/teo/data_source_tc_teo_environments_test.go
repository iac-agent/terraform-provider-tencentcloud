package teo_test

import (
	"context"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

func TestAccTencentCloudTeoEnvironmentsDataSource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{{
			Config: testAccTeoEnvironmentsDataSource,
			Check: resource.ComposeTestCheckFunc(
				tcacctest.AccCheckTencentCloudDataSourceID("data.tencentcloud_teo_environments.teo_environments"),
				resource.TestCheckResourceAttr("data.tencentcloud_teo_environments.teo_environments", "zone_id", "zone-2xkazzl8yf6k"),
				resource.TestCheckResourceAttrSet("data.tencentcloud_teo_environments.teo_environments", "env_infos.#"),
			),
		}},
	})
}

func TestAccTencentCloudTeoEnvironmentsDataSource_sourceVersion(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{{
			Config: testAccTeoEnvironmentsDataSource,
			Check: resource.ComposeTestCheckFunc(
				tcacctest.AccCheckTencentCloudDataSourceID("data.tencentcloud_teo_environments.teo_environments"),
				resource.TestCheckResourceAttrSet("data.tencentcloud_teo_environments.teo_environments", "env_infos.#"),
				resource.TestCheckResourceAttrSet("data.tencentcloud_teo_environments.teo_environments", "env_infos.0.current_config_group_version_infos.#"),
				resource.TestCheckResourceAttrSet("data.tencentcloud_teo_environments.teo_environments", "env_infos.0.current_config_group_version_infos.0.source_version"),
			),
		}},
	})
}

const testAccTeoEnvironmentsDataSource = `

data "tencentcloud_teo_environments" "teo_environments" {
  zone_id = "zone-2xkazzl8yf6k"
}
`

// --- gomonkey mock unit tests for source_version ---
// go test ./tencentcloud/services/teo/ -run "TestTeoEnvironmentsDataSource" -v -count=1 -gcflags="all=-l"

type mockMetaTeoEnvironmentsDS struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaTeoEnvironmentsDS) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaTeoEnvironmentsDS{}

func newMockMetaTeoEnvironmentsDS() *mockMetaTeoEnvironmentsDS {
	return &mockMetaTeoEnvironmentsDS{client: &connectivity.TencentCloudClient{}}
}

func ptrStrTeoEnvDS(s string) *string {
	return &s
}

// TestTeoEnvironmentsDataSource_SourceVersion tests that source_version of the effective config
// group version is flattened from DescribeEnvironments response into the data source state.
func TestTeoEnvironmentsDataSource_SourceVersion(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patches.ApplyMethodFunc(&teo.TeoService{}, "DescribeTeoEnvironmentsByFilter", func(_ context.Context, _ map[string]interface{}) ([]*teov20220901.EnvInfo, error) {
		return []*teov20220901.EnvInfo{
			{
				EnvId:   ptrStrTeoEnvDS("env-2kplomhisdcb"),
				EnvType: ptrStrTeoEnvDS("production"),
				Status:  ptrStrTeoEnvDS("running"),
				Scope:   []*string{ptrStrTeoEnvDS("ALL")},
				CurrentConfigGroupVersionInfos: []*teov20220901.ConfigGroupVersionInfo{
					{
						VersionId:     ptrStrTeoEnvDS("ver-2kplomhisdcb"),
						VersionNumber: ptrStrTeoEnvDS("1"),
						SourceVersion: ptrStrTeoEnvDS("ver-aaaaaaaaaaaa"),
						GroupId:       ptrStrTeoEnvDS("cg-3lchxitnb5pb"),
						GroupType:     ptrStrTeoEnvDS("l7_acceleration"),
						Description:   ptrStrTeoEnvDS("test version"),
						Status:        ptrStrTeoEnvDS("active"),
						CreateTime:    ptrStrTeoEnvDS("2025-01-01T00:00:00Z"),
					},
				},
				CreateTime: ptrStrTeoEnvDS("2025-01-01T00:00:00Z"),
				UpdateTime: ptrStrTeoEnvDS("2025-01-02T00:00:00Z"),
			},
		}, nil
	})

	meta := newMockMetaTeoEnvironmentsDS()
	res := teo.DataSourceTencentCloudTeoEnvironments()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id": "zone-2qtuhspy7cr6",
	})

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.NotEmpty(t, d.Id())

	envInfos := d.Get("env_infos").([]interface{})
	assert.Len(t, envInfos, 1)

	envInfo := envInfos[0].(map[string]interface{})
	assert.Equal(t, "env-2kplomhisdcb", envInfo["env_id"])
	assert.Equal(t, "production", envInfo["env_type"])

	versionInfos := envInfo["current_config_group_version_infos"].([]interface{})
	assert.Len(t, versionInfos, 1)

	versionInfo := versionInfos[0].(map[string]interface{})
	assert.Equal(t, "ver-2kplomhisdcb", versionInfo["version_id"])
	assert.Equal(t, "ver-aaaaaaaaaaaa", versionInfo["source_version"])
}

// TestTeoEnvironmentsDataSource_SourceVersionNil tests that a nil SourceVersion is safely skipped
// and no error is raised, while the remaining fields are still populated.
func TestTeoEnvironmentsDataSource_SourceVersionNil(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patches.ApplyMethodFunc(&teo.TeoService{}, "DescribeTeoEnvironmentsByFilter", func(_ context.Context, _ map[string]interface{}) ([]*teov20220901.EnvInfo, error) {
		return []*teov20220901.EnvInfo{
			{
				EnvId:   ptrStrTeoEnvDS("env-2kplomhisdcb"),
				EnvType: ptrStrTeoEnvDS("staging"),
				Status:  ptrStrTeoEnvDS("version_deploying"),
				CurrentConfigGroupVersionInfos: []*teov20220901.ConfigGroupVersionInfo{
					{
						VersionId:     ptrStrTeoEnvDS("ver-2kplomhisdcb"),
						VersionNumber: ptrStrTeoEnvDS("0"),
						SourceVersion: nil,
						GroupId:       ptrStrTeoEnvDS("cg-3lchxitnb5pb"),
						GroupType:     ptrStrTeoEnvDS("l7_acceleration"),
						Status:        ptrStrTeoEnvDS("inactive"),
					},
				},
				CreateTime: ptrStrTeoEnvDS("2025-01-01T00:00:00Z"),
				UpdateTime: ptrStrTeoEnvDS("2025-01-02T00:00:00Z"),
			},
		}, nil
	})

	meta := newMockMetaTeoEnvironmentsDS()
	res := teo.DataSourceTencentCloudTeoEnvironments()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id": "zone-2qtuhspy7cr6",
	})

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.NotEmpty(t, d.Id())

	envInfos := d.Get("env_infos").([]interface{})
	assert.Len(t, envInfos, 1)

	envInfo := envInfos[0].(map[string]interface{})
	assert.Equal(t, "staging", envInfo["env_type"])

	versionInfos := envInfo["current_config_group_version_infos"].([]interface{})
	assert.Len(t, versionInfos, 1)

	versionInfo := versionInfos[0].(map[string]interface{})
	assert.Equal(t, "ver-2kplomhisdcb", versionInfo["version_id"])
	// The Read loop skips setting the key when SourceVersion is nil, so it defaults to empty string.
	assert.Equal(t, "", versionInfo["source_version"])
}

// TestTeoEnvironmentsDataSource_EmptyResponse tests that an empty environment list does not error.
func TestTeoEnvironmentsDataSource_EmptyResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patches.ApplyMethodFunc(&teo.TeoService{}, "DescribeTeoEnvironmentsByFilter", func(_ context.Context, _ map[string]interface{}) ([]*teov20220901.EnvInfo, error) {
		return nil, nil
	})

	meta := newMockMetaTeoEnvironmentsDS()
	res := teo.DataSourceTencentCloudTeoEnvironments()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id": "zone-2qtuhspy7cr6",
	})

	err := res.Read(d, meta)
	assert.NoError(t, err)

	envInfos := d.Get("env_infos").([]interface{})
	assert.Len(t, envInfos, 0)
}

// TestTeoEnvironmentsDataSource_Schema validates the schema definition of source_version.
func TestTeoEnvironmentsDataSource_Schema(t *testing.T) {
	res := teo.DataSourceTencentCloudTeoEnvironments()

	assert.NotNil(t, res)
	assert.NotNil(t, res.Read)

	envInfos, ok := res.Schema["env_infos"]
	assert.True(t, ok)
	assert.Equal(t, schema.TypeList, envInfos.Type)
	assert.True(t, envInfos.Computed)

	envInfoElem := envInfos.Elem.(*schema.Resource)
	versionInfos, ok := envInfoElem.Schema["current_config_group_version_infos"]
	assert.True(t, ok)
	assert.Equal(t, schema.TypeList, versionInfos.Type)
	assert.True(t, versionInfos.Computed)

	versionInfoElem := versionInfos.Elem.(*schema.Resource)
	sourceVersionSchema, ok := versionInfoElem.Schema["source_version"]
	assert.True(t, ok)
	assert.Equal(t, schema.TypeString, sourceVersionSchema.Type)
	assert.True(t, sourceVersionSchema.Computed)
	assert.False(t, sourceVersionSchema.Optional)
	assert.False(t, sourceVersionSchema.Required)
}
