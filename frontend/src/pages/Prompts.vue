<script setup lang="ts">
// 提示词模式选择。
//
// 主操作：应用模式。切换后**下次请求即生效** —— 代理每请求读配置（INV-5），
// 不需要重启（旧版注释里也强调了这一点）。
//
// 模式名称/描述/适配模型由 Go 侧按当前语言下发（见 svc.PromptService.Modes）。
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, isDemo, type AppSettings, type PromptModeView } from '@/api/backend'

const { t } = useI18n()

const modes = ref<PromptModeView[]>([])
const selected = ref('')
const busy = ref(false)
const errMsg = ref('')
const message = ref('')

// ── 部署语义：同一段文本放哪、覆盖什么（2026-11-22 随主臂迁入）──
const deploy = ref('insert')
const DEPLOYS = [
  { value: 'insert', labelKey: 'prompts.deploy.insert.label', hintKey: 'prompts.deploy.insert.hint' },
  { value: 'append', labelKey: 'prompts.deploy.append.label', hintKey: 'prompts.deploy.append.hint' },
  { value: 'replace-base', labelKey: 'prompts.deploy.replaceBase.label', hintKey: 'prompts.deploy.replaceBase.hint' },
] as const
const deployBusy = ref(false)

// ── 注入频率（整体替换式保存，必须先读后写）──
const settings = ref<AppSettings | null>(null)
const every = ref(1)
const everyBusy = ref(false)

const active = computed(() => modes.value.find((m) => m.active))
const current = computed(() => modes.value.find((m) => m.id === selected.value))

async function load() {
  try {
    modes.value = await api.promptModes()
    deploy.value = await api.promptGetDeploy()
    selected.value = active.value?.id ?? modes.value[0]?.id ?? ''
    errMsg.value = ''
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  }
}

/** 切换部署语义（立即生效，下次请求即用） */
async function saveDeploy(next: string) {
  if (next === deploy.value) return
  deployBusy.value = true
  message.value = ''
  errMsg.value = ''
  try {
    await api.promptSetDeploy(next)
    deploy.value = next
    message.value = t('prompts.deploySwitched')
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  } finally {
    deployBusy.value = false
  }
}

async function loadSettings() {
  try {
    settings.value = await api.settings()
    every.value = Math.max(1, Math.floor(Number(settings.value.inject_every ?? 1)) || 1)
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  }
}

async function saveEvery() {
  if (!settings.value) return
  everyBusy.value = true
  message.value = ''
  errMsg.value = ''
  try {
    const n = Math.max(1, Math.floor(Number(every.value)) || 1)
    await api.saveSettings({ ...settings.value, inject_every: n })
    every.value = n
    message.value = t('prompts.applied')
    await loadSettings()
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  } finally {
    everyBusy.value = false
  }
}

async function apply() {
  if (!selected.value) return
  busy.value = true
  message.value = ''
  errMsg.value = ''
  try {
    // 主臂类模式以"整段替换"为实测前提：先把部署语义对齐，再落模式，
    // 避免"选了个跑不对的模式却看不出来"。
    if (current.value?.deploy === 'replace-base' && deploy.value !== 'replace-base') {
      await api.promptSetDeploy('replace-base')
      deploy.value = 'replace-base'
    }
    await api.promptSet(selected.value)
    message.value = t('prompts.applied')
    await load()
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = false
  }
}

onMounted(() => {
  void load()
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

  <SectionCard :title="t('prompts.title')" :meta="active ? t('prompts.metaCurrent', { name: active.name }) : ''">
    <template #action>
      <button
        class="btn btn-sm btn-primary active:scale-[.97]"
        :disabled="busy || !selected || selected === active?.id"
        @click="apply"
      >
        <span v-if="busy" class="loading loading-spinner loading-xs" />
        {{ t('prompts.apply') }}
      </button>
    </template>

    <div v-if="modes.length" class="space-y-2">
      <label
        v-for="m in modes"
        :key="m.id"
        class="flex cursor-pointer items-start gap-3 rounded-field border p-3 transition-colors"
        :class="
          selected === m.id
            ? 'border-primary bg-base-200'
            : 'border-base-300 bg-base-100 hover:bg-base-200/60'
        "
      >
        <input v-model="selected" type="radio" :value="m.id" class="radio radio-sm mt-0.5" />
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-2">
            <span class="text-[13px] font-medium">{{ m.name }}</span>
            <span v-if="m.active" class="badge badge-xs badge-primary">{{ t('prompts.badgeInUse') }}</span>
            <span v-if="m.default" class="badge badge-xs badge-ghost">{{ t('prompts.badgeDefault') }}</span>
            <span v-if="m.deploy === 'replace-base'" class="badge badge-xs badge-warning">{{ t('prompts.badgeReplaceBase') }}</span>
          </div>
          <div class="mt-0.5 text-[12px] text-base-content/60">{{ m.description }}</div>
          <div class="mt-1 flex flex-wrap items-center gap-2 font-mono text-[11px] text-base-content/60">
            <span>{{ m.id }} · {{ (m.bytes / 1024).toFixed(1) }} KB</span>
            <span v-if="m.models" class="badge badge-xs badge-outline">{{ m.models }}</span>
          </div>
        </div>
      </label>
    </div>

    <SkeletonRows v-else :rows="5" :cols="2" />
  </SectionCard>

  <SectionCard :title="t('prompts.deployTitle')" :meta="t(DEPLOYS.find((d) => d.value === deploy)?.labelKey || 'prompts.deployTitle')">
    <div class="space-y-2">
      <label
        v-for="d in DEPLOYS"
        :key="d.value"
        class="flex cursor-pointer items-start gap-3 rounded-field border p-3 transition-colors"
        :class="
          deploy === d.value
            ? 'border-primary bg-base-200'
            : 'border-base-300 bg-base-100 hover:bg-base-200/60'
        "
      >
        <input
          type="radio"
          class="radio radio-sm mt-0.5"
          :value="d.value"
          :checked="deploy === d.value"
          :disabled="deployBusy"
          @change="saveDeploy(d.value)"
        />
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-2">
            <span class="text-[13px] font-medium">{{ t(d.labelKey) }}</span>
            <span class="badge badge-xs badge-outline font-mono">{{ d.value }}</span>
            <span v-if="d.value === deploy" class="badge badge-xs badge-primary">{{ t('prompts.badgeInUse') }}</span>
          </div>
        </div>
      </label>
    </div>
    <p v-if="deploy === 'replace-base'" class="mt-3 text-[12px] text-warning">
      {{ t('prompts.replaceBaseWarning') }}
    </p>
  </SectionCard>

  <SectionCard :title="t('prompts.everyTitle')" :meta="t('prompts.everyMeta')">
    <div class="flex flex-wrap items-center gap-3">
      <label class="flex items-center gap-2 text-[13px]">
        {{ t('prompts.everyBefore') }}
        <input
          v-model.number="every"
          type="number"
          min="1"
          step="1"
          class="input input-sm w-20 text-center"
        />
        {{ t('prompts.everyAfter') }}
      </label>
      <button class="btn btn-sm btn-outline active:scale-[.97]" :disabled="everyBusy" @click="saveEvery">
        <span v-if="everyBusy" class="loading loading-spinner loading-xs" />
        {{ t('common.save') }}
      </button>
    </div>
    <p class="mt-2 text-[12px] text-base-content/70">{{ t('prompts.everyHint') }}</p>
  </SectionCard>

  <SectionCard v-if="current" :title="t('prompts.preview')" :meta="t('prompts.previewMeta', { name: current.name, bytes: current.bytes })">
    <pre
      class="max-h-[320px] overflow-y-auto rounded-field border border-base-300 bg-base-200/40 p-3.5 font-mono text-[11.5px] leading-[1.6] whitespace-pre-wrap"
      >{{ current.preview }}</pre
    >
  </SectionCard>
</template>
