<template>
  <AppLayout>
    <div class="space-y-6">
      <dl class="grid gap-4 sm:grid-cols-3">
        <div v-for="stat in stats" :key="stat.label" class="card p-5">
          <dt class="text-sm text-gray-500 dark:text-gray-400">{{ stat.label }}</dt>
          <dd class="mt-1 text-xl font-bold text-gray-900 dark:text-white">{{ info ? mb(stat.bytes) + ' MB' : '—' }}</dd>
        </div>
      </dl>
      <div class="card overflow-hidden">
        <div class="space-y-3 border-b border-gray-100 p-5 dark:border-dark-700">
          <div class="flex flex-wrap items-end justify-between gap-3">
            <div>
              <label for="cleanup-cutoff" class="input-label">{{ t('databaseCleanup.before') }}</label>
              <input id="cleanup-cutoff" v-model="cutoff" class="input" type="date" :max="formatDateLocalInput(new Date())" :disabled="busy" />
            </div>
            <button class="btn btn-secondary" :disabled="loading || busy" @click="load">
              <Icon name="refresh" size="sm" aria-hidden="true" />{{ t('common.refresh') }}
            </button>
          </div>
          <p class="input-hint">{{ t('databaseCleanup.note') }}</p>
          <p v-if="progress" role="status" class="text-sm">{{ progress }}</p>
        </div>
        <DataTable row-key="name" :data="rows" :columns="columns" :loading="loading">
          <template #cell-name="{ row }">
            <span class="break-all">{{ label(row.name) }}</span>
          </template>
          <template #cell-bytes="{ value }">{{ mb(value) }}</template>
          <template #cell-cleanable="{ value }">
            <span class="badge" :class="value ? 'badge-success' : 'badge-gray'">
              {{ t(value ? 'databaseCleanup.allowed' : 'databaseCleanup.retained') }}
            </span>
          </template>
          <template #cell-actions="{ row }">
            <button v-if="row.cleanable" class="btn btn-secondary btn-sm" :disabled="busy"
              :aria-label="t('databaseCleanup.clean') + ' · ' + label(row.name)" @click="select(row.name)">
              <Icon name="trash" size="sm" aria-hidden="true" />{{ t('databaseCleanup.clean') }}
            </button>
          </template>
        </DataTable>
      </div>
    </div>
    <ConfirmDialog :show="!!selected" :title="t('databaseCleanup.clean')"
      :message="t('databaseCleanup.confirm', { table: label(selected), time: cutoff })"
      :confirm-text="t('databaseCleanup.clean')" danger @cancel="selected = ''" @confirm="clean" />
    <UsageCleanupDialog :show="usageOpen" :filters="{}" :start-date="usageStart" :end-date="usageEnd" @close="closeUsage" />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import UsageCleanupDialog from '@/components/admin/usage/UsageCleanupDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { cleanDatabaseBatch, getDatabaseUsage, type DatabaseUsage } from '@/api/admin/databaseCleanup'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateLocalInput } from '@/utils/format'

const { t, te, locale } = useI18n()
const app = useAppStore()
const info = ref<DatabaseUsage>()
const loading = ref(true)
const busy = ref(false)
const progress = ref('')
const selected = ref('')
const usageOpen = ref(false)
const usageStart = ref('')
const usageEnd = ref('')
const initialCutoff = new Date()
initialCutoff.setDate(initialCutoff.getDate() - 30)
const cutoff = ref(formatDateLocalInput(initialCutoff))
let active = true

const stats = computed(() => {
  const total = info.value?.total_bytes ?? 0
  const cleanable = info.value?.cleanable_bytes ?? 0
  return [
    { label: t('databaseCleanup.total'), bytes: total },
    { label: t('databaseCleanup.cleanable'), bytes: cleanable },
    { label: t('databaseCleanup.protected'), bytes: total - cleanable }
  ]
})
const columns = computed(() => [
  { key: 'name', label: t('databaseCleanup.type') },
  { key: 'bytes', label: t('databaseCleanup.size') },
  { key: 'cleanable', label: t('databaseCleanup.status') },
  { key: 'actions', label: t('common.actions') }
])
const rows = computed(() => {
  if (!info.value) return []
  const { tables, total_bytes } = info.value
  const other = total_bytes - tables.reduce((sum, table) => sum + table.bytes, 0)
  return [...tables, { name: '', bytes: Math.max(other, 0), cleanable: false }]
})
function mb(bytes: number) {
  return (bytes / 1048576).toLocaleString(locale.value, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}
function label(name: string) {
  if (!name) return t('databaseCleanup.overhead')
  const key = 'databaseCleanup.tables.' + name
  return te(key) ? t(key) : name
}
async function load() {
  loading.value = true
  try {
    info.value = await getDatabaseUsage()
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('databaseCleanup.loadFailed')))
  } finally {
    loading.value = false
  }
}
function select(name: string) {
  const date = new Date(cutoff.value + 'T00:00:00')
  if (!Number.isFinite(date.getTime()) || date.getTime() > Date.now()) {
    app.showError(t('databaseCleanup.invalidDate'))
    return
  }
  if (name === 'usage_logs') {
    date.setDate(date.getDate() - 1)
    usageEnd.value = formatDateLocalInput(date)
    date.setDate(date.getDate() - 6)
    usageStart.value = formatDateLocalInput(date)
    usageOpen.value = true
  } else {
    selected.value = name
  }
}
function closeUsage() {
  usageOpen.value = false
  void load()
}
async function clean() {
  const table = selected.value
  const before = new Date(cutoff.value + 'T00:00:00').toISOString()
  selected.value = ''
  busy.value = true
  let count = 0
  try {
    let deleted
    do {
      deleted = await cleanDatabaseBatch(table, before)
      count += deleted
      progress.value = t('databaseCleanup.running', { count })
    } while (active && deleted === 5000)
    if (active) progress.value = t('databaseCleanup.done', { count })
  } catch (error) {
    progress.value = t('databaseCleanup.running', { count }) + ' · ' + t('databaseCleanup.cleanFailed')
    app.showError(extractApiErrorMessage(error, t('databaseCleanup.cleanFailed')))
  } finally {
    busy.value = false
    if (active) await load()
  }
}
onMounted(load)
onBeforeUnmount(() => { active = false })
</script>
