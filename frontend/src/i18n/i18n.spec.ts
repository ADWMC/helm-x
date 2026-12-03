import { describe, it, expect } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'
import zhCN from './locales/zh-CN'
import en from './locales/en'

// 扁平化嵌套文案对象为点号 key 集合。
function flatten(obj: Record<string, unknown>, prefix = ''): string[] {
  const out: string[] = []
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object') out.push(...flatten(v as Record<string, unknown>, key))
    else out.push(key)
  }
  return out
}

// 递归收集 src 下所有 .vue/.ts（排除 locales 与测试本身）。
function collectFiles(dir: string, acc: string[] = []): string[] {
  for (const name of readdirSync(dir)) {
    const full = join(dir, name)
    const st = statSync(full)
    if (st.isDirectory()) {
      if (name === 'locales' || name === 'node_modules') continue
      collectFiles(full, acc)
    } else if (/\.(vue|ts)$/.test(name) && !name.endsWith('.spec.ts')) {
      acc.push(full)
    }
  }
  return acc
}

const zhKeys = new Set(flatten(zhCN as unknown as Record<string, unknown>))
const enKeys = new Set(flatten(en as unknown as Record<string, unknown>))

describe('i18n integrity', () => {
  it('中英两套文案 key 完全一致', () => {
    const missingEn = [...zhKeys].filter((k) => !enKeys.has(k))
    const missingZh = [...enKeys].filter((k) => !zhKeys.has(k))
    expect(missingEn, `英文缺少: ${missingEn.join(', ')}`).toHaveLength(0)
    expect(missingZh, `中文缺少: ${missingZh.join(', ')}`).toHaveLength(0)
  })

  it('代码里静态使用的 t(\'key\') 都在文案表中存在', () => {
    const files = collectFiles(join(__dirname, '..'))
    const used = new Set<string>()
    const re = /\bt\(\s*['"]([\w.]+)['"]/g
    for (const f of files) {
      const src = readFileSync(f, 'utf8')
      let m: RegExpExecArray | null
      while ((m = re.exec(src))) {
        // 只校验纯静态、无插值的 key
        if (!m[1].includes('${')) used.add(m[1])
      }
    }
    const missing = [...used].filter((k) => !zhKeys.has(k))
    expect(missing, `代码用到但文案表缺失: ${missing.join(', ')}`).toHaveLength(0)
  })
})
