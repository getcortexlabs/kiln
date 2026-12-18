import { boot, readBoot } from './boot'

type Args = Record<string, string | number>

export function t(key: string, args?: Args) {
  const text = boot.text[key] ?? key
  if (!args) return text
  return text.replace(/\{(\w+)\}/g, (whole, name) => String(args[name] ?? whole))
}

export function plural(key: string, n: number, args?: Args) {
  return t(`${key}.${n === 1 ? 'one' : 'other'}`, { n: new Intl.NumberFormat(boot.lang).format(n), ...args })
}

export function split(key: string, name: string): [string, string] {
  const [before, after = ''] = t(key).split(`{${name}}`)
  return [before, after]
}

export async function speak(lang: string) {
  const res = await fetch(`${boot.prefix}/?lang=${encodeURIComponent(lang)}`, { credentials: 'same-origin', headers: { Accept: 'text/html' } })
  const next = readBoot(new DOMParser().parseFromString(await res.text(), 'text/html'))
  boot.text = next.text
  boot.lang = next.lang
  document.documentElement.lang = next.lang
}
