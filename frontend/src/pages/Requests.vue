<script setup lang="ts">
// 请求列表 —— 新增页（原 dashboard 没有）。
//
// 这是 P2/P3/P8 这类问题的**唯一可视证据来源**（PLAN.md N4）：
// 每个请求一行，显示判定结果与补救动作。旧版只能 findstr 日志。
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, isDemo, isDesktop, type RequestRecord } from '@/api/backend'
import { useVerdictStyle, type Verdict } from '@/composables/useVerdictStyle'
import VerdictBadge from '@/components/VerdictBadge.vue'
import { useRequestStream } from '@/composables/useRequestStream'

const { t } = useI18n()
const { styleOf, all } = useVerdictStyle()

const rows = ref<RequestRecord[]>([])
const filter = ref<Verdict | 'all'>('all')
const search = ref('')
const errMsg = ref('')

const filtered = computed(() => {
  let out = rows.value
  if (filter.value !== 'all') out = out.filter((r) => r.class === filter.value)
  if (search.value.trim()) {
    const q = search.value.trim().toLowerCase()
    out = out.filter(
      (r) => r.path.toLowerCase().includes(q) || (r.note || '').toLowerCase().includes(q),
    )
  }
  // 最新在前
  return [...out].reverse()
})

const counts = computed(() => {
  const m: Record<string, number> = {}
  for (const r of rows.value) m[r.class] = (m[r.class] || 0) + 1
  return m
})

async function load() {
  try {
    rows.value = await api.requests(500)
    errMsg.value = ''
  } catch (e) {
    errMsg.value = e instanceof Error ? e.message : String(e)
  }
}

// 自动刷新（2026-10-28 体验审查：停留 30s 页面仍是 0，必须切走再回来）
let pollTimer: number | undefined
function startPoll() {
  stopPoll()
  pollTimer = window.setInterval(() => {
    if (document.visibilityState === 'visible') void load()
  }, 5000)
}
function stopPoll() {
  if (pollTimer !== undefined) {
    window.clearInterval(pollTimer)
    pollTimer = undefined
  }
}

// 实时流（SSE）+ 轮询兜底。
//
// 实测 Wails 的 `proxy:request` 事件在本机 WebView2 下收不到，所以主通道改成
// 代理自己的 `/__helmx/events`（loopback 只读 SSE）；连不上时退回 5 秒轮询。
const stream = useRequestStream((rec) => {
  if (rows.value.some((r) => r.id === rec.id)) return // 回放与增量去重
  rows.value = [...rows.value, rec]
})

onMounted(async () => {
  await load()
  startPoll()
  if (isDesktop) {
    try {
      const st = await api.status()
      stream.start(st.proxy.listen)
    } catch {
      // 拿不到监听地址就只用轮询
    }
  }
})

onUnmounted(() => {
  stopPoll()
  stream.stop()
})

function fmtBytes(n: number): string {
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(2)} MB`
}

function fmtTime(ts: string): string {
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return ts
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

// 补救动作的本地化文案（术语表见 DESIGN.md §4.2）
const KNOWN_ACTIONS = ['none', 'retry', 'attach_marker', 'pass_through']
function actionLabel(a: string): string {
  return KNOWN_ACTIONS.includes(a) ? t(`action.${a}`) : a
}
</script>

<template>
  <div v-if="isDemo" class="alert alert-warning mb-4 py-2 text-[12px]">
    <span>{{ t('common.demoBannerShort') }}</span>
  </div>
  <div v-if="errMsg" class="alert alert-error mb-4 py-2 text-[12px]">
    <span>{{ errMsg }}</span>
  </div>

  <!-- 过滤：按判定状态，附带计数 -->
  <div class="mb-4 flex flex-wrap items-center gap-2">
    <button
      class="btn btn-xs active:scale-[.97]"
      :class="filter === 'all' ? 'btn-primary' : 'btn-ghost'"
      @click="filter = 'all'"
    >
      {{ t('requests.filterAll', { n: rows.length }) }}
    </button>
    <button
      v-for="v in all()"
      :key="v"
      class="btn btn-xs active:scale-[.97]"
      :class="filter === v ? 'btn-primary' : 'btn-ghost'"
      :disabled="!counts[v]"
      @click="filter = v"
    >
      <span :class="styleOf(v).color">{{ styleOf(v).dot }}</span>
      {{ styleOf(v).label }} {{ counts[v] || 0 }}
    </button>
    <input
      v-model="search"
      class="input input-sm ml-auto w-48"
      :placeholder="t('requests.searchPlaceholder')"
      type="search"
    />
  </div>

  <SectionCard :title="t('requests.title')" :meta="filtered.length ? t('requests.metaCount', { n: filtered.length }) : ''">
    <template #action>
      <button class="btn btn-xs btn-ghost active:scale-[.97]" @click="api.clearRequests().then(load)">{{ t('requests.clear') }}</button>
    </template>

    <div v-if="filtered.length" class="overflow-x-auto">
      <table class="table table-sm table-zebra">
        <thead>
          <tr class="text-[12px]">
            <th class="w-32">{{ t('requests.col.time') }}</th>
            <th class="w-16">{{ t('requests.col.session') }}</th>
            <th>{{ t('requests.col.path') }}</th>
            <th class="w-28">{{ t('requests.col.size') }}</th>
            <th class="w-28">{{ t('requests.col.verdict') }}</th>
            <th class="w-28">{{ t('requests.col.remedy') }}</th>
            <th class="w-16 text-right">{{ t('requests.col.upstream') }}</th>
            <th class="w-20 text-right">{{ t('requests.col.duration') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in filtered" :key="r.id" class="text-[12px]">
            <td class="font-mono text-base-content/60">{{ fmtTime(r.ts) }}</td>
            <td class="font-mono text-[11px] text-base-content/70">
              {{ r.sessionId ? r.sessionId.slice(0, 8) : '—' }}
            </td>
            <td class="font-mono">
              {{ r.path }}
              <span v-if="r.injected" class="badge badge-ghost badge-xs ml-1.5">{{ t('requests.injected') }}</span>
            </td>
            <td class="font-mono text-base-content/70">
              {{ fmtBytes(r.inBytes) }} → {{ fmtBytes(r.outBytes) }}
            </td>
            <td><VerdictBadge :verdict="r.class" /></td>
            <td class="text-[12px] text-base-content/70">
              {{ actionLabel(r.action) }}
            </td>
            <td class="text-right font-mono text-base-content/60">{{ r.upstreamHits }}</td>
            <td class="text-right font-mono text-base-content/60">{{ r.durationMs }} ms</td>
          </tr>
        </tbody>
      </table>
    </div>

    <p v-else class="text-[13px] text-base-content/60">
      {{ t('requests.empty') }}
    </p>
  </SectionCard>
</template>
