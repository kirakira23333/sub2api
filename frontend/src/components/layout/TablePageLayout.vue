<template>
  <div class="flex flex-col gap-6 lg:h-[calc(100vh-8rem)]">
    <div v-if="$slots.actions" class="shrink-0"><slot name="actions" /></div>
    <div v-if="$slots.filters" class="shrink-0"><slot name="filters" /></div>
    <UCard
      class="table-scroll-container min-h-0 lg:flex lg:flex-1 lg:flex-col lg:overflow-hidden"
      :ui="{ body: 'contents' }"
    >
      <slot name="table" />
    </UCard>
    <div v-if="$slots.pagination" class="shrink-0"><slot name="pagination" /></div>
  </div>
</template>

<script setup lang="ts">
import UCard from '@nuxt/ui/components/Card.vue'
</script>

<style scoped>
.table-scroll-container :deep(.table-wrapper) {
  scrollbar-gutter: stable;
}
</style>
