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

func TestAccTencentCloudTeoFunctionRuntimeEnvironmentResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccTeoFunctionRuntimeEnvironment,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "id"),
					resource.TestCheckResourceAttrSet("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "function_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "zone_id"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.#", "2"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.0.key", "test-a"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.0.type", "string"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.0.value", "AAA"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.1.key", "test-b"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.1.type", "string"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.1.value", "BBB"),
				),
			},
			{
				ResourceName:      "tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTeoFunctionRuntimeEnvironmentUp,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "id"),
					resource.TestCheckResourceAttrSet("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "function_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "zone_id"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.#", "2"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.0.key", "test-b"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.0.type", "string"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.0.value", "BBB"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.1.key", "test-a"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.1.type", "string"),
					resource.TestCheckResourceAttr("tencentcloud_teo_function_runtime_environment.teo_function_runtime_environment", "environment_variables.1.value", "AAA"),
				),
			},
		},
	})
}

const testAccTeoFunctionRuntimeEnvironment = `

resource "tencentcloud_teo_function_runtime_environment" "teo_function_runtime_environment" {
    function_id = "ef-txx7fnua"
    zone_id     = "zone-2qtuhspy7cr6"

    environment_variables {
        key   = "test-a"
        type  = "string"
        value = "AAA"
    }
    environment_variables {
        key   = "test-b"
        type  = "string"
        value = "BBB"
    }
}
`
const testAccTeoFunctionRuntimeEnvironmentUp = `

resource "tencentcloud_teo_function_runtime_environment" "teo_function_runtime_environment" {
    function_id = "ef-txx7fnua"
    zone_id     = "zone-2qtuhspy7cr6"

    environment_variables {
        key   = "test-b"
        type  = "string"
        value = "BBB"
    }
    environment_variables {
        key   = "test-a"
        type  = "string"
        value = "AAA"
    }
}
`

type mockMetaRuntimeEnv struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaRuntimeEnv) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaRuntimeEnv{}

func newMockMetaRuntimeEnv() *mockMetaRuntimeEnv {
	return &mockMetaRuntimeEnv{client: &connectivity.TencentCloudClient{}}
}

func ptrStringRuntimeEnv(s string) *string {
	return &s
}

func patchDescribeRuntimeEnvironment(t *testing.T, teoClient *teov20220901.Client, patches *gomonkey.Patches) {
	patches.ApplyMethodFunc(teoClient, "DescribeFunctionRuntimeEnvironment", func(request *teov20220901.DescribeFunctionRuntimeEnvironmentRequest) (*teov20220901.DescribeFunctionRuntimeEnvironmentResponse, error) {
		assert.Equal(t, "zone-test123", *request.ZoneId)
		assert.Equal(t, "ef-test456", *request.FunctionId)

		resp := teov20220901.NewDescribeFunctionRuntimeEnvironmentResponse()
		resp.Response = &teov20220901.DescribeFunctionRuntimeEnvironmentResponseParams{
			EnvironmentVariables: []*teov20220901.FunctionEnvironmentVariable{
				{
					Key:   ptrStringRuntimeEnv("test-a"),
					Value: ptrStringRuntimeEnv("AAA"),
					Type:  ptrStringRuntimeEnv("secret"),
				},
				{
					Key: ptrStringRuntimeEnv("test-b"),
				},
			},
			RequestId: ptrStringRuntimeEnv("fake-request-id-read"),
		}
		return resp, nil
	})
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctionRuntimeEnvironment_Create" -v -count=1 -gcflags="all=-l"
func TestTeoFunctionRuntimeEnvironment_Create(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(newMockMetaRuntimeEnv().client, "UseTeoV20220901Client", teoClient)

	patches.ApplyMethodFunc(teoClient, "HandleFunctionRuntimeEnvironmentWithContext", func(_ context.Context, request *teov20220901.HandleFunctionRuntimeEnvironmentRequest) (*teov20220901.HandleFunctionRuntimeEnvironmentResponse, error) {
		assert.Equal(t, "zone-test123", *request.ZoneId)
		assert.Equal(t, "ef-test456", *request.FunctionId)
		assert.Equal(t, "setEnvironmentVariable", *request.Operation)
		assert.Equal(t, 2, len(request.EnvironmentVariables))
		assert.Equal(t, "test-a", *request.EnvironmentVariables[0].Key)
		assert.Equal(t, "AAA", *request.EnvironmentVariables[0].Value)
		assert.Equal(t, "json", *request.EnvironmentVariables[0].Type)
		assert.Equal(t, "test-b", *request.EnvironmentVariables[1].Key)

		resp := teov20220901.NewHandleFunctionRuntimeEnvironmentResponse()
		resp.Response = &teov20220901.HandleFunctionRuntimeEnvironmentResponseParams{
			RequestId: ptrStringRuntimeEnv("fake-request-id-create"),
		}
		return resp, nil
	})

	patchDescribeRuntimeEnvironment(t, teoClient, patches)

	meta := newMockMetaRuntimeEnv()
	res := teo.ResourceTencentCloudTeoFunctionRuntimeEnvironment()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id":     "zone-test123",
		"function_id": "ef-test456",
		"environment_variables": []interface{}{
			map[string]interface{}{
				"key":   "test-a",
				"value": "AAA",
				"type":  "json",
			},
			map[string]interface{}{
				"key": "test-b",
			},
		},
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "zone-test123#ef-test456", d.Id())
	assert.Equal(t, "zone-test123", d.Get("zone_id"))
	assert.Equal(t, "ef-test456", d.Get("function_id"))
	assert.Equal(t, 2, d.Get("environment_variables.#"))
	assert.Equal(t, "test-a", d.Get("environment_variables.0.key"))
	assert.Equal(t, "AAA", d.Get("environment_variables.0.value"))
	assert.Equal(t, "secret", d.Get("environment_variables.0.type"))
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctionRuntimeEnvironment_Read" -v -count=1 -gcflags="all=-l"
func TestTeoFunctionRuntimeEnvironment_Read(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(newMockMetaRuntimeEnv().client, "UseTeoV20220901Client", teoClient)

	patchDescribeRuntimeEnvironment(t, teoClient, patches)

	meta := newMockMetaRuntimeEnv()
	res := teo.ResourceTencentCloudTeoFunctionRuntimeEnvironment()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id":               "zone-test123",
		"function_id":           "ef-test456",
		"environment_variables": []interface{}{},
	})
	d.SetId("zone-test123#ef-test456")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "zone-test123#ef-test456", d.Id())
	assert.Equal(t, 2, d.Get("environment_variables.#"))
	assert.Equal(t, "test-a", d.Get("environment_variables.0.key"))
	assert.Equal(t, "AAA", d.Get("environment_variables.0.value"))
	assert.Equal(t, "secret", d.Get("environment_variables.0.type"))
	// nil Value / Type in the response must not break the read back.
	assert.Equal(t, "test-b", d.Get("environment_variables.1.key"))
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctionRuntimeEnvironment_ReadEmpty" -v -count=1 -gcflags="all=-l"
func TestTeoFunctionRuntimeEnvironment_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(newMockMetaRuntimeEnv().client, "UseTeoV20220901Client", teoClient)

	patches.ApplyMethodFunc(teoClient, "DescribeFunctionRuntimeEnvironment", func(request *teov20220901.DescribeFunctionRuntimeEnvironmentRequest) (*teov20220901.DescribeFunctionRuntimeEnvironmentResponse, error) {
		resp := teov20220901.NewDescribeFunctionRuntimeEnvironmentResponse()
		resp.Response = &teov20220901.DescribeFunctionRuntimeEnvironmentResponseParams{}
		return resp, nil
	})

	meta := newMockMetaRuntimeEnv()
	res := teo.ResourceTencentCloudTeoFunctionRuntimeEnvironment()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id":     "zone-test123",
		"function_id": "ef-test456",
		"environment_variables": []interface{}{
			map[string]interface{}{
				"key":   "test-a",
				"value": "AAA",
				"type":  "string",
			},
		},
	})
	d.SetId("zone-test123#ef-test456")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "zone-test123#ef-test456", d.Id())
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctionRuntimeEnvironment_ReadNilResponse" -v -count=1 -gcflags="all=-l"
func TestTeoFunctionRuntimeEnvironment_ReadNilResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(newMockMetaRuntimeEnv().client, "UseTeoV20220901Client", teoClient)

	patches.ApplyMethodFunc(teoClient, "DescribeFunctionRuntimeEnvironment", func(request *teov20220901.DescribeFunctionRuntimeEnvironmentRequest) (*teov20220901.DescribeFunctionRuntimeEnvironmentResponse, error) {
		return teov20220901.NewDescribeFunctionRuntimeEnvironmentResponse(), nil
	})

	meta := newMockMetaRuntimeEnv()
	res := teo.ResourceTencentCloudTeoFunctionRuntimeEnvironment()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id":     "zone-test123",
		"function_id": "ef-test456",
		"environment_variables": []interface{}{
			map[string]interface{}{
				"key":   "test-a",
				"value": "AAA",
				"type":  "string",
			},
		},
	})
	d.SetId("zone-test123#ef-test456")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "", d.Id())
}

// go test ./tencentcloud/services/teo/ -run "TestTeoFunctionRuntimeEnvironment_Update" -v -count=1 -gcflags="all=-l"
func TestTeoFunctionRuntimeEnvironment_Update(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(newMockMetaRuntimeEnv().client, "UseTeoV20220901Client", teoClient)

	called := false
	patches.ApplyMethodFunc(teoClient, "HandleFunctionRuntimeEnvironmentWithContext", func(_ context.Context, request *teov20220901.HandleFunctionRuntimeEnvironmentRequest) (*teov20220901.HandleFunctionRuntimeEnvironmentResponse, error) {
		called = true
		assert.Equal(t, "zone-test123", *request.ZoneId)
		assert.Equal(t, "ef-test456", *request.FunctionId)
		assert.Equal(t, "resetEnvironmentVariable", *request.Operation)
		assert.Equal(t, 1, len(request.EnvironmentVariables))
		assert.Equal(t, "test-a", *request.EnvironmentVariables[0].Key)
		assert.Equal(t, "BBB", *request.EnvironmentVariables[0].Value)
		assert.Equal(t, "string", *request.EnvironmentVariables[0].Type)

		resp := teov20220901.NewHandleFunctionRuntimeEnvironmentResponse()
		resp.Response = &teov20220901.HandleFunctionRuntimeEnvironmentResponseParams{
			RequestId: ptrStringRuntimeEnv("fake-request-id-update"),
		}
		return resp, nil
	})

	patchDescribeRuntimeEnvironment(t, teoClient, patches)

	meta := newMockMetaRuntimeEnv()
	res := teo.ResourceTencentCloudTeoFunctionRuntimeEnvironment()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone_id":     "zone-test123",
		"function_id": "ef-test456",
		"environment_variables": []interface{}{
			map[string]interface{}{
				"key":   "test-a",
				"value": "BBB",
				"type":  "string",
			},
		},
	})
	d.SetId("zone-test123#ef-test456")

	err := res.Update(d, meta)
	assert.NoError(t, err)
	assert.True(t, called)
}
