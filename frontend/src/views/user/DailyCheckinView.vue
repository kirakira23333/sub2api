<template>
  <AppLayout>
    <div class="card mx-auto max-w-2xl space-y-5 p-6">
      <p v-if="loading" role="status">{{ t('common.loading') }}</p>
      <template v-else-if="status">
        <p v-if="!status.enabled">{{ t('dailyCheckin.disabled') }}</p>
        <p v-else-if="!status.reward">{{ t('dailyCheckin.unset') }}</p>
        <template v-else>
          <div>
            <p class="input-label">{{ t('dailyCheckin.amount') }}</p>
            <p class="text-2xl font-bold text-gray-900 dark:text-white">${{ amount }}</p>
          </div>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            {{ t('dailyCheckin.nextReset') }} · <time :datetime="status.next_reset">{{ formatDateTime(status.next_reset) }}</time>
          </p>
          <button class="btn btn-primary" :disabled="claiming || status.checked_in" @click="claim">
            <Icon name="checkCircle" size="sm" aria-hidden="true" />
            {{ t(status.checked_in ? 'dailyCheckin.claimed' : 'dailyCheckin.claim') }}
          </button>
        </template>
      </template>
      <button v-else class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { claimCheckin, getCheckinStatus, type CheckinStatus } from '@/api/dailyCheckin'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'

const { t, locale } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const status = ref<CheckinStatus>()
const loading = ref(true)
const claiming = ref(false)
const amount = computed(() => status.value?.reward.toLocaleString(locale.value, { maximumFractionDigits: 8 }))

async function load() {
  loading.value = true
  try {
    status.value = await getCheckinStatus()
  } catch (error) {
    status.value = undefined
    app.showError(extractApiErrorMessage(error, t('dailyCheckin.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function claim() {
  claiming.value = true
  try {
    status.value = await claimCheckin()
    app.showSuccess(t('dailyCheckin.success', { amount: amount.value }))
    void auth.refreshUser().catch(console.error)
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('dailyCheckin.claimFailed')))
    await load()
  } finally {
    claiming.value = false
  }
}

watch(() => status.value?.next_reset, (next, _, onCleanup) => {
  if (!next) return
  const timer = window.setTimeout(load, Math.max(1000, Date.parse(next) - Date.now() + 100))
  onCleanup(() => window.clearTimeout(timer))
})
onMounted(load)
</script>
