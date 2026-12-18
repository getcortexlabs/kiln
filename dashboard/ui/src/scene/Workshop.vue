<script setup lang="ts">
import { pointerFollow } from '@rafaelaugusto/jolt/web/gestures'
import { bind } from '@rafaelaugusto/jolt/web/values'
import { particles } from '@rafaelaugusto/jolt/web/effects'
import { onBeforeUnmount, ref, useTemplateRef } from 'vue'
import { t } from '../lib/i18n'
import { calm, effects, rt, useScope } from '../lib/motion'
import { heat, mood } from '../lib/overview'

const stage = useTemplateRef('stage')
const float = useTemplateRef('float')
const sprite = useTemplateRef('sprite')
const sparks = useTemplateRef('sparks')
const quip = ref('')
let turn = 0
let timer = 0
let drag: { id: number; x: number; y: number } | undefined
let burst: ReturnType<typeof particles> | undefined

useScope(() => {
  if (calm() || !stage.value || !float.value) return
  const el = float.value
  const follow = pointerFollow(effects, stage.value, { spring: { stiffness: 135, damping: 16 } })
  const pose = bind(effects, el, {
    x: follow.x.to([-1, 1], [-12, 12]),
    y: follow.y.to([-1, 1], [-7, 7]),
    rotate: follow.x.to([-1, 1], [-7, 7]),
  })
  const geometry = effects.observeGeometry(el)
  return () => {
    pose.dispose()
    geometry.dispose()
    follow.dispose()
    effects.release(el)
  }
})

function grab(e: PointerEvent) {
  if (!sprite.value || e.button || drag) return
  sprite.value.setPointerCapture(e.pointerId)
  drag = { id: e.pointerId, x: e.clientX, y: e.clientY }
  quip.value = ''
}

function pull(e: PointerEvent) {
  if (!sprite.value || e.pointerId !== drag?.id || calm()) return
  const x = 110 * Math.tanh((e.clientX - drag.x) / 125)
  const y = 70 * Math.tanh((e.clientY - drag.y) / 90)
  rt.set(sprite.value, { x, y, rotate: x / 4 })
}

function release(e: PointerEvent) {
  if (e.pointerId !== drag?.id) return
  drag = undefined
  if (sprite.value && !calm()) rt.animate(sprite.value, { x: 0, y: 0, rotate: 0 }, 'bouncy')
}

function poke() {
  const lines = t(`quip.${mood.value}`).split('\n')
  quip.value = lines[turn++ % lines.length]
  clearTimeout(timer)
  timer = window.setTimeout(() => quip.value = '', 2900)
  if (!sprite.value || !sparks.value || calm()) return
  rt.animate(sprite.value, { scale: [0.83, 1.12, 0.97, 1] }, { duration: 560, ease: 'easeOut' })
  burst?.dispose()
  burst = particles(effects, sparks.value, {
    colors: ['#ffce54', '#ff8532', '#fff8bf'], shape: 'circle', source: 'bottom', rate: 135, lifetime: 1020,
    size: 5, velocity: 260, velocityRange: 100, spread: 120, angle: 0, gravity: 350, duration: 225, fadeOut: true,
  })
}
onBeforeUnmount(() => {
  clearTimeout(timer)
  burst?.dispose()
  if (sprite.value) rt.release(sprite.value)
})
</script>

<template>
  <section ref="stage" class="shop">
    <div class="copy"><slot /></div>
    <div class="embers" aria-hidden="true">
      <i v-for="n in 14" :key="n" :style="{ left: 38 + (n * 31 % 45) + '%', animationDelay: -n * 1.34 + 's' }" />
    </div>
    <div class="spirit">
      <div v-if="!quip" class="hint" aria-hidden="true">
        {{ t('hero.poke') }}
        <svg viewBox="0 0 64 34" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
          <path d="M3 13c11 19 29 16 26 4-3-10-17-1-6 8 10 8 29 1 36-18m-11 4 12-7 1 13"/>
        </svg>
      </div>
      <svg class="twinkle" viewBox="0 0 46 46" aria-hidden="true">
        <path d="M17 8c2 14 4 16 14 18-10 2-12 4-14 18C15 30 13 28 3 26 13 24 15 22 17 8M36 0c1 7 3 9 8 10-5 1-7 3-8 10-1-7-3-9-8-10 5-1 7-3 8-10"/>
      </svg>
      <div class="glow" :style="{ opacity: .28 + heat * .72 }" />
      <div ref="sparks" class="sparks" aria-hidden="true" />
      <button ref="sprite" type="button" :aria-label="t('hero.poke')" @pointerdown="grab" @pointermove="pull"
        @lostpointercapture="release" @click="poke">
        <span ref="float" class="float"><img src="../assets/ember.webp" alt="" draggable="false" /></span>
      </button>
      <span class="quip" aria-live="polite">{{ quip }}</span>
    </div>
  </section>
</template>

<style scoped>
.shop {
  position: relative;
  display: flex;
  align-items: center;
  min-height: clamp(222px, 18vw, 285px);
  background: linear-gradient(90deg, #0610298c, transparent 70%), url('../assets/valley.webp') center 58% / cover #071332;
  border-radius: 24px;
  color: #fffaf2;
  isolation: isolate;
}
.copy { padding: 30px 0 30px 4%; width: 56%; overflow-wrap: anywhere; }
.spirit {
  position: absolute;
  width: min(24%, 302px);
  aspect-ratio: 1;
  left: 65%;
  top: 48%;
  translate: -50% -50%;
}
button, .glow, .sparks { position: absolute; inset: 0; }
.embers { position: absolute; inset: 0; overflow: hidden; pointer-events: none; }
.embers i {
  position: absolute; bottom: -10px; width: 4px; height: 4px; background: #ffce58;
  box-shadow: 0 0 6px 2px #ff8726a8; border-radius: 50%; animation: drift 6s linear infinite;
}
.embers i:nth-child(odd) { animation-duration: 4.3s; width: 2px; height: 2px; }
@keyframes drift {
  0%, 92%, 100% { opacity: 0; }
  35% { opacity: 1; }
  to { transform: translate(35px,-280px); }
}
.twinkle { position: absolute; width: 13%; top: 17%; left: 6%; fill: #fff3bd; animation: shine 3.6s ease-in-out infinite; }
@keyframes shine { 50% { transform: scale(.75) rotate(12deg); opacity: .7; } }
.hint {
  position: absolute; right: 98%; white-space: nowrap; top: 69%; rotate: -8deg;
  color: #fff6d5; font: italic 680 16px/1.2 var(--display);
}
.hint svg { width: 52px; display: inline-block; vertical-align: middle; margin-left: 8px; }
@media (max-width: 970px) { .hint { display: none; } }
@media (min-width: 971px) { .quip:not(:empty) { max-width: min(155px, 94%); } }
@media (max-width: 620px) { .twinkle { left: 8%; top: 9%; } }
@media (prefers-reduced-motion: reduce) { .embers { display: none; } }
.glow {
  inset: -12%;
  background: radial-gradient(closest-side,#ff9d24ae, transparent);
  transition: opacity 1s;
  pointer-events: none;
}
.sparks { pointer-events: none; inset: -15% 0 20%; }
button { cursor: grab; touch-action: none; user-select: none; border-radius: 50%; }
button:active { cursor: grabbing; }
.float { display: block; pointer-events: none; }
img { display: block; width: 100%; pointer-events: none; filter: drop-shadow(0 15px 12px #12051666); animation: bob 4s ease-in-out infinite; }
@keyframes bob {
  0%,100% { transform: translateY(2%) rotate(-5deg); }
  50% { transform: translateY(-2%) rotate(1deg); }
}
.quip:not(:empty) {
  position: absolute;
  top: 12%;
  left: 88%;
  padding: 8px 15px;
  color: #152035;
  background: #fffaf2;
  font: 700 14px/1.25 var(--display);
  width: max-content;
  max-width: 155px;
  border-radius: 18px 18px 18px 2px;
  rotate: 5deg;
  box-shadow: var(--shadow-float);
  pointer-events: none;
}
@media (max-width: 970px) {
  .spirit { width: 30%; left: 69%; }
  .quip:not(:empty) { left: 58%; top: 69%; max-width: 89%; }
}
@media (max-width: 620px) {
  .shop { overflow: clip; min-height: 224px; border-radius: 20px; background-position: 75% center; background-image: linear-gradient(90deg,#061029e6, #06102977 53%, transparent), url('../assets/valley.webp'); }
  .copy { padding: 21px 0 21px 19px; width: 61%; }
  .spirit { left: 80%; width: 42%; top: 46%; }
  .quip:not(:empty) { top: 85%; left: 0; rotate: 0deg; font-size: 12px; padding: 7px 10px; border-radius: 12px; }
}
</style>
