<script setup lang="ts">
import { computed } from 'vue'
import { read } from '../lib/api'
import { plural, t } from '../lib/i18n'
import { useLive } from '../lib/live'
import { vPress, vRise } from '../lib/motion'
import type { Queue } from '../lib/types'
import Empty from '../parts/Empty.vue'
import LoadState from '../parts/LoadState.vue'
import Num from '../parts/Num.vue'
import QueueLane from '../parts/QueueLane.vue'
import StateIcon from '../parts/StateIcon.vue'

const { data, error, refresh } = useLive(s => read<{ queues: Queue[] }>('/queues', s))
const metrics = ['enqueued', 'processing', 'scheduled', 'throttled'] as const
const totals = computed(() => metrics.map(state => ({
  state, value: data.value?.queues.reduce((sum, q) => sum + q[state], 0) ?? 0,
})))
</script>

<template>
  <div class="stacked">
    <LoadState :error="error" :loading="!data" />
    <template v-if="data?.queues.length">
      <nav class="summary card" :aria-label="t('queues.load')">
        <RouterLink v-for="{ state, value } in totals" :key="state" v-press :class="'s-' + state" :to="'/jobs/' + state">
          <StateIcon :state="state" />
          <div>{{ t('col.' + state) }}<b><Num :value="value" /></b></div>
        </RouterLink>
      </nav>
      <section class="card">
        <h2>{{ plural('queues.count', data.queues.length) }}</h2>
        <QueueLane v-for="(q,i) in data.queues" :key="q.name" v-rise="i" full :queue="q" @changed="refresh" />
      </section>
    </template>
    <Empty v-else-if="data" class="card" :title="t('queues.empty')" :text="t('overview.no_queues_hint')" />
  </div>
</template>

<style scoped>
.summary { display: grid; grid-template-columns: repeat(4,1fr); padding: 7px; }
.summary a { display: flex; align-items: center; gap: 13px; padding: 11px 16px; font-weight: 530; color: var(--ink-2); border-radius: 14px; }
.summary a:hover { background: var(--raised); }
.summary .sign { width: 40px; height: 40px; border-radius: 13px; background: color-mix(in srgb,var(--s) 12%,transparent); }
.summary b { display: block; color: var(--ink); font: 730 27px/1.1 var(--display); }
section { padding-block: 10px; }
h2 { padding: 10px 20px 12px; }
.lane { border-top: 1px solid var(--line); padding-block: 20px; }
@media (max-width: 860px) {
  .summary { grid-template-columns: 1fr 1fr; }
  .summary a { padding: 10px 6px; font-size: 12px; gap: 8px; }
  .summary b { font-size: 22px; }
  .summary .sign { width: 32px; height: 32px; }
}
</style>
