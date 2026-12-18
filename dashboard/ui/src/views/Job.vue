<script setup lang="ts">
import { MAlert } from '@getcortexlabs/mavis-web'
import { IconChevronRight } from '@getcortexlabs/mavis-web/icons'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { read } from '../lib/api'
import { boot } from '../lib/boot'
import { duration } from '../lib/format'
import { plural, t } from '../lib/i18n'
import { useLive } from '../lib/live'
import type { Job } from '../lib/types'
import Badge from '../parts/Badge.vue'
import Console from '../parts/Console.vue'
import History from '../parts/History.vue'
import JobActions from '../parts/JobActions.vue'
import JsonBlock from '../parts/JsonBlock.vue'
import LoadState from '../parts/LoadState.vue'
import When from '../parts/When.vue'

const route = useRoute()
const path = computed(() => route.path)
const { data: job, error, refresh } = useLive(s => read<Job>(path.value, s), { on: path })
const payloads = ['args','output','meta'] as const
const dependencies = ['parents','children'] as const
</script>

<template>
  <div class="stacked">
    <LoadState :error="error" :loading="!job" />
    <template v-if="job">
      <div class="toolbar">
        <RouterLink class="more" :to="'/jobs/' + job.state">{{ t('state.' + job.state + '.jobs') }}<IconChevronRight /></RouterLink>
        <span class="mono dim">#{{ job.id }}</span>
      </div>
      <section class="card panel">
        <header class="section-head wrap">
          <div class="toolbar"><h1>{{ job.title || job.kind }}</h1><Badge :state="job.state" /></div>
          <JobActions v-if="!error" :id="job.id" :state="job.state" @changed="refresh" />
        </header>
        <div class="toolbar">
          <code v-if="job.title">{{ job.kind }}</code>
          <RouterLink class="chip" :to="{ path: '/jobs/' + job.state, query: { queue: job.queue } }">{{ t('col.queue') }} · {{ job.queue }}</RouterLink>
          <RouterLink v-for="tag in job.tags" :key="tag" class="chip" :to="{ path: '/jobs/' + job.state, query: { tag } }">#{{ tag }}</RouterLink>
          <span class="dim">{{ t('job.attempt_of', { n: job.attempt, max: job.max_attempts }) }}</span>
        </div>
      </section>
      <MAlert v-if="job.cancel_requested" tone="warning" :title="t('job.cancel_requested')" />
      <div class="columns">
        <div class="stacked">
          <History class="card panel" :job="job" />
          <Console v-if="boot.console" :id="job.id" :key="job.id" />
        </div>
        <div class="stacked">
          <dl class="card panel facts">
            <div><dt>{{ t('col.created') }}</dt><dd><When :at="job.created_at" /></dd></div>
            <div v-if="job.run_at"><dt>{{ t('col.run_at') }}</dt><dd><When :at="job.run_at" /></dd></div>
            <div v-if="job.attempted_at"><dt>{{ t('col.last_attempt') }}</dt><dd><When :at="job.attempted_at" /></dd></div>
            <div v-if="job.finalized_at"><dt>{{ t('col.finished') }}</dt><dd><When :at="job.finalized_at" /></dd></div>
            <div><dt>{{ t('col.priority') }}</dt><dd>{{ job.priority }}</dd></div>
            <div v-if="job.timeout_ms"><dt>{{ t('col.timeout') }}</dt><dd>{{ job.timeout_ms < 0 ? t('job.no_timeout') : duration(job.timeout_ms) }}</dd></div>
            <div v-if="job.server"><dt>{{ t('col.server') }}</dt><dd>{{ job.server }}</dd></div>
            <div v-if="job.limit_key"><dt>{{ t('col.limit') }}</dt><dd>{{ job.limit_key }}</dd></div>
            <div v-if="job.batch_id"><dt>{{ t('col.batch') }}</dt><dd><RouterLink :to="'/batches/' + job.batch_id">#{{ job.batch_id }}</RouterLink></dd></div>
            <div v-if="job.after_batch"><dt>{{ t('col.after_batch') }}</dt><dd><RouterLink :to="'/batches/' + job.after_batch">#{{ job.after_batch }}</RouterLink></dd></div>
            <div v-if="job.recurring_id"><dt>{{ t('col.recurring') }}</dt><dd><RouterLink to="/recurring">{{ job.recurring_id }}</RouterLink></dd></div>
            <div v-if="job.pending_deps"><dt>{{ t('col.waiting') }}</dt><dd>{{ plural('job.unresolved',job.pending_deps) }}</dd></div>
            <template v-for="key in dependencies" :key="key">
              <div v-if="job[key]?.length"><dt>{{ t('col.' + key) }}</dt><dd class="toolbar"><RouterLink v-for="id in job[key]" :key="id" :to="'/jobs/' + id">#{{ id }}</RouterLink></dd></div>
            </template>
          </dl>
          <template v-for="key in payloads" :key="key">
            <section v-if="job[key] !== undefined" class="card panel">
              <h2>{{ t(key === 'meta' ? key : 'job.' + key) }}</h2>
              <JsonBlock :value="job[key]" />
            </section>
          </template>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
h1 { font-size: clamp(24px, 3vw, 37px); }
.columns { display: grid; grid-template-columns: minmax(0,1.4fr) minmax(0,1fr); gap: var(--gap); align-items: start; }
@media (max-width: 980px) { .columns { grid-template-columns: minmax(0,1fr); } }
</style>
