package verifycode

type Store interface {
	// 保存验证码
	Set(id string, value string) bool
	// 检查验证码
	Verify(id, answer string) bool
}
