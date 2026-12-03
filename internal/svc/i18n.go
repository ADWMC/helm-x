package svc

import "github.com/ADWMC/helm-x/internal/i18n"

// I18nService 让前端切换界面语言，并把它同步给 Go 侧。
//
// 为什么需要：后端也会产出面向用户的文案（自检项、提示词名称/描述、QA、
// 服务消息与错误）。前端切语言时若不通知后端，这些文案仍停在旧语言。
// 前端的 i18n 管静态界面串；这个服务管 Go 侧动态串，两者用同一套 Locale 值。
type I18nService struct {
	s *Services
}

// I18nView 是当前语言与可选语言。
type I18nView struct {
	Locale    string   `json:"locale"`
	Supported []string `json:"supported"`
}

// Get 返回当前语言与全部受支持的语言。
func (v *I18nService) Get() (I18nView, error) {
	sup := i18n.Supported()
	out := make([]string, len(sup))
	for i, l := range sup {
		out[i] = string(l)
	}
	return I18nView{Locale: string(i18n.Get()), Supported: out}, nil
}

// Set 切换 Go 侧的当前语言，返回生效后的语言。
func (v *I18nService) Set(locale string) (string, error) {
	return string(i18n.Set(locale)), nil
}
