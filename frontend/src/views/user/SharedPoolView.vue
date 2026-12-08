<template>
  <AppLayout>
    <div class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('sharedPool.balanceHint') }}</p>
        <button class="btn btn-secondary" :disabled="loading" @click="load">{{ t('common.refresh') }}</button>
      </div>
      <div v-if="loading" class="flex justify-center py-12"><LoadingSpinner /></div>
      <p v-else-if="failed" role="alert">{{ t('sharedPool.loadFailed') }}</p>
      <p v-else-if="!groups.length" class="card p-6 text-gray-500 dark:text-gray-400">{{ t('sharedPool.empty') }}</p>
      <section v-for="group in groups" v-else :key="group.id" class="card overflow-hidden" :aria-labelledby="`pool-${group.id}`">
        <div class="border-b border-gray-100 p-5 dark:border-dark-700">
          <h2 :id="`pool-${group.id}`" class="text-lg font-semibold text-gray-900 dark:text-white">{{ group.name }}</h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{ t('sharedPool.availableAccounts') }}：{{ group.available_count }} / {{ group.account_count }}
            · {{ t('sharedPool.balance') }}：{{ group.balance === null ? t('sharedPool.unknown') : formatCurrency(group.balance) }}
          </p>
          <p v-if="group.unknown_balance_count" class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('sharedPool.partial', { count: group.unknown_balance_count }) }}</p>
        </div>
        <DataTable :data="group.accounts || []" :columns="columns">
          <template #cell-balance="{ value }">{{ value === null ? t('sharedPool.unknown') : formatCurrency(value) }}</template>
          <template #cell-available="{ value }">
            <span class="badge" :class="value ? 'badge-success' : 'badge-gray'">{{ t(value ? 'sharedPool.available' : 'sharedPool.unavailable') }}</span>
          </template>
        </DataTable>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { getSharedPool, type SharedPoolGroup } from '@/api/sharedPool'
import { formatCurrency } from '@/utils/format'

const { t } = useI18n()
const groups = ref<SharedPoolGroup[]>([])
const loading = ref(true)
const failed = ref(false)
const columns = computed(() => [
  { key: 'name', label: t('sharedPool.accountName') },
  { key: 'balance', label: t('sharedPool.accountBalance') },
  { key: 'available', label: t('common.status') },
])

async function load() {
  loading.value = true
  failed.value = false
  try {
    groups.value = await getSharedPool(true)
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
