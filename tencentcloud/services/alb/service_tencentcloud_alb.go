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

// AddTargetsToTargetGroup adds backend services to an ALB target group. The
// API is synchronous and answers with the request id only, so nothing but an
// error is returned.
func (me *AlbService) AddTargetsToTargetGroup(ctx context.Context, request *albv20251030.AddTargetsToTargetGroupRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().AddTargetsToTargetGroup(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("add targets to target group failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s add targets to target group failed, reason:%+v", logId, err)
	}

	return
}

// RemoveTargetsFromTargetGroup removes backend services from an ALB target
// group. The API is synchronous and answers with the request id only.
func (me *AlbService) RemoveTargetsFromTargetGroup(ctx context.Context, request *albv20251030.RemoveTargetsFromTargetGroupRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().RemoveTargetsFromTargetGroup(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("remove targets from target group failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s remove targets from target group failed, reason:%+v", logId, err)
	}

	return
}

// DescribeTargetGroupTargets queries the backend services of an ALB target
// group. The API pages with NextToken (MaxResults caps one page at 100), so the
// paging loop is built in: a single target group terminates after one round, a
// full listing keeps paging until the last page. TotalCount is a paging detail
// and never part of the return value.
func (me *AlbService) DescribeTargetGroupTargets(ctx context.Context, request *albv20251030.DescribeTargetGroupTargetsRequest) (targets []*albv20251030.TargetOutput, err error) {
	var (
		logId  = tccommon.GetLogId(ctx)
		limit  = uint64(100)
		marker string
	)

	targets = make([]*albv20251030.TargetOutput, 0)

	for {
		request.MaxResults = &limit
		if marker == "" {
			request.NextToken = nil
		} else {
			request.NextToken = &marker
		}

		var response *albv20251030.DescribeTargetGroupTargetsResponse

		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeTargetGroupTargets(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe target group targets failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe target group targets failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Targets) < 1 {
			break
		}

		targets = append(targets, response.Response.Targets...)

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		marker = *response.Response.NextToken
	}

	return
}
