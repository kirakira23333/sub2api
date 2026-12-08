<template>
  <AppLayout>
    <div class="card mx-auto max-w-3xl p-6">
      <div v-if="loading" class="flex justify-center py-6"><LoadingSpinner /></div>
      <form v-else-if="config" class="space-y-5" @submit.prevent="save">
        <fieldset>
          <legend class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('sharedPool.selectGroups') }}</legend>
          <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">{{ t('sharedPool.selectionHint') }}</p>
          <label class="my-4 flex items-center gap-2 text-sm">
            <input type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-800"
              :checked="allSelected" :indeterminate="selectedCount > 0 && !allSelected" :disabled="!groups.length"
              @change="config.group_ids = ($event.target as HTMLInputElement).checked ? groups.map(group => group.id) : []" />
            {{ t('common.selectAll') }}
          </label>
          <div class="grid gap-3 sm:grid-cols-2">
            <label v-for="group in groups" :key="group.id" class="flex cursor-pointer items-center gap-3 rounded-lg border border-gray-200 p-3 dark:border-dark-700">
              <input v-model="config.group_ids" type="checkbox" :value="group.id" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-800" />
              <span class="text-sm">{{ group.name }}</span>
            </label>
          </div>
          <p v-if="!groups.length" class="text-sm text-gray-500 dark:text-gray-400">{{ t('sharedPool.noGroups') }}</p>
        </fieldset>
        <button class="btn btn-primary" type="submit" :disabled="saving">{{ t(saving ? 'common.saving' : 'common.save') }}</button>
      </form>
      <button v-else class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { getAll } from '@/api/admin/groups'
import { getSharedPoolConfig, saveSharedPoolConfig, type SharedPoolConfig } from '@/api/sharedPool'
import type { AdminGroup } from '@/types'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const app = useAppStore()
const config = ref<SharedPoolConfig>()
const groups = ref<AdminGroup[]>([])
const loading = ref(true)
const saving = ref(false)
const selectedCount = computed(() => groups.value.filter(group => config.value?.group_ids.includes(group.id)).length)
const allSelected = computed(() => groups.value.length > 0 && selectedCount.value === groups.value.length)

async function load() {
  loading.value = true
  try {
    [config.value, groups.value] = await Promise.all([getSharedPoolConfig(), getAll()])
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('sharedPool.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!config.value) return
  saving.value = true
  try {
    config.value = await saveSharedPoolConfig(config.value.group_ids)
    app.showSuccess(t('sharedPool.saved'))
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('sharedPool.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
