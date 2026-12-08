<template>
  <UCard class="dashboard-metric" :ui="{ body: 'dashboard-metric-body' }">
    <div class="dashboard-metric-label">
      <span>{{ label }}</span>
      <Icon :name="icon" size="sm" />
    </div>
    <p class="dashboard-metric-value"><slot /></p>
    <div class="dashboard-metric-detail"><slot name="detail" /></div>
  </UCard>
</template>

<script setup lang="ts">
import UCard from '@nuxt/ui/components/Card.vue'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ label: string; icon: InstanceType<typeof Icon>['$props']['name'] }>()
</script>
