<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { num, span } from '../lib/format'
import { plural, t } from '../lib/i18n'
import type { Server } from '../lib/types'
import Num from './Num.vue'
import When from './When.vue'

const props = defineProps<{ server: Server; full?: boolean }>()

const stale = computed(() => props.server.heartbeat_age_ms > 60_000)
const name = computed(() => props.server.host || props.server.id)
const dots = computed(() => Math.min(props.server.workers, 60))
const lit = computed(() => Math.ceil((props.server.running / Math.max(1, props.server.workers)) * dots.value))
const beatKey = ref(0)

watch(() => props.server.heartbeat_at, () => beatKey.value++)
</script>

<template>
  <article class="server card" :class="{ stale }">
    <header>
      <span class="mini" aria-hidden="true">
        <svg viewBox="0 0 44 48"><path class="shell" d="M6 46C3 33 7 22 15 15c3-3 4-6 4-11h6c0 5 1 8 4 11 8 7 12 18 9 31z" /><path class="mouth" d="M13 46V36a9 9 0 0 1 18 0v10z" /><path v-if="!stale" class="fire" d="M22 29c1 4 5 6 5 11a5 5 0 0 1-10 0c0-3 2-4 2.500-6 .6 1 1.200 1.600 1.800 1.700C21 33.500 21 31 22 29z" /></svg>
      </span>
      <div>
        <h3 class="clip" :title="server.id">{{ name }}</h3>
        <small :title="t(stale ? 'overview.stale' : 'overview.beating')"><i :key="beatKey" class="beat" /><span class="num">{{ t('server.beat', { t: span(server.heartbeat_age_ms) }) }}</span></small>
      </div>
      <p class="load"><b><Num :value="server.running" /></b><span class="num">/{{ num(server.workers) }}</span></p>
    </header>
    <div class="coals" role="img" :aria-label="`${num(server.running)}/${num(server.workers)} ${t('vital.workers')}`">
      <i v-for="i in dots" :key="i" :class="{ lit: i <= lit }" :style="{ transitionDelay: `${i * 12}ms`, animationDelay: `${(i * 0.31) % 2}s` }" />
    </div>
    <template v-if="full">
      <div class="chips"><RouterLink v-for="q in server.queues ?? []" :key="q" class="chip" :to="{ path: '/jobs/enqueued', query: { queue: q } }">{{ q }}</RouterLink></div>
      <details>
        <summary>{{ server.kinds?.length ? plural('server.kinds', server.kinds.length) : t('servers.all_kinds') }}</summary>
        <div class="chips"><RouterLink v-for="k in server.kinds ?? []" :key="k" class="chip" :to="{ path: '/jobs/processing', query: { kind: k } }">{{ k }}</RouterLink></div>
      </details>
      <footer><span class="num">{{ t('col.started') }} <When :at="server.started_at" /></span><code class="clip">{{ server.version }}</code></footer>
    </template>
  </article>
</template>

<style scoped>
.server {
  display: grid;
  align-content: start;
  gap: 16px;
  padding: 18px 20px 20px;
}
header {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
}
.mini svg {
  display: block;
  width: 44px;
  height: 48px;
}
.shell { fill: #c9633c; }
.mouth { fill: #22101f; }
.fire {
  fill: #ff9d2e;
  transform-origin: 22px 45px;
  animation: burn 1s ease-in-out infinite;
}
@keyframes burn {
  50% { transform: scale(0.86, 1.2) rotate(4deg); }
}
.stale .shell { fill: var(--line-strong); }
h3 {
  font-size: 17px;
  font-weight: 670;
  letter-spacing: -0.015em;
}
small {
  display: flex;
  align-items: center;
  gap: 7px;
  color: var(--ink-3);
  font-size: 12.5px;
}
.beat {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--succeeded);
  animation: thump 0.9s ease-out;
}
@keyframes thump {
  from { box-shadow: 0 0 0 0 color-mix(in srgb, var(--succeeded) 70%, transparent); transform: scale(1.5); }
  to { box-shadow: 0 0 0 12px transparent; }
}
.stale .beat { background: var(--failed); }
.stale small { color: var(--danger-ink); }
.load {
  font: 720 25px/1 var(--display);
  letter-spacing: -0.03em;
}
.load span {
  color: var(--ink-3);
  font-size: 16px;
  font-weight: 560;
}
.coals {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.coals i {
  width: 12px;
  height: 14px;
  flex: 1 1 8px;
  max-width: 32px;
  border-radius: 5px;
  background: var(--raised);
  transition: background-color 0.3s, scale 0.4s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.coals .lit {
  background: var(--ember);
  scale: 1.08;
  animation: smoulder 2s ease-in-out infinite;
}
@keyframes smoulder {
  50% { filter: brightness(1.25) saturate(1.2); }
}
.stale .coals .lit {
  background: var(--deleted);
  animation: none;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
summary {
  color: var(--ink-2);
  cursor: pointer;
}
details .chips {
  margin-top: 10px;
}
footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  color: var(--ink-3);
  font-size: 12.5px;
}
</style>
