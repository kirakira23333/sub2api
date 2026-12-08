<template>
  <UCard :ui="{ header: 'dashboard-panel-header', body: 'dashboard-panel-body' }">
    <template #header>
      <div class="dashboard-section-heading"><h2>{{ t('dashboard.quickActions') }}</h2></div>
    </template>
    <div class="grid gap-1">
      <DashboardShortcut to="/keys" icon="key"
        :label="t('dashboard.createApiKey')" :description="t('dashboard.generateNewKey')" />
      <DashboardShortcut to="/usage" icon="chart"
        :label="t('dashboard.viewUsage')" :description="t('dashboard.checkDetailedLogs')" />
      <DashboardShortcut v-if="canUseBatchImage" to="/batch-image" icon="sparkles"
        :label="t('dashboard.batchImageAgent')" :description="t('dashboard.batchImageAgentDesc')" />
      <DashboardShortcut to="/redeem" icon="gift"
        :label="t('dashboard.redeemCode')" :description="t('dashboard.addBalanceWithCode')" />
    </div>
  </UCard>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import UCard from '@nuxt/ui/components/Card.vue'
import DashboardShortcut from '@/components/dashboard/DashboardShortcut.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
const { t } = useI18n()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

onMounted(() => {
  void refreshBatchImageAccess()
})
</script>
