<template>
  <section v-if="enabled && groups.length" class="card p-5" aria-labelledby="shared-pool-title">
    <div class="mb-4 flex items-center justify-between gap-3">
      <h2 id="shared-pool-title" class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('sharedPool.title') }}</h2>
      <router-link to="/shared-pool" class="text-sm text-primary-600 hover:underline dark:text-primary-400">{{ t('sharedPool.details') }}</router-link>
    </div>
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <div v-for="group in groups" :key="group.id" class="rounded-lg bg-gray-50 p-4 dark:bg-dark-800">
        <h3 class="mb-2 font-medium text-gray-900 dark:text-white">{{ group.name }}</h3>
        <dl class="space-y-1 text-sm">
          <div class="flex justify-between gap-3">
            <dt class="text-gray-500 dark:text-gray-400">{{ t('sharedPool.availableAccounts') }}</dt>
            <dd class="font-medium">{{ group.available_count }} / {{ group.account_count }}</dd>
          </div>
          <div class="flex justify-between gap-3">
            <dt class="text-gray-500 dark:text-gray-400">{{ t('sharedPool.balance') }}</dt>
            <dd class="font-medium">{{ group.balance === null ? t('sharedPool.unknown') : formatCurrency(group.balance) }}</dd>
          </div>
        </dl>
        <p v-if="group.unknown_balance_count" class="mt-2 text-xs text-gray-500 dark:text-gray-400">{{ t('sharedPool.partial', { count: group.unknown_balance_count }) }}</p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { getSharedPool, type SharedPoolGroup } from '@/api/sharedPool'
import { formatCurrency } from '@/utils/format'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const app = useAppStore()
const groups = ref<SharedPoolGroup[]>([])
const enabled = computed(() => app.cachedPublicSettings?.shared_pool_enabled === true)

watch(enabled, async (value) => {
  if (!value) {
    groups.value = []
    return
  }
  try {
    groups.value = await getSharedPool()
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('sharedPool.loadFailed')))
  }
}, { immediate: true })
</script>
