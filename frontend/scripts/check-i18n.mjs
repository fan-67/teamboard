import { baseCompile } from '@intlify/message-compiler'
import * as core from '../src/i18n/locales/core.js'
import * as workspace from '../src/i18n/locales/workspace.js'
import * as admin from '../src/i18n/locales/admin.js'

const bundles = [
  ['core', core],
  ['workspace', workspace],
  ['admin', admin],
]

function flatten(obj, prefix = '') {
  const out = []
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      out.push(...flatten(v, key))
    } else {
      out.push([key, v])
    }
  }
  return out
}

let failures = 0

for (const [name, mod] of bundles) {
  const zhEntries = flatten(mod.zh)
  const enEntries = flatten(mod.en)
  const zhKeys = new Set(zhEntries.map(([k]) => k))
  const enKeys = new Set(enEntries.map(([k]) => k))

  for (const k of zhKeys) {
    if (!enKeys.has(k)) {
      console.error(`[parity] ${name}: missing in en -> ${k}`)
      failures++
    }
  }
  for (const k of enKeys) {
    if (!zhKeys.has(k)) {
      console.error(`[parity] ${name}: missing in zh -> ${k}`)
      failures++
    }
  }

  for (const [lang, entries] of [['zh', zhEntries], ['en', enEntries]]) {
    for (const [key, val] of entries) {
      if (typeof val !== 'string') continue
      const errs = []
      baseCompile(val, { onError: (e) => errs.push(e.message) })
      if (errs.length > 0) {
        console.error(`[compile] ${name}.${lang}.${key}: ${errs.join('; ')} | value=${JSON.stringify(val)}`)
        failures++
      }
    }
  }
}

if (failures > 0) {
  console.error(`i18n check failed with ${failures} error(s).`)
  process.exit(1)
}
console.log('i18n check passed: all bundles have 1:1 zh/en parity and 0 message-compiler errors.')
