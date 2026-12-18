<script setup lang="ts">
import { IconArrowUpRight, IconChevronRight } from '@getcortexlabs/mavis-web/icons'
import { short, countCap } from '../../lib/format'
import { t } from '../../lib/i18n'
import { overview } from '../../lib/overview'
import { states } from '../../lib/types'
import StateIcon from '../../parts/StateIcon.vue'
import Num from '../../parts/Num.vue'
</script>

<template>
  <section v-if="overview" class="card panel">
    <div class="section-head">
      <h2>{{ t('flow.title') }}</h2>
      <RouterLink class="more" to="/jobs/enqueued">{{ t('nav.jobs') }}<IconArrowUpRight /></RouterLink>
    </div>
    <div class="states">
      <RouterLink v-for="s in states" :key="s" :class="`s-${s}`" :to="`/jobs/${s}`">
        <StateIcon :state="s" />{{ t(`state.${s}`) }}
        <b><Num :value="overview.counts[s]" :format="short" />{{ overview.counts.capped && overview.counts[s] >= countCap ? '+' : '' }}</b>
        <IconChevronRight />
      </RouterLink>
    </div>
  </section>
</template>

<style scoped>
.panel { display: flex; flex-direction: column; }
.states { display: grid; flex: 1; }
.states a {
  display: flex; gap: 11px; align-items: center;
  padding: 6px 9px;
  margin-inline: -9px;
  min-height: 36px;
  border-radius: 10px;
  color: var(--ink-2);
  font-weight: 500;
}
.states a:hover { background: color-mix(in srgb,var(--s) 9%,var(--panel)); }
.states b { color: var(--ink); margin-left: auto; font: 690 16px/1 var(--display); }
.states svg { width: 15px; height: 15px; color: var(--ink-3); }
.s-failed b { color: var(--danger-ink); }
</style>
