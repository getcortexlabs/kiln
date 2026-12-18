<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { read } from '../lib/api'
import { num } from '../lib/format'
import { t } from '../lib/i18n'
import { useLive } from '../lib/live'
import { states, type Batch } from '../lib/types'
import Badge from '../parts/Badge.vue'
import BatchList from '../parts/BatchList.vue'
import JsonBlock from '../parts/JsonBlock.vue'
import LoadState from '../parts/LoadState.vue'
import When from '../parts/When.vue'

const route = useRoute()
const path = computed(() => route.path)
const { data: batch, error } = useLive(s => read<Batch>(path.value, s), { on: path })
</script>

<template>
  <div class="stacked">
    <LoadState :error="error" :loading="!batch" />
    <template v-if="batch">
      <RouterLink class="more" to="/batches">{{ t('nav.batches') }} / #{{ batch.id }}</RouterLink>
      <section class="card panel stacked">
        <div class="toolbar">
          <h2>{{ batch.description || t('batch.title',{ id: batch.id }) }}</h2>
          <span class="chip">{{ t(batch.finished ? 'batch.finished' : batch.sealed ? 'batch.running' : 'batch.open') }}</span>
        </div>
        <div class="toolbar dim">
          {{ t('col.jobs') }} · {{ num(batch.total) }}
          <span>{{ t('col.created') }} <When :at="batch.created_at" /></span>
          <span v-if="batch.finished_at">{{ t('col.finished') }} <When :at="batch.finished_at" /></span>
          <RouterLink v-if="batch.parent" class="chip" :to="'/batches/' + batch.parent">{{ t('batch.parent') }} #{{ batch.parent }}</RouterLink>
        </div>
        <div class="toolbar">
          <RouterLink v-for="state in states" :key="state" :to="{ path: '/jobs/' + state, query: { batch: batch.id } }">
            <Badge :state="state" :label="t('state.' + state) + ' · ' + num(batch.counts[state] ?? 0)" />
          </RouterLink>
        </div>
      </section>
      <section v-if="batch.nested_batches" class="card panel">
        <div class="section-head wrap">
          <p>{{ t('batch.nested_done', { finished: batch.nested_finished ?? 0, total: batch.nested ?? 0 }) }}</p>
          <RouterLink class="more" :to="{ path: '/batches', query: { parent: batch.id } }">{{ t('batch.view_all') }}</RouterLink>
        </div>
        <BatchList :items="batch.nested_batches.batches" :label="t('batch.nested')" />
      </section>
      <section v-if="batch.meta !== undefined" class="card panel"><h2>{{ t('meta') }}</h2><JsonBlock :value="batch.meta" /></section>
    </template>
  </div>
</template>
