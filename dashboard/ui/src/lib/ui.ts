import { useToast } from '@getcortexlabs/mavis-core/vue'
import { markRaw, reactive, ref } from 'vue'
import { ApiError } from './api'
import { t } from './i18n'

type Toasts = ReturnType<typeof useToast>

let toasts: Toasts | undefined

export function bindToasts(next: Toasts) {
  toasts = markRaw(next)
}

export function say(message: string, tone: 'success' | 'error' | 'info' = 'success') {
  toasts?.show({ message, tone, duration: tone === 'error' ? 5000 : 2400 })
}

export const palette = ref(false)

interface Ask {
  title: string
  text?: string
  verb: string
  danger?: boolean
  run: () => Promise<unknown>
}

export const dialog = reactive<{ open: boolean; busy: boolean; ask?: Ask }>({ open: false, busy: false })

export function ask(next: Ask) {
  dialog.ask = next
  dialog.busy = false
  dialog.open = true
}

export async function attempt(run: () => Promise<unknown>) {
  try {
    await run()
    return true
  } catch (err) {
    say(err instanceof ApiError && err.status ? err.message : t('live.lost'), 'error')
    return false
  }
}

export async function confirmAsk() {
  if (!dialog.ask || dialog.busy) return
  dialog.busy = true
  await attempt(dialog.ask.run)
  dialog.busy = false
  dialog.open = false
}
