package teo_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
)

func TestAccTencentCloudTeoInferenceServiceDeploymentRecordsDataSource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{{
			Config: testAccTeoInferenceServiceDeploymentRecordsDataSource,
			Check: resource.ComposeTestCheckFunc(
				tcacctest.AccCheckTencentCloudDataSourceID("data.tencentcloud_teo_inference_service_deployment_records.teo_inference_service_deployment_records"),
				resource.TestCheckResourceAttr("data.tencentcloud_teo_inference_service_deployment_records.teo_inference_service_deployment_records", "zone_id", "zone-2xkazzl8yf6k"),
				resource.TestCheckResourceAttrSet("data.tencentcloud_teo_inference_service_deployment_records.teo_inference_service_deployment_records", "record_set.#"),
			),
		}},
	})
}

const testAccTeoInferenceServiceDeploymentRecordsDataSource = `

data "tencentcloud_teo_inference_service_deployment_records" "teo_inference_service_deployment_records" {
  zone_id    = "zone-2xkazzl8yf6k"
  service_id = "svc-2xkazzl8yf6k"
}
`
