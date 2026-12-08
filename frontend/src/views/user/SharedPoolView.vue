<template>
  <AppLayout>
    <div class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <p class="text-sm text-muted">{{ t('sharedPool.balanceHint') }}</p>
        <UButton color="neutral" variant="outline" class="justify-center" :disabled="loading" @click="load">{{ t('common.refresh') }}</UButton>
      </div>
      <div v-if="loading" class="flex justify-center py-12"><LoadingSpinner /></div>
      <p v-else-if="failed" role="alert">{{ t('sharedPool.loadFailed') }}</p>
      <p v-else-if="!groups.length" class="card p-6 text-muted">{{ t('sharedPool.empty') }}</p>
      <UCard as="section" :ui="{ body: 'contents' }" v-for="group in groups" v-else :key="group.id" class="overflow-hidden" :aria-labelledby="`pool-${group.id}`">
        <div class="border-b border-muted p-5">
          <h2 :id="`pool-${group.id}`" class="text-lg font-semibold text-highlighted">{{ group.name }}</h2>
          <p class="mt-1 text-sm text-muted">
            {{ t('sharedPool.availableAccounts') }}：{{ group.available_count }} / {{ group.account_count }}
            · {{ t('sharedPool.balance') }}：{{ group.balance === null ? t('sharedPool.unknown') : formatCurrency(group.balance) }}
          </p>
          <p v-if="group.unknown_balance_count" class="mt-1 text-xs text-muted">{{ t('sharedPool.partial', { count: group.unknown_balance_count }) }}</p>
        </div>
        <DataTable :data="group.accounts || []" :columns="columns">
          <template #cell-balance="{ value }">{{ value === null ? t('sharedPool.unknown') : formatCurrency(value) }}</template>
          <template #cell-available="{ value }">
            <span class="badge" :class="value ? 'badge-success' : 'badge-gray'">{{ t(value ? 'sharedPool.available' : 'sharedPool.unavailable') }}</span>
          </template>
        </DataTable>
      </UCard>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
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
