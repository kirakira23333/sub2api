<template>
  <USelectMenu
    :id="id"
    v-model:open="open"
    v-model:search-term="query"
    :model-value="selected"
    :items="items"
    by="value"
    class="w-full"
    :disabled="disabled"
    :aria-label="ariaLabel"
    :aria-describedby="ariaDescribedby"
    :color="error ? 'error' : 'primary'"
    :highlight="error"
    :clear="clearable && modelValue != null && modelValue !== ''"
    :placeholder="placeholder ?? t('common.selectOption')"
    :search-input="canSearch && { placeholder: searchPlaceholder ?? t('common.searchPlaceholder') }"
    :filter-fields="['label', 'description']"
    :ignore-filter="remote"
    :create-item="creatable && canSearch && !remote && !!query.trim() && { when: 'always', position: 'top' }"
    :ui="{ content: 'z-[100000020] min-w-[min(12.5rem,95vw)] max-w-[95vw]', value: 'min-w-0 flex-1 truncate' }"
    @update:model-value="choose"
    @create="create"
  >
    <template v-if="$slots.selected || (creatable && !selected && modelValue != null)" #default>
      <span class="min-w-0 flex-1 truncate text-start">
        <slot name="selected" :option="selected?.source ?? null">{{ selected?.label ?? modelValue }}</slot>
      </span>
    </template>
    <template v-if="$slots.option" #item="{ item }">
      <slot name="option" :option="item.source" :selected="item.value === modelValue" />
    </template>
    <template #create-item-label="{ item }">{{ creatablePrefix || t('common.search') }} "{{ item.trim() }}"</template>
    <template #empty>{{ loading ? t('common.loading') : emptyText ?? t('common.noOptionsFound') }}</template>
  </USelectMenu>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import USelectMenu from '@nuxt/ui/components/SelectMenu.vue'

export interface SelectOption {
  value: string | number | boolean | null
  label: string
  disabled?: boolean
  [key: string]: unknown
}

interface Props {
  modelValue: string | number | boolean | null | undefined
  options: SelectOption[] | Array<Record<string, unknown>>
  placeholder?: string
  disabled?: boolean
  error?: boolean
  searchable?: boolean | 'auto'
  searchPlaceholder?: string
  emptyText?: string
  valueKey?: string
  labelKey?: string
  creatable?: boolean
  creatablePrefix?: string
  clearable?: boolean
  id?: string
  ariaLabel?: string
  ariaDescribedby?: string
  remote?: boolean
  loading?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: string | number | boolean | null): void
  (e: 'change', value: string | number | boolean | null, option: SelectOption | null): void
  (e: 'search', query: string): void
}

const props = withDefaults(defineProps<Props>(), {
  disabled: false,
  error: false,
  searchable: 'auto',
  creatable: false,
  creatablePrefix: '',
  clearable: false,
  valueKey: 'value',
  labelKey: 'label',
  remote: false,
  loading: false
})

const emit = defineEmits<Emits>()

const { t } = useI18n()
const open = ref(false)
const query = ref('')
const canSearch = computed(() => props.remote || (props.searchable === 'auto' ? props.options.length > 5 : props.searchable))

// Pass whole items to the combobox so a selectable null value is distinct from clearing the field.
const items = computed(() => props.options.map(option => ({
  source: option as SelectOption,
  value: option[props.valueKey] as SelectOption['value'],
  label: String(option[props.labelKey] ?? ''),
  description: String(option.description ?? ''),
  type: option.kind === 'group' ? 'label' as const : 'item' as const,
  disabled: !!option.disabled
})))
type MenuItem = (typeof items.value)[number]
const selected = computed(() => items.value.find(item => item.value === props.modelValue))

function choose(item: MenuItem | null | undefined) {
  emit('update:modelValue', item?.value ?? null)
  emit('change', item?.value ?? null, item?.source ?? null)
}

function create(input: string) {
  const value = input.trim()
  const option = { [props.valueKey]: value, [props.labelKey]: `${props.creatablePrefix || t('common.search')} "${value}"`, _creatable: true } as unknown as SelectOption
  emit('update:modelValue', value)
  emit('change', value, option)
  open.value = false
}

watch(() => props.disabled, disabled => { if (disabled) open.value = false })
watch([query, open], ([term, isOpen], [previous], onCleanup) => {
  if (!props.remote || !isOpen || term === previous) return
  const timer = setTimeout(() => emit('search', term.trim()), 300)
  onCleanup(() => clearTimeout(timer))
})
</script>
