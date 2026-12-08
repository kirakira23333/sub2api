<template>
  <UCard v-if="enabled && groups.length" as="section" class="dashboard-pool" aria-labelledby="shared-pool-title"
    :ui="{ header: 'dashboard-panel-header', body: 'dashboard-panel-body' }">
    <template #header>
      <div class="dashboard-section-heading">
        <h2 id="shared-pool-title">{{ t('sharedPool.title') }}</h2>
        <UButton to="/shared-pool" color="primary" variant="ghost" size="sm">
          {{ t('sharedPool.details') }} <Icon name="arrowRight" size="sm" />
        </UButton>
      </div>
    </template>
    <div class="dashboard-pool-groups">
      <div v-for="group in groups" :key="group.id" class="dashboard-pool-group">
        <h3>{{ group.name }}</h3>
        <dl>
          <div>
            <dt>{{ t('sharedPool.balance') }}</dt>
            <dd class="dashboard-pool-balance">{{ group.balance === null ? t('sharedPool.unknown') : formatCurrency(group.balance) }}</dd>
          </div>
          <div>
            <dt>{{ t('sharedPool.availableAccounts') }}</dt>
            <dd><UBadge color="neutral" variant="subtle" size="sm">{{ group.available_count }} / {{ group.account_count }}</UBadge></dd>
          </div>
        </dl>
        <p v-if="group.unknown_balance_count" class="mt-2 text-xs text-gray-500 dark:text-gray-400">{{ t('sharedPool.partial', { count: group.unknown_balance_count }) }}</p>
      </div>
    </div>
  </UCard>
</template>

<script setup lang="ts">
import UCard from '@nuxt/ui/components/Card.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UBadge from '@nuxt/ui/components/Badge.vue'
import Icon from '@/components/icons/Icon.vue'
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
