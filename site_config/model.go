package site_config

import (
	"encoding/json"

	"github.com/og-saas/framework/utils"
	"github.com/og-saas/framework/utils/consts"
	commonv1 "github.com/og-saas/proto/pb/common/v1"
	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/stringx"
)

type LangAware interface {
	GetLangData() (string, bool)
}

// LanguageContent 语言内容信息
type LanguageContent struct {
	Lang    string `json:"lang"`    // 语言编码
	Content string `json:"content"` // 内容
}

func (l *LanguageContent) GetLangData() (string, bool) {
	var hasContent bool
	if stringx.NotEmpty(l.Content) {
		hasContent = true
	}
	return l.Lang, hasContent
}

// VipPromoteInfo vip推广信息
type VipPromoteInfo struct {
	DefaultLanguage string                  `json:"default_language"`
	H5              *VipEndpointPromoteInfo `json:"h5"`
	PC              *VipEndpointPromoteInfo `json:"pc"`
	APP             *VipEndpointPromoteInfo `json:"app"`
}

// VipEndpointPromoteInfo vip终端推广信息
type VipEndpointPromoteInfo struct {
	Image    string             `json:"image"`    // 图片
	Contents []*LanguageContent `json:"contents"` // 内容列表
}

// VipCustomerService vip客服信息
type VipCustomerService struct {
	DefaultLanguage string                        `json:"default_language"`
	H5              []*VipEndpointCustomerService `json:"h5"`
	PC              []*VipEndpointCustomerService `json:"pc"`
	APP             []*VipEndpointCustomerService `json:"app"`
}

// VipEndpointCustomerService vip终端客服信息
type VipEndpointCustomerService struct {
	Icon              string                  `json:"icon"`                    // 图标 (废弃)
	Link              string                  `json:"link"`                    // 跳转链接 (废弃)
	Names             []*LanguageContent      `json:"names"`                   // 名称列表 (废弃)
	LinkType          int                     `json:"link_type"`               // 链接类型 (废弃)
	VipLevel          int32                   `json:"vip_level"`               // vip等级
	VipLevels         []int32                 `json:"vip_levels"`              // vip等级
	CustomerServiceID int64                   `json:"customer_service,string"` // 客服ID
	ShowSide          []commonv1.EndpointType `json:"show_side"`               // 展示终端
}

// CurrencyConvertConfig 币种兑换配置
type CurrencyConvertConfig struct {
	AutoConvert int `json:"auto_convert"` // 客户端自动换算开关1=开2=关
	FeeEnabled  int `json:"fee_enabled"`  // 是否启用手续费1=开2=关,启用后,需要配置fee_setting
	FeeSetting  struct {
		FeeType int     `json:"fee_type"` // 手续费类型percent或fixed
		FeeRate float64 `json:"fee_rate"` // 手续费值
	} `json:"fee_setting"` // 手续费配置
	ExchangeMin            int64   `json:"exchange_min"`              // 单笔最小兑换
	ExchangeMax            int64   `json:"exchange_max"`              // 单笔最大兑换
	ExchangeDailyLimit     int64   `json:"exchange_daily_limit"`      // 每日兑换上限
	UserDailyTotalLimit    int64   `json:"user_daily_total_limit"`    // 单日玩家总上限
	ExchangeDailyFreeCount int64   `json:"exchange_daily_free_count"` // 每日免费兑换次数,0=无免费次数
	ExchangeCooldown       int64   `json:"exchange_cooldown"`         // 兑换冷却时间(秒),0=无冷却
	OperationTimeUnlimited int     `json:"operation_time_unlimited"`  // 是否不限制运营时间,1=开 2=关
	AutoCredit             int     `json:"auto_credit"`               // 自动入账开关,1=开 2=关
	OperatingHours         []int64 `json:"operating_hours"`           // 运营时段配置
}

type GameCalcBetAmount struct {
	ActiveIndex int                     `json:"active_index"`
	Items       []GameCalcBetAmountItem `json:"items"`
}

type GameCalcBetAmountItem struct {
	Type GameCalcBetAmountType `json:"type"`
	Desc string                `json:"desc"`
}

type PayoutMonitor struct {
	Rules    []PayoutMonitorRule `json:"rules"`
	Enabled  bool                `json:"enabled"`
	Notice   bool                `json:"notice"`
	MediaIDs []string            `json:"media_ids"`
}

type PayoutMonitorRule struct {
	Remark            string          `json:"remark"`
	CurrencyCode      string          `json:"currency_code"`
	BigWinAmount      decimal.Decimal `json:"big_win_amount"`
	HighPowerAmount   decimal.Decimal `json:"high_power_amount"`
	HighPowerMultiple decimal.Decimal `json:"high_power_multiple"`
}

// PlatformCurrencyMode 币种模式
type PlatformCurrencyMode struct {
	CurrencyCode string               `json:"currency_code"`
	Mode         PlatformCurrencyType `json:"mode"`
}

type AppIcon struct {
	Src  string `json:"src"`
	Type string `json:"type"`
}

type AppIconMap struct {
	Icon192 AppIcon `json:"icon192"`
	Icon512 AppIcon `json:"icon512"`
}

type DownGuide struct {
	Windows []*LanguageContent `json:"windows"`
	Mac     []*LanguageContent `json:"mac"`
	Ios     []*LanguageContent `json:"ios"`
	Android []*LanguageContent `json:"android"`
}

type APPInstall struct {
	DefaultLanguage   string             `json:"default_language"`
	Status            consts.StatusType  `json:"status"`              // 状态 1-开启 2-关闭
	Name              []*LanguageContent `json:"name"`                // 标题
	Remark            []*LanguageContent `json:"remark"`              // 描述
	PwaName           string             `json:"pwa_name"`            // 应用名称
	PwaShortName      string             `json:"pwa_short_name"`      // 应用短名称
	StartURL          string             `json:"start_url"`           // 启动地址
	Display           string             `json:"display"`             // 显示模式
	ThemeColor        string             `json:"theme_color"`         // 主题色
	BackgroundColor   string             `json:"background_color"`    // 背景色
	Icons             *AppIconMap        `json:"icons"`               // PWA icon
	DownGuide         *DownGuide         `json:"down_guide"`          // 下载引导
	AutoInstallWindow consts.StatusType  `json:"auto_install_window"` // 自动打开安装窗口: 1-打开，2-关闭
}

// SidebarVisualMenu 侧边栏可视化配置
type SidebarVisualMenu struct {
	DefaultLanguage  string                  `json:"default_language"`
	Type             int                     `json:"type"`              // 类型：1-链接 2-组件 3-分组
	TitlesLang       []*LanguageContent      `json:"titles_lang"`       // 多语言标题
	Icon             string                  `json:"icon"`              // 图标
	SelectedIcon     string                  `json:"selected_icon"`     // 选中图标
	LoginStatus      []int                   `json:"login_status"`      // 登录状态：1-登录前 2-登录后
	EndpointTypes    []commonv1.EndpointType `json:"endpoint_types"`    // 终端：1-h5 2-app 3-pc
	VipLevels        []int32                 `json:"vip_levels"`        // VIP等级限制
	UserIds          []int64                 `json:"user_ids"`          // 用户ID限制
	ChannelIds       []int64                 `json:"channel_ids"`       // 渠道ID限制
	Consignee        MemberScope             `json:"consignee"`         // 会员可见范围：1-全部会员 2-自定义会员 3-VIP等级 4-指定渠道
	Link             *SidebarLink            `json:"link"`              // 链接信息
	Component        *SidebarComponent       `json:"component"`         // 组件信息
	InteractionTypes []int                   `json:"interaction_types"` // 交互类型：1-点击 2-悬浮
	Children         []*SidebarVisualMenu    `json:"children"`          // 子集
}

type SidebarLink struct {
	LinkType commonv1.LinkType `json:"link_type"` // 链接类型
	Link     string            `json:"link"`      // 链接
	LinkArgs string            `json:"link_args"` // 链接参数
}

type SidebarComponent struct {
	ComponentType int                `json:"component_type"` // 组件类型： 1-个人中心 2-广告
	TipsLang      []*LanguageContent `json:"tips_lang"`      // 多语言提示语
	Image         string             `json:"image"`          // 图片
	ImageLang     []*LanguageContent `json:"image_lang"`     // 多语言图片
}

type MarqueeIcon struct {
	H5Icon  string `json:"h5_icon"`  // h5端图标
	PcIcon  string `json:"pc_icon"`  // pc端图标
	AppIcon string `json:"app_icon"` // app端图标
}

// 0: 无符号位置，1: 左侧，2: 右侧
type SymbolPosition struct {
	Valid    int32 `json:"valid,default=1"`    // 法币
	Number   int32 `json:"number,default=1"`   // 数字币
	Platform int32 `json:"platform,default=1"` // 平台币
}

type SiteLanguageConfig struct {
	Status    commonv1.Status           `json:"status"`    // 状态
	Languages []*SiteLanguageConfigItem `json:"languages"` // 语言
}

type SiteLanguageConfigItem struct {
	Weight                int64  `json:"weight"`                  // 权重
	RecommendLanguageCode string `json:"recommend_language_code"` // 推荐语言code
	RecommendLanguageName string `json:"recommend_language_name"` // 推荐语言名称
}

func GetSymbolPosition(position SymbolPosition, currencyType commonv1.CurrencyType) int32 {
	// 0: 无符号位置，1: 左侧，2: 右侧
	left := int32(1)
	right := int32(2)
	switch currencyType {
	case commonv1.CurrencyType_CURRENCY_TYPE_VALID:
		return utils.Ternary(position.Valid != 0, position.Valid, left)
	case commonv1.CurrencyType_CURRENCY_TYPE_NUMBER:
		return utils.Ternary(position.Number != 0, position.Number, right)
	case commonv1.CurrencyType_CURRENCY_TYPE_PLATFORM:
		return utils.Ternary(position.Platform != 0, position.Platform, left)
	default:
		return left
	}
}

// 代理结算自动审核配置
type AgentSettleAutoAuditConfig struct {
	Deny                      commonv1.Status `json:"deny"`                         // 黑名单开关 1=是 2=否
	Allow                     commonv1.Status `json:"allow"`                        // 白名单开关 1=是 2=否
	AutoDirectCommissionAmt   decimal.Decimal `json:"auto_direct_commission_amt"`   //直属佣金自动放行金额
	AutoIndirectCommissionAmt decimal.Decimal `json:"auto_indirect_commission_amt"` // 非直属佣金自动放行金额
	DirectTeamCashFlow        decimal.Decimal `json:"direct_team_cash_flow"`        // 直属团队总有效流水
	NonDirectTeamCashFlow     decimal.Decimal `json:"non_direct_team_cash_flow"`    // 非直属团队总有效流水
	DirectSubordinateCount    int64           `json:"direct_subordinate_count"`     // 有效直属人数
	DirectFlowRatio           decimal.Decimal `json:"direct_flow_ratio"`            //直属流水占比最低门槛（%）
}

// UserFeedbackConfig 用户反馈配置
type UserFeedbackConfig struct {
	DisplayAmount decimal.Decimal `json:"display_amount"` // 客户端展示金额
	Multiple      decimal.Decimal `json:"multiple"`       // 稽核倍数
	DailyLimit    int64           `json:"daily_limit"`    // 用户每日反馈上限
}

// RechargeChannelExceptionConfig 充值通道异常监控配置
type RechargeChannelExceptionConfig struct {
	Alarm           *RechargeChannelAlarm           `json:"alarm"`            // 异常报警指标
	ExceptionNotice *RechargeChannelExceptionNotice `json:"exception_notice"` // 通道异常通知
	NormalNotice    *RechargeChannelNormalNotice    `json:"normal_notice"`    // 通道日常通知
}

// RechargeChannelAlarm 充值通道异常报警指标
// 高风险规则:统计窗口内拉单失败次数达到 FailCount 时,将支付通道标记为异常,
// 仅发送异常通知,不自动调整排序或关闭支付通道,需运营人工处理(置底/关闭)后解除异常状态
type RechargeChannelAlarm struct {
	StatWindow int `json:"stat_window"` // 统计窗口(分钟),仅支持1-120的正整数
	FailCount  int `json:"fail_count"`  // 拉单失败次数,仅支持1-99的正整数,达到该次数即触发拉单失败异常
}

// RechargeChannelExceptionNotice 充值通道异常通知配置
// 通知条件:达到异常报警指标并命中异常值时立即通知,之后按间隔重复通知,
// 达到最大通知次数或运营处理完成后停止重复通知
type RechargeChannelExceptionNotice struct {
	Telegram *NoticeAccountConfig `json:"telegram"`  // Telegram通知
	Lark     *NoticeAccountConfig `json:"lark"`      // Lark通知
	Interval int                  `json:"interval"`  // 通知间隔(分钟/次),仅支持1-30的正整数
	MaxTimes int                  `json:"max_times"` // 最大通知次数(次),仅支持1-30的正整数,不含首次即时通知
}

// RechargeChannelNormalNotice 充值通道日常通知配置
// 通知条件:按汇总通知频率统计实时(近24小时)所有充值支付通道的支付成功率、拉单失败率后发送汇总通知
type RechargeChannelNormalNotice struct {
	Telegram  *NoticeAccountConfig `json:"telegram"`  // Telegram通知
	Lark      *NoticeAccountConfig `json:"lark"`      // Lark通知
	Frequency int                  `json:"frequency"` // 汇总通知频率(小时),仅支持1-24的正整数
}

// NoticeAccountConfig 通知账号配置
type NoticeAccountConfig struct {
	Enabled  bool     `json:"enabled"`   // 是否启用,true-开启 false-关闭
	MediaIDs []string `json:"media_ids"` // 通知账号(社媒ID列表)
}

// NoticeMediaItem 推送媒介
type NoticeMediaItem struct {
	Type     int      `json:"type"`      // 推送媒介：1=飞书 2=Telegram
	MediaIDs []string `json:"media_ids"` // notice_media 表的媒体账号ID
}

// Config 站点配置（site_config.content）
type Config struct {
	SampleCount          int               `json:"sample_count"`           // 样本总数(次)
	FailureRateThreshold decimal.Decimal   `json:"failure_rate_threshold"` // 失败率阈值(%)
	AutoOffline          commonv1.Status   `json:"auto_offline"`           // 达到阈值时自动下架游戏：1=开启 2=关闭
	Notice               commonv1.Status   `json:"notice"`                 // 告警推送开关：1=开启 2=关闭
	NoticeMedias         []NoticeMediaItem `json:"notice_medias"`          // 推送账号绑定列表
	NoticeTemplate       string            `json:"notice_template"`        // 告警内容模板
}

// DefaultRechargeChannelConfig 充值默认支付通道开关配置
type DefaultRechargeChannelConfig struct {

	// 充值相关
	Strategy                   DefaultRechargeChannelType `json:"strategy"`                      // 模式
	RechargeWaterMultiple      *decimal.Decimal           `json:"recharge_water_multiple"`       // 全局默认充值稽核倍数
	RechargeCurrencyCodeConfig RechargeCurrencyCodeConfig `json:"recharge_currency_code_config"` // 充值币种配置，键为币种代码

	// 提现相关
	WithdrawFeeDeductStatus    consts.StatusType                  `json:"withdraw_fee_deduct_status"`    // 提现手续费减免 // 1-启用 2-关闭
	WithdrawFeeDeductConfig    WithdrawFeeDeductConfig            `json:"withdraw_fee_deduct_config"`    // 提现手续费减免配置
	WithdrawCurrencyCodeConfig map[string]*WithdrawCurrencyConfig `json:"withdraw_currency_code_config"` // 提现币种配置，键为币种代码
}

type RechargeCurrencyCodeConfig map[string]*RechargeCurrencyConfig

func (c *RechargeCurrencyCodeConfig) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	result := make(RechargeCurrencyCodeConfig, len(raw))

	for k, v := range raw {
		if k == "default_language" {
			continue
		}
		var cfg RechargeCurrencyConfig
		if err := json.Unmarshal(v, &cfg); err != nil {
			return err
		}
		result[k] = &cfg
	}

	*c = result
	return nil
}

type WithdrawCurrencyCodeConfig map[string]*WithdrawCurrencyConfig

func (c *WithdrawCurrencyCodeConfig) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	result := make(WithdrawCurrencyCodeConfig, len(raw))

	for k, v := range raw {
		if k == "default_language" {
			continue
		}
		var cfg WithdrawCurrencyConfig
		if err := json.Unmarshal(v, &cfg); err != nil {
			return err
		}
		result[k] = &cfg
	}

	*c = result
	return nil
}

// RechargeCurrencyConfig 充值币种配置。
type RechargeCurrencyConfig struct {
	MinAmount      decimal.Decimal `json:"min_amount"`       // 最小金额 0不限制
	MaxAmount      decimal.Decimal `json:"max_amount"`       // 最大金额 0不限制
	DailyMaxAmount decimal.Decimal `json:"daily_max_amount"` // 每日最高限额 0不限制
	SingleFixedFee decimal.Decimal `json:"single_fixed_fee"` // 单笔固定手续费 大于等于0
	FeeRatio       decimal.Decimal `json:"fee_ratio"`        // 手续费比例 大于等于0
}

// WithdrawCurrencyConfig 提现币种配置。
type WithdrawCurrencyConfig struct {
	MinAmount            decimal.Decimal `json:"min_amount"`              // 最小金额 0不限制
	MaxAmount            decimal.Decimal `json:"max_amount"`              // 最大金额 0不限制
	DailyMaxAmount       decimal.Decimal `json:"daily_max_amount"`        // 每日最高限额 0不限制
	SingleFixedFee       decimal.Decimal `json:"single_fixed_fee"`        // 单笔固定手续费 大于等于0
	FeeRatio             decimal.Decimal `json:"fee_ratio"`               // 手续费比例 大于等于0
	MinAllRechargeAmount decimal.Decimal `json:"min_all_recharge_amount"` // 累计最低提现额 0不限制 会员累计达到该金额后才允许提现
	MaxWithdrawTimes     int             `json:"max_withdraw_times"`      // 同时最高提现笔数 限制会员同时存在的待处理/审核中提现订单数量
}

type WithdrawFeeDeductConfig struct {
	Type        uint32          `json:"type"`         // 减免规则 1-首次提款减免
	DeductRate  decimal.Decimal `json:"deduct_rate"`  // 减免百分比 50 - 50%
	DeductLimit decimal.Decimal `json:"deduct_limit"` // 减免上限 平台币
}

// NegativeProfitAgentAutoAuditConfig 代理负盈利佣金自动审核配置
type NegativeProfitAgentAutoAuditConfig struct {
	Enable    commonv1.Status `json:"enable"`     // 自动审核开关：1-开启，2-关闭
	MinAmount decimal.Decimal `json:"min_amount"` // 单笔自动审核最小佣金金额，包含该值
	MaxAmount decimal.Decimal `json:"max_amount"` // 单笔自动审核最大佣金金额，包含该值
}

// WithdrawPinConfig 提现PIN配置（站点配置 withdraw_pin_config）
type WithdrawPinConfig struct {
	MaxFailCount        int `json:"max_fail_count"`         // 最大失败次数
	FirstLockFailCount  int `json:"first_lock_fail_count"`  // 首次锁定失败次数
	FirstLockDuration   int `json:"first_lock_duration"`    // 首次锁定时间（秒）
	MaxFailLockDuration int `json:"max_fail_lock_duration"` // 最大失败次数/提现锁定时间（小时）
}

// WithDefaults 填充默认配置
func (c WithdrawPinConfig) WithDefaults() WithdrawPinConfig {
	if c.MaxFailCount <= 0 {
		c.MaxFailCount = 5
	}
	if c.FirstLockFailCount <= 0 {
		c.FirstLockFailCount = 3
	}
	if c.FirstLockDuration <= 0 {
		c.FirstLockDuration = 60
	}
	if c.MaxFailLockDuration <= 0 {
		c.MaxFailLockDuration = 24
	}
	return c
}
