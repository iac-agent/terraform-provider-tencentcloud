package alb

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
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

// CreateListener creates an ALB listener and returns its id.
func (me *AlbService) CreateListener(ctx context.Context, request *albv20251030.CreateListenerRequest) (listenerId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *albv20251030.CreateListenerResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateListener(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create listener failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create listener failed, reason:%+v", logId, err)
		return
	}

	if response.Response.ListenerId == nil {
		err = fmt.Errorf("api %s returns empty listener id", request.GetAction())
		return
	}

	listenerId = *response.Response.ListenerId

	return
}

// DescribeListenerDetail queries the detail of a single listener. The API is an
// exact lookup addressed by the listener id and the load balancer id, so the
// item is returned directly; a response without a listener id is the shared
// fwHelper.ErrNotFound sentinel (the caller turns that into a not-found).
func (me *AlbService) DescribeListenerDetail(ctx context.Context, request *albv20251030.DescribeListenerDetailRequest) (listener *albv20251030.DescribeListenerDetailResponseParams, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *albv20251030.DescribeListenerDetailResponse
	)

	errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeListenerDetail(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe listener detail failed, Response is nil."))
		}

		response = result
		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s describe listener detail failed, reason:%+v", logId, errRet)
		return nil, errRet
	}

	if response.Response.ListenerId == nil {
		return nil, fwHelper.ErrNotFound
	}

	listener = response.Response

	return
}

// ModifyListenerAttributes modifies the attributes of an existing listener.
func (me *AlbService) ModifyListenerAttributes(ctx context.Context, request *albv20251030.ModifyListenerAttributesRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().ModifyListenerAttributes(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify listener attributes failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify listener attributes failed, reason:%+v", logId, err)
	}

	return
}

// DeleteListener deletes a listener of the specified load balancer.
func (me *AlbService) DeleteListener(ctx context.Context, request *albv20251030.DeleteListenerRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteListener(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete listener failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete listener failed, reason:%+v", logId, err)
	}

	return
}
