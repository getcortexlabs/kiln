import { reactive } from 'vue'

export interface Boot {
  prefix: string
  title: string
  lang: string
  langs: { tag: string; name: string }[]
  text: Record<string, string>
  write: boolean
  actor?: string
  limits: boolean
  console: boolean
}

export function readBoot(doc: Document): Boot {
  return JSON.parse(doc.getElementById('boot')!.textContent!)
}

export const boot = reactive(readBoot(document))

export function remember(name: string, value: string) {
  const age = value ? 365 * 24 * 60 * 60 : 0
  document.cookie = `${name}=${value}; Path=${boot.prefix || '/'}; Max-Age=${age}; SameSite=Lax`
}
