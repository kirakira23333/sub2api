<template>
  <UFormField class="w-full" :label="label" :required="required" :error="error" :help="error ? undefined : hint">
    <UInput
      :id="id"
      ref="control"
      class="w-full"
      :type="type"
      :autocomplete="autocomplete"
      :model-value="String(modelValue ?? '')"
      :disabled="disabled"
      :required="required"
      :placeholder="placeholder"
      :readonly="readonly"
      @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
      @change="emit('change', ($event.target as HTMLInputElement).value)"
      @blur="emit('blur', $event)"
      @focus="emit('focus', $event)"
      @keyup.enter="emit('enter', $event)"
    >
      <template v-if="$slots.prefix" #leading><slot name="prefix" /></template>
      <template v-if="$slots.suffix" #trailing><slot name="suffix" /></template>
    </UInput>
  </UFormField>
</template>

<script setup lang="ts">
import { useTemplateRef } from 'vue'
import UFormField from '@nuxt/ui/components/FormField.vue'
import UInput from '@nuxt/ui/components/Input.vue'

interface Props {
  modelValue: string | number | null | undefined
  type?: string
  label?: string
  placeholder?: string
  disabled?: boolean
  required?: boolean
  readonly?: boolean
  error?: string
  hint?: string
  id?: string
  autocomplete?: string
}

withDefaults(defineProps<Props>(), {
  type: 'text',
  disabled: false,
  required: false,
  readonly: false
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'change', value: string): void
  (e: 'blur', event: FocusEvent): void
  (e: 'focus', event: FocusEvent): void
  (e: 'enter', event: KeyboardEvent): void
}>()

const control = useTemplateRef<{ inputRef: HTMLInputElement | null }>('control')
defineExpose({
  focus: () => control.value?.inputRef?.focus(),
  select: () => control.value?.inputRef?.select()
})
</script>
