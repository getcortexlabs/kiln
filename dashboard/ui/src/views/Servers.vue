<script setup lang="ts">
import { MGauge, MThemeProvider } from '@getcortexlabs/mavis-web'
import { IconArrowUpRight } from '@getcortexlabs/mavis-web/icons'
import { computed } from 'vue'
import { read } from '../lib/api'
import { num } from '../lib/format'
import { plural, t } from '../lib/i18n'
import { useLive } from '../lib/live'
import { calm, vRise } from '../lib/motion'
import { themes } from '../lib/theme'
import type { Server } from '../lib/types'
import Empty from '../parts/Empty.vue'
import LoadState from '../parts/LoadState.vue'
import Num from '../parts/Num.vue'
import ServerCard from '../parts/ServerCard.vue'

const { data, error } = useLive(s => read<{ servers: Server[] }>('/servers', s))
const capacity = computed(() => {
  let workers = 0, running = 0, stale = 0
  for (const s of data.value?.servers ?? []) {
    workers += s.workers
    running += s.running
    if (s.heartbeat_age_ms > 60_000) stale++
  }
  return { workers, running, stale, percent: workers ? Math.round(running * 100 / workers) : 0 }
})
</script>

<template>
  <div class="stacked">
    <LoadState :error="error" :loading="!data" />
    <template v-if="data?.servers.length">
      <section class="studio">
        <div class="hearth" aria-hidden="true" :style="{ opacity: capacity.percent / 100 }" />
        <div v-rise class="stats">
          <MThemeProvider :theme="themes.dark" appearance="dark">
            <MGauge :value="capacity.percent" suffix="%" :label="t('col.busy')" color="#ff9b39" :size="128" :stroke-width="10" :animated="!calm()" animate-number />
          </MThemeProvider>
          <div>
            <h2>{{ t('servers.capacity') }}</h2>
            <RouterLink to="/jobs/processing" :aria-label="t('state.processing.jobs')">
              <Num :value="capacity.running" /><small> / {{ num(capacity.workers) }}</small><IconArrowUpRight />
            </RouterLink>
            <p>{{ t('servers.free') }} · {{ num(capacity.workers - capacity.running) }}</p>
          </div>
        </div>
      </section>
      <header class="toolbar">
        <h2>{{ plural('servers.count', data.servers.length) }}</h2>
        <span v-if="capacity.stale" class="chip danger">{{ t('servers.stale') }} · {{ capacity.stale }}</span>
      </header>
      <div class="rack">
        <ServerCard v-for="(server,i) in data.servers" :key="server.id" v-rise="i+1" :server="server" full />
      </div>
    </template>
    <Empty v-else-if="data" class="card" :title="t('servers.empty')" :text="t('overview.no_servers_hint')" />
  </div>
</template>

<style scoped>
.studio {
  position: relative; overflow: hidden; border-radius: var(--r-card);
  display: flex; align-items: center; min-height: clamp(200px,17vw,265px); padding: 3.5%;
  background: linear-gradient(90deg,#061029b0, #06102989 34%, transparent 65%), url('../assets/studio.webp') center 48% / cover #071332;
  color: #fff9ec;
}
.hearth {
  position: absolute; inset: 0; pointer-events: none;
  background: radial-gradient(circle at 82% 55%, #ffa627ad, transparent 19%);
  mix-blend-mode: screen; transition: opacity 1s;
  animation: kindle 2.5s ease-in-out infinite;
}
@keyframes kindle { 50% { transform: scale(1.09); filter: brightness(1.45); } }
.stats { display: flex; align-items: center; gap: clamp(18px,2.4vw,45px); }
h2 { font-size: 19px; }
.stats :deep(.m-gauge) { position: relative; }
.stats :deep(.m-gauge > :nth-child(2)) { position: absolute !important; top: 46px; font: 740 30px/1.15 var(--display) !important; letter-spacing: -.04em !important; }
a { display: inline-block; font: 760 clamp(40px,4.4vw,66px)/1.15 var(--display); letter-spacing: -.05em; }
a:hover { color: #ffb56c; }
small { font-size: .57em; opacity: .78; }
svg { width: 19px; height: 19px; margin-left: 12px; }
p { color: #e0e8ff; }
header { margin-top: 10px; }
@media (max-width: 640px) {
  .studio { padding: 20px; background-position: 80% center; min-height: 182px; }
  .studio::before { content: ''; position: absolute; inset: 0; background: linear-gradient(90deg,#041029e6, #04102977 60%, transparent); }
  .stats { position: relative; }
  .stats :deep(.m-gauge) { display: none !important; }
  .stats h2 { font-size: 16px; max-width: 17ch; }
}
</style>
