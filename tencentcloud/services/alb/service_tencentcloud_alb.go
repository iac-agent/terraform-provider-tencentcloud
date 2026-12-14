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

// DescribeListeners queries the listeners of an ALB instance. The API pages
// with MaxResults/NextToken, so the whole set is fetched here: the loop stops
// on an empty page or when the API returns no next token. TotalCount is a
// paging implementation detail and never leaves this method.
func (me *AlbService) DescribeListeners(ctx context.Context, request *albv20251030.DescribeListenersRequest) (listeners []*albv20251030.ListenerOutput, errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	listeners = make([]*albv20251030.ListenerOutput, 0)

	for {
		var (
			nextToken *string
			pageItems []*albv20251030.ListenerOutput
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeListeners(request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe listeners failed, Response is nil."))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			nextToken = result.Response.NextToken
			pageItems = result.Response.Listeners
			return nil
		})

		if err != nil {
			errRet = err
			log.Printf("[CRITAL]%s describe listeners failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		listeners = append(listeners, pageItems...)

		if len(pageItems) < 1 {
			break
		}

		if nextToken == nil || *nextToken == "" {
			break
		}

		request.NextToken = nextToken
	}

	return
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

// DescribeHealthCheckTemplates queries the health check template list. The
// API is token paged (MaxResults + NextToken) with no total-count driven
// offset, so the paging loop below carries the NextToken returned by each
// page and stops as soon as the response no longer returns one. The total
// count stays an internal paging detail and is never returned.
func (me *AlbService) DescribeHealthCheckTemplates(ctx context.Context, request *albv20251030.DescribeHealthCheckTemplatesRequest) (templates []*albv20251030.HealthCheckTemplate, err error) {
	var (
		logId     = tccommon.GetLogId(ctx)
		response  *albv20251030.DescribeHealthCheckTemplatesResponse
		nextToken *string
		pageItems []*albv20251030.HealthCheckTemplate
	)

	templates = make([]*albv20251030.HealthCheckTemplate, 0)

	for {
		request.NextToken = nextToken

		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeHealthCheckTemplates(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe health check templates failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe health check templates failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.HealthCheckTemplates) < 1 {
			break
		}

		pageItems = response.Response.HealthCheckTemplates

		templates = append(templates, pageItems...)

		nextToken = response.Response.NextToken
		if nextToken == nil || *nextToken == "" {
			break
		}
	}

	return
}
