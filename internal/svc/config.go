package svc

import (
	"fmt"
	"github.com/ADWMC/helm-x/internal/i18n"

	"github.com/ADWMC/helm-x/internal/codexcfg"
	"github.com/ADWMC/helm-x/internal/config"
)

// ConfigService 暴露 codex 配置的读状态与危险操作。
type ConfigService struct {
	s *Services
}

// State 返回 codex 配置状态。
func (c *ConfigService) State() (CodexState, error) {
	_, cs, _ := c.s.statusSnapshot()
	return cs, nil
}

// ConfigDiff 描述一次将要发生的修改，供危险操作确认弹窗展示。
//
// 对应 DESIGN.md §3.1：必须告诉用户"改哪个文件、改什么、怎么撤销"。
type ConfigDiff struct {
	TargetFile string `json:"targetFile"`
	Key        string `json:"key"`
	OldValue   string `json:"oldValue"`
	NewValue   string `json:"newValue"`
	BackupPath string `json:"backupPath"`
	UndoHint   string `json:"undoHint"`
}

// Preview 计算 apply 会带来什么变化，但不写入。
func (c *ConfigService) Preview() ([]ConfigDiff, error) {
	h, ok := c.s.rt.Home()
	if !ok {
		return nil, fmt.Errorf("%s", i18n.T("svc.config.no_dir"))
	}
	probe, err := h.Probe()
	if err != nil {
		return nil, err
	}
	out := []ConfigDiff{{
		TargetFile: h.ConfigPath(),
		Key:        fmt.Sprintf("[model_providers.%s].base_url", probe.Name),
		OldValue:   probe.BaseURL,
		NewValue:   c.s.rt.Store.ProxyBaseURL(),
		BackupPath: h.ProxyBakPath(),
		UndoHint:   i18n.T("svc.config.undo_restore"),
	}}
	for _, kv := range codexcfg.ContextDefaultKeys {
		out = append(out, ConfigDiff{
			TargetFile: h.ConfigPath(),
			Key:        kv.Key,
			OldValue:   i18n.T("svc.config.reading"),
			NewValue:   kv.Val,
			BackupPath: h.BakPath(),
			UndoHint:   i18n.T("svc.config.undo_remove"),
		})
	}
	return out, nil
}

// ApplyResult 是 apply / remove 的结果。
type ApplyResult struct {
	OK      bool     `json:"ok"`
	Changed []string `json:"changed"`
	Message string   `json:"message"`
}

// Apply 注入配置。
func (c *ConfigService) Apply() (ApplyResult, error) {
	h, ok := c.s.rt.Home()
	if !ok {
		return ApplyResult{}, fmt.Errorf("%s", i18n.T("svc.config.no_dir"))
	}
	res, err := h.Apply(codexcfg.ApplyOptions{ProxyAddr: c.s.rt.Store.ProxyBaseURL()})
	if err != nil {
		return ApplyResult{OK: false, Message: err.Error()}, err
	}

	changed := []string{}
	if res.NewBaseURL != "" {
		changed = append(changed, fmt.Sprintf(i18n.T("svc.config.changed_base"), res.NewBaseURL))
	}
	for _, k := range res.InjectedKey {
		changed = append(changed, fmt.Sprintf(i18n.T("svc.config.changed_inject"), k))
	}
	if len(changed) == 0 {
		changed = append(changed, i18n.T("svc.config.unchanged"))
	}
	if res.BackupMade {
		changed = append(changed, fmt.Sprintf(i18n.T("svc.config.backed_up"), res.BackupPath))
	}

	c.s.rt.Logger.Info(i18n.T("svc.config.injected_log"), changed)
	c.s.emit(EventConfigChg, nil)
	return ApplyResult{OK: true, Changed: changed, Message: i18n.T("svc.config.inject_done")}, nil
}

// Remove 还原并清理注入。
func (c *ConfigService) Remove() (ApplyResult, error) {
	h, ok := c.s.rt.Home()
	if !ok {
		return ApplyResult{}, fmt.Errorf("%s", i18n.T("svc.config.no_dir"))
	}
	res, err := h.Remove(codexcfg.RemoveOptions{})
	if err != nil {
		return ApplyResult{OK: false, Message: err.Error()}, err
	}
	if res.NothingToDo {
		return ApplyResult{OK: true, Message: i18n.T("svc.config.no_backup")}, nil
	}

	c.s.rt.Logger.Info("%s", i18n.T("svc.config.remove_done"))
	c.s.emit(EventConfigChg, nil)
	return ApplyResult{OK: true, Changed: []string{i18n.T("svc.config.changed_restored")}, Message: i18n.T("svc.config.remove_done")}, nil
}

// RestoreProxy 只还原 base_url（保留注入）。
func (c *ConfigService) RestoreProxy() (ApplyResult, error) {
	h, ok := c.s.rt.Home()
	if !ok {
		return ApplyResult{}, fmt.Errorf("%s", i18n.T("svc.config.no_dir"))
	}
	port, _ := listenPortOf(c.s.rt.Store.ListenAddress())
	done, err := h.RestoreProxyOn(port)
	if err != nil {
		return ApplyResult{OK: false, Message: err.Error()}, err
	}
	msg := i18n.T("svc.config.upstream_restored")
	if !done {
		msg = i18n.T("svc.config.not_proxied")
	}
	c.s.emit(EventConfigChg, nil)
	return ApplyResult{OK: true, Message: msg}, nil
}

// OpenConfigDir 返回配置文件所在目录，供界面显示。
func (c *ConfigService) OpenConfigDir() (string, error) {
	h, ok := c.s.rt.Home()
	if !ok {
		return "", fmt.Errorf("%s", i18n.T("svc.config.no_dir"))
	}
	return h.Dir, nil
}

// SettingsView 是下发给前端设置页的视图。
//
// 2026-11-22：改写器整体移除后，这个视图里不再有需要脱敏的字段 ——
// 直接内嵌 config.Settings 即可（曾经的 RewriterAPIKeySet 一并删掉）。
type SettingsView struct {
	config.Settings
}

// Settings 返回可编辑的运行设置。
func (c *ConfigService) Settings() (SettingsView, error) {
	return SettingsView{Settings: c.s.rt.Store.Get()}, nil
}

// SaveSettings 保存运行设置（立即生效，INV-5）。
func (c *ConfigService) SaveSettings(v config.Settings) error {
	if err := c.s.rt.Store.Save(v); err != nil {
		return err
	}
	c.s.emit(EventConfigChg, nil)
	return nil
}
