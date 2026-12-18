<script setup lang="ts">
import { IconTriangleAlert, IconChevronRight } from '@getcortexlabs/mavis-web/icons'
import { stamp } from '../lib/format'
import { t } from '../lib/i18n'
import type { Job } from '../lib/types'
import Badge from './Badge.vue'
import When from './When.vue'

defineProps<{ job: Job }>()
</script>

<template>
  <section class="history">
    <h2>{{ t('job.history') }}</h2>
    <ol>
      <li v-for="(entry,i) in [...(job.history ?? [])].reverse()" :key="entry.at + i" :class="'s-' + entry.state">
        <div class="toolbar">
          <Badge v-if="entry.state" :state="entry.state" />
          <span v-if="entry.attempt">{{ t('job.attempt',{ n: entry.attempt }) }}</span>
          <time class="dim" :datetime="entry.at">{{ stamp(entry.at) }}</time>
        </div>
        <p v-if="entry.error" class="failure"><IconTriangleAlert />{{ entry.error }}</p>
        <div v-if="entry.server || entry.reason" class="details">
          <code>{{ entry.server }}</code>
          <span v-if="entry.reason" class="chip">{{ entry.reason }}</span>
        </div>
        <details v-if="entry.trace">
          <summary><IconChevronRight />{{ t('job.trace') }}</summary>
          <pre>{{ entry.trace }}</pre>
        </details>
      </li>
      <li>{{ t('job.created') }} · <When :at="job.created_at" /></li>
    </ol>
  </section>
</template>

<style scoped>
.history { overflow-wrap: anywhere; }
ol { margin-top: 18px; }
li { position: relative; padding: 0 0 20px 24px; }
li:not(:last-child)::before { content: ''; position: absolute; left: 5px; inset-block: 12px -9px; border-left: 2px dotted var(--line-strong); }
li::after {
  content: ''; position: absolute; left: 1px; top: 8px; width: 10px; height: 10px;
  border-radius: 50%; background: var(--s, var(--line-strong));
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--s, var(--line-strong)) 12%, var(--panel));
}
li:last-child { padding-bottom: 0; }
time { margin-left: auto; font-size: 12px; }
.details, .failure, summary { display: flex; gap: 8px; align-items: center; margin-top: 10px; }
.details { flex-wrap: wrap; color: var(--ink-2); }
.failure { align-items: flex-start; padding: 10px 12px; border-radius: 12px; color: var(--danger-ink); background: var(--danger-soft); font: 12.5px/1.6 var(--mono); white-space: pre-wrap; }
svg { flex: none; width: 16px; height: 16px; margin-top: 2px; }
summary { list-style: none; font-size: 13px; }
summary::-webkit-details-marker { display: none; }
summary svg { transition: rotate .2s; }
details[open] svg { rotate: 90deg; }
</style>
