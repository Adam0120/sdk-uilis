package requests

type OrderPreRequest struct {
	Uid        string `sign:"uid" valid:"uid" json:"uid"`
	PlatUid    string `sign:"-" valid:"plat_uid" json:"plat_uid,omitempty"`
	AccountId  string `sign:"account_id" valid:"account_id" json:"account_id"`
	Role       string `sign:"role" valid:"role" json:"role"`
	RoleId     string `sign:"role_id" valid:"role_id" json:"role_id"`
	ServerId   string `sign:"server_id" valid:"server_id" json:"server_id"`
	TotalFee   string `sign:"total_fee" valid:"total_fee" json:"total_fee"`
	OutTradeNo string `sign:"out_trade_no" valid:"out_trade_no" json:"out_trade_no"`
	GoodsName  string `sign:"goods_name" valid:"goods_name" json:"goods_name"`
	Body       string `sign:"body" valid:"body" json:"body"`
	NotifyUrl  string `sign:"notify_url" valid:"notify_url" json:"notify_url"`
	ExtraInfo  string `sign:"extra_info" valid:"extra_info" json:"extra_info"`
	OrderSign  string `sign:"-" valid:"order_sign" json:"order_sign"`
	State      string `sign:"state" valid:"state" json:"state"`
	Channel    string `sign:"-" valid:"pay_channel" json:"pay_channel"`
	ExtraInfo2 string `sign:"-" json:"extra_info2"`
}

type OrderPreH5Request struct {
	Uid        string `sign:"uid" valid:"uid" json:"uid"`
	PlatUid    string `sign:"-" valid:"plat_uid" json:"plat_uid,omitempty"`
	AccountId  string `sign:"account_id" valid:"account_id" json:"account_id"`
	Role       string `sign:"role" valid:"role" json:"role"`
	RoleId     string `sign:"role_id" valid:"role_id" json:"role_id"`
	ServerId   string `sign:"server_id" valid:"server_id" json:"server_id"`
	TotalFee   string `sign:"total_fee" valid:"total_fee" json:"total_fee"`
	OutTradeNo string `sign:"out_trade_no" valid:"out_trade_no" json:"out_trade_no"`
	GoodsName  string `sign:"goods_name" valid:"goods_name" json:"goods_name"`
	Body       string `sign:"body" valid:"body" json:"body"`
	NotifyUrl  string `sign:"notify_url" valid:"notify_url" json:"notify_url"`
	ExtraInfo  string `sign:"extra_info" valid:"extra_info" json:"extra_info"`
	OrderSign  string `sign:"-" valid:"order_sign" json:"order_sign"`
	State      string `sign:"state" valid:"state" json:"state"`
	PayChannel string `sign:"-" valid:"pay_channel" json:"pay_channel"`
	Channel    string `sign:"-" valid:"channel" json:"channel"`
	ExtraInfo2 string `sign:"-" json:"extra_info2"`
	Url        string `sign:"-" json:"url"`
}
