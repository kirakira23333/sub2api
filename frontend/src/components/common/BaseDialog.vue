<template>
  <Teleport to="body">
    <div class="relative" :style="{ zIndex }">
      <UModal
        :open="show"
        :portal="false"
        :title="title"
        :close="showCloseButton"
        :content="{
          onEscapeKeyDown: (event: Event) => { if (!closeOnEscape) event.preventDefault() },
          onInteractOutside: (event: Event) => { if (!closeOnClickOutside) event.preventDefault() }
        }"
        :ui="{ content: widths[width], footer: 'justify-end' }"
        @update:open="open => { if (!open) emit('close') }"
      >
        <template #body><slot /></template>
        <template v-if="$slots.footer" #footer><slot name="footer" /></template>
      </UModal>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import UModal from '@nuxt/ui/components/Modal.vue'

const widths = {
  narrow: 'sm:max-w-md',
  normal: 'sm:max-w-lg',
  wide: 'sm:max-w-2xl md:max-w-3xl lg:max-w-4xl',
  'extra-wide': 'sm:max-w-3xl md:max-w-4xl lg:max-w-5xl xl:max-w-6xl',
  full: 'sm:max-w-4xl md:max-w-5xl lg:max-w-6xl xl:max-w-7xl'
}

withDefaults(defineProps<{
  show: boolean
  title: string
  width?: keyof typeof widths
  closeOnEscape?: boolean
  closeOnClickOutside?: boolean
  showCloseButton?: boolean
  zIndex?: number
}>(), {
  width: 'normal',
  closeOnEscape: true,
  showCloseButton: true,
  zIndex: 50
})

const emit = defineEmits<{ close: [] }>()
</script>
