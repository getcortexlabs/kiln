<script setup lang="ts">
import { MDataTable, MProgress } from '@getcortexlabs/mavis-web'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { query, read } from '../lib/api'
import { duration, num } from '../lib/format'
import { t } from '../lib/i18n'
import { useLive } from '../lib/live'
import type { LimitPage } from '../lib/types'
import Empty from '../parts/Empty.vue'
import LoadState from '../parts/LoadState.vue'
import Pager from '../parts/Pager.vue'
import When from '../parts/When.vue'

const route = useRoute()
const url = computed(() => '/limits' + query({ after: String(route.query.after ?? '') }))
const { data, error } = useLive(s => read<LimitPage>(url.value, s), { on: url })
const columns = computed(() => ['key','active','rate','burst','reserved','throttled','next_start'].map(key => ({ key, label: t('col.' + key), width: key === 'key' ? 160 : 110 })))
</script>

<template>
  <div class="stacked">
    <LoadState :error="error" :loading="!data" />
    <section v-if="data?.limits.length" class="card panel">
      <MDataTable :label="t('nav.limits')" item-key="key" :items="data.limits" :columns="columns">
        <template #cell:key="{ item }"><code>{{ item.key }}</code></template>
        <template #cell:active="{ item }">
          {{ num(item.active) }}
          <template v-if="item.max">
            / {{ num(item.max) }}
            <MProgress :label="t('col.active')" :max="item.max" :value="Math.min(item.max, item.active)" size="sm" tone="accent" />
          </template>
        </template>
        <template #cell:rate="{ item }">{{ item.rate ? num(item.rate) + ' ' + t('limits.per',{ d: duration(item.per_ms) }) : '—' }}</template>
        <template #cell:next_start="{ item }"><When :at="item.next_start" /></template>
      </MDataTable>
    </section>
    <Empty v-else-if="data" class="card" :title="t('limits.empty')" />
    <Pager :next="data?.next" param="after" />
  </div>
</template>
