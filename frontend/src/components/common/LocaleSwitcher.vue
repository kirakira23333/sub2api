<template>
  <USelect
    :model-value="current?.code"
    :items="items"
    value-key="code"
    variant="ghost"
    color="neutral"
    :disabled="switching"
    :aria-label="current?.name"
    :title="current?.name"
    @update:model-value="selectLocale"
  >
    <span>{{ current?.flag }}</span>
    <span class="hidden sm:inline">{{ current?.code.toUpperCase() }}</span>
  </USelect>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import USelect from '@nuxt/ui/components/Select.vue'
import { availableLocales, setLocale } from '@/i18n'

const { locale } = useI18n()
const switching = ref(false)
const items = availableLocales.map(item => ({ ...item, label: `${item.flag} ${item.name}` }))
const current = computed(() => items.find(item => item.code === locale.value))

async function selectLocale(code: string) {
  if (code === locale.value) return
  switching.value = true
  try {
    await setLocale(code)
    window.location.reload()
  } finally {
    switching.value = false
  }
}
</script>
