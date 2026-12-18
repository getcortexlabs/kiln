<script setup lang="ts">
import { MButton, MProgress, MSheet } from '@getcortexlabs/mavis-web'
import { IconArrowUpRight, IconChevronLeft, IconChevronRight } from '@getcortexlabs/mavis-web/icons'
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { read } from '../lib/api'
import { t } from '../lib/i18n'
import { useLive } from '../lib/live'
import { vPress, vRise } from '../lib/motion'
import type { Job } from '../lib/types'
import Badge from './Badge.vue'
import History from './History.vue'
import JsonBlock from './JsonBlock.vue'
import LoadState from './LoadState.vue'

const router = useRouter()
const open = ref(false)
const index = ref(0)
const ids = ref<number[]>([])
const id = computed(() => ids.value[index.value])

function show(jobs: Job[], target: number) {
  ids.value = jobs.map(job => job.id)
  index.value = ids.value.indexOf(target)
  open.value = true
}

defineExpose({ show })
const target = computed(() => open.value ? id.value : undefined)
const { data: job, error } = useLive(async signal => {
  if (target.value) return read<Job>('/jobs/' + target.value, signal)
}, { on: target, every: () => open.value ? 5000 : 0 })
const content = ref<HTMLElement>()
watch(id, () => content.value?.scrollTo(0, 0))

function move(offset: number) {
  const next = index.value + offset
  if (next >= 0 && next < ids.value.length) index.value = next
}

watch(open, (active, _, cleanup) => {
  if (!active) return
  function navigate(event: KeyboardEvent) {
    if (event.defaultPrevented || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
    event.preventDefault()
    move(event.key === 'ArrowLeft' ? -1 : 1)
  }
  document.addEventListener('keydown', navigate)
  cleanup(() => document.removeEventListener('keydown', navigate))
})

function visit() {
  open.value = false
  router.push('/jobs/' + id.value)
}
</script>

<template>
  <MSheet v-model:open="open" :title="t('job.title',{ id: '#' + (id ?? '') })" :close-label="t('close')" align="stretch">
    <div class="inspector">
      <div class="tools">
        <button v-press type="button" :aria-label="t('jobs.prev')" :disabled="!index" @click="move(-1)"><IconChevronLeft /></button>
        <span class="num dim">{{ index + 1 }} / {{ ids.length }}</span>
        <button v-press type="button" :aria-label="t('jobs.next')" :disabled="index + 1 === ids.length" @click="move(1)"><IconChevronRight /></button>
        <MButton size="sm" :text="t('flash.view')" @click="visit"><template #trailing><IconArrowUpRight /></template></MButton>
      </div>
      <div ref="content" class="content" tabindex="0">
        <LoadState :loading="!job" :error="error" />
        <div v-if="job" :key="job.id" v-rise class="stacked">
          <header>
            <h2>{{ job.title || job.kind }}</h2>
            <div class="toolbar">
              <Badge :state="job.state" />
              <span class="chip">{{ job.queue }}</span>
              <span class="dim">{{ t('job.attempt_of',{ n: job.attempt,max: job.max_attempts }) }}</span>
            </div>
          </header>
          <MProgress v-if="job.state === 'processing' && job.progress != null" :label="t('col.progress')" tone="accent" :max="100" :value="job.progress" />
          <History :job="job" />
          <section><h2>{{ t('job.args') }}</h2><JsonBlock :value="job.args" /></section>
        </div>
      </div>
    </div>
  </MSheet>
</template>

<style scoped>
.inspector { min-width: 0; overflow-wrap: anywhere; }
.tools { display: flex; align-items: center; gap: 9px; padding-bottom: 14px; border-bottom: 1px solid var(--line); }
.tools :deep(.m-button) { margin-left: auto; }
.tools span { font-size: 12px; white-space: nowrap; }
button:not(.m-button) { display: grid; place-items: center; width: 34px; height: 34px; background: var(--raised); border-radius: 50%; }
button:disabled { opacity: .45; }
svg { width: 16px; height: 16px; }
.content { padding: 20px 3px; max-height: min(55dvh, 580px); overflow-y: auto; overscroll-behavior: contain; }
header h2 { font-size: 25px; margin-bottom: 10px; }
@media (max-width: 370px) { .tools { gap: 4px; } }
</style>
