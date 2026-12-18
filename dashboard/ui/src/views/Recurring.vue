<script setup lang="ts">
import { MButton } from '@getcortexlabs/mavis-web'
import { ref } from 'vue'
import { read, send } from '../lib/api'
import { boot } from '../lib/boot'
import { plural, t } from '../lib/i18n'
import { useLive } from '../lib/live'
import { vRise } from '../lib/motion'
import { refreshOverview } from '../lib/overview'
import type { Recurring } from '../lib/types'
import { ask, attempt, say } from '../lib/ui'
import Empty from '../parts/Empty.vue'
import JsonBlock from '../parts/JsonBlock.vue'
import LoadState from '../parts/LoadState.vue'
import When from '../parts/When.vue'

const { data, error, refresh } = useLive(s => read<{ recurring: Recurring[] }>('/recurring', s))
const busy = ref('')
function act(id: string, op: 'trigger' | 'pause' | 'resume' | 'remove') {
  async function run() {
    busy.value = id
    try {
      const result = await send<{ id: number }>(`/recurring/${encodeURIComponent(id)}/${op}`)
      if (op === 'trigger') say(t('flash.triggered', { id: result.id }))
      else say(t('flash.recurring_' + { pause: 'paused', resume: 'resumed', remove: 'removed' }[op]))
      refreshOverview()
      await refresh()
    } finally {
      busy.value = ''
    }
  }
  if (op === 'remove') ask({ title: t('recurring.confirm_remove', { id }), verb: t('action.remove'), danger: true, run })
  else attempt(run)
}
</script>

<template>
  <div class="stacked">
    <LoadState :error="error" :loading="!data" />
    <template v-if="data?.recurring.length">
      <p class="dim">{{ plural('recurring.count', data.recurring.length) }}</p>
      <div class="schedules">
        <article v-for="(r,i) in data.recurring" :key="r.id" v-rise="i" class="card panel stacked">
          <header class="toolbar">
            <h2>{{ r.id }}</h2>
            <span :class="r.paused ? 'dim' : 'active'">{{ t(r.paused ? 'recurring.paused' : 'queue.active') }}</span>
          </header>
          <div class="toolbar"><code>{{ r.kind }}</code><span class="chip">{{ r.queue }}</span><span v-if="r.group" class="chip">{{ r.group }}</span></div>
          <dl class="facts">
            <div><dt>{{ t('col.schedule') }}</dt><dd><code>{{ r.spec }}</code> · {{ r.location }}</dd></div>
            <div><dt>{{ t('col.next_run') }}</dt><dd><When :at="r.paused ? undefined : r.next_run_at" /></dd></div>
            <div><dt>{{ t('col.last_run') }}</dt><dd><When :at="r.last_run_at" />
              <RouterLink v-if="r.last_job_id" class="chip" :to="'/jobs/' + r.last_job_id">#{{ r.last_job_id }}</RouterLink></dd></div>
          </dl>
          <details v-if="r.args !== undefined"><summary>{{ t('job.args') }}</summary><JsonBlock :value="r.args" /></details>
          <footer v-if="boot.write" class="toolbar">
            <MButton size="sm" :disabled="!!busy" @click="act(r.id,'trigger')">{{ t('action.trigger') }}</MButton>
            <MButton size="sm" variant="secondary" :disabled="!!busy" @click="act(r.id,r.paused ? 'resume' : 'pause')">{{ t(r.paused ? 'action.resume' : 'action.pause') }}</MButton>
            <MButton size="sm" variant="ghost" class="danger" :disabled="!!busy" @click="act(r.id,'remove')">{{ t('action.remove') }}</MButton>
          </footer>
        </article>
      </div>
    </template>
    <Empty v-else-if="data" class="card" :title="t('recurring.empty')" />
  </div>
</template>

<style scoped>
.schedules { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(100%,395px),1fr)); gap: var(--gap); align-items: start; }
header { justify-content: space-between; }
.active { color: var(--ok-ink); font-weight: 600; }
</style>
