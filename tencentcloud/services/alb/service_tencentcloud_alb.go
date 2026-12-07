package alb

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewAlbService(client *connectivity.TencentCloudClient) AlbService {
	return AlbService{client: client}
}

type AlbService struct {
	client *connectivity.TencentCloudClient
}

// DescribeSecurityPolicyCapabilities queries the TLS security policy
// capabilities (supported TLS protocol versions and their cipher suites) of
// the current region. The API takes no request parameters and returns the
// full capability list in one call, so no pagination loop is involved.
func (me *AlbService) DescribeSecurityPolicyCapabilities(ctx context.Context, request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (capabilities []*albv20251030.SecurityPolicyCapability, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *albv20251030.DescribeSecurityPolicyCapabilitiesResponse
	)

	capabilities = make([]*albv20251030.SecurityPolicyCapability, 0)

	errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeSecurityPolicyCapabilities(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe security policy capabilities failed, Response is nil."))
		}

		response = result
		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s describe security policy capabilities failed, reason:%+v", logId, errRet)
		return nil, errRet
	}

	capabilities = append(capabilities, response.Response.SecurityPolicyCapabilities...)

	return
}

// DescribeTargetGroups queries the target group list. The API pages with
// NextToken/MaxResults, so the method loops internally and returns the
// complete list; the paging token and the total count never leave it.
func (me *AlbService) DescribeTargetGroups(ctx context.Context, request *albv20251030.DescribeTargetGroupsRequest) (targetGroups []*albv20251030.TargetGroupOutput, err error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	targetGroups = make([]*albv20251030.TargetGroupOutput, 0)

	for {
		var (
			response  *albv20251030.DescribeTargetGroupsResponse
			nextToken *string
			pageItems []*albv20251030.TargetGroupOutput
		)

		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeTargetGroups(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe target groups failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe target groups failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		nextToken = response.Response.NextToken
		pageItems = response.Response.TargetGroups

		if len(pageItems) < 1 {
			break
		}

		targetGroups = append(targetGroups, pageItems...)

		if nextToken == nil || *nextToken == "" {
			break
		}

		request.NextToken = nextToken
	}

	return
}
