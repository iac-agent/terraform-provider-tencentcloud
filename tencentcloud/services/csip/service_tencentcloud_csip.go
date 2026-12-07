package csip

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	csip "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewCsipService(client *connectivity.TencentCloudClient) CsipService {
	return CsipService{client: client}
}

type CsipService struct {
	client *connectivity.TencentCloudClient
}

func (me *CsipService) DescribeCsipRiskCenterById(ctx context.Context, taskId string) (riskCenter *csip.ScanTaskInfoList, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := csip.NewDescribeScanTaskListRequest()
	request.Filter = &csip.Filter{
		Filters: []*csip.WhereFilter{
			{
				Name:         common.StringPtr("TaskId"),
				Values:       common.StringPtrs([]string{taskId}),
				OperatorType: common.Int64Ptr(1),
			},
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseCsipClient().DescribeScanTaskList(request)
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || len(response.Response.Data) != 1 {
		return
	}

	riskCenter = response.Response.Data[0]
	return
}

func (me *CsipService) StopCsipRiskCenterById(ctx context.Context, taskId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := csip.NewStopRiskCenterTaskRequest()
	request.TaskIdList = []*csip.TaskIdListKey{
		{
			TaskId: common.StringPtr(taskId),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseCsipClient().StopRiskCenterTask(request)
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

func (me *CsipService) DeleteCsipRiskCenterById(ctx context.Context, taskId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := csip.NewDeleteRiskScanTaskRequest()
	request.TaskIdList = []*csip.TaskIdListKey{
		{
			TaskId: common.StringPtr(taskId),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseCsipClient().DeleteRiskScanTask(request)
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

// DescribeRiskScanCronConfig returns the account-wide risk scan cron
// configuration. The Describe API takes no locator at all; a response that
// carries no configuration object is reported as fwHelper.ErrNotFound so the
// caller can drop the resource from state.
func (me *CsipService) DescribeRiskScanCronConfig(ctx context.Context, request *csip.DescribeRiskScanCronConfigRequest) (cronConfig *csip.RiskCronConfig, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil && !errors.Is(errRet, fwHelper.ErrNotFound) {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *csip.DescribeRiskScanCronConfigResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCsipClient().DescribeRiskScanCronConfigWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeRiskScanCronConfig returned an empty response"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	if response.Response.CronConfig == nil {
		errRet = fwHelper.ErrNotFound
		return
	}

	cronConfig = response.Response.CronConfig
	return
}

// ModifyRiskScanCronConfig writes the account-wide risk scan cron configuration.
func (me *CsipService) ModifyRiskScanCronConfig(ctx context.Context, request *csip.ModifyRiskScanCronConfigRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCsipClient().ModifyRiskScanCronConfigWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ModifyRiskScanCronConfig returned an empty response"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	return
}
