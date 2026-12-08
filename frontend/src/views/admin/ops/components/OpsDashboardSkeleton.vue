<script setup lang="ts">
import USkeleton from '@nuxt/ui/components/Skeleton.vue'
interface Props {
  fullscreen?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  fullscreen: false
})
</script>

<template>
  <div class="space-y-6">
    <!-- Header (matches OpsDashboardHeader + overview blocks) -->
    <div :class="['rounded-3xl bg-white shadow-sm ring-1 ring-gray-900/5 dark:bg-dark-800 dark:ring-dark-700', props.fullscreen ? 'p-8' : 'p-6']">
      <div class="flex flex-wrap items-center justify-between gap-4 border-b border-muted pb-4">
        <div class="space-y-2">
          <USkeleton class="h-6 w-44 rounded"></USkeleton>
          <USkeleton class="h-3 w-80 max-w-full rounded dark:bg-dark-700/70"></USkeleton>
        </div>
        <div v-if="!props.fullscreen" class="flex flex-wrap items-center gap-3">
          <USkeleton class="h-9 w-[140px] rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-[160px] rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-[150px] rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-9 rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-28 rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-28 rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-9 rounded-xl"></USkeleton>
        </div>
      </div>

      <div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div class="rounded-2xl bg-gray-50 p-4 dark:bg-dark-900/30 lg:col-span-5">
          <div class="grid h-full grid-cols-1 gap-6 md:grid-cols-[200px_1fr] md:items-center">
            <USkeleton class="h-28 rounded-xl dark:bg-dark-700/70"></USkeleton>
            <div class="space-y-4">
              <USkeleton class="h-4 w-32 rounded"></USkeleton>
              <div class="grid grid-cols-2 gap-3">
                <USkeleton v-for="i in 4" :key="i" class="h-14 rounded-xl dark:bg-dark-700/70"></USkeleton>
              </div>
            </div>
          </div>
        </div>

        <div class="lg:col-span-7">
          <div class="grid h-full grid-cols-1 content-center gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <USkeleton v-for="i in 7" :key="i" class="h-20 rounded-2xl dark:bg-dark-900/30"></USkeleton>
          </div>
        </div>
      </div>
    </div>

    <!-- Row: Concurrency + Throughput (matches OpsDashboard.vue) -->
    <div class="grid grid-cols-1 gap-6 lg:grid-cols-4">
      <div :class="['min-h-[360px] rounded-3xl bg-white shadow-sm ring-1 ring-gray-900/5 dark:bg-dark-800 dark:ring-dark-700 lg:col-span-1', props.fullscreen ? 'p-8' : 'p-6']">
        <USkeleton class="h-4 w-44 rounded"></USkeleton>
        <USkeleton class="mt-6 h-72 rounded-2xl dark:bg-dark-700/70"></USkeleton>
      </div>
      <div :class="['min-h-[360px] rounded-3xl bg-white shadow-sm ring-1 ring-gray-900/5 dark:bg-dark-800 dark:ring-dark-700 lg:col-span-1', props.fullscreen ? 'p-8' : 'p-6']">
        <USkeleton class="h-4 w-44 rounded"></USkeleton>
        <USkeleton class="mt-6 h-72 rounded-2xl dark:bg-dark-700/70"></USkeleton>
      </div>
      <div :class="['min-h-[360px] rounded-3xl bg-white shadow-sm ring-1 ring-gray-900/5 dark:bg-dark-800 dark:ring-dark-700 lg:col-span-2', props.fullscreen ? 'p-8' : 'p-6']">
        <USkeleton class="h-4 w-56 rounded"></USkeleton>
        <USkeleton class="mt-6 h-72 rounded-2xl dark:bg-dark-700/70"></USkeleton>
      </div>
    </div>

    <!-- Row: Visual Analysis (baseline 3-up grid) -->
    <div class="grid grid-cols-1 gap-6 md:grid-cols-3">
      <div
        v-for="i in 3"
        :key="i"
        :class="['rounded-3xl bg-white shadow-sm ring-1 ring-gray-900/5 dark:bg-dark-800 dark:ring-dark-700', props.fullscreen ? 'p-8' : 'p-6']"
      >
        <USkeleton class="h-4 w-44 rounded"></USkeleton>
        <USkeleton class="mt-6 h-56 rounded-2xl dark:bg-dark-700/70"></USkeleton>
      </div>
    </div>

    <!-- Alert Events -->
    <div :class="['rounded-3xl bg-white shadow-sm ring-1 ring-gray-900/5 dark:bg-dark-800 dark:ring-dark-700', props.fullscreen ? 'p-8' : 'p-6']">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <USkeleton class="h-4 w-48 rounded"></USkeleton>
        <div v-if="!props.fullscreen" class="flex flex-wrap items-center gap-2">
          <USkeleton class="h-9 w-[140px] rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-[120px] rounded-xl"></USkeleton>
          <USkeleton class="h-9 w-[120px] rounded-xl"></USkeleton>
        </div>
      </div>

      <div class="mt-6 space-y-3">
        <div v-for="i in 6" :key="i" class="flex items-center justify-between gap-4 rounded-2xl bg-gray-50 p-4 dark:bg-dark-900/30">
          <div class="flex-1 space-y-2">
            <USkeleton class="h-3 w-56 rounded"></USkeleton>
            <USkeleton class="h-3 w-80 max-w-full rounded dark:bg-dark-700/70"></USkeleton>
          </div>
          <USkeleton class="h-7 w-20 rounded-xl"></USkeleton>
        </div>
      </div>
    </div>
  </div>
</template>
