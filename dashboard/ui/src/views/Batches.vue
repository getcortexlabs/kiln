<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { read } from '../lib/api'
import { t } from '../lib/i18n'
import { useLive } from '../lib/live'
import type { BatchPage } from '../lib/types'
import BatchList from '../parts/BatchList.vue'
import Empty from '../parts/Empty.vue'
import LoadState from '../parts/LoadState.vue'
import Pager from '../parts/Pager.vue'

const route = useRoute()
const url = computed(() => route.fullPath)
const { data, error } = useLive(s => read<BatchPage>(url.value, s), { on: url })
</script>

<template>
  <div class="stacked">
    <RouterLink v-if="route.query.parent" class="more" :to="'/batches/' + route.query.parent">{{ t('batches.nested_in', { id: String(route.query.parent) }) }}</RouterLink>
    <LoadState :error="error" :loading="!data" />
    <section v-if="data?.batches.length" class="card panel"><BatchList :items="data.batches" :label="t('nav.batches')" /></section>
    <Empty v-else-if="data" class="card" :title="t('batches.empty')" />
    <Pager :next="data?.next" />
  </div>
</template>
