package site_config

import (
	"context"
	"encoding/json"

	"github.com/og-saas/framework/utils/xerr"
	tenantV1 "github.com/og-saas/proto/pb/tenant/v1"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// SiteConfigGetter 站点配置获取接口（tenantservice.TenantService 满足该接口）
type SiteConfigGetter interface {
	GetSiteConfig(ctx context.Context, in *tenantV1.SiteConfigReq, opts ...grpc.CallOption) (*tenantV1.BytesResp, error)
}

// GetWithdrawPinConfig 获取站点提现PIN配置，配置不存在时返回默认值
func GetWithdrawPinConfig(ctx context.Context, getter SiteConfigGetter) (WithdrawPinConfig, error) {
	cfg := WithdrawPinConfig{}.WithDefaults()
	if getter == nil {
		return cfg, nil
	}
	resp, err := getter.GetSiteConfig(ctx, &tenantV1.SiteConfigReq{
		Category: int32(SiteConfigCategoryBaseInfo),
		Key:      string(SiteConfigKeyWithdrawPinConfig),
	})
	if err != nil {
		if status.Code(err) == xerr.ErrCodeSystemConfigNotFound {
			return cfg, nil
		}
		return cfg, err
	}
	if resp == nil || len(resp.GetData()) == 0 {
		return cfg, nil
	}
	var parsed WithdrawPinConfig
	if err := json.Unmarshal(resp.GetData(), &parsed); err != nil {
		logx.WithContext(ctx).Errorf("unmarshal withdraw pin config error: %v", err)
		return cfg, err
	}
	return parsed.WithDefaults(), nil
}
