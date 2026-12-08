<template>
  <UFormField class="w-full" :label="label" :required="required" :error="error" :help="error ? undefined : hint">
    <UTextarea
      :id="id"
      ref="control"
      class="w-full"
      :rows="Number(rows)"
      :model-value="modelValue ?? ''"
      :disabled="disabled"
      :required="required"
      :placeholder="placeholder"
      :readonly="readonly"
      @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
      @change="emit('change', ($event.target as HTMLTextAreaElement).value)"
      @blur="emit('blur', $event)"
      @focus="emit('focus', $event)"
    />
  </UFormField>
</template>

<script setup lang="ts">
import { useTemplateRef } from 'vue'
import UFormField from '@nuxt/ui/components/FormField.vue'
import UTextarea from '@nuxt/ui/components/Textarea.vue'

interface Props {
  modelValue: string | null | undefined
  label?: string
  placeholder?: string
  disabled?: boolean
  required?: boolean
  readonly?: boolean
  error?: string
  hint?: string
  id?: string
  rows?: number | string
}

withDefaults(defineProps<Props>(), {
  disabled: false,
  required: false,
  readonly: false,
  rows: 3
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'change', value: string): void
  (e: 'blur', event: FocusEvent): void
  (e: 'focus', event: FocusEvent): void
}>()

const control = useTemplateRef<{ textareaRef: HTMLTextAreaElement | null }>('control')
defineExpose({
  focus: () => control.value?.textareaRef?.focus(),
  select: () => control.value?.textareaRef?.select()
})
</script>
