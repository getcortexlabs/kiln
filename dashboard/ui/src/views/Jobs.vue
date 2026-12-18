<script setup lang="ts">
import { MButton, MDataTable, MInput, MSelect } from '@getcortexlabs/mavis-web'
import { IconEye } from '@getcortexlabs/mavis-web/icons'
import { computed, ref, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { query, read } from '../lib/api'
import { boot } from '../lib/boot'
import { num, short } from '../lib/format'
import { plural, t } from '../lib/i18n'
import { useLive } from '../lib/live'
import { vPress } from '../lib/motion'
import { overview } from '../lib/overview'
import { states, type Job, type JobPage, type State } from '../lib/types'
import Empty from '../parts/Empty.vue'
import JobActions from '../parts/JobActions.vue'
import LoadState from '../parts/LoadState.vue'
import JobPreview from '../parts/JobPreview.vue'
import StateIcon from '../parts/StateIcon.vue'
import Num from '../parts/Num.vue'
import Pager from '../parts/Pager.vue'
import When from '../parts/When.vue'

const props = defineProps<{ retries?: boolean }>()
const route = useRoute()
const router = useRouter()
const param = (key: string) => String(route.query[key] ?? '')
const state = computed(() => props.retries ? 'scheduled' : route.params.state as State)
const preview = useTemplateRef('preview')
const selected = ref<number[]>([])
const queue = ref('')
const kind = ref('')
const tag = ref('')
const showFilters = ref(false)
const filters = computed(() => ({ queue: param('queue'), kind: param('kind'), tag: param('tag'), batch: param('batch') }))
const filtered = computed(() => Object.values(filters.value).some(Boolean))
const url = computed(() => route.path + query({ ...(!props.retries && filters.value), cursor: param('cursor') }))
watch(url, () => {
  selected.value = []
  queue.value = param('queue')
  kind.value = param('kind')
  tag.value = param('tag')
}, { immediate: true })

const { data, error, refresh } = useLive(s => read<JobPage>(url.value, s), { on: url })
watch(data, page => {
  if (selected.value.length) selected.value = selected.value.filter(id => page?.jobs.some(j => j.id === id))
})
const bulk = computed(() => {
  const f = filters.value
  if (props.retries || f.tag || (f.batch && !Number.isSafeInteger(Number(f.batch)))) return
  return { queue: f.queue, kind: f.kind, batch: Number(f.batch) }
})
function apply() {
  showFilters.value = false
  router.push({ query: { queue: queue.value || undefined, kind: kind.value || undefined, tag: tag.value.trim() || undefined, batch: route.query.batch } })
}
function options(values: string[], current: string, label: string) {
  return [{ value: '', label }, ...Array.from(new Set([...values, current])).filter(Boolean).map(value => ({ value, label: value }))]
}
const timeKey = computed(() => {
  if (props.retries) return 'next_retry'
  switch (state.value) {
    case 'processing': return 'started'
    case 'scheduled': return 'run_at'
    case 'succeeded': case 'deleted': case 'failed': return 'finished'
    default: return 'created'
  }
})
function time(j: Job) {
  switch (timeKey.value) {
    case 'started': return j.attempted_at
    case 'next_retry': case 'run_at': return j.run_at
    case 'finished': return j.finalized_at ?? j.attempted_at
    default: return j.created_at
  }
}
const columns = computed(() => [
  { key: 'kind', label: t('col.job'), width: 285 },
  { key: 'queue', label: t('col.queue'), width: 135 },
  { key: 'attempt', label: t('col.attempt'), width: 104 },
  { key: 'time', label: t('col.' + timeKey.value), width: 140 },
  ...(state.value === 'processing' ? [{ key: 'server', label: t('col.server') }] :
    state.value === 'throttled' ? [{ key: 'limit_key', label: t('col.limit') }] :
    state.value === 'awaiting' ? [{ key: 'pending_deps', label: t('col.waiting') }] :
    [{ key: 'priority', label: t('col.priority'), width: 94 }]),
])
const empty = computed(() => {
  if (props.retries) return t(data.value?.next ? 'retries.empty_page' : 'retries.empty')
  if (!filtered.value && state.value === 'failed') return t('jobs.empty_failed')
  return t(filtered.value ? (data.value?.next ? 'jobs.empty_filtered_page' : 'jobs.empty_filtered') : 'jobs.empty',
    { state: t(`state.${state.value}.job`) })
})
</script>

<template>
  <div class="stacked">
    <p v-if="retries" class="dim">{{ t('retries.sub') }}</p>
    <template v-else>
      <nav class="tabs card" :aria-label="t('jobs.states')">
        <RouterLink v-for="s in states" :key="s" :class="`s-${s}`" :to="{ path: '/jobs/' + s, query: { ...route.query, cursor: undefined } }">
          <StateIcon :state="s" />{{ t('state.' + s) }}<small v-if="overview"><Num :value="overview.counts[s]" :format="short" /></small>
        </RouterLink>
      </nav>
      <div class="mobile-filter toolbar">
        <MButton size="sm" variant="secondary" :aria-expanded="showFilters" @click="showFilters = !showFilters">{{ t('action.filter') }}</MButton>
        <RouterLink v-if="filtered" class="more" :to="route.path">{{ t('action.clear') }}</RouterLink>
      </div>
      <form class="card panel filters" :class="{ expanded: showFilters }" @submit.prevent="apply">
        <MSelect :label="t('col.queue')" :options="options(overview?.queue_list.map(q => q.name) ?? [], queue, t('jobs.all_queues'))" :model-value="queue" @update:model-value="queue = String($event ?? '')" />
        <MSelect :label="t('col.kind')" :options="options(overview?.kinds ?? [], kind, t('jobs.all_kinds'))" :model-value="kind" @update:model-value="kind = String($event ?? '')" />
        <MInput v-model="tag" :label="t('jobs.tag')" :placeholder="t('jobs.any_tag')" />
        <div class="toolbar">
          <MButton type="submit">{{ t('action.filter') }}</MButton>
          <MButton v-if="filtered || queue || kind || tag" variant="secondary" @click="queue = kind = tag = ''; router.push(route.path)">{{ t('action.clear') }}</MButton>
        </div>
      </form>
      <RouterLink v-if="filters.batch" class="chip unbatch" :title="t('jobs.unbatch')" :to="{ query: { ...route.query, cursor: undefined, batch: undefined } }">
        {{ t('batch.title', { id: filters.batch }) }} ×
      </RouterLink>
    </template>
    <LoadState :error="error" :loading="!data" />
    <section v-if="data?.jobs.length" class="card panel">
      <MDataTable :items="data.jobs" item-key="id" :label="t(retries ? 'nav.retries' : 'state.' + state + '.jobs')" :columns="columns"
        :selectable="boot.write" :selected="selected" :select-all-label="t('jobs.select_all')" :select-label="t('col.job')"
        :row-label="j => String(j.id)" :selection-label="n => plural('selected', n)" @update:selected="selected = $event.map(Number)">
        <template #actions>
          <JobActions v-if="!error" :state="state" :selected="selected" :filters="bulk" @changed="selected = []; refresh()" />
        </template>
        <template #footer><p class="dim">{{ t('jobs.on_page',{ n: num(data.jobs.length) }) }}</p></template>
        <template #cell:kind="{ item }">
          <div class="identity">
            <button v-press type="button" class="preview" :class="'s-' + item.state"
              :title="t('jobs.preview', { id: item.id })" :aria-label="t('jobs.preview', { id: item.id })"
              @click="preview?.show(data!.jobs, item.id)"><IconEye /></button>
            <RouterLink class="row-link" :to="'/jobs/' + item.id">
              {{ item.title || item.kind }}
              <small>#{{ item.id }} {{ item.title ? item.kind : '' }}</small>
              <span class="mobile-meta">{{ item.queue }} · <When :at="time(item)" /> · {{ item.attempt }}/{{ item.max_attempts }}</span>
            </RouterLink>
          </div>
        </template>
        <template #cell:queue="{ item }"><span class="chip">{{ item.queue }}</span></template>
        <template #cell:attempt="{ item }">{{ item.attempt }} / {{ item.max_attempts }}</template>
        <template #cell:time="{ item }"><When :at="time(item)" /></template>
      </MDataTable>
    </section>
    <Empty v-else-if="data" class="card" :state="state" :title="empty" />
    <Pager :next="data?.next" />
    <JobPreview :key="url" ref="preview" />
  </div>
</template>

<style scoped>
.mobile-filter { display: none; }
.identity { display: flex; align-items: center; gap: 12px; }
.preview {
  display: grid; place-items: center; flex: none; width: 34px; height: 34px; border-radius: 11px;
  background: color-mix(in srgb, var(--s) 9%, var(--panel));
  color: color-mix(in srgb, var(--s) 75%, var(--ink));
}
.preview:hover { background: color-mix(in srgb, var(--s) 21%, var(--panel)); }
.preview svg { width: 17px; height: 17px; }
.mobile-meta { display: none; }
@media (max-width: 600px) {
  .mobile-meta { display: block; font: 12px/1.4 var(--body); color: var(--ink-2); }
  .identity { gap: 8px; }
  :deep(.m-data-table-scroll :is(td,th)) { padding-inline: 6px !important; }
  :deep(.m-data-table-scroll :is(td,th):has(.m-checkbox)) { min-width: 40px !important; width: 40px !important; }
  :deep(.m-data-table-scroll tr:has(.m-checkbox) > :nth-child(n+3)),
  :deep(.m-data-table-scroll tr:not(:has(.m-checkbox)) > :nth-child(n+2)) { display: none; }
  :deep(.m-data-table-scroll :is(td,th):not(:has(.m-checkbox))) { min-width: 0 !important; width: auto !important; }
}
.filters :deep(.m-select-trigger) { padding: 8px 12px !important; }
.tabs { display: grid; grid-template-columns: repeat(4,1fr); padding: 7px; gap: 3px; }
.tabs a {
  display: flex; flex: auto; align-items: center; justify-content: center; gap: 7px;
  padding: 10px 9px; border-radius: 13px;
  font: 630 14px/1.4 var(--display); color: var(--ink-2);
}
.tabs a:hover { background: var(--raised); }
.tabs a.router-link-active { background: color-mix(in srgb,var(--s) 14%,var(--panel)); color: var(--ink); }

.tabs small { font-variant-numeric: tabular-nums; color: var(--ink-3); }
.filters { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)) auto; gap: 16px; align-items: end; }
.unbatch { justify-self: start; }
@media (min-width: 1320px) {
  .tabs { grid-template-columns: repeat(8,minmax(0,1fr)); }
  .tabs a { flex-direction: column; gap: 5px; padding-inline: 2px; font-size: 13px; }
  .tabs small { font-size: 21px; line-height: 1.15; font-weight: 700; color: var(--ink); letter-spacing: -.035em; }
}
@media (max-width: 930px) {
  .filters { grid-template-columns: repeat(2,minmax(0,1fr)); }
  .tabs { display: grid; grid-template-columns: repeat(auto-fit,minmax(140px,1fr)); }
  .tabs a { justify-content: start; }
}
@media (max-width: 500px) {
  .mobile-filter { display: flex; }
  .filters { display: none; }
  .filters.expanded { display: grid; grid-template-columns: minmax(0,1fr); gap: 9px; }
  .tabs { grid-template-columns: 1fr 1fr; }
  .tabs a { padding: 7px 5px; font-size: 12px; gap: 4px; }
  .tabs small { margin-left: auto; }
}
@media (max-width: 370px) {
  .tabs .sign { display: none; }
}
</style>
