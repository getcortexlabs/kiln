import { computed, ref } from 'vue'
import { skew } from './api'
import { boot } from './boot'
import { t } from './i18n'

const fmt = computed(() => ({
  whole: new Intl.NumberFormat(boot.lang),
  tenths: new Intl.NumberFormat(boot.lang, { maximumFractionDigits: 1, useGrouping: false }),
  clock: new Intl.DateTimeFormat(boot.lang, { hour: 'numeric', minute: '2-digit' }),
  second: new Intl.DateTimeFormat(boot.lang, { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false }),
  stamp: new Intl.DateTimeFormat(boot.lang, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit' }),
  full: new Intl.DateTimeFormat(boot.lang, { dateStyle: 'full', timeStyle: 'long' }),
}))

export const countCap = 100_000

export const now = ref(Date.now())
setInterval(() => {
  if (!document.hidden) now.value = Date.now() + skew.value
}, 1000)

export const num = (n: number) => fmt.value.whole.format(n)
export const clock = (at: string | number) => fmt.value.clock.format(new Date(at))
export const seconds = (at: string) => fmt.value.second.format(new Date(at))
export const stamp = (at: string) => fmt.value.stamp.format(new Date(at))
export const full = (at: string) => fmt.value.full.format(new Date(at))

export function short(n: number) {
  if (n >= 1e6) return t('count.million', { n: fmt.value.tenths.format(Math.floor(n / 1e5) / 10) })
  if (n >= 1e5) return t('count.thousand', { n: fmt.value.tenths.format(Math.floor(n / 100) / 10) })
  return num(n)
}

export function tick(n: number) {
  if (n >= 1e6) return t('count.million', { n: fmt.value.tenths.format(n / 1e6) })
  if (n >= 1e4) return t('count.thousand', { n: fmt.value.tenths.format(n / 1e3) })
  return num(n)
}

function unit(key: string, n: number) {
  return t(`unit.${key}`, { n: fmt.value.tenths.format(n) })
}

export function span(ms: number) {
  const s = Math.floor(ms / 1000)
  if (s < 60) return unit('s', s)
  if (s < 3600) return unit('m', Math.floor(s / 60))
  if (s < 86400) return unit('h', Math.floor(s / 3600))
  return unit('d', Math.floor(s / 86400))
}

export function duration(ms: number) {
  if (ms < 1000) return unit('ms', Math.round(ms))
  if (ms < 60_000) return unit('s', ms / 1000)
  const pair = (big: number, bk: string, small: number, sk: string) =>
    [unit(bk, Math.floor(ms / big)), Math.floor((ms % big) / small) && unit(sk, Math.floor((ms % big) / small))].filter(Boolean).join(' ')
  if (ms < 3600_000) return pair(60_000, 'm', 1000, 's')
  if (ms < 86400_000) return pair(3600_000, 'h', 60_000, 'm')
  return pair(86400_000, 'd', 3600_000, 'h')
}

export function ago(at: string) {
  const d = now.value - Date.parse(at)
  if (Math.abs(d) < 1000) return t('time.now')
  return d > 0 ? t('time.ago', { t: span(d) }) : t('time.in', { t: span(-d) })
}
