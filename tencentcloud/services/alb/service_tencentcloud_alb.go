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

// CreateHealthCheckTemplate creates a health check template and returns its id.
func (me *AlbService) CreateHealthCheckTemplate(ctx context.Context, request *albv20251030.CreateHealthCheckTemplateRequest) (templateId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *albv20251030.CreateHealthCheckTemplateResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateHealthCheckTemplate(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create health check template failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create health check template failed, reason:%+v", logId, err)
		return
	}

	if response.Response.HealthCheckTemplateId == nil {
		err = fmt.Errorf("api %s returns empty health check template id", request.GetAction())
		return
	}

	templateId = *response.Response.HealthCheckTemplateId

	return
}

// DescribeHealthCheckTemplates queries health check templates. The API pages
// with NextToken/MaxResults, so the loop below is built in: a unique-id filter
// terminates after the first round, while a broad filter keeps paging until the
// full set is fetched.
func (me *AlbService) DescribeHealthCheckTemplates(ctx context.Context, request *albv20251030.DescribeHealthCheckTemplatesRequest) (templates []*albv20251030.HealthCheckTemplate, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *albv20251030.DescribeHealthCheckTemplatesResponse
		limit    = "100"
	)

	templates = make([]*albv20251030.HealthCheckTemplate, 0)

	for {
		request.MaxResults = &limit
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

		templates = append(templates, response.Response.HealthCheckTemplates...)

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		nextToken := *response.Response.NextToken
		request.NextToken = &nextToken
	}

	return
}

// ModifyHealthCheckTemplate modifies an existing health check template.
func (me *AlbService) ModifyHealthCheckTemplate(ctx context.Context, request *albv20251030.ModifyHealthCheckTemplateRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().ModifyHealthCheckTemplate(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify health check template failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify health check template failed, reason:%+v", logId, err)
	}

	return
}

// DeleteHealthCheckTemplates deletes health check templates.
func (me *AlbService) DeleteHealthCheckTemplates(ctx context.Context, request *albv20251030.DeleteHealthCheckTemplatesRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteHealthCheckTemplates(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete health check templates failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete health check templates failed, reason:%+v", logId, err)
	}

	return
}
