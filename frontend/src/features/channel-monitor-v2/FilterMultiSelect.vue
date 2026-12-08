<template>
  <USelectMenu
    :model-value="modelValue"
    :items="options"
    value-key="value"
    multiple
    :search-input="false"
    :size="compact ? 'sm' : 'md'"
    :class="compact ? 'min-w-26 shrink-0' : 'min-w-40'"
    :aria-label="label"
    :ui="{ content: 'min-w-48' }"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <span class="truncate">{{ t('channelMonitorV2.filters.labelValue', { label, value: selectionLabel }) }}</span>
    <template #content-top>
      <UButton color="neutral" variant="ghost" class="m-1" @click="emit('update:modelValue', [])">{{ allLabel }}</UButton>
    </template>
    <template #item-label="{ item }">
      {{ item.label }}
      <small v-if="item.count != null" class="ms-2 text-muted">{{ formatCount(item.count) }}</small>
    </template>
    <template #empty>{{ t('channelMonitorV2.filters.empty') }}</template>
  </USelectMenu>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import UButton from '@nuxt/ui/components/Button.vue'
import USelectMenu from '@nuxt/ui/components/SelectMenu.vue'
import { monitorIntlLocale } from '@/features/channel-monitor-v2/monitorFormat'

interface FilterOption {
  value: string
  label: string
  count?: number
}

const props = defineProps<{
  label: string
  allLabel: string
  modelValue: string[]
  options: FilterOption[]
  compact?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()
const { t, locale } = useI18n()

const selectionLabel = computed(() => {
  if (!props.modelValue.length) return props.allLabel
  if (props.modelValue.length === 1) return props.options.find(item => item.value === props.modelValue[0])?.label ?? props.modelValue[0]
  return t('channelMonitorV2.filters.selectedCount', { count: props.modelValue.length })
})

function formatCount(value: number) {
  return Intl.NumberFormat(locale.value || monitorIntlLocale(), {
    notation: value >= 10000 ? 'compact' : 'standard'
  }).format(value)
}
</script>
