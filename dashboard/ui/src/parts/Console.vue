<script setup lang="ts">
import { MAlert, MProgress } from '@getcortexlabs/mavis-web'
import { shallowRef } from 'vue'
import { query, read } from '../lib/api'
import { seconds } from '../lib/format'
import { t } from '../lib/i18n'
import { useLive } from '../lib/live'
import type { LogLine, Logs } from '../lib/types'

const props = defineProps<{ id: number }>()
const lines = shallowRef<LogLine[]>([])
const limit = 250
const { data, error } = useLive(async signal => {
  const params = query({ after: lines.value.at(-1)?.seq, limit })
  const next = await read<Logs>(`/jobs/${props.id}/logs${params}`, signal)
  if (!signal.aborted && next.lines.length) lines.value = [...lines.value, ...next.lines].slice(-2000)
  return next
}, { every: logs => logs?.lines.length === limit ? 150 : logs?.state === 'processing' ? 1500 : 5000 })
</script>

<template>
  <section class="card panel">
    <div class="section-head">
      <h2>{{ t('job.console') }}</h2>
      <span v-if="data" class="dim">{{ t('progress', { n: data.progress }) }}</span>
    </div>
    <MAlert v-if="error" tone="error" :title="error.message" />
    <MProgress v-if="data" :label="t('col.progress')" :value="data.progress" :max="100" tone="accent" size="sm" />
    <pre v-if="lines.length"><span v-for="line in lines" :key="line.seq"><time :datetime="line.at">{{ seconds(line.at) }} · {{ t('console.attempt', { n: line.attempt }) }}</time>  {{ line.text }}{{ '\n' }}</span></pre>
    <p v-else class="dim">{{ t('console.empty') }}</p>
  </section>
</template>

<style scoped>
time { color: #a1b5dc; }
p { margin-top: 12px; }
</style>
