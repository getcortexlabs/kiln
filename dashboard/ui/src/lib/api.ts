import { ref } from 'vue'
import { boot } from './boot'

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message)
  }
}

export class Exact {
  constructor(readonly source: string) {}
}

export const signedOut = ref(false)
export const skew = ref(0)

export function parse(text: string) {
  return JSON.parse(text, function (this: unknown, _key: string, value: unknown, context?: { source?: string }) {
    if (typeof value === 'number' && context?.source && String(value) !== context.source) return new Exact(context.source)
    return value
  } as (key: string, value: unknown) => unknown)
}

async function call<T>(path: string, init: RequestInit): Promise<T> {
  const res = await fetch(`${boot.prefix}/api${path}`, { credentials: 'same-origin', cache: 'no-store', redirect: 'manual', ...init })
  if (res.type === 'opaqueredirect' || res.status === 401 || (res.status === 403 && init.method !== 'POST')) {
    signedOut.value = true
    throw new ApiError(res.status || 401, 'signed out')
  }
  signedOut.value = false
  const date = Date.parse(res.headers.get('Date') ?? '')
  if (date) skew.value = Math.abs(date - Date.now()) > 3000 ? date - Date.now() : 0
  if (res.status === 204) return undefined as T
  const text = await res.text()
  if (!res.ok) {
    let message = text.trim()
    try {
      message = JSON.parse(text).error ?? message
    } catch {}
    throw new ApiError(res.status, message)
  }
  return parse(text) as T
}

export function query(values: Record<string, string | number | undefined>) {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(values)) if (v !== undefined && v !== '') q.set(k, String(v))
  const s = q.toString()
  return s && `?${s}`
}

export function read<T>(path: string, signal?: AbortSignal) {
  return call<T>(path, { signal, headers: { Accept: 'application/json' } })
}

export function send<T = void>(path: string, body: unknown = {}) {
  return call<T>(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
}
