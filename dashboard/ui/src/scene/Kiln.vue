<script setup lang="ts">
import { particles } from '@rafaelaugusto/jolt/web/effects'
import { motionValue, springValue } from '@rafaelaugusto/jolt/web/values'
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import { t } from '../lib/i18n'
import { calm, rt, wait } from '../lib/motion'
import { heat, mood } from '../lib/overview'
import { flame } from './flame'

const root = useTemplateRef<HTMLElement>('root')
const body = useTemplateRef<HTMLElement>('body')
const smoke = useTemplateRef<HTMLElement>('smoke')
const sparks = useTemplateRef<HTMLElement>('sparks')
const bubble = useTemplateRef<HTMLElement>('bubble')
const layers = [useTemplateRef<SVGPathElement>('f1'), useTemplateRef<SVGPathElement>('f2'), useTemplateRef<SVGPathElement>('f3')]
const face = useTemplateRef<SVGGElement>('face')
const eyes = useTemplateRef<SVGGElement>('eyes')
const glow = useTemplateRef<SVGElement>('glow')

const quip = ref('')
const grin = ref(false)
const look = computed(() => {
  if (grin.value) return 'grin'
  return { fresh: 'smile', cold: 'sleep', failed: 'worry', busy: 'smile', waiting: 'oh', idle: 'sleep' }[mood.value]
})

const own = <T extends { dispose(): void }>(v: T) => {
  owned.push(v)
  return v
}
const owned: { dispose(): void }[] = []

const clock = own(motionValue(rt, 0))
const fuel = own(motionValue(rt, 0))
const power = own(springValue(rt, fuel, { stiffness: 60, damping: 9 }))
const squash = own(motionValue(rt, 1))
const gaze = { x: own(motionValue(rt, 0)), y: own(motionValue(rt, 0)) }
const eye = { x: own(springValue(rt, gaze.x, { stiffness: 220, damping: 22 })), y: own(springValue(rt, gaze.y, { stiffness: 220, damping: 22 })) }
const lids = own(motionValue(rt, 1))

function draw() {
  const p = Math.max(0.05, power.get())
  const s = squash.get()
  const time = clock.get()
  const x = 150
  const y = 378
  const lean = eye.x.get() * 9
  const wild = 0.5 + p * 0.6
  const tall = (36 + p * 78) * s
  const wide = (20 + p * 20) * (2 - s)
  const sizes = [1, 0.7, 0.42]
  const heights = [1, 0.72, 0.45]
  layers.forEach((l, i) =>
    l.value?.setAttribute('d', flame({ x, y: y - i * 2, width: wide * sizes[i], height: tall * heights[i], lean: lean * heights[i], time, phase: i * 1.4, wild })),
  )
  const fy = y - tall * 0.24
  const fs = 0.62 + p * 0.5
  face.value?.setAttribute('transform', `translate(${(x + lean * 0.25).toFixed(1)} ${fy.toFixed(1)}) scale(${fs.toFixed(3)} ${(fs * (0.4 + s * 0.6)).toFixed(3)})`)
  eyes.value?.setAttribute('transform', `translate(${(eye.x.get() * 3.4).toFixed(2)} ${(eye.y.get() * 2.6).toFixed(2)}) scale(1 ${lids.get().toFixed(2)})`)
  glow.value?.setAttribute('opacity', Math.min(1, 0.25 + p * 0.7 + Math.sin(time * 7) * 0.03).toFixed(3))
}

let burning: ReturnType<typeof rt.animate> | undefined
let fume: ReturnType<typeof particles> | undefined
let visible = true
let alive = true

function aim(e: PointerEvent) {
  const box = root.value?.getBoundingClientRect()
  if (!box || !visible) return
  const dx = e.clientX - (box.left + box.width / 2)
  const dy = e.clientY - (box.top + box.height * 0.83)
  const d = Math.hypot(dx, dy) || 1
  const k = Math.min(1, d / 180)
  gaze.x.set((dx / d) * k)
  gaze.y.set((dy / d) * k)
}

function burn() {
  fume?.dispose()
  fume = undefined
  if (!smoke.value || calm() || heat.value < 0.3 || !visible) return
  fume = particles(rt, smoke.value, {
    colors: ['#c9c1cf', '#b5acbd', '#ddd6e0'], shape: 'circle', source: 'bottom', rate: 2 + heat.value * 7, lifetime: 2600, size: 17,
    velocity: 46, velocityRange: 18, angle: 0, spread: 24, gravity: -14, fadeOut: true,
  })
}

async function blink() {
  while (alive) {
    await wait(2200 + Math.random() * 4200)
    if (!alive) return
    if (visible && !document.hidden && !calm()) rt.animate(lids, [1, 0.08, 1], { duration: 170, ease: 'easeInOut' })
  }
}

const seen = new IntersectionObserver(([e]) => {
  visible = e.isIntersecting
  if (visible) burning?.play()
  else burning?.pause()
  burn()
})

onMounted(() => {
  draw()
  for (const v of [clock, power, squash, eye.x, eye.y, lids]) v.subscribe(draw)
  fuel.set(heat.value)
  if (!calm()) burning = rt.animate(clock, [0, 900], { type: 'tween', duration: 900_000, ease: 'linear', repeat: Infinity })
  seen.observe(root.value!)
  window.addEventListener('pointermove', aim, { passive: true })
  blink()
})

onBeforeUnmount(() => {
  alive = false
  clearTimeout(hush)
  clearInterval(pumping)
  seen.disconnect()
  window.removeEventListener('pointermove', aim)
  fume?.dispose()
  burning?.stop()
  for (const v of owned.reverse()) v.dispose()
})

watch(heat, (h) => {
  fuel.set(h)
  burn()
})

function spit(colors: string[], count = 26) {
  if (!sparks.value || calm()) return
  particles(rt, sparks.value, {
    colors, shape: 'circle', source: 'bottom', rate: count * 4, lifetime: 900, size: 5, velocity: 190, velocityRange: 110, angle: 0, spread: 78,
    gravity: 260, duration: 240, fadeOut: true,
  })
}

const flames = ['#ffd27a', '#ff9a3d', '#ff6a1f']

function gulp(force = 1) {
  if (!body.value || calm()) return
  rt.animate(body.value, { scaleX: [1, 1 + 0.03 * force, 1 - 0.015 * force, 1], scaleY: [1, 1 - 0.04 * force, 1 + 0.02 * force, 1] }, { duration: 420, ease: 'easeOut' })
  rt.animate(squash, [1, 1.22, 0.94, 1], { duration: 520, ease: 'easeOut' })
}

function cough() {
  spit(['#8b8694', '#5c5568', '#b5acbd'], 20)
  if (body.value && !calm()) rt.animate(body.value, { x: [0, -5, 5, -3, 2, 0], rotate: [0, -0.8, 0.8, -0.4, 0] }, { duration: 460 })
}

let hush = 0
let turn = 0

function talk(key: string) {
  const lines = t(`quip.${key}`).split('\n')
  quip.value = lines[turn++ % lines.length]
  clearTimeout(hush)
  hush = window.setTimeout(() => (quip.value = ''), 3400)
  const el = bubble.value
  if (el && !calm()) rt.animate(el, { scale: [0.6, 1], rotate: [-6, 0], y: [14, 0] }, 'bouncy')
}

let pumping = 0

function pump() {
  clearInterval(pumping)
  grin.value = true
  let k = 0
  pumping = window.setInterval(() => {
    k++
    fuel.set(Math.min(1.7, heat.value + 0.2 + k * 0.09))
    if (k % 4 === 0) spit(flames, 6)
  }, 90)
  if (body.value && !calm()) rt.animate(body.value, { scaleX: 1.025, scaleY: 0.97 }, 'snappy')
}

async function release() {
  if (!pumping) return
  clearInterval(pumping)
  pumping = 0
  spit(flames, 44)
  gulp(1.6)
  talk(mood.value)
  fuel.set(heat.value)
  await wait(900)
  grin.value = false
}

defineExpose({ gulp, cough, spit: () => spit(['#26af98', '#ffd27a', '#8fe3d4'], 20), talk })
</script>

<template>
  <div ref="root" class="kiln" :class="mood">
    <div ref="smoke" class="smoke" aria-hidden="true" />
    <button
      ref="body"
      class="body"
      type="button"
      :aria-label="t('hero.poke')"
      @pointerdown="pump"
      @pointerup="release"
      @pointerleave="release"
      @pointercancel="release"
      @keydown.enter.prevent="pump"
      @keydown.space.prevent="pump"
      @keyup="release"
      @blur="release"
      @contextmenu.prevent
    >
      <svg viewBox="0 0 300 410" aria-hidden="true">
        <defs>
          <clipPath id="k-body"><path d="M38 396C18 306 38 224 92 170c24-25 30-58 30-102h56c0 44 6 77 30 102 54 54 74 136 54 226z" /></clipPath>
          <clipPath id="k-mouth"><path d="M88 392V304a62 62 0 0 1 124 0v88z" /></clipPath>
          <linearGradient id="k-side" x1="0" x2="1"><stop offset="0" stop-color="#fff" stop-opacity=".2" /><stop offset=".35" stop-color="#fff" stop-opacity="0" /><stop offset="1" stop-color="#1b0a1e" stop-opacity=".42" /></linearGradient>
          <radialGradient id="k-glow" cx=".5" cy=".95" r=".85"><stop offset="0" stop-color="#ffb04d" /><stop offset=".45" stop-color="#f0551a" stop-opacity=".75" /><stop offset="1" stop-color="#f0551a" stop-opacity="0" /></radialGradient>
          <pattern id="k-bricks" width="40" height="26" patternUnits="userSpaceOnUse"><path class="mortar" d="M0 0h40M0 13h40M10 0v13M30 13v13" /></pattern>
        </defs>
        <g class="collar"><rect x="6" y="318" width="50" height="78" rx="10" /><rect x="244" y="318" width="50" height="78" rx="10" /></g>
        <path class="clay" d="M38 396C18 306 38 224 92 170c24-25 30-58 30-102h56c0 44 6 77 30 102 54 54 74 136 54 226z" />
        <g clip-path="url(#k-body)">
          <rect width="300" height="410" fill="url(#k-bricks)" />
          <path class="strap" d="M30 214q120 26 240 0M112 120q38 9 76 0" />
          <rect width="300" height="410" fill="url(#k-side)" />
        </g>
        <rect class="lip" x="112" y="54" width="76" height="20" rx="8" />
        <path class="arch" d="M80 392V304a70 70 0 0 1 140 0v88" />
        <path class="hole" d="M88 392V304a62 62 0 0 1 124 0v88z" />
        <g clip-path="url(#k-mouth)">
          <rect ref="glow" x="80" y="230" width="140" height="170" fill="url(#k-glow)" />
          <path ref="f1" class="f1" /><path ref="f2" class="f2" /><path ref="f3" class="f3" />
          <g ref="face" class="face" :class="look">
            <g ref="eyes" class="open"><ellipse cx="-11" cy="0" rx="4.6" ry="6.4" /><ellipse cx="11" cy="0" rx="4.6" ry="6.4" /><circle cx="-9.4" cy="-2.2" r="1.7" /><circle cx="12.6" cy="-2.2" r="1.7" /></g>
            <path class="shut" d="M-16 0q5 5 10 0M6 0q5 5 10 0" />
            <path class="brow" d="M-17-9l9-4M17-9l-9-4" />
            <path class="m smile" d="M-6 10q6 6 12 0" /><path class="m grin" d="M-8 9q8 14 16 0z" /><ellipse class="m oh" cx="0" cy="13" rx="3.4" ry="4" /><path class="m worry" d="M-5 14q5-5 10 0" /><path class="m sleep" d="M-3 11h6" />
            <circle class="blush" cx="-19" cy="9" r="4" /><circle class="blush" cx="19" cy="9" r="4" />
          </g>
        </g>
        <path class="sill" d="M74 392h152" />
      </svg>
    </button>
    <div ref="sparks" class="sparks" aria-hidden="true" />
    <span v-if="look === 'sleep'" class="zzz" aria-hidden="true"><i>z</i><i>z</i><i>z</i></span>
    <p class="say" :class="{ on: quip }" role="status"><span ref="bubble">{{ quip }}</span></p>
  </div>
</template>

<style scoped>
.kiln {
  position: relative;
  width: 100%;
  height: 100%;
}
.body {
  display: block;
  width: 100%;
  height: 100%;
  transform-origin: 50% 96%;
  touch-action: manipulation;
  -webkit-tap-highlight-color: transparent;
  user-select: none;
}
.body:focus-visible {
  outline-offset: 0;
  border-radius: 40px;
}
svg {
  display: block;
  width: 100%;
  height: 100%;
  overflow: visible;
}
.clay {
  fill: #c9633c;
}
.mortar {
  fill: none;
  stroke: #8e3a20;
  stroke-opacity: 0.42;
  stroke-width: 2;
}
.strap {
  fill: none;
  stroke: #3b2436;
  stroke-width: 8;
}
.collar rect,
.lip {
  fill: #3b2436;
}
.arch {
  fill: none;
  stroke: #f0b58c;
  stroke-width: 17;
  stroke-dasharray: 21 3;
}
.hole {
  fill: #22101f;
}
.sill {
  stroke: #3b2436;
  stroke-width: 10;
  stroke-linecap: round;
}
.f1 { fill: #f25a16; }
.f2 { fill: #ff9d2e; }
.f3 { fill: #ffe08a; }
.open ellipse,
.grin.m,
.oh.m {
  fill: #43160d;
}
.open circle {
  fill: #fff;
}
.shut,
.brow,
.m {
  fill: none;
  stroke: #43160d;
  stroke-width: 2.6;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.m,
.shut,
.brow {
  display: none;
}
.blush {
  fill: #ff5a2a;
  opacity: 0.55;
}
.face.smile .m.smile,
.face.grin .m.grin,
.face.oh .m.oh,
.face.worry .m.worry,
.face.sleep .m.sleep,
.face.sleep .shut,
.face.worry .brow {
  display: inline;
}
.face.grin .m.grin,
.face.oh .m.oh {
  fill: #43160d;
}
.face.sleep .open {
  display: none;
}
.smoke {
  position: absolute;
  left: 22%;
  width: 56%;
  bottom: 85%;
  height: 190px;
  pointer-events: none;
  filter: blur(3px);
  opacity: 0.6;
}
.sparks {
  position: absolute;
  left: -10%;
  right: -10%;
  bottom: 12%;
  height: 70%;
  pointer-events: none;
}
.zzz {
  position: absolute;
  left: 71%;
  top: 58%;
  font: 750 22px/1 var(--display);
  color: var(--ink-2);
  pointer-events: none;
}
.zzz i {
  position: absolute;
  font-style: normal;
  opacity: 0;
  animation: doze 3.6s ease-in infinite;
}
.zzz i:nth-child(2) { animation-delay: 1.2s; }
.zzz i:nth-child(3) { animation-delay: 2.4s; }
@keyframes doze {
  from { transform: translate(0, 0) scale(0.6); opacity: 0; }
  25% { opacity: 0.9; }
  to { transform: translate(34px, -86px) scale(1.5) rotate(14deg); opacity: 0; }
}
.say {
  position: absolute;
  z-index: 3;
  right: 76%;
  top: 30%;
  width: max-content;
  max-width: 230px;
  opacity: 0;
  transition: opacity 0.2s;
  pointer-events: none;
}
.say.on {
  opacity: 1;
}
.say span {
  display: block;
  padding: 12px 18px;
  border-radius: 22px 22px 5px 22px;
  background: var(--panel);
  box-shadow: var(--shadow-float);
  font: 620 16px/1.3 var(--display);
  letter-spacing: -0.01em;
  transform-origin: 100% 100%;
}
</style>
