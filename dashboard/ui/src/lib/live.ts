import { onBeforeUnmount, shallowRef, watch, type ShallowRef, type WatchSource } from 'vue'
import { ApiError } from './api'

export interface Live<T> {
  data: ShallowRef<T | undefined>
  error: ShallowRef<ApiError | undefined>
  refresh: () => Promise<void>
}

export function poll(run: (signal: AbortSignal) => Promise<unknown>, every: () => number) {
  let timer = 0
  let current: AbortController | undefined
  let stopped = false

  async function tick() {
    clearTimeout(timer)
    current?.abort()
    if (stopped) return
    const mine = (current = new AbortController())
    if (!document.hidden) {
      try {
        await run(mine.signal)
      } catch (err) {
        if (!mine.signal.aborted) console.warn('kiln:', err)
      }
    }
    if (mine.signal.aborted || stopped) return
    const ms = every()
    if (ms > 0) timer = window.setTimeout(tick, ms)
  }

  const wake = () => {
    if (!document.hidden) tick()
  }
  document.addEventListener('visibilitychange', wake)
  tick()
  return {
    tick,
    stop() {
      stopped = true
      clearTimeout(timer)
      current?.abort()
      document.removeEventListener('visibilitychange', wake)
    },
  }
}

export function useLive<T>(
  load: (signal: AbortSignal) => Promise<T>,
  options: { every?: (data: T | undefined) => number; on?: WatchSource; keep?: boolean } = {},
): Live<T> {
  const data = shallowRef<T>()
  const error = shallowRef<ApiError>()
  const loop = poll(
    async (signal) => {
      try {
        const next = await load(signal)
        if (signal.aborted) return
        data.value = next
        error.value = undefined
      } catch (err) {
        if (signal.aborted) return
        error.value = err instanceof ApiError ? err : new ApiError(0, String(err))
      }
    },
    () => options.every?.(data.value) ?? 5000,
  )
  if (options.on)
    watch(options.on, () => {
      if (!options.keep) data.value = undefined
      error.value = undefined
      loop.tick()
    })
  onBeforeUnmount(loop.stop)
  return { data, error, refresh: loop.tick }
}
