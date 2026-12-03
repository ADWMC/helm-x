// 前端 i18n 装配。
//
// 两层文案：
//   - 静态界面串（本目录 locales）由 vue-i18n 负责；
//   - Go 侧动态串（自检项、提示词名称/描述、QA、服务消息）由后端 i18n 负责，
//     前端切换语言时通过 I18nService.SetLanguage 同步过去。
//
// 语言来源优先级：localStorage 记忆 → 浏览器语言 → 默认中文。
import { createI18n } from 'vue-i18n'
import zhCN from './locales/zh-CN'
import en from './locales/en'

export type AppLocale = 'zh-CN' | 'en'

export const LOCALES: { value: AppLocale; label: string }[] = [
  { value: 'zh-CN', label: '中文' },
  { value: 'en', label: 'English' },
]

const KEY = 'helmx.locale'

function isAppLocale(v: string | null): v is AppLocale {
  return v === 'zh-CN' || v === 'en'
}

function detect(): AppLocale {
  try {
    const v = localStorage.getItem(KEY)
    if (isAppLocale(v)) return v
  } catch {
    // localStorage 不可用（隐私模式）：走浏览器语言
  }
  let nav = ''
  try {
    nav = typeof navigator !== 'undefined' ? navigator.language || '' : ''
  } catch {
    nav = ''
  }
  const low = nav.toLowerCase()
  if (low.startsWith('zh')) return 'zh-CN'
  if (low.startsWith('en')) return 'en'
  return 'zh-CN'
}

export const i18n = createI18n({
  legacy: false,
  locale: detect(),
  fallbackLocale: 'zh-CN',
  messages: { 'zh-CN': zhCN, en },
  // 缺 key 时不刷警告（覆盖不全时静态回落到中文即可）
  missingWarn: false,
  fallbackWarn: false,
})

export function getLocale(): AppLocale {
  const v = i18n.global.locale.value
  return isAppLocale(v) ? v : 'zh-CN'
}

/** 把语言同步给 Go 侧（动态文案）。后端不可用（浏览器预览）时静默忽略。 */
async function syncBackend(l: AppLocale) {
  try {
    const { api } = await import('@/api/backend')
    await api.setLanguage(l)
  } catch {
    // 预览模式或后端未就绪：忽略
  }
}

/** 设置语言并持久化，同时同步后端（返回 Promise，调用方可等后端同步完成）。 */
export async function setLocale(l: AppLocale) {
  i18n.global.locale.value = l
  try {
    localStorage.setItem(KEY, l)
  } catch {
    // 忽略持久化失败
  }
  try {
    document.documentElement.lang = l
    document.title = i18n.global.t('app.title')
  } catch {
    // 忽略
  }
  await syncBackend(l)
}

/** 应用启动时调用一次：落 html lang、初始化后端语言。 */
export function initI18n() {
  const l = getLocale()
  try {
    document.documentElement.lang = l
    document.title = i18n.global.t('app.title')
  } catch {
    // 忽略
  }
  void syncBackend(l)
}
