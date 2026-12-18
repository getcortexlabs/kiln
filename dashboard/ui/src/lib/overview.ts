import { computed, shallowRef } from 'vue'
import { read } from './api'
import { poll } from './live'
import type { Overview } from './types'

export type Mood = 'fresh' | 'cold' | 'failed' | 'busy' | 'waiting' | 'idle'

export const beat = 5000
export const overview = shallowRef<Overview>()
export const connected = shallowRef(true)

const listeners = new Set<(next: Overview, last: Overview | undefined) => void>()

export function onOverview(fn: (next: Overview, last: Overview | undefined) => void) {
  listeners.add(fn)
  return () => void listeners.delete(fn)
}

let loop: ReturnType<typeof poll> | undefined

export function watchOverview() {
  loop ??= poll(
    async (signal) => {
      try {
        const next = await read<Overview>('/overview?detail=1', signal)
        const last = overview.value
        overview.value = next
        connected.value = true
        for (const fn of listeners) fn(next, last)
      } catch (err) {
        if (!signal.aborted) connected.value = false
        throw err
      }
    },
    () => beat,
  )
}

export function refreshOverview() {
  return loop?.tick()
}

export const mood = computed<Mood>(() => {
  const o = overview.value
  if (!o) return 'idle'
  const c = o.counts
  if (!o.servers) {
    const any = c.awaiting + c.scheduled + c.throttled + c.enqueued + c.processing + c.failed + c.succeeded + c.deleted
    return any ? 'cold' : 'fresh'
  }
  if (c.failed) return 'failed'
  if (c.processing) return 'busy'
  if (c.enqueued) return 'waiting'
  return 'idle'
})

export const heat = computed(() => {
  const o = overview.value
  if (!o?.servers) return 0
  if (!o.workers || !o.running) return 0.25
  return 0.4 + 0.6 * Math.min(1, o.running / o.workers)
})
