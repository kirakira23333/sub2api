<template>
  <AppLayout>
    <UCard :ui="{ body: 'contents' }" class="mx-auto max-w-2xl p-6">
      <p v-if="loading" role="status">{{ t('common.loading') }}</p>
      <form v-else-if="config" class="space-y-5" @submit.prevent="save">
        <div>
          <label for="checkin-reward" class="input-label">{{ t('dailyCheckin.amount') }}</label>
          <UInput id="checkin-reward" v-model.number="config.reward" class="w-full" type="number" min="0" step="0.00000001" required aria-describedby="reward-hint" />
          <p id="reward-hint" class="input-hint">{{ t('dailyCheckin.amountHint') }}</p>
        </div>
        <div>
          <label for="checkin-reset" class="input-label">{{ t('dailyCheckin.reset') }}</label>
          <UInput id="checkin-reset" v-model="config.reset_time" class="w-full" type="time" required aria-describedby="reset-hint" />
          <p id="reset-hint" class="input-hint">{{ t('dailyCheckin.timezone', { timezone: config.timezone }) }}</p>
        </div>
        <UButton class="justify-center" type="submit" :disabled="saving">
          {{ t(saving ? 'common.saving' : 'common.save') }}
        </UButton>
      </form>
      <UButton color="neutral" variant="outline" v-else class="justify-center" @click="load">{{ t('common.refresh') }}</UButton>
    </UCard>
  </AppLayout>
</template>

<script setup lang="ts">
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { getCheckinConfig, saveCheckinConfig, type CheckinConfig } from '@/api/dailyCheckin'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const app = useAppStore()
const config = ref<CheckinConfig>()
const loading = ref(true)
const saving = ref(false)

async function load() {
  loading.value = true
  try {
    config.value = await getCheckinConfig()
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('dailyCheckin.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!config.value) return
  saving.value = true
  try {
    config.value = await saveCheckinConfig(config.value)
    app.showSuccess(t('dailyCheckin.saveSuccess'))
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('dailyCheckin.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
