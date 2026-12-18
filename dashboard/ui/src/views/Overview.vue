<script setup lang="ts">
import { MAlert, MButton, MSkeleton } from '@getcortexlabs/mavis-web'
import { IconChevronRight, IconArrowRight, IconServer, IconCpu, IconLayers, IconCalendarClock } from '@getcortexlabs/mavis-web/icons'
import { confetti } from '@rafaelaugusto/jolt/web/effects'
import { computed, onBeforeUnmount, useTemplateRef } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { boot } from '../lib/boot'
import { now, num } from '../lib/format'
import { plural, split, t } from '../lib/i18n'
import { calm, effects, vRise, vPress } from '../lib/motion'
import { connected, mood, onOverview, overview } from '../lib/overview'
import Empty from '../parts/Empty.vue'
import Num from '../parts/Num.vue'
import QueueLane from '../parts/QueueLane.vue'
import ServerCard from '../parts/ServerCard.vue'
import Workshop from '../scene/Workshop.vue'
import Flow from './overview/Flow.vue'
import Throughput from './overview/Throughput.vue'

const router = useRouter()
const party = useTemplateRef<HTMLElement>('party')

const hello = computed(() => {
  const h = new Date(now.value).getHours()
  const name = boot.actor
  if (h < 5) return name ? t('hello.late_name', { name }) : t('hello.late')
  const greeting = t(h < 12 ? 'hello.morning' : h < 18 ? 'hello.afternoon' : 'hello.evening')
  return name ? t('hello.name', { greeting, name }) : greeting
})

const hero = computed(() => {
  const c = overview.value?.counts
  if (!c) return undefined
  const m = mood.value
  if (m === 'failed') return { n: c.failed, title: plural('hero.failed', c.failed), to: '/jobs/failed' }
  if (m === 'busy') return { n: c.processing, title: plural('hero.busy', c.processing), to: '/jobs/processing' }
  if (m === 'waiting') return { n: c.enqueued, title: plural('hero.waiting', c.enqueued), to: '/queues' }
  return { title: t(`hero.${m}.title`) }
})

const fresh = computed(() => split('hero.fresh.text', 'server'))
const queues = computed(() =>
  [...(overview.value?.queue_list ?? [])].sort((a, b) => b.enqueued + b.processing - a.enqueued - a.processing || a.name.localeCompare(b.name)).slice(0, 6),
)
const servers = computed(() => overview.value?.server_list.slice(0, 6) ?? [])

const off = onOverview((next, last) => {
  if (last?.counts.failed && !next.counts.failed && party.value && !calm() && !document.hidden)
    confetti(effects, party.value, { count: 110, colors: ['#eb5e1b', '#26af98', '#ffd27a', '#4c80f5', '#8f80ea'] })
})
onBeforeUnmount(off)
</script>

<template>
  <div class="overview">
    <MAlert v-if="!connected" tone="warning" :title="t('live.lost')" />
    <Workshop v-if="overview && hero">
      <h1 v-rise="0">{{ hello }}<span v-if="!hello.endsWith('?')">!</span></h1>
      <p v-rise="1" class="text">
        <template v-if="hero.n !== undefined"><Num :value="hero.n" /> {{ hero.title }}.</template>
        <template v-else-if="mood === 'fresh'">{{ fresh[0] }}<code>kiln.Server</code>{{ fresh[1] }}</template>
        <template v-else>{{ hero.title }}. {{ t(`hero.${mood}.text`) }}</template>
      </p>
      <div v-if="hero.to" v-rise="2">
        <MButton class="review" :text="t(`hero.${mood}.action`)" @click="router.push(hero.to!)">
          <template #trailing><IconArrowRight /></template>
        </MButton>
      </div>
    </Workshop>
    <MSkeleton v-else-if="connected" :height="235" radius="lg" />
    <div ref="party" class="party" aria-hidden="true" />

    <div v-if="overview" class="vitals">
      <RouterLink v-rise="2" v-press to="/servers" class="card servers">
        <span><IconServer /></span>
        <div>{{ t('nav.servers') }}<b><Num :value="overview.servers" /></b></div>
      </RouterLink>
      <RouterLink v-rise="3" v-press to="/jobs/processing" class="card workers">
        <span><IconCpu /></span>
        <div>{{ t('vital.workers') }}<b><Num :value="overview.running" /><small> / {{ num(overview.workers) }}</small></b></div>
      </RouterLink>
      <RouterLink v-rise="4" v-press to="/queues" class="card queues">
        <span><IconLayers /></span>
        <div>{{ t('nav.queues') }}<b><Num :value="overview.queues" />
          <em v-if="overview.paused_queues">{{ num(overview.paused_queues) }} {{ plural('vital.paused', overview.paused_queues) }}</em>
        </b></div>
      </RouterLink>
      <RouterLink v-rise="5" v-press to="/recurring" class="card recurring">
        <span><IconCalendarClock /></span>
        <div>{{ t('nav.recurring') }}<b><Num :value="overview.recurring" /></b></div>
      </RouterLink>
    </div>

    <div class="analytics">
      <Throughput />
      <Flow v-if="overview" />
    </div>

    <section v-if="overview" class="section">
      <div class="section-head"><h2>{{ t('nav.queues') }}</h2><RouterLink class="more" to="/queues">{{ t('queues.all') }}<IconChevronRight /></RouterLink></div>
      <div class="card lanes">
        <QueueLane v-for="q in queues" :key="q.name" :queue="q" />
        <Empty v-if="!queues.length" state="enqueued" :title="t('overview.no_queues')" :text="t('overview.no_queues_hint')" />
      </div>
    </section>

    <section v-if="overview" class="section">
      <div class="section-head"><h2>{{ t('nav.servers') }}</h2><RouterLink class="more" to="/servers">{{ t('overview.all_servers') }}<IconChevronRight /></RouterLink></div>
      <div v-if="servers.length" class="rack"><ServerCard v-for="s in servers" :key="s.id" :server="s" /></div>
      <div v-else class="card"><Empty state="deleted" :title="t('overview.no_servers')" :text="t('overview.no_servers_hint')" /></div>
    </section>
  </div>
</template>

<style scoped>
.overview {
  position: relative;
}
.party {
  position: absolute;
  inset: 0 0 auto;
  height: 700px;
  z-index: 5;
  pointer-events: none;
}
h1 { font-size: clamp(34px, 3.9vw, 65px); letter-spacing: -.055em; font-weight: 780; text-wrap: pretty; }
h1 span { color: #ff9c42; }
.text { margin: 12px 0 23px; color: #f4f4ff; font-size: clamp(15px, 1.3vw, 19px); text-wrap: pretty; }
.review { background: #fff9ec !important; color: #131c33 !important; }
.review :deep(*) { color: inherit !important; }
.review svg { width: 17px; height: 17px; }
.vitals, .analytics { display: grid; gap: var(--gap); margin-top: var(--gap); }
.vitals { grid-template-columns: repeat(4, minmax(0,1fr)); }
.vitals a {
  display: flex;
  align-items: center;
  gap: clamp(12px, 1vw, 18px);
  padding: 19px clamp(14px,1.55vw,26px);
  color: var(--ink-2);
  font-size: 14px;
  font-weight: 520;

}
.vitals a:hover { border-color: color-mix(in srgb,var(--tint) 50%,var(--line)); box-shadow: var(--shadow-float); }
.vitals a > span {
  display: grid; place-items: center; flex: none;
  width: 48px; height: 48px; border-radius: 16px;
  color: var(--tint); background: color-mix(in srgb,var(--tint) 12%,transparent);
}
.servers { --tint: var(--enqueued); }
.workers { --tint: var(--processing); }
.queues { --tint: var(--awaiting); }
.recurring { --tint: var(--succeeded); }
.vitals a > div::first-letter { text-transform: uppercase; }
.vitals b { display: flex; align-items: baseline; color: var(--ink); font: 730 31px/1.12 var(--display); letter-spacing: -.04em; }
.vitals small { color: var(--ink-3); font-size: 18px; font-weight: 530; margin-left: 5px; }
.vitals em { margin-left: 9px; align-self: center; padding: 3px 8px; border-radius: 99px; background: var(--ember-soft); color: var(--ember-ink); font: 550 11px/1.3 var(--body); letter-spacing: normal; }
.analytics { grid-template-columns: minmax(0, 2fr) minmax(295px,1fr); }
.lanes { padding: 8px 0; }
@media (max-width: 1200px) {
  .vitals a > span { width: 38px; height: 38px; border-radius: 12px; }
  .vitals svg { width: 20px; }
}
@media (max-width: 970px) {
  .analytics { grid-template-columns: minmax(0,1fr); }
  .vitals { grid-template-columns: repeat(2,minmax(0,1fr)); }
  .vitals a { padding: 13px; }
}
@media (max-width: 620px) {
  h1 { font-size: clamp(29px,7vw,36px); }
  .text { font-size: 14px; margin: 10px 0 16px; }
  .review { padding-inline: 13px !important; font-size: 13px !important; }
  .review :deep(.m-button-adornment) { display: none; }
  .vitals a { font-size: 11.5px; padding: 12px 9px; gap: 9px; }
  .vitals b { font-size: 24px; }
  .vitals em { font-size: 10px; padding: 2px 5px; margin-left: 5px; }
}
@media (max-width: 352px) {
  .vitals a > span { display: none; }
}
</style>
