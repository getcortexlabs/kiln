<script setup lang="ts">
import { IconPause, IconPlay } from '@getcortexlabs/mavis-web/icons'
import { JoltTransitionGroup } from '@rafaelaugusto/jolt/web/vue'
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { send } from '../lib/api'
import { boot } from '../lib/boot'
import { span } from '../lib/format'
import { t } from '../lib/i18n'
import { vPress } from '../lib/motion'
import { refreshOverview } from '../lib/overview'
import type { Queue } from '../lib/types'
import { ask, attempt, say } from '../lib/ui'
import Num from './Num.vue'
import Pot from './Pot.vue'

const props = defineProps<{ queue: Queue; full?: boolean }>()
const emit = defineEmits<{ changed: [] }>()
const busy = ref(false)

const max = 9
const pots = computed(() => Array.from({ length: Math.min(max, props.queue.enqueued) }, (_, i) => i).reverse())
const fires = computed(() => Array.from({ length: Math.min(8, props.queue.processing) }, (_, i) => i))
const metrics = computed(() => props.full
  ? ['enqueued','processing','scheduled','throttled'] as const
  : ['enqueued','processing'] as const)

const to = (state: string) => ({ path: `/jobs/${state}`, query: { queue: props.queue.name } })

async function act(op: 'pause' | 'resume') {
  await send(`/queues/${encodeURIComponent(props.queue.name)}/${op}`)
  say(t(op === 'pause' ? 'flash.queue_paused' : 'flash.queue_resumed'))
  emit('changed')
  refreshOverview()
}

async function toggle() {
  if (!props.queue.paused) {
    ask({ title: `${t('action.pause')} ${props.queue.name}?`, text: t('queues.confirm_pause', { name: props.queue.name }), verb: t('action.pause'), run: () => act('pause') })
    return
  }
  busy.value = true
  await attempt(() => act('resume'))
  busy.value = false
}
</script>

<template>
  <div class="lane" :class="{ paused: queue.paused, full }">
    <div class="who">
      <RouterLink class="name clip" :to="to('enqueued')">{{ queue.name }}</RouterLink>
      <small v-if="queue.paused" class="state">{{ t('queue.paused') }}</small>
      <small v-else-if="queue.latency_ms >= 1000" class="dim num" :title="t('col.latency')">{{ t('queue.oldest', { t: span(queue.latency_ms) }) }}</small>
      <small v-else class="dim">{{ t('queue.clear') }}</small>
    </div>
    <RouterLink class="track" :to="to('enqueued')" tabindex="-1" aria-hidden="true">
      <span v-if="queue.enqueued > max" class="extra num">+{{ queue.enqueued - max }}</span>
      <JoltTransitionGroup tag="span" class="pots" move="snappy">
        <span v-for="i in pots" :key="i" class="pot"><Pot state="enqueued" :seed="`${queue.name}${i}`" :size="30" /></span>
      </JoltTransitionGroup>
      <span class="gate"><i /></span>
      <span class="fires">
        <i v-for="i in fires" :key="i" :style="{ animationDelay: `${i * -0.37}s` }" />
      </span>
    </RouterLink>
    <dl>
      <div v-for="s in metrics" :key="s">
        <dt>{{ t('col.' + s) }}</dt>
        <dd><RouterLink :class="'s-' + s" :to="to(s)" :aria-label="queue.name + ' · ' + t('col.' + s) + ' · ' + queue[s]"><Num :value="queue[s]" /></RouterLink></dd>
      </div>
    </dl>
    <button v-if="full && boot.write" v-press="0.88" class="switch" type="button" :disabled="busy" :title="t(queue.paused ? 'action.resume' : 'action.pause')" :aria-label="`${t(queue.paused ? 'action.resume' : 'action.pause')} ${queue.name}`" @click="toggle">
      <IconPlay v-if="queue.paused" /><IconPause v-else />
    </button>
  </div>
</template>

<style scoped>
.lane {
  display: grid;
  grid-template-columns: minmax(90px, 150px) minmax(0, 1fr) auto;
  align-items: center;
  gap: 20px;
  padding: 12px 20px;
}
.lane.full { grid-template-columns: minmax(90px, 150px) minmax(0, 1fr) auto auto; }
.who {
  display: grid;
}
.name {
  font: 650 16px/1.35 var(--display);
  letter-spacing: -0.01em;
}
.name:hover {
  color: var(--ember-ink);
}
small {
  font-size: 12px;
}
.state {
  color: var(--ember-ink);
  font-weight: 600;
}
.track {
  position: relative;
  display: flex;
  align-items: flex-end;
  height: 46px;
  padding: 0 14px 9px;
  border-radius: 14px;
  background: var(--raised);
  overflow: hidden;
}
.track::after {
  content: '';
  position: absolute;
  inset: auto 0 0;
  height: 9px;
  background: repeating-linear-gradient(105deg, transparent 0 10px, color-mix(in srgb, var(--ink) 9%, transparent) 10px 14px) 0 0 / 14.49px 100%, var(--line-strong);
  animation: slide 0.9s linear infinite;
}
.paused .track::after {
  animation-play-state: paused;
}
@keyframes slide {
  to { background-position: 14.49px 0, 0 0; }
}
.pots {
  flex: 1;
  display: flex;
  justify-content: flex-end;
  min-width: 0;
}
.pot {
  flex: 0 1 26px;
  min-width: 10px;
}
.extra {
  position: absolute;
  z-index: 1;
  left: 8px;
  top: 8px;
  padding: 1px 8px;
  border-radius: 99px;
  background: var(--panel);
  font-size: 12px;
  font-weight: 650;
}
.gate {
  position: relative;
  flex: none;
  align-self: stretch;
  width: 30px;
}
.gate i {
  position: absolute;
  left: 13px;
  bottom: 0;
  width: 5px;
  height: 30px;
  border-radius: 3px;
  background: repeating-linear-gradient(var(--ember) 0 6px, var(--panel) 6px 12px);
  transform-origin: 50% 100%;
  transform: scaleY(0);
  transition: transform 0.5s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.paused .gate i {
  transform: none;
}
.fires {
  flex: none;
  display: flex;
  align-items: flex-end;
  gap: 3px;
  width: 116px;
}
.fires i {
  width: 11px;
  height: 21px;
  border-radius: 50% 50% 46% 46% / 72% 72% 28% 28%;
  background: radial-gradient(circle at 50% 78%, #ffe08a 0 22%, #ff9d2e 42%, #f25a16 76%);
  transform-origin: 50% 100%;
  animation: lick 0.9s ease-in-out infinite;
}
@keyframes lick {
  0%, 100% { transform: scale(1, 0.9) rotate(-3deg); }
  40% { transform: scale(0.88, 1.12) rotate(4deg); }
  70% { transform: scale(1.06, 0.94) rotate(-2deg); }
}
dl {
  display: flex;
  gap: 18px;
}
dl div {
  min-width: 58px;
  text-align: right;
}
dt {
  color: var(--ink-3);
  font-size: 11.5px;
}
dd {
  font: 680 19px/1.25 var(--display);
  letter-spacing: -0.02em;
}
.switch {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: var(--raised);
  color: var(--ink-2);
}
.switch:hover {
  color: var(--ember-ink);
}
.paused .switch {
  background: var(--ember);
  color: #fff;
}
.switch svg {
  width: 17px;
  height: 17px;
  fill: currentColor;
}
dd a:hover { color: var(--s); }
@media (max-width: 960px) {
  .lane.full { grid-template-columns: minmax(0,1fr) auto auto; gap: 12px; }
  .full .track { grid-column: 1/-1; order: 3; }
}
@media (max-width: 650px) {
  .lane, .lane.full { grid-template-columns: minmax(0,1fr) auto; gap: 10px; padding: 14px; }
  .track { grid-column: 1 / -1; order: 3; }
  .full dl { grid-column: 1/-1; justify-content: space-between; gap: 5px; }
  .full .switch { grid-column: 2; grid-row: 1; }
  .full dt { font-size: clamp(10px, 2.75vw, 11.5px); }
  dl div { min-width: 0; }
  .fires { width: 30%; }
}
</style>
