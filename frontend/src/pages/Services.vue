<script setup lang="ts">
// 服务页：代理启停、自愈守护、配置注入。
//
// 主操作唯一（DESIGN.md §1.1）：启动/停止代理。
// 配置注入属危险操作 → 走 §3.1 流程（列出改哪个文件、怎么撤销）。
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, isDemo, type AppSettings, type ConfigDiff, type StatusView } from '@/api/backend'
import { useTheme, type ThemePref } from '@/composables/useTheme'

const { t } = useI18n()

const status = ref<StatusView | null>(null)
const busy = ref('')
const message = ref('')
const errMsg = ref('')

// ── 转发 UA 兜底（整体替换式保存，必须先读后写）──
const settings = ref<AppSettings | null>(null)
const fallbackUA = ref('')
const uaBusy = ref(false)

const showConfirm = ref(false)
const preview = ref<ConfigDiff[]>([])
const pendingAction = ref<'apply' | 'remove'>('apply')

// 主题：纯渲染层偏好，存 localStorage，不经 Go（见 composables/useTheme.ts）
const { pref: themePref, effective: themeEffective, setTheme } = useTheme()
const THEMES: { value: ThemePref; labelKey: string; hintKey: string }[] = [
  { value: 'light', labelKey: 'theme.light.label', hintKey: 'theme.light.hint' },
  { value: 'dark', labelKey: 'theme.dark.label', hintKey: 'theme.dark.hint' },
  { value: 'system', labelKey: 'theme.system.label', hintKey: 'theme.system.hint' },
]

const proxy = computed(() => status.value?.proxy)
const codex = computed(() => status.value?.codex)
const watch = computed(() => status.value?.watch)

async function refresh() {
  status.value = await api.status()
}

async function loadSettings() {
  try {
    settings.value = await api.settings()
    fallbackUA.value = String(settings.value.forward_user_agent ?? '')
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  }
}

async function saveUA() {
  if (!settings.value) return
  uaBusy.value = true
  message.value = ''
  errMsg.value = ''
  try {
    await api.saveSettings({ ...settings.value, forward_user_agent: fallbackUA.value.trim() })
    message.value = t('services.uaSaved')
    await loadSettings()
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  } finally {
    uaBusy.value = false
  }
}

async function toggleProxy() {
  busy.value = 'proxy'
  message.value = ''
  errMsg.value = ''
  try {
    if (proxy.value?.running) {
      await api.stopProxy()
      message.value = t('services.proxyStopped')
    } else {
      await api.startProxy()
      message.value = t('services.proxyStarted')
    }
    await refresh()
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = ''
  }
}

async function toggleWatch() {
  busy.value = 'watch'
  try {
    if (watch.value?.running) {
      await api.watchStop()
    } else {
      await api.watchStart(60)
    }
    await refresh()
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = ''
  }
}

async function askApply() {
  pendingAction.value = 'apply'
  try {
    preview.value = await api.configPreview()
  } catch {
    preview.value = []
  }
  showConfirm.value = true
}

async function askRemove() {
  pendingAction.value = 'remove'
  preview.value = []
  showConfirm.value = true
}

async function confirmDanger() {
  busy.value = 'config'
  showConfirm.value = false
  try {
    const res = pendingAction.value === 'apply' ? await api.configApply() : await api.configRemove()
    message.value = [res.message, ...(res.changed || [])].join(' · ')
    await refresh()
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = ''
  }
}

onMounted(() => {
  void refresh()
  void loadSettings()
})
</script>

<template>
  <div v-if="isDemo" class="alert alert-warning mb-4 py-2 text-[12px]">
    <span>{{ t('common.demoBannerShort') }}</span>
  </div>

  <div v-if="message" class="alert alert-success mb-4 py-2 text-[12px]">
    <span>{{ message }}</span>
  </div>
  <div v-if="errMsg" class="alert alert-error mb-4 py-2 text-[12px]">
    <span>{{ errMsg }}</span>
  </div>

  <SectionCard :title="t('services.proxyTitle')" :meta="proxy?.upstream || ''">
    <div class="flex flex-wrap items-center gap-3">
      <button
        class="btn btn-sm active:scale-[.97]"
        :class="proxy?.running ? 'btn-error btn-outline' : 'btn-primary'"
        :disabled="busy === 'proxy' || proxy?.external"
        @click="toggleProxy"
      >
        <span v-if="busy === 'proxy'" class="loading loading-spinner loading-xs" />
        {{ proxy?.running ? t('services.stopProxy') : t('services.startProxy') }}
      </button>
      <span class="font-mono text-[12px] text-base-content/60">{{ proxy?.listen }}</span>
      <span class="text-[12px] text-base-content/60">
        {{ proxy?.running
          ? (proxy?.external ? t('services.runningExternal') : t('services.running'))
          : t('services.stopped') }}
      </span>
    </div>
    <p class="mt-2 text-[12px] text-base-content/60">{{ t('services.proxyHint') }}</p>
    <p v-if="proxy?.external" class="mt-1 text-[12px] text-warning">{{ t('services.externalHint') }}</p>
  </SectionCard>

  <SectionCard :title="t('services.watchTitle')" :meta="watch?.running ? t('services.running') : t('services.stopped')">
    <div class="flex flex-wrap items-center gap-3">
      <button class="btn btn-sm btn-outline active:scale-[.97]" :disabled="busy === 'watch'" @click="toggleWatch">
        {{ watch?.running ? t('services.stopWatch') : t('services.startWatch') }}
      </button>
      <span class="text-[12px] text-base-content/60">
        {{ t('services.restores', { n: watch?.restores || 0 }) }}
      </span>
    </div>
    <p v-if="watch?.lastError" class="mt-2 text-[12px] text-error">
      {{ t('services.lastError', { error: watch.lastError }) }}
    </p>
    <p class="mt-2 text-[12px] text-base-content/60">{{ t('services.watchHint') }}</p>
  </SectionCard>

  <section class="rounded-box border border-error/40 bg-base-100">
    <header class="flex items-center justify-between border-b border-error/30 px-[18px] py-3">
      <h2 class="text-[15px] font-semibold">{{ t('services.configTitle') }}</h2>
      <span class="font-mono text-[11px] text-base-content/60">
        {{ codex?.injected ? t('services.injected') : t('services.notInjected') }}
      </span>
    </header>
    <div class="p-[18px]">
      <dl class="mb-4 grid gap-1.5 text-[12px]">
        <div class="flex gap-2">
          <dt class="w-20 shrink-0 text-base-content/70">{{ t('services.dlConfigFile') }}</dt>
          <dd class="font-mono break-all">{{ codex?.configPath || t('services.dlConfigFileMissing') }}</dd>
        </div>
        <div class="flex gap-2">
          <dt class="w-20 shrink-0 text-base-content/70">{{ t('services.dlUpstream') }}</dt>
          <dd class="font-mono break-all">{{ codex?.baseUrl || '—' }}</dd>
        </div>
        <div class="flex gap-2">
          <dt class="w-20 shrink-0 text-base-content/70">{{ t('services.dlBackup') }}</dt>
          <dd class="font-mono break-all">{{ codex?.hasBackup ? t('services.backupExists') : t('services.backupMissing') }}</dd>
        </div>
      </dl>

      <div class="flex flex-wrap gap-2">
        <button class="btn btn-sm btn-outline active:scale-[.97]" :disabled="busy === 'config'" @click="askApply">
          {{ t('services.applyConfig') }}
        </button>
        <button
          class="btn btn-sm btn-error btn-outline"
          :disabled="busy === 'config' || !codex?.hasBackup"
          @click="askRemove"
        >
          {{ t('services.removeConfig') }}
        </button>
      </div>
      <p v-if="!codex?.hasBackup" class="mt-2 text-[12px] text-base-content/70">
        {{ t('services.noBackupHint') }}
      </p>
    </div>
  </section>

  <SectionCard :title="t('services.uaTitle')" :meta="t('services.uaMeta')">
    <div class="flex flex-wrap items-center gap-3">
      <input
        v-model="fallbackUA"
        type="text"
        class="input input-sm w-full max-w-md"
        :placeholder="t('services.uaPlaceholder')"
      />
      <button class="btn btn-sm btn-outline active:scale-[.97]" :disabled="uaBusy" @click="saveUA">
        <span v-if="uaBusy" class="loading loading-spinner loading-xs" />
        {{ t('common.save') }}
      </button>
    </div>
    <p class="mt-2 text-[12px] text-base-content/70">
      {{ t('services.uaHint') }}
    </p>
  </SectionCard>

  <SectionCard
    :title="t('theme.title')"
    :meta="themePref === 'system'
      ? t('theme.followSystemCurrent', { theme: themeEffective })
      : t('theme.current', { theme: themeEffective })"
  >
    <div class="flex flex-wrap gap-2">
      <button
        v-for="th in THEMES"
        :key="th.value"
        class="btn btn-sm active:scale-[.97]"
        :class="themePref === th.value ? 'btn-primary' : 'btn-outline'"
        :title="t(th.hintKey)"
        @click="setTheme(th.value)"
      >
        {{ t(th.labelKey) }}
      </button>
    </div>
  </SectionCard>
  <div v-if="showConfirm" class="modal modal-open" role="dialog">
    <div class="modal-box max-w-2xl">
      <h3 class="text-[15px] font-semibold">
        {{ pendingAction === 'apply' ? t('services.confirmApply') : t('services.confirmRemove') }}
      </h3>

      <div v-if="pendingAction === 'apply' && preview.length" class="mt-3 space-y-2">
        <p class="text-[12px] text-base-content/70">{{ t('services.willChange') }}</p>
        <div
          v-for="(d, i) in preview"
          :key="i"
          class="rounded-field border border-base-300 bg-base-200/40 p-3 text-[12px]"
        >
          <div class="font-mono text-[12px] break-all text-base-content/60">{{ d.targetFile }}</div>
          <div class="mt-1 font-mono">{{ d.key }}</div>
          <div class="mt-1 text-base-content/70">
            <span class="text-base-content/70">{{ t('services.oldValue') }}</span> {{ d.oldValue || t('services.empty') }}
            <span class="mx-1.5">→</span>
            <span class="text-base-content/70">{{ t('services.newValue') }}</span> {{ d.newValue }}
          </div>
          <div class="mt-1 text-[12px] text-base-content/70">{{ t('services.undo', { hint: d.undoHint }) }}</div>
        </div>
      </div>

      <p v-else class="mt-3 text-[12px] text-base-content/70">
        {{ t('services.removeConfirmBody') }}
      </p>

      <div class="modal-action">
        <button class="btn btn-sm btn-ghost active:scale-[.97]" @click="showConfirm = false">{{ t('common.cancel') }}</button>
        <button class="btn btn-sm btn-error btn-outline" @click="confirmDanger">
          {{ pendingAction === 'apply' ? t('services.applyAndBackup') : t('services.restoreConfig') }}
        </button>
      </div>
    </div>
  </div>
</template>
