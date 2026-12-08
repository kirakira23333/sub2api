<template>
  <UButton :to="to" color="neutral" variant="ghost" class="dashboard-shortcut">
    <Icon :name="icon" size="md" class="dashboard-shortcut-icon" />
    <span class="min-w-0 flex-1 text-left">
      <span class="block font-medium">{{ label }}</span>
      <span class="block text-xs font-normal text-gray-500 dark:text-gray-400">{{ description }}</span>
    </span>
    <Icon name="chevronRight" size="sm" class="shrink-0 text-gray-400" />
  </UButton>
</template>

<script setup lang="ts">
import UButton from '@nuxt/ui/components/Button.vue'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ to: string; label: string; description: string; icon: InstanceType<typeof Icon>['$props']['name'] }>()
</script>
