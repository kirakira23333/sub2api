<template>
  <UPopover v-model:open="open" :mode="trigger" arrow :content="{ side: 'top' }" :ui="{ content: ['z-[99999] max-w-[90vw] p-3 text-xs leading-relaxed', widthClass] }">
    <span class="ml-1 inline-flex cursor-help items-center align-middle">
      <slot name="trigger"><Icon name="infoCircle" size="sm" class="text-muted" /></slot>
    </span>
    <template #content>
      <UButton v-if="trigger === 'click'" class="float-end" size="xs" color="neutral" variant="ghost" icon="i-lucide-x" :aria-label="t('common.close')" @click="open = false" />
      <slot>{{ content }}</slot>
    </template>
  </UPopover>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import UButton from '@nuxt/ui/components/Button.vue'
import UPopover from '@nuxt/ui/components/Popover.vue'
import Icon from '@/components/icons/Icon.vue'

withDefaults(defineProps<{
  content?: string
  trigger?: 'hover' | 'click'
  widthClass?: string
}>(), { trigger: 'hover', widthClass: 'w-64' })

const { t } = useI18n()
const open = ref(false)
</script>
