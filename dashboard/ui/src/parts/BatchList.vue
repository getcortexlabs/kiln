<script setup lang="ts">
import { MDataTable, MProgress } from '@getcortexlabs/mavis-web'
import { computed } from 'vue'
import { num } from '../lib/format'
import { t } from '../lib/i18n'
import type { Batch } from '../lib/types'
import When from './When.vue'

defineProps<{ items: Batch[]; label: string }>()
const columns = computed(() => ['batch','status','progress','created'].map(key => ({ key, label: t('col.' + key) })))
const done = (b: Batch) => (b.counts.succeeded ?? 0) + (b.counts.deleted ?? 0)
</script>

<template>
  <MDataTable :label="label" :items="items" item-key="id" :columns="columns">
    <template #cell:batch="{ item }">
      <RouterLink class="row-link" :to="'/batches/' + item.id">
        {{ item.description || t('batch.untitled') }}<small>#{{ item.id }}</small>
      </RouterLink>
    </template>
    <template #cell:status="{ item }"><span class="chip">{{ t(item.finished ? 'batch.finished' : item.sealed ? 'batch.running' : 'batch.open') }}</span></template>
    <template #cell:progress="{ item }">
      <span class="num">{{ t('batch.done',{ done: num(done(item)), total: num(item.total) }) }}</span>
      <MProgress v-if="item.total" :label="t('col.progress')" :max="item.total" :value="done(item)" tone="success" size="sm" />
    </template>
    <template #cell:created="{ item }"><When :at="item.created_at" /></template>
  </MDataTable>
</template>
