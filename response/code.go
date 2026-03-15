package response

const (
	// 通用 code码
	RequestOk                 = 0
	RequestErrMsg             = 9
	NotInit                   = -101
	UserAgentErr              = -102
	ParamsErr                 = -400
	ValidErr                  = -401
	RequestNotExist           = -404
	ServerMaintenance         = -444
	ServerErr                 = -500
	ServerApiErr              = -502
	ApiLimitErr               = -503
	TouristRegistrationClosed = -900
	RequestJsonErr            = -10001

	UserNotLogin   = 1001
	UserIsLogOff   = 1002
	UserIsBan      = 1003
	PhoneCodeErr   = 1004
	RealAuthErr    = 1005
	RealMaxIdCount = 1006

	AppKeyNotExist         = 2000
	ServerNetWorkErr       = 2001
	InvalidToken           = 2002
	InvalidApiSign         = 2003
	TouristsRechargeClosed = 2007
	ServerTimeErr          = 2008
	RepeatedReporting      = 2009

	UserNoLogin        = 3001
	UserLogoutErr      = 3003
	UserLoginDeviceErr = 3004

	//订单相关
	CreateOrderFailed = 7000
	OrderSignErr      = 7001
	OrderExpTime      = 7002
	OrderNotExist     = 7004
	OrderOrUidErr     = 7005
	PaymentFailed     = 7007
	PayNotifyFailed   = 7009
	PayLimitBan       = 7010
	PayChannelErr     = 7011

	Fusing          = 60005
	CurrentLimiting = 60006
	//账户相关
	ClosedLogin    = 91001
	ClosedRegister = 91002

	AccountPassErr = 500003
	TooManyPass    = 500004
	NameIllegal    = 500005
	NameIsExist    = 500006
	EmailIllegal   = 500007
	EmailIsExist   = 500008
	PhoneIllegal   = 500009
	PhoneIsExist   = 500010
	SendCodeErr    = 500011
	PassUnsafe     = 500012
	SendCodeMax    = 500013
	PassIdOld      = 500014
	PasswordErr    = 500015

	UnknownErr = 900001
)

var messageMap = map[int]string{
	RequestOk:                 "请求成功",
	RequestErrMsg:             "请求失败",
	NotInit:                   "未初始化",
	UserAgentErr:              "UserAgent错误",
	ParamsErr:                 "参数错误",
	ValidErr:                  "参数校验失败",
	RequestNotExist:           "请求数据不存在",
	ServerMaintenance:         "服务器维护中",
	ServerErr:                 "服务器错误",
	ServerApiErr:              "服务器API错误",
	ApiLimitErr:               "请求过快，请稍后再试",
	TouristRegistrationClosed: "游客注册已关闭",
	RequestJsonErr:            "请求JSON格式错误",

	UserNotLogin:   "用户未登录",
	UserIsLogOff:   "用户正在注销",
	UserIsBan:      "用户被禁用",
	PhoneCodeErr:   "手机验证码错误",
	RealAuthErr:    "身份验证失败",
	RealMaxIdCount: "实名认证超过最大次数",

	AppKeyNotExist:         "AppKey不存在",
	ServerNetWorkErr:       "服务器网络错误",
	InvalidToken:           "无效的Token",
	InvalidApiSign:         "无效的API签名",
	TouristsRechargeClosed: "游客充值已关闭",
	ServerTimeErr:          "服务器时间与sdk服务器时间不一致！",
	RepeatedReporting:      "数据已经存在，请勿重复上报！",

	UserNoLogin:        "用户未登录",
	UserLogoutErr:      "用户注销失败",
	UserLoginDeviceErr: "风险设备，请重新登录",

	CreateOrderFailed: "创建订单失败",
	OrderSignErr:      "订单签名错误",
	OrderExpTime:      "订单已过期",
	OrderNotExist:     "订单不存在",
	OrderOrUidErr:     "订单或用户错误",
	PaymentFailed:     "支付失败",
	PayNotifyFailed:   "服务器通讯失败",
	PayLimitBan:       "当前账号异常，已封禁充值，如有疑问，请联系客服",
	PayChannelErr:     "支付渠道变更，请重新下单",

	Fusing:          "系统繁忙",
	CurrentLimiting: "当前限制",

	ClosedLogin:    "登录已关闭",
	ClosedRegister: "注册已关闭",

	AccountPassErr: "账号或密码错误",
	TooManyPass:    "密码错误次数过多",
	NameIllegal:    "输入不合法",
	NameIsExist:    "用户名已存在",
	EmailIllegal:   "邮箱不合法",
	EmailIsExist:   "邮箱已存在",
	PhoneIllegal:   "手机号不合法",
	PhoneIsExist:   "手机号已存在",
	SendCodeErr:    "发送验证码失败",
	PassUnsafe:     "密码不安全",
	SendCodeMax:    "发送验证码次数过多",
	PassIdOld:      "密码与原密码相同",
	PasswordErr:    "原密码不正确",

	UnknownErr: "未知错误",
}

func StatusText(code int) string {
	if msg, ok := messageMap[code]; ok {
		return msg
	}
	return "fill!"
}
