<script setup lang="ts">
// 系统总览。
//
// 【设计要点】修原版 dashboard 的三处缺陷（DESIGN.md §0-A）：
//   V1 首屏 3/4 是空占位 → 无数据时显示"下一步做什么"，不用大卡片占位
//   V3 标题重复        → 标题只在内容区出现（App.vue 的 h1）
//   V5 24px 红字抢焦点 → 指标降到 18px，异常才上色
//
// 信息顺序按重要性：代理状态 → 最近请求 → 次要指标。
// 原版把四个等宽指标格放在最显眼位置，而运行时常有三个是空的。
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, isDemo, isDesktop, type RequestRecord, type StatusView } from '@/api/backend'
import { useVerdictStyle, type Verdict } from '@/composables/useVerdictStyle'
import VerdictBadge from '@/components/VerdictBadge.vue'
import { useRequestStream } from '@/composables/useRequestStream'

const { t } = useI18n()
const { styleOf } = useVerdictStyle()

const status = ref<StatusView | null>(null)
const requests = ref<RequestRecord[]>([])
const loading = ref(true)
const error = ref('')

async function refresh() {
  try {
    status.value = await api.status()
    requests.value = await api.requests(20)
    error.value = ''
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    loading.value = false
  }
}

// 实时流（SSE）+ 兜底轮询。
//
// 主通道是代理自己的 `/__helmx/events` —— Wails 的 `proxy:request` 在本机
// WebView2 下收不到（自检页同因暴露）。连不上时退回 5 秒轮询，页面不可见时不拉。
let pollTimer: number | undefined
const stream = useRequestStream((rec) => {
  if (requests.value.some((r) => r.id === rec.id)) return
  requests.value = [rec, ...requests.value].slice(0, 20)
})

onMounted(async () => {
  await refresh()
  pollTimer = window.setInterval(() => {
    if (document.visibilityState === 'visible') void refresh()
  }, 5000)

  if (isDesktop) {
    stream.start(status.value?.proxy.listen ?? '')
  }
})

onUnmounted(() => {
  if (pollTimer !== undefined) window.clearInterval(pollTimer)
  stream.stop()
})

const proxy = computed(() => status.value?.proxy)
const codex = computed(() => status.value?.codex)
const running = computed(() => proxy.value?.running ?? false)

const mainStatusText = computed(() => {
  if (!proxy.value) return t('overview.status.loading')
  return proxy.value.running ? t('overview.status.running') : t('overview.status.stopped')
})

// 首屏要回答的三个问题：配置在哪、有没有注入、codex 是否走本代理
const hints = computed(() => {
  const c = codex.value
  if (!c || !c.found) {
    return [t('overview.hint.notFound')]
  }
  const out: string[] = []
  if (!c.injected) {
    out.push(t('overview.hint.notInjected', { keys: c.missingKeys.join(t('common.listSep')) }))
  }
  if (proxy.value && !proxy.value.proxied) {
    out.push(t('overview.hint.notProxied'))
  }
  if (out.length === 0) {
    out.push(t('overview.hint.ready'))
  }
  return out
})

function fmtBytes(n: number): string {
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(2)} MB`
}

function fmtTime(ts: string): string {
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return ts
  const today = new Date()
  const sameDay =
    d.getFullYear() === today.getFullYear() &&
    d.getMonth() === today.getMonth() &&
    d.getDate() === today.getDate()
  const pad = (n: number) => String(n).padStart(2, '0')
  const hm = `${pad(d.getHours())}:${pad(d.getMinutes())}`
  if (sameDay) return `${hm}:${pad(d.getSeconds())}`
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${hm}`
}
</script>

<template>
  <div v-if="isDemo" class="alert alert-warning mb-4 py-2 text-[12px]">
    <span>{{ t('common.demoBanner') }}</span>
  </div>

  <div v-if="error" class="alert alert-error mb-4 py-2 text-[12px]">
    <span>{{ t('overview.errorReading', { error }) }}</span>
  </div>

  <!-- 主状态条：一屏唯一说"代理在跑没有"的地方 -->
  <section class="mb-6 rounded-box border border-base-300 bg-base-100 px-4 py-3.5">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div class="flex items-center gap-3">
        <span
          class="inline-block size-2 shrink-0 rounded-full"
          :class="running ? 'bg-success' : 'bg-base-content/45'"
          aria-hidden="true"
        />
        <strong class="text-[15px]">{{ mainStatusText }}</strong>
        <span v-if="proxy" class="font-mono text-[12px] text-base-content/60">
          {{ proxy.listen }}
        </span>
      </div>
      <div class="text-right font-mono text-[12px] text-base-content/60">
        <div>{{ t('overview.upstream', { upstream: proxy?.upstream || '—' }) }}</div>
        <div v-if="proxy">{{ t('overview.forwarded', { n: proxy.requests }) }}</div>
      </div>
    </div>
    <ul class="mt-3 space-y-1 border-t border-base-300 pt-3">
      <li v-for="(h, i) in hints" :key="i" class="text-[12px] text-base-content/70">
        {{ h }}
      </li>
    </ul>
  </section>

  <!-- 最近请求：真实数据优先于空指标 -->
  <SectionCard :title="t('overview.recent')" :meta="requests.length ? t('overview.recentMeta', { n: requests.length }) : ''">
    <template #action>
      <RouterLink to="/requests" class="btn btn-xs btn-ghost active:scale-[.97]">{{ t('overview.all') }}</RouterLink>
    </template>

    <div v-if="requests.length" class="overflow-x-auto">
      <table class="table table-sm">
        <thead>
          <tr class="text-[12px]">
            <th class="w-20">{{ t('overview.col.time') }}</th>
            <th>{{ t('overview.col.path') }}</th>
            <th class="w-28">{{ t('overview.col.size') }}</th>
            <th class="w-28">{{ t('overview.col.verdict') }}</th>
            <th class="w-20 text-right">{{ t('overview.col.duration') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in requests" :key="r.id" class="text-[12px]">
            <td class="font-mono text-base-content/60">{{ fmtTime(r.ts) }}</td>
            <td class="font-mono">{{ r.path }}</td>
            <td class="font-mono text-base-content/70">
              {{ fmtBytes(r.inBytes) }} → {{ fmtBytes(r.outBytes) }}
            </td>
            <td><VerdictBadge :verdict="r.class" /></td>
            <td class="text-right font-mono text-base-content/60">{{ r.durationMs }} ms</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 空状态必须说下一步做什么 -->
    <SkeletonRows v-else-if="loading" :rows="4" :cols="5" />
    <p v-else class="text-[13px] text-base-content/60">
      {{ t('overview.emptyBefore') }} <code class="font-mono">base_url</code>
      {{ t('overview.emptyMiddle') }}
      <code class="font-mono">{{ proxy?.listen || '127.0.0.1:1800' }}/v1</code>{{ t('overview.emptyAfter') }}
    </p>
  </SectionCard>

  <!-- 次要指标：降级到下方，18px 而非原版的 24px -->
  <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
    <StatTile
      :label="t('overview.stat.codexConfig')"
      :value="codex?.injected ? t('overview.stat.injected') : codex?.found ? t('overview.stat.notInjected') : t('overview.stat.notFound')"
      :hint="codex?.found ? codex.configPath : t('overview.stat.configHintMissing')"
      :tone="codex?.injected ? 'ok' : codex?.found ? 'bad' : 'default'"
    />
    <StatTile
      :label="t('overview.stat.provider')"
      :value="codex?.provider || t('overview.stat.unknown')"
      :hint="codex?.baseUrl || t('overview.stat.baseUrlMissing')"
    />
    <StatTile
      :label="t('overview.stat.verdictDist')"
      :value="proxy?.requests ? String(proxy.requests) : '0'"
      :hint="
        proxy?.byClass && Object.keys(proxy.byClass).length
          ? Object.entries(proxy.byClass)
              .map(([k, v]) => `${styleOf(k as Verdict).label} ${v}`)
              .join(' · ')
          : t('overview.stat.noRequests')
      "
    />
  </div>
</template>
