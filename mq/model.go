package mq

import (
	"github.com/og-saas/framework/utils/consts"
	commonv1 "github.com/og-saas/proto/pb/common/v1"
)

type UserOperationLogNotify struct {
	UserID          int64                        `json:"user_id"`
	ChannelID       int64                        `json:"channel_id"`
	SiteID          int64                        `json:"site_id"`
	OperationType   commonv1.UserOperationType   `json:"operation_type"`
	BizID           string                       `json:"biz_id"`
	Amount          string                       `json:"amount"`
	CurrencyCode    string                       `json:"currency_code"`
	ActivityID      int64                        `json:"activity_id"`
	Status          commonv1.UserOperationStatus `json:"status"`
	Domain          string                       `json:"domain"`
	IP              string                       `json:"ip"`
	IPCountry       string                       `json:"ip_country"`
	IPProvince      string                       `json:"ip_province"`
	IPCountryCode   string                       `json:"ip_country_code"`
	IPContinentCode string                       `json:"ip_continent_code"`
	IPCity          string                       `json:"ip_city"`
	IPIsp           string                       `json:"ip_isp"`
	IsProxy         commonv1.Status              `json:"is_proxy"`
	DeviceID        string                       `json:"device_id"`
	DeviceType      string                       `json:"device_type"`
	DeviceEndpoint  string                       `json:"device_endpoint"`
	DeviceOS        string                       `json:"device_os"`
	OSVersion       string                       `json:"os_version"`
	AppVersion      string                       `json:"app_version"`
	Timezone        string                       `json:"timezone"`
	UserAgent       string                       `json:"user_agent"`
	Language        string                       `json:"language"`
	ExtraInfo       []byte                       `json:"extra_info"`
	Remark          string                       `json:"remark"`
	OperatedAt      int64                        `json:"operated_at"`
}

// UserWalletTransferNotify 用户钱包交易通知
type UserWalletTransferNotify struct {
	UserId          int64  `json:"user_id,omitempty"`          // 用户ID
	SiteId          int64  `json:"site_id,omitempty"`          // 站点ID
	ChannelId       int64  `json:"channel_id,omitempty"`       // 渠道ID
	TradeTime       int64  `json:"trade_time,omitempty"`       // 交易时间（毫秒级时间戳）
	Username        string `json:"username,omitempty"`         // 用户账号
	OrderNo         string `json:"order_no,omitempty"`         // 订单号
	CurrencyCode    string `json:"currency_code,omitempty"`    // 币种编码
	WalletType      int32  `json:"wallet_type,omitempty"`      // 账变钱包
	Category        int32  `json:"category,omitempty"`         // 账变大类
	SubCategory     int32  `json:"sub_category,omitempty"`     // 账变小类
	Amount          string `json:"amount,omitempty"`           // 变动金额
	BalancePrevious string `json:"balance_previous,omitempty"` // 变动前余额, 单位:微
	BalanceAfter    string `json:"balance_after,omitempty"`    // 变动后余额, 单位:微
	Remark          string `json:"remark,omitempty"`           // 备注
	Operator        string `json:"operator,omitempty"`         // 操作人
	RelatedId       int64  `json:"related_id,omitempty"`       // 关联ID，如游戏ID，商品ID，活动ID
	TransactionId   int64  `json:"transaction_id,omitempty"`   // 主键 id
}

// GameBetRecordNotify 游戏下注记录通知
type GameBetRecordNotify struct {
	RecordNo            string `json:"record_no,omitempty"`              // 记录号
	UserId              int64  `json:"user_id,omitempty"`                // 用户 id
	Username            string `json:"username,omitempty"`               // 用户名
	GameId              int64  `json:"game_id,omitempty"`                // 游戏 id
	ThirdGameCategoryId int64  `json:"third_game_category_id,omitempty"` // 三方游戏分类 id
	GameCategoryId      int64  `json:"game_category_id,omitempty"`       // 游戏分类 id
	ThirdPlatformId     int64  `json:"third_platform_id,omitempty"`      // 三方厂商 id
	GamePlatformId      int64  `json:"game_platform_id,omitempty"`       // 厂商 id
	CurrencyCode        string `json:"currency_code,omitempty"`          // 币种
	RoundId             string `json:"round_id,omitempty"`               // 牌局 id
	BetAmount           string `json:"bet_amount,omitempty"`             // 投注金额
	CancelBetAmount     string `json:"cancel_bet_amount,omitempty"`      // 取消投注金额
	SettleAmount        string `json:"settle_amount,omitempty"`          // 结算金额
	CancelSettleAmount  string `json:"cancel_settle_amount,omitempty"`   // 取消结算金额
	BetStatus           int32  `json:"bet_status,omitempty"`             // 下注状态 1=未结算，2=已结算，3=已撤单
	BetAt               int64  `json:"bet_at,omitempty"`                 // 下注时间
	SettledAt           int64  `json:"settled_at,omitempty"`             // 结算时间
	SiteId              int64  `json:"site_id,omitempty"`                // 站点 id

	ValidBetAmount    string         `json:"valid_bet_amount,omitempty"`    // 有效投注金额
	ValidPtbAmount    consts.PtbCoin `json:"valid_ptb_amount,omitempty"`    // 有效投注平台币(有效投注金额换算出来的)
	UserWinAmount     consts.PtbCoin `json:"user_win_amount,omitempty"`     // 玩家输赢金额 赢为正 输为负
	BetPtbAmount      consts.PtbCoin `json:"bet_ptb_amount,omitempty"`      // 实际投注金额（平台币） BetAmount - CancelBetAmount
	ValidSettleAmount consts.PtbCoin `json:"valid_settle_amount,omitempty"` // 实际结算金额（平台币） SettleAmount - CancelSettleAmount

	RecordId     int64  `json:"record_id,omitempty"`     // 投注记录表主键id
	ConvertRatio string `json:"convert_ratio,omitempty"` // 转换比例
	FeeRate string `json:"fee_rate"` // 厂商服务费率
}

// RechargeOrderNotify 充值订单通知
type RechargeOrderNotify struct {
	UserId                int64                     `json:"user_id,omitempty"`                  // 用户 ID
	OrderNo               string                    `json:"order_no,omitempty"`                 // 订单编号
	ThirdOrderNo          string                    `json:"third_order_no,omitempty"`           // 三方订单号
	Username              string                    `json:"username,omitempty"`                 // 用户名
	CurrencyCode          string                    `json:"currency_code,omitempty"`            // 币种
	RechargeAmount        string                    `json:"recharge_amount,omitempty"`          // 充值金额
	FeeAmount             string                    `json:"fee_amount,omitempty"`               // 手续费金额
	GiftAmount            string                    `json:"gift_amount,omitempty"`              // 赠送金额
	ActualAmount          string                    `json:"actual_amount,omitempty"`            // 实际到账金额
	Phone                 string                    `json:"phone,omitempty"`                    // 手机号
	RealName              string                    `json:"real_name,omitempty"`                // 真实姓名
	OrderStatus           int32                     `json:"order_status,omitempty"`             // 订单状态
	FailReason            string                    `json:"fail_reason,omitempty"`              // 失败原因
	SitePaymentPlatformId int64                     `json:"site_payment_platform_id,omitempty"` // 站点三方支付平台 ID
	PaymentPlatformCode   string                    `json:"payment_platform_code,omitempty"`    // 支付平台编码
	SitePaymentChannelId  int64                     `json:"site_payment_channel_id,omitempty"`  // 站点三方支付通道 ID
	PaymentChannelCode    string                    `json:"payment_channel_code,omitempty"`     // 通道编码
	PaymentTypeCode       string                    `json:"payment_type_code,omitempty"`        // 支付类型编码
	SuccessTime           int64                     `json:"success_time,omitempty"`             // 订单成功时间
	FailTime              int64                     `json:"fail_time,omitempty"`                // 订单失败时间
	Remark                string                    `json:"remark,omitempty"`                   // 备注
	SiteId                int64                     `json:"site_id,omitempty"`                  // 站点 ID
	FirstSign             bool                      `json:"first_sign,omitempty"`               // 是否首充
	RechargePtbAmount     consts.PtbCoin            `json:"valid_ptb_amount,omitempty"`         // 充值金额平台币(充值金额换算出来的)
	ConvertRatio          string                    `json:"convert_ratio,omitempty"`            // 转换比例
	TargetType            consts.RechargeTargetType `json:"target_type,omitempty"`              // 充值目标类型 1-活动
	TargetId              []string                  `json:"target_id,omitempty"`                // 充值目标ID列表
}

type AgentLevelGrowthNotify struct {
	UserId                   int64          `json:"user_id"`                               // 用户 ID
	GrowthType               int32          `json:"growth_type"`                           // 成长类型 1-充值 2-投注 3-登录
	RechargePtbAmount        consts.PtbCoin `json:"recharge_ptb_amount,omitempty"`         // 充值金额平台币(充值金额换算出来的) 有效 代理总计
	BetPtbAmount             consts.PtbCoin `json:"bet_ptb_amount,omitempty"`              // 投注金额平台币(投注金额换算出来的) 有效 代理总计
	CurrentRechargePtbAmount consts.PtbCoin `json:"current_recharge_ptb_amount,omitempty"` // 充值金额平台币(充值金额换算出来的) 有效 当次
	CurrentBetPtbAmount      consts.PtbCoin `json:"current_bet_ptb_amount,omitempty"`      // 投注金额平台币(投注金额换算出来的) 有效 当次
	ContinueLoginDay         int64          `json:"continue_login_day,omitempty"`          // 连续登录天数
	LoginDay                 int64          `json:"login_day,omitempty"`                   // 累计登录天数
	SiteId                   int64          `json:"site_id"`                               // 站点 ID
	LabelNo                  string         `json:"label_no"`                              // 消息标识
	DataTime                 int64          `json:"data_time,omitempty"`                   // 数据时间
}

type AgentBetRebatNotify struct {
	SiteId         int64  `json:"site_id"`                    // 站点 ID
	UserId         int64  `json:"user_id,omitempty"`          // 用户 ID
	RecordNo       string `json:"record_no,omitempty"`        // 记录号
	RecordId       int64  `json:"record_id,omitempty"`        // 投注记录表主键id
	BetPtbAmount   string `json:"bet_ptb_amount,omitempty"`   // 投注金额（平台币）
	ValidPtbAmount string `json:"valid_ptb_amount,omitempty"` // 有效投注平台币(有效投注金额换算出来的)
	UserWinAmount  string `json:"user_win_amount,omitempty"`  // 玩家输赢金额 赢为正 输为负
	BetAt          int64  `json:"bet_at,omitempty"`           // 下注时间
	SettledAt      int64  `json:"settled_at,omitempty"`       // 结算时间
	GameCategoryId int64  `json:"game_category_id,omitempty"` // 游戏分类 id
	CurrencyCode   string `json:"currency_code,omitempty"`    // 币种
	ConvertRatio   string `json:"convert_ratio,omitempty"`    // 转换比例
	GameId         int64  `json:"game_id,omitempty"`          // 游戏id
	GamePlatformId int64  `json:"game_platform_id,omitempty"` // 游戏平台id
	FeeRate string `json:"fee_rate"` // 厂商服务费率
}

// UserRegisterNotify 用户注册通知
type UserRegisterNotify struct {
	SiteID         int64             `json:"site_id"`         // 站点id
	ChannelID      int64             `json:"channel_id"`      // 渠道id
	UserID         int64             `json:"user_id"`         // 用户id
	IP             string            `json:"ip"`              // 注册ip
	Domain         string            `json:"domain"`          // 注册域名
	DeviceID       string            `json:"device_id"`       // 设备id
	DeviceEndpoint string            `json:"device_endpoint"` // 设备终端 APP H5 PC
	DeviceType     consts.DeviceType `json:"device_type"`     // 设备类型
	RegisterType   int64             `json:"register_type"`   // 注册方式
	SourceTarget   int64             `json:"source_target"`   // 注册来源 1-活动 2-游戏 3-代理推广
	SourceID       int64             `json:"source_id"`       // 注册来源id
	CountryCode    string            `json:"country_code"`    // 国家码
	RegisterAt     int64             `json:"register_at"`     // 注册时间
	TimeZone       string            `json:"time_zone"`       // 时区
}

// WithdrawOrderCreateNotify 发起提现通知
type WithdrawOrderCreateNotify struct {
	OrderId        int64  `json:"order_id,omitempty"`        // 订单ID 主键
	UserId         int64  `json:"user_id,omitempty"`         // 用户ID
	SiteId         int64  `json:"site_id,omitempty"`         // 站点ID
	OrderNo        string `json:"order_no,omitempty"`        // 订单编号
	CurrencyCode   string `json:"currency_code,omitempty"`   // 币种
	WithdrawAmount string `json:"withdraw_amount,omitempty"` // 提现金额
	ActualAmount   string `json:"actual_amount,omitempty"`   // 实际到账金额 = 提现金额 - 手续费金额
	AccountId      int64  `json:"account_id,omitempty"`      // 提现账号ID
	OrderStatus    int32  `json:"order_status,omitempty"`    // 提现订单状态 1-待审核 2-审核驳回 3-待出款/审核通过 4-出款成功 5-出款失败 6-出款已取消 7-提现失败
	ShowStatus     int32  `json:"show_status,omitempty"`     // C端展示状态 1-处理中 2-已到账 3-失败 4-已取消
}

// UserRiskMonitorNotify 用户行为风控监控通知
type UserRiskMonitorNotify struct {
	SiteID     int64                 `json:"site_id"`     // 站点ID
	UserID     int64                 `json:"user_id"`     // 用户ID
	Behavior   int32                 `json:"behavior"`    // 风控行为 1=注册 2=登录 3=提现 4=在线 5=奖励 6=管理员操作
	IP         string                `json:"ip"`          // 用户IP
	DeviceID   string                `json:"device_id"`   // 设备ID
	Username   string                `json:"username"`    // 用户名
	BehaviorAt int64                 `json:"behavior_at"` // 行为发生时间
	RuleType   commonv1.RiskRuleType `json:"rule_type"`   // 风控规则类型
	Amount     consts.PtbCoin        `json:"amount"`      // 平台币金额(提现)
}

// UserVipLevelChangeNotify VIP等级变化通知
type UserVipLevelChangeNotify struct {
	UserId   int64 `json:"user_id,omitempty"`   // 用户ID
	SiteId   int64 `json:"site_id,omitempty"`   // 站点ID
	VipLevel int32 `json:"vip_level,omitempty"` // 变化后VIP等级
	EventAt  int64 `json:"event_at,omitempty"`  // 事件时间
	OldLevel int32 `json:"old_level,omitempty"` // 变化前VIP等级
}

// JackpotMatchRankNotify 锦标赛达成指定名次通知
type JackpotMatchRankNotify struct {
	UserId     int64 `json:"user_id,omitempty"`     // 用户ID
	SiteId     int64 `json:"site_id,omitempty"`     // 站点ID
	ActivityId int64 `json:"activity_id,omitempty"` // 活动id
	Rank       int32 `json:"rank,omitempty"`        // 名次
	EventAt    int64 `json:"event_at,omitempty"`    // 事件时间
}

// UserPageLoginNotify 登录指定页面通知
type UserPageLoginNotify struct {
	UserId   int64  `json:"user_id,omitempty"`   // 用户ID
	SiteId   int64  `json:"site_id,omitempty"`   // 站点ID
	PageUrl  string `json:"page_url,omitempty"`  // 页面URL
	DeviceId string `json:"device_id,omitempty"` // 设备ID
	EventAt  int64  `json:"event_at,omitempty"`  // 事件时间
}

// UserActivityCompleteNotify 指定活动全部完成通知
type UserActivityCompleteNotify struct {
	UserId     int64 `json:"user_id,omitempty"`     // 用户ID
	SiteId     int64 `json:"site_id,omitempty"`     // 站点ID
	ActivityId int64 `json:"activity_id,omitempty"` // 活动ID
	EventAt    int64 `json:"event_at,omitempty"`    // 事件时间
}

// UserBankruptNotify  用户破产事件通知
type UserBankruptNotify struct {
	UserId  int64 `json:"user_id,omitempty"`  // 用户ID
	SiteId  int64 `json:"site_id,omitempty"`  // 站点ID
	EventAt int64 `json:"event_at,omitempty"` // 事件时间
}

// SiteMsgVipNotify VIP消息通知
type SiteMsgVipNotify struct {
	UserId       int64   `json:"user_id,omitempty"`       // 用户ID
	SiteId       int64   `json:"site_id,omitempty"`       // 站点ID
	NotifyType   int32   `json:"notify_type,omitempty"`   // 通知类型 1=升级 2=奖励创建 3=奖励发放
	VipLevel     int32   `json:"vip_level,omitempty"`     // 当前/新VIP等级
	OldVipLevel  int32   `json:"old_vip_level,omitempty"` // 原VIP等级（升级时）
	RewardIds    []int64 `json:"reward_ids,omitempty"`    // 奖励ID列表
	RewardAmount string  `json:"reward_amount,omitempty"` // 奖励金额
	CurrencyCode string  `json:"currency_code,omitempty"` // 币种
	TriggerTime  int64   `json:"trigger_time,omitempty"`  // 触发时间
	ExpireTime   int64   `json:"expire_time,omitempty"`   // 过期时间 奖励可领取场景
}

// SiteMsgActivityRewardNotify 活动奖励消息通知
type SiteMsgActivityRewardNotify struct {
	UserId       int64   `json:"user_id,omitempty"`       // 用户ID
	SiteId       int64   `json:"site_id,omitempty"`       // 站点ID
	ActivityId   int64   `json:"activity_id,omitempty"`   // 活动ID
	NotifyType   int32   `json:"notify_type,omitempty"`   // 通知类型 1=可领取 2=发放成功
	RewardIds    []int64 `json:"reward_ids,omitempty"`    // 奖励ID列表
	RewardAmount string  `json:"reward_amount,omitempty"` // 奖励金额
	CurrencyCode string  `json:"currency_code,omitempty"` // 币种
	TriggerTime  int64   `json:"trigger_time,omitempty"`  // 触发时间
	ExpireTime   int64   `json:"expire_time,omitempty"`   // 过期时间 奖励可领取场景
	TotalCycle   int64   `json:"total_cycle,omitempty"`   // 总周期数 锦标赛活动
	CycleNum     int32   `json:"cycle_num,omitempty"`     // 当前周期数 锦标赛活动
}

// JackpotActivityScoreNotify 活动Jackpot触发通知
type JackpotActivityScoreNotify struct {
	SiteId      int64 `json:"site_id,omitempty"`      // 站点ID
	ActivityId  int64 `json:"activity_id,omitempty"`  // 活动ID
	TotalCycle  int64 `json:"total_cycle,omitempty"`  // 总周期数
	CycleNum    int32 `json:"cycle_num,omitempty"`    // 当前周期数
	UserId      int64 `json:"user_id,omitempty"`      // 用户ID
	StartAt     int64 `json:"start_at,omitempty"`     // 开始时间
	EndAt       int64 `json:"end_at,omitempty"`       // 结束时间
	Mode        int32 `json:"mode,omitempty"`         // 模式 1=投注 2=充值 3=投注+充值
	Score       int32 `json:"score,omitempty"`        // 积分
	TriggerTime int64 `json:"trigger_time,omitempty"` // 触发时间
}

// SiteMsgActivityScheduleNotify 活动定时调度通知（开始通知/结束前提醒）
type SiteMsgActivityScheduleNotify struct {
	ActivityId int64 `json:"activity_id,omitempty"` // 活动ID
	SiteId     int64 `json:"site_id,omitempty"`     // 站点ID
	NotifyType int32 `json:"notify_type,omitempty"` // 通知类型 1=开始 2=结束前提醒
	StartTime  int64 `json:"start_time,omitempty"`  // 活动开始时间
	EndTime    int64 `json:"end_time,omitempty"`    // 活动结束时间
}

// WithdrawAuditNotify 提现审核结果通知
type WithdrawAuditNotify struct {
	OrderId      int64  `json:"order_id,omitempty"`      // 订单ID
	UserId       int64  `json:"user_id,omitempty"`       // 用户ID
	SiteId       int64  `json:"site_id,omitempty"`       // 站点ID
	OrderNo      string `json:"order_no,omitempty"`      // 订单编号
	AuditStatus  int32  `json:"audit_status,omitempty"`  // 审核状态 1=通过 2=拒绝
	Amount       string `json:"amount,omitempty"`        // 提现金额
	CurrencyCode string `json:"currency_code,omitempty"` // 币种
	FailReason   string `json:"fail_reason,omitempty"`   // 拒绝原因
	TriggerTime  int64  `json:"trigger_time,omitempty"`  // 触发时间
}

// SiteMsgRechargeFailNotify 充值失败通知
type SiteMsgRechargeFailNotify struct {
	OrderId      int64  `json:"order_id,omitempty"`      // 订单ID
	UserId       int64  `json:"user_id,omitempty"`       // 用户ID
	SiteId       int64  `json:"site_id,omitempty"`       // 站点ID
	OrderNo      string `json:"order_no,omitempty"`      // 订单编号
	Amount       string `json:"amount,omitempty"`        // 充值金额
	CurrencyCode string `json:"currency_code,omitempty"` // 币种
	FailReason   string `json:"fail_reason,omitempty"`   // 失败原因
	TriggerTime  int64  `json:"trigger_time,omitempty"`  // 触发时间
}

// WithdrawOrderNotify 提现订单回调通知（出款成功/失败）
type WithdrawOrderNotify struct {
	UserId                 int64          `json:"user_id,omitempty"`                  // 用户 ID
	OrderNo                string         `json:"order_no,omitempty"`                 // 订单编号
	SubOrderNo             string         `json:"sub_order_no,omitempty"`             // 子订单号
	ThirdOrderNo           string         `json:"third_order_no,omitempty"`           // 三方订单号
	Username               string         `json:"username,omitempty"`                 // 用户名
	CurrencyCode           string         `json:"currency_code,omitempty"`            // 币种
	WithdrawAmount         string         `json:"withdraw_amount,omitempty"`          // 提现金额
	FeeAmount              string         `json:"fee_amount,omitempty"`               // 手续费金额
	ActualAmount           string         `json:"actual_amount,omitempty"`            // 实际到账金额
	Phone                  string         `json:"phone,omitempty"`                    // 手机号
	RealName               string         `json:"real_name,omitempty"`                // 真实姓名
	OrderStatus            int32          `json:"order_status,omitempty"`             // 订单状态
	FailReason             string         `json:"fail_reason,omitempty"`              // 失败原因
	SitePaymentPlatformId  int64          `json:"site_payment_platform_id,omitempty"` // 站点三方支付平台 ID
	PaymentPlatformCode    string         `json:"payment_platform_code,omitempty"`    // 支付平台编码
	SitePaymentChannelId   int64          `json:"site_payment_channel_id,omitempty"`  // 站点三方支付通道 ID
	PaymentChannelCode     string         `json:"payment_channel_code,omitempty"`     // 通道编码
	PaymentTypeCode        string         `json:"payment_type_code,omitempty"`        // 支付类型编码
	SuccessTime            int64          `json:"success_time,omitempty"`             // 订单成功时间
	FailTime               int64          `json:"fail_time,omitempty"`                // 订单失败时间
	Remark                 string         `json:"remark,omitempty"`                   // 备注
	SiteId                 int64          `json:"site_id,omitempty"`                  // 站点 ID
	AccountId              int64          `json:"account_id,omitempty"`               // 提现账号ID
	WithdrawPtbAmount      consts.PtbCoin `json:"withdraw_ptb_amount,omitempty"`      // 提现金额平台币(提现金额换算出来的)
	ConvertRatio           string         `json:"convert_ratio,omitempty"`            // 转换比例
	WithdrawableBalance    string         `json:"withdrawable_balance,omitempty"`     // 可提现余额
	WithdrawablePtbBalance consts.PtbCoin `json:"withdrawable_ptb_balance,omitempty"` // 可提现余额平台币
}

// UserJourneyActionNotify 用户旅程动作通知
type UserJourneyActionNotify struct {
	SiteId     int64                    `json:"site_id,omitempty"`     // 站点ID
	UserId     int64                    `json:"user_id,omitempty"`     // 用户ID
	JourneyId  int64                    `json:"journey_id,omitempty"`  // 旅程id
	ActionType consts.JourneyActionType `json:"action_type,omitempty"` // 动作类型 1弹窗,2toast,3push,4站内信,5悬浮图标,6tips,7banner,8活动,9奖励
	ContentId  int64                    `json:"content_id,omitempty"`  // 对应类型的表主键
	Params     any                      `json:"params,omitempty"`      // 额外参数配置 case ActionType=9  JourneyRewardParams
	StartTime  int64                    `json:"start_time,omitempty"`  // 开始时间
	EndTime    int64                    `json:"end_time,omitempty"`    // 结束时间
	Step       int64                    `json:"step,omitempty"`        // 第几阶段
}

// WebsocketOnlineNotify websocket上线通知
type WebsocketOnlineNotify struct {
	UserId       int64  `json:"user_id,omitempty"`       // 用户ID
	SiteId       int64  `json:"site_id,omitempty"`       // 站点ID
	DeviceId     string `json:"device_id,omitempty"`     // 设备ID
	Endpoint     string `json:"endpoint,omitempty"`      // 终端类型 APP H5 PC
	ConnectTimes int32  `json:"connect_times,omitempty"` // 连接次数
	EventAt      int64  `json:"event_at,omitempty"`      // 事件时间 (这里直接使用的java callback的 单位毫秒)
}

// ReportRecordNotify 上报记录
type ReportRecordNotify struct {
	SiteId         int64               `json:"site_id,omitempty"`                             // 站点ID
	ChannelId      int64               `json:"channel_id,omitempty"`                          // 渠道ID
	Domain         string              `json:"domain,omitempty"`                              // 域名
	Ip             string              `json:"ip,omitempty"`                                  // IP地址
	DeviceId       string              `json:"device_id,omitempty"`                           // 设备ID
	DeviceType     consts.DeviceType   `gorm:"column:device_type" json:"device_type"`         // 设备类型
	DeviceEndpoint consts.EndpointType `gorm:"column:device_endpoint" json:"device_endpoint"` // 终端信息
	DeviceOs       string              `gorm:"column:device_os" json:"device_os"`             // 设备操作系统
	AppVersion     string              `json:"app_version,omitempty"`                         // 版本号
	Timezone       string              `json:"timezone,omitempty"`                            // 时区
	Language       string              `json:"language,omitempty"`                            // 语言
	Events         []*ReportEvent      `json:"events"`                                        // 事件列表
}

type ReportEvent struct {
	Type    consts.ReportEventType `json:"type"`    // 事件类型: 1-应用访问量，2-首页访问量，3-APP下载量
	Content string                 `json:"content"` // 事件内容（可以是数量、结构化的对象数据）
	Time    int64                  `json:"time"`    // 事件时间（时间戳，秒级）
}

// RewardUnclaimedNotify 奖励未领取通知
type RewardUnclaimedNotify struct {
	SiteId      int64 `json:"site_id,omitempty"`      // 站点ID
	UserId      int64 `json:"user_id,omitempty"`      // 用户ID
	RewardId    int64 `json:"reward_id,omitempty"`    // 奖励ID
	Category    int32 `json:"category,omitempty"`     // 分类: 1-活动奖励, 2-代理奖励, 3-VIP奖励
	CategorySub int32 `json:"category_sub,omitempty"` // 子类: 101-注册活动奖励, 102-首充活动奖励, 103-累充活动奖励, 104-单充活动奖励, 201-代理邀请奖励, 202-代理佣金直属, 203-代理佣金非直属, 301-VIP升级礼金, 302-VIP周度俸禄, 303-VIP月度俸禄, 304-VIP流水返利, 305-VIP亏损返还, 306-VIP救济金, 307-VIP每日打码任务, 308-VIP每周打码任务, 309-VIP每日充值任务, 310-VIP每周充值任务, 401-充值红利
	ExpireAt    int64 `json:"expire_at,omitempty"`    // 过期时间
	CreatedAt   int64 `json:"created_at,omitempty"`   // 创建时间
}

// UserCompleteInfoNotify SaaS用户完善信息通知
type UserCompleteInfoNotify struct {
	SiteId    int64               `json:"site_id,omitempty"`    // 站点ID
	UserId    int64               `json:"user_id,omitempty"`    // 用户ID
	BindType  consts.UserBindType `json:"bind_type,omitempty"`  // 绑定类型 1=绑定手机号 2=绑定邮箱 3=绑定提现方式
	BindValue string              `json:"bind_value,omitempty"` // 绑定内容（手机号/邮箱/提现方式）
	EventAt   int64               `json:"event_at,omitempty"`   // 事件时间
}

// UserAgentEventNotify 用户代理事件通知
type UserAgentEventNotify struct {
	UserId      int64 `json:"user_id,omitempty"`       // 用户ID
	SiteId      int64 `json:"site_id,omitempty"`       // 站点ID
	IsTopAgent  bool  `json:"is_top_agent,omitempty"`  // 是否顶级代理
	ChildUserId int64 `json:"child_user_id,omitempty"` // 下级用户ID
	EventAt     int64 `json:"event_at,omitempty"`      // 事件时间
}

// UserWithdrawableBalanceChangeNotify 用户可提现余额变动事件通知
type UserWithdrawableBalanceChangeNotify struct {
	UserId              int64  `json:"user_id,omitempty"`              // 用户ID
	SiteId              int64  `json:"site_id,omitempty"`              // 站点ID
	WithdrawableBalance string `json:"withdrawable_balance,omitempty"` // 可提现余额
	EventAt             int64  `json:"event_at,omitempty"`             // 事件时间
}
