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

// DescribeLoadBalancers queries the application load balancer list. The API is
// token paged (MaxResults + NextToken) with no total-count driven offset, so
// the paging loop below carries the NextToken returned by each page and stops
// as soon as the response no longer returns one. The total count stays an
// internal paging detail and is never returned.
func (me *AlbService) DescribeLoadBalancers(ctx context.Context, request *albv20251030.DescribeLoadBalancersRequest) (loadBalancers []*albv20251030.LoadBalancer, err error) {
	var (
		logId     = tccommon.GetLogId(ctx)
		response  *albv20251030.DescribeLoadBalancersResponse
		nextToken *string
		pageItems []*albv20251030.LoadBalancer
	)

	loadBalancers = make([]*albv20251030.LoadBalancer, 0)

	for {
		request.NextToken = nextToken

		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeLoadBalancers(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe load balancers failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe load balancers failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.LoadBalancers) < 1 {
			break
		}

		pageItems = response.Response.LoadBalancers

		loadBalancers = append(loadBalancers, pageItems...)

		nextToken = response.Response.NextToken
		if nextToken == nil || *nextToken == "" {
			break
		}
	}

	return
}
