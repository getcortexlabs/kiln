<script setup lang="ts">
import { MSegmentedControl } from '@getcortexlabs/mavis-web'
import { IconChartColumn, IconTable } from '@getcortexlabs/mavis-web/icons'
import { motionValue, springValue } from '@rafaelaugusto/jolt/web/values'
import { computed, nextTick, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue'
import { read } from '../../lib/api'
import { clock, num, tick } from '../../lib/format'
import { t } from '../../lib/i18n'
import { useLive } from '../../lib/live'
import { calm, rt, vPress } from '../../lib/motion'
import type { Series } from '../../lib/types'
import Num from '../../parts/Num.vue'

const range = ref<'1h' | '24h'>('1h')
const { data, error } = useLive((signal) => read<Series>(`/series?range=${range.value}`, signal), {
  every: () => (range.value === '1h' ? 5000 : 60_000),
  on: range,
  keep: true,
})

const plot = useTemplateRef<HTMLElement>('plot')
const bars = useTemplateRef<HTMLElement>('bars')
const needle = useTemplateRef<HTMLElement>('needle')
const tip = useTemplateRef<HTMLElement>('tip')
const hover = ref(-1)
const table = ref(false)
const shown = ref<Series>()

const points = computed(() => shown.value?.points ?? [])
const series = ['succeeded', 'failed', 'retried', 'deleted'] as const
type Metric = typeof series[number]
const hidden = ref<Metric[]>([])
const visible = computed(() => series.filter(key => !hidden.value.includes(key)))
const totals = computed(() => {
  const sum = { succeeded: 0, failed: 0, retried: 0, deleted: 0 }
  for (const p of points.value) for (const key of series) sum[key] += p[key]
  return sum
})
const summary = computed(() => visible.value.map(k => num(totals.value[k]) + ' ' + t('chart.' + k)).join(', '))
const empty = computed(() => visible.value.every(key => totals.value[key] === 0))

function toggle(key: Metric) {
  hover.value = -1
  if (hidden.value.includes(key)) hidden.value = hidden.value.filter(k => k !== key)
  else if (visible.value.length > 1) hidden.value.push(key)
}

const scale = computed(() => {
  const top = Math.max(4, ...points.value.map((p) => visible.value.reduce((n,key) => n + p[key], 0)))
  const raw = top / 4
  const mag = 10 ** Math.floor(Math.log10(raw))
  const step = Math.ceil([1, 2, 2.5, 5, 10].map(k => k * mag).find(k => k >= raw)!)
  const lines = Math.ceil(top / step)
  return { max: step * lines, ticks: Array.from({ length: lines + 1 }, (_, i) => i * step) }
})

const labels = computed(() => {
  const n = points.value.length
  if (!n) return []
  const every = Math.ceil(n / 6)
  return points.value.map((p, i) => ({ at: p.at, i })).filter(({ i }) => (n - 1 - i) % every === 0)
})

const share = (n: number) => `${(n / scale.value.max) * 100}%`

const spot = motionValue(rt, 0)
const glide = springValue(rt, spot, { stiffness: 520, damping: 38 })

function placeTip() {
  const x = glide.get()
  const w = plot.value?.clientWidth ?? 0
  if (needle.value) rt.set(needle.value, { x })
  if (tip.value) rt.set(tip.value, { x: Math.max(0, Math.min(w - tip.value.offsetWidth, x - tip.value.offsetWidth / 2)) })
}

const stop = glide.subscribe(placeTip)
onBeforeUnmount(() => {
  stop()
  glide.dispose()
  spot.dispose()
})

function point(i: number) {
  const n = points.value.length
  if (!n || !plot.value) return
  const next = Math.max(0, Math.min(n - 1, i))
  const x = ((next + 0.5) / n) * plot.value.clientWidth
  const fresh = hover.value < 0
  hover.value = next
  spot.set(x)
  if (fresh) nextTick(() => {
    glide.jump?.()
    placeTip()
  })
}

function track(e: PointerEvent) {
  const box = plot.value!.getBoundingClientRect()
  point(Math.floor(((e.clientX - box.left) / box.width) * points.value.length))
}

function key(e: KeyboardEvent) {
  const d = { ArrowLeft: -1, ArrowRight: 1 }[e.key]
  if (e.key === 'Escape') hover.value = -1
  if (!d) return
  e.preventDefault()
  point(hover.value < 0 ? (d > 0 ? 0 : points.value.length - 1) : hover.value + d)
}

function grow() {
  const cols = [...(bars.value?.children ?? [])] as HTMLElement[]
  if (!cols.length || calm() || document.hidden) return
  cols.forEach((c, i) => {
    const stack = c.firstElementChild as HTMLElement
    rt.animate(stack, { scaleY: [0, 1] }, { type: 'spring', bounce: 0.3, duration: 620, delay: i * (420 / cols.length) })
  })
}

watch(data, async (next, last) => {
  if (!next) return
  const from = shown.value
  const switched = !from || from.step !== next.step
  const slid = !switched && from!.points[0]?.at !== next.points[0]?.at
  shown.value = next
  if (!last || switched) {
    hover.value = -1
    await nextTick()
    grow()
  } else if (slid && !calm()) {
    await nextTick()
    if (bars.value) rt.animate(bars.value, { x: [bars.value.clientWidth / next.points.length, 0] }, { duration: 520, ease: 'easeInOut' })
  }
})


const current = computed(() => points.value[hover.value])
const narrow = window.matchMedia('(max-width: 520px)')
const compact = ref(narrow.matches)
const resize = () => (compact.value = narrow.matches)
narrow.addEventListener('change', resize)
onBeforeUnmount(() => narrow.removeEventListener('change', resize))
const options = computed(() => [
  { value: '1h', label: compact.value ? '1h' : t('chart.hour') },
  { value: '24h', label: compact.value ? '24h' : t('chart.day') },
])
const per = computed(() => t(range.value === '1h' ? 'chart.per_minute' : 'chart.per_half_hour'))
</script>

<template>
  <section class="card panel">
    <div class="section-head">
      <div><h2>{{ t('chart.title') }}</h2><small class="dim">{{ per }}</small></div>
      <div class="controls">
        <button v-press class="flip" type="button" :class="{ on: table }" :aria-pressed="table" :title="t('chart.table')" :aria-label="t('chart.table')" @click="table = !table"><IconChartColumn v-if="table" /><IconTable v-else /></button>
        <MSegmentedControl v-model="range" :label="t('chart.range')" :options="options" />
      </div>
    </div>
    <div class="box" :class="{ stale: !!error }">
      <div class="legend">
        <button v-for="key in series" :key="key" v-press type="button" :class="'s-' + key"
          :aria-pressed="visible.includes(key)" :disabled="visible.length === 1 && visible[0] === key"
          :title="t(visible.includes(key) ? 'chart.hide' : 'chart.show', { name: t('chart.' + key) })"
          @click="toggle(key)">
          <span><i />{{ t('chart.' + key) }}</span>
          <b><Num :value="totals[key]" /></b>
        </button>
      </div>
      <div v-if="table" class="table" tabindex="0">
        <table>
          <thead><tr><th>{{ t('col.finished') }}</th><th v-for="key in visible" :key="key" class="r">{{ t('chart.' + key) }}</th></tr></thead>
          <tbody><tr v-for="p in [...points].reverse()" :key="p.at"><td class="num">{{ clock(p.at) }}</td><td v-for="key in visible" :key="key" class="r num">{{ num(p[key]) }}</td></tr></tbody>
        </table>
      </div>
      <div v-else class="chart">
        <div class="axis" aria-hidden="true"><span v-for="n in scale.ticks" :key="n" class="num" :style="{ bottom: share(n) }">{{ tick(n) }}</span></div>
        <div
          ref="plot" class="plot" tabindex="0" role="img"
          :aria-label="`${t('chart.title')}: ${summary}`"
          @pointerdown="track" @pointermove="track" @pointerleave="hover = -1" @keydown="key" @blur="hover = -1"
        >
          <i v-for="n in scale.ticks" :key="n" class="grid" :class="{ base: !n }" :style="{ bottom: share(n) }" />
          <div ref="needle" class="needle" :class="{ on: hover >= 0 }" />
          <div class="window">
            <div :key="shown?.step" ref="bars" class="bars">
              <div v-for="(p, i) in points" :key="p.at" class="col" :class="{ dimmed: hover >= 0 && hover !== i }">
                <div class="stack">
                  <template v-for="key in visible" :key="key">
                    <i v-if="p[key]" :class="'s-' + key" :style="{ height: share(p[key]) }" />
                  </template>
                </div>
              </div>
            </div>
          </div>
          <p v-if="shown && empty" class="quiet">{{ t(range === '1h' ? 'chart.empty_hour' : 'chart.empty_day') }}</p>
          <div ref="tip" class="tip" :class="{ on: current }">
            <template v-if="current">
              <time class="num">{{ clock(current.at) }}</time>
              <p v-for="key in visible" :key="key" :class="'s-' + key"><i /><b class="num">{{ num(current[key]) }}</b> {{ t('chart.' + key) }}</p>
            </template>
          </div>
        </div>
        <div class="times" aria-hidden="true"><span v-for="l in labels" :key="l.at" class="num" :style="{ left: `${((l.i + 0.5) / points.length) * 100}%` }">{{ clock(l.at) }}</span></div>
      </div>
      <p v-if="error" class="dim" role="status">{{ t('chart.error') }}</p>
    </div>
  </section>
</template>

<style scoped>
.controls {
  display: flex;
  align-items: center;
  gap: 10px;
}
.flip {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  color: var(--ink-3);
}
.flip:hover,
.flip.on {
  background: var(--raised);
  color: var(--ink);
}
.flip svg {
  width: 17px;
  height: 17px;
}
.box {
  container-type: inline-size;
  padding-top: 6px;
}
.stale .chart {
  opacity: 0.5;
}
.s-retried { --s: var(--awaiting); }
.legend {
  display: grid; grid-template-columns: repeat(4,minmax(0,1fr));
  gap: 4px; margin: -5px -8px 18px;
}
.legend button {
  display: grid; justify-items: start; gap: 5px;
  padding: 8px; border-radius: 12px; text-align: left; color: var(--ink-2); font-size: 13px;
}
.legend button:hover { background: color-mix(in srgb, var(--s) 9%, transparent); }
.legend button[aria-pressed=false] { opacity: .63; }
.legend button[aria-pressed=false] i { background: transparent; border: 2px solid var(--s); }
.legend button[aria-pressed=false] span { text-decoration: line-through; }
.legend button > span { display: flex; gap: 7px; align-items: center; }
.legend i, .tip i { flex: none; align-self: center; width: 9px; height: 9px; border-radius: 3px; background: var(--s); }
.legend b { color: var(--ink); font: 720 25px/1 var(--display); letter-spacing: -.035em; }
.chart {
  display: grid;
  grid-template-columns: auto 1fr;
  column-gap: 12px;
}
.axis {
  position: relative;
  min-width: 34px;
  height: 178px;
}
.axis span {
  position: absolute;
  right: 0;
  translate: 0 50%;
  color: var(--ink-3);
  font-size: 11.5px;
  white-space: nowrap;
}
.plot {
  position: relative;
  height: 178px;
  border-radius: 6px;
  touch-action: pan-y;
}
.grid {
  position: absolute;
  left: 0;
  right: 0;
  height: 1px;
  border-top: 1px dashed var(--line);
}
.grid.base {
  background: var(--line-strong);
}
.window {
  position: absolute;
  inset: 0 0 1px;
  overflow: hidden;
}
.bars {
  display: flex;
  height: 100%;
}
.col {
  flex: 1;
  min-width: 0;
  display: flex;
  justify-content: center;
  padding: 0 1px;
  transition: opacity 0.15s;
}
.dimmed {
  opacity: 0.45;
}
.stack {
  display: flex;
  flex-direction: column-reverse;
  justify-content: flex-start;
  gap: 1px;
  width: 100%;
  max-width: 24px;
  height: 100%;
  transform-origin: 50% 100%;
}
.stack i {
  min-height: 2px;
  transition: height 0.5s cubic-bezier(0.22, 1, 0.36, 1);
}
.stack i { background: linear-gradient(var(--s), color-mix(in srgb, var(--s) 78%, var(--panel))); }
.stack i:last-child { border-radius: 4px 4px 0 0; }
.needle {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: 1px;
  background: var(--ink-3);
  opacity: 0;
}
.needle.on {
  opacity: 0.6;
}
.tip {
  position: absolute;
  z-index: 2;
  bottom: calc(100% - 54px);
  left: 0;
  padding: 10px 14px;
  border-radius: 16px;
  background: var(--panel);
  box-shadow: var(--shadow-float);
  color: var(--ink-2);
  font-size: 12.5px;
  white-space: nowrap;
  pointer-events: none;
  opacity: 0;
}
.tip.on {
  opacity: 1;
}
.tip time {
  color: var(--ink-3);
}
.tip p {
  display: flex;
  align-items: center;
  gap: 7px;
}
.tip b {
  color: var(--ink);
}
.quiet {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  color: var(--ink-3);
}
.times {
  position: relative;
  grid-column: 2;
  height: 26px;
}
.times span {
  position: absolute;
  top: 8px;
  translate: -50% 0;
  color: var(--ink-3);
  font-size: 11.5px;
  white-space: nowrap;
}
.times span:last-child {
  translate: -80% 0;
}
.table {
  height: 204px;
  overflow: auto;
}
table {
  width: 100%;
  border-collapse: collapse;
}
th {
  position: sticky;
  top: 0;
  background: var(--panel);
  color: var(--ink-3);
  font-weight: 500;
  text-align: left;
}
th,
td {
  padding: 7px 4px;
  border-bottom: 1px solid var(--line);
}
.r {
  text-align: right;
}
@container (max-width: 440px) {
  .legend { grid-template-columns: repeat(2,minmax(0,1fr)); gap: 0; }
  .legend button { font-size: 12px; }
  .legend b { font-size: 20px; }
  .times span:nth-child(odd) { display: none; }
  .col { padding: 0 .5px; }
}
@media (max-width: 620px) {
  .section-head { flex-wrap: wrap; gap: 8px; }
  .axis, .plot { height: 150px; }
}
</style>
