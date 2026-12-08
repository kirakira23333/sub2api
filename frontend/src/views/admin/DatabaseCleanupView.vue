<template>
  <AppLayout>
    <div class="space-y-6">
      <dl class="grid gap-4 sm:grid-cols-3">
        <UCard :ui="{ body: 'contents' }" v-for="stat in stats" :key="stat.label" class="p-5">
          <dt class="text-sm text-muted">{{ stat.label }}</dt>
          <dd class="mt-1 text-xl font-bold text-highlighted">{{ info ? mb(stat.bytes) + ' MB' : '—' }}</dd>
        </UCard>
      </dl>
      <UCard :ui="{ body: 'contents' }" class="overflow-hidden">
        <div class="space-y-3 border-b border-muted p-5">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <label class="flex items-center gap-2 text-sm">
              <input type="checkbox" class="h-4 w-4 rounded border-accented text-primary-600 focus:ring-primary-500 dark:bg-dark-800" :checked="allSelected"
                :indeterminate="selected.length > 0 && !allSelected" :disabled="loading || busy || !cleanable.length"
                @change="selected = ($event.target as HTMLInputElement).checked ? cleanable.map(row => row.name) : []" />
              {{ t('common.selectAll') }}
              <span>{{ t('common.selectedCount', { count: selected.length }) }}</span>
            </label>
            <div class="flex flex-wrap gap-2">
              <UButton class="justify-center" :disabled="loading || busy || !selected.length" @click="confirm('all')">
                <Icon name="trash" size="sm" aria-hidden="true" />{{ t('databaseCleanup.clean') }}
              </UButton>
              <UButton color="neutral" variant="outline" class="justify-center" :disabled="loading || busy || !selected.length" @click="confirm('seven_days')">
                {{ t('databaseCleanup.sevenDays') }}
              </UButton>
              <UButton color="neutral" variant="outline" class="justify-center" :disabled="loading || busy" @click="load">
                <Icon name="refresh" size="sm" aria-hidden="true" />{{ t('common.refresh') }}
              </UButton>
            </div>
          </div>
          <p class="input-hint">{{ t('databaseCleanup.note') }}</p>
          <p v-if="progress" role="status" class="text-sm">{{ progress }}</p>
        </div>
        <DataTable row-key="name" :data="rows" :columns="columns" :loading="loading">
          <template #cell-selection="{ row }">
            <input v-if="row.cleanable" v-model="selected" type="checkbox" class="h-4 w-4 rounded border-accented text-primary-600 focus:ring-primary-500 dark:bg-dark-800" :value="row.name"
              :disabled="busy" :aria-label="t('common.selectOption') + ' · ' + label(row.name)" />
          </template>
          <template #cell-name="{ row }">
            <span class="break-all">{{ label(row.name) }}</span>
          </template>
          <template #cell-bytes="{ value }">{{ mb(value) }}</template>
          <template #cell-cleanable="{ value }">
            <span class="badge" :class="value ? 'badge-success' : 'badge-gray'">
              {{ t(value ? 'databaseCleanup.allowed' : 'databaseCleanup.retained') }}
            </span>
          </template>
        </DataTable>
      </UCard>
    </div>
    <ConfirmDialog :show="confirmOpen" :title="t(mode === 'all' ? 'databaseCleanup.clean' : 'databaseCleanup.sevenDays')"
      :message="t(mode === 'all' ? 'databaseCleanup.confirm' : 'databaseCleanup.confirmSevenDays', { tables: selected.map(label).join('、') })"
      :confirm-text="t('common.confirm')" danger @cancel="confirmOpen = false" @confirm="clean" />
  </AppLayout>
</template>

<script setup lang="ts">
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { cleanDatabase, getDatabaseUsage, type DatabaseUsage, type CleanupMode } from '@/api/admin/databaseCleanup'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, te, locale } = useI18n()
const app = useAppStore()
const info = ref<DatabaseUsage>()
const loading = ref(true)
const busy = ref(false)
const progress = ref('')
const selected = ref<string[]>([])
const confirmOpen = ref(false)
const mode = ref<CleanupMode>('all')
const cleanable = computed(() => info.value?.tables.filter(row => row.cleanable) ?? [])
const allSelected = computed(() => cleanable.value.length > 0 && selected.value.length === cleanable.value.length)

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
  { key: 'selection', label: t('common.selectOption') },
  { key: 'name', label: t('databaseCleanup.type') },
  { key: 'bytes', label: t('databaseCleanup.size') },
  { key: 'cleanable', label: t('databaseCleanup.status') }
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
function confirm(action: CleanupMode) {
  mode.value = action
  confirmOpen.value = true
}
async function clean() {
  confirmOpen.value = false
  busy.value = true
  progress.value = t('common.processing')
  try {
    const count = await cleanDatabase(selected.value, mode.value)
    progress.value = t('databaseCleanup.done', { count })
  } catch (error) {
    progress.value = t('databaseCleanup.cleanFailed')
    app.showError(extractApiErrorMessage(error, t('databaseCleanup.cleanFailed')))
  } finally {
    busy.value = false
    await load()
  }
}
onMounted(load)
</script>
