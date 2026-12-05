/**
 * 判定状态 → 样式映射。全项目唯一一处（DESIGN-SPEC §4）。
 *
 * 三条硬约束：
 * 1. dot 用形状而非仅颜色 —— 色盲用户、黑白截图都要能读出状态（web-ui 规则 6）
 *    六种形状必须互不相同。最初 Healthy/Refused/Flagged 都用了 ●，
 *    等于退回"只靠颜色"，被 useVerdictStyle.spec.ts 拦下。
 * 2. **颜色也要能区分语义档位**，不能两两撞色。
 *    原实现 Refused/Unresolved 同为 warning、Flagged/UpstreamFailed 同为 error：
 *    形状虽然不同，但扫一眼颜色会把"已改写"和"未补救"、"已重建"和"上游失败"
 *    混为一谈 —— 前者是"处理成功了"，后者是"没处理好"，语义相反。
 *    现在按 info / warning / error / neutral 四档展开，测试锁死唯一性。
 * 3. 业务组件不得自行判断颜色，只能消费这里的结果
 *
 * 这些字符串是协议的一部分，与 Go 侧 ResponseState.Class 一一对应。
 * 改动前先读 PLAN.md §5.5。
 */
import { i18n } from '@/i18n'

export type Verdict =
  | 'Healthy'
  | 'Refused'
  | 'Flagged'
  | 'CyberPolicy'
  | 'UpstreamFailed'
  | 'Malformed'
  | 'Unresolved'
  | 'ClientGone'

export interface VerdictStyle {
  /** 形状标记。七种必须互不相同，否则退回"只靠颜色"。 */
  dot: string
  /** 文本色 class。只允许用主题语义色，禁止裸色值。七种必须互不相同。 */
  color: string
  /** 中文界面词（术语表见 DESIGN.md §4.2） */
  label: string
  labelEn: string
  /** tooltip 文案：说明这个状态意味着什么 */
  desc: string
}

const VERDICT: Record<Verdict, { dot: string; color: string }> = {
  Healthy: { dot: '●', color: 'text-success' }, // 实心圆：一切正常
  Refused: { dot: '◍', color: 'text-info' }, // 带环实心：已介入且处理成功
  Flagged: { dot: '◉', color: 'text-primary' }, // 同心双环：换过会话，上下文已重建
  // 带斜杠圆：被上游策略拦住，补救无效。语义：外部策略决定，不是我们补救失败
  CyberPolicy: { dot: '⊘', color: 'text-secondary' },
  UpstreamFailed: { dot: '○', color: 'text-error' }, // 空心：没有内容
  Malformed: { dot: '◌', color: 'text-base-content/60' }, // 虚线圈：形态未知
  Unresolved: { dot: '◐', color: 'text-warning' }, // 半填充：补救未完成
  // 右上四分之一圆：客户端中途离开，既非成功也非故障（issue #9）
  ClientGone: { dot: '◔', color: 'text-base-content/70' },
}

const ORDER: Verdict[] = [
  'Healthy',
  'Refused',
  'Flagged',
  'CyberPolicy',
  'UpstreamFailed',
  'Malformed',
  'Unresolved',
  'ClientGone',
]

/**
 * 把判定映射成完整样式（含当前语言的文案）。
 *
 * label/desc 走 vue-i18n，读取 locale 时建立依赖关系，
 * 因此语言切换后使用它的 computed 会自动重算。
 * labelEn 固定返回英文，供需要双语并排的场景使用。
 */
function fullStyle(v: Verdict): VerdictStyle {
  const base = VERDICT[v]
  return {
    ...base,
    label: i18n.global.t(`verdict.${v}.label`),
    desc: i18n.global.t(`verdict.${v}.desc`),
    labelEn: i18n.global.t(`verdict.${v}.label`, {}, { locale: 'en' }),
  }
}

export function useVerdictStyle() {
  return {
    styleOf: (v: Verdict): VerdictStyle => fullStyle(v),
    all: (): Verdict[] => [...ORDER],
  }
}
