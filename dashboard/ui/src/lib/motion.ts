import { createWebRuntime, type Keyframes, type AnimateOptions, type SpringName, type WebMotionScope, type WebRuntime } from '@rafaelaugusto/jolt/web'
import { press } from '@rafaelaugusto/jolt/web/press'
import { pointerFollow } from '@rafaelaugusto/jolt/web/gestures'
import { bind } from '@rafaelaugusto/jolt/web/values'
import { onBeforeUnmount, onMounted, type Directive } from 'vue'

export const rt: WebRuntime = createWebRuntime(document)
export const effects = createWebRuntime(document)

export const calm = () => rt.reducedMotion()

export function useScope(setup: (scope: WebMotionScope) => void | (() => void)) {
  let scope: WebMotionScope | undefined
  let cleanup: void | (() => void)
  onMounted(() => {
    scope = rt.scope()
    cleanup = setup(scope)
  })
  onBeforeUnmount(() => {
    cleanup?.()
    scope?.dispose()
  })
}

export async function play(el: HTMLElement, frames: Keyframes | string, options?: AnimateOptions | SpringName) {
  if (!el.isConnected) return
  await rt.animate(el, frames, options).finished
  if (el.isConnected) rt.release(el)
}

export function wait(ms: number) {
  return new Promise<void>((r) => setTimeout(r, ms))
}

const rising = new WeakSet<HTMLElement>()

export const vRise: Directive<HTMLElement, number | undefined> = {
  mounted(el, { value = 0 }) {
    if (calm() || document.hidden) return
    rising.add(el)
    rt.animate(
      el,
      { opacity: [0, 1], y: [18, 0] },
      { delay: Math.min(value, 14) * 38, opacity: { type: 'tween', duration: 260 }, y: { type: 'spring', bounce: 0.28, duration: 620 } },
    ).finished.then(() => {
      if (rising.delete(el) && el.isConnected) rt.release(el)
    })
  },
  beforeUnmount(el) {
    rising.delete(el)
    rt.release(el)
  },
}

const presses = new WeakMap<HTMLElement, { dispose(): void }>()

export const vPress: Directive<HTMLElement, number | undefined> = {
  mounted(el, { value = 0.96 }) {
    presses.set(el, press(rt, el, { scale: value }, { transition: 'bouncy' }))
  },
  beforeUnmount(el) {
    presses.get(el)?.dispose()
  },
}

const tilts = new WeakMap<HTMLElement, () => void>()

export const vTilt: Directive<HTMLElement, number | undefined> = {
  mounted(el, { value = 7 }) {
    const enter = () => {
      const inner = el.firstElementChild as HTMLElement
      const follow = pointerFollow(rt, el, { spring: { stiffness: 260, damping: 20 } })
      const binding = bind(rt, inner, {
        rotateX: follow.y.to([-1, 1], [value, -value]),
        rotateY: follow.x.to([-1, 1], [-value, value]),
        scale: follow.presence.to([0, 1], [1, 1.015]),
      })
      tilts.set(el, () => {
        binding.dispose()
        follow.dispose()
      })
    }
    el.addEventListener('pointerenter', enter, { once: true })
  },
  beforeUnmount(el) {
    tilts.get(el)?.()
  },
}
