<template>
  <UPopover v-model:open="open" :content="{ align: 'start', sideOffset: 4 }" :ui="{ content: 'z-[100000020] w-(--reka-popper-anchor-width) min-w-[min(18rem,90vw)] p-2' }">
    <UButton color="neutral" variant="outline" class="w-full justify-between" trailing-icon="i-lucide-chevron-down" :disabled="disabled">
      <span class="truncate">{{ selectedLabel }}</span>
    </UButton>
    <template #content>
      <div class="mb-2 flex gap-1">
        <UInput v-model="searchQuery" class="min-w-0 flex-1" icon="i-lucide-search" :placeholder="t('admin.proxies.searchProxies')" />
        <UButton v-if="proxies.length" color="neutral" variant="ghost" icon="i-lucide-play" :aria-label="t('admin.proxies.batchTest')" :title="t('admin.proxies.batchTest')" :loading="batchTesting" @click="handleBatchTest" />
      </div>
      <div class="max-h-64 space-y-1 overflow-y-auto">
        <UButton block class="justify-start" :variant="modelValue === null ? 'soft' : 'ghost'" color="neutral" @click="selectOption(null)">
          {{ t('admin.accounts.noProxy') }}
        </UButton>
        <div v-for="proxy in filteredProxies" :key="proxy.id" class="flex items-center gap-1">
          <UButton color="neutral" :variant="modelValue === proxy.id ? 'soft' : 'ghost'" class="min-w-0 flex-1 justify-start text-start" @click="selectOption(proxy.id)">
            <span class="min-w-0 flex-1">
              <span class="block truncate font-medium">{{ proxy.name }}</span>
              <span class="block truncate text-xs text-muted">{{ proxy.protocol }}://{{ proxy.host }}:{{ proxy.port }}</span>
            </span>
            <UBadge v-if="testResults[proxy.id]" :color="testResults[proxy.id].success ? 'success' : 'error'" variant="subtle" size="sm">
              {{ testResults[proxy.id].success ? [testResults[proxy.id].country, testResults[proxy.id].latency_ms != null ? testResults[proxy.id].latency_ms + 'ms' : ''].filter(Boolean).join(' ') : t('admin.proxies.testFailed') }}
            </UBadge>
            <UBadge v-if="proxy.account_count !== undefined" color="neutral" variant="subtle" size="sm" data-test="proxy-account-count" :title="t('admin.proxies.selectorAccountCountTitle')">
              {{ t('admin.proxies.selectorAccountCount', proxy.account_count) }}
            </UBadge>
          </UButton>
          <UButton color="neutral" variant="ghost" size="xs" icon="i-lucide-play" :aria-label="t('admin.proxies.testConnection')" :title="t('admin.proxies.testConnection')" :loading="testingProxyIds.has(proxy.id)" @click="handleTestProxy(proxy)" />
        </div>
        <p v-if="!filteredProxies.length && searchQuery" class="p-3 text-center text-sm text-muted">{{ t('common.noOptionsFound') }}</p>
      </div>
    </template>
  </UPopover>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import UBadge from '@nuxt/ui/components/Badge.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import UPopover from '@nuxt/ui/components/Popover.vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { Proxy } from '@/types'

const { t } = useI18n()

interface ProxyTestResult {
  success: boolean
  message: string
  latency_ms?: number
  ip_address?: string
  city?: string
  region?: string
  country?: string
}

interface Props {
  modelValue: number | null
  proxies: Proxy[]
  disabled?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  disabled: false
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const open = ref(false)
const searchQuery = ref('')
watch(open, value => { if (!value) searchQuery.value = '' })
watch(() => props.disabled, value => { if (value) open.value = false })

// Test state
const testResults = reactive<Record<number, ProxyTestResult>>({})
const testingProxyIds = reactive(new Set<number>())
const batchTesting = ref(false)

const selectedProxy = computed(() => {
  if (props.modelValue === null) return null
  return props.proxies.find((p) => p.id === props.modelValue) || null
})

const selectedLabel = computed(() => {
  if (!selectedProxy.value) {
    return t('admin.accounts.noProxy')
  }
  const proxy = selectedProxy.value
  return `${proxy.name} (${proxy.protocol}://${proxy.host}:${proxy.port})`
})

const filteredProxies = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) {
    return props.proxies
  }
  return props.proxies.filter((proxy) => {
    const name = proxy.name.toLowerCase()
    const host = proxy.host.toLowerCase()
    return name.includes(query) || host.includes(query)
  })
})

function selectOption(value: number | null) {
  emit('update:modelValue', value)
  open.value = false
}

const handleTestProxy = async (proxy: Proxy) => {
  if (testingProxyIds.has(proxy.id)) return

  testingProxyIds.add(proxy.id)
  try {
    const result = await adminAPI.proxies.testProxy(proxy.id)
    testResults[proxy.id] = result
  } catch (error: any) {
    testResults[proxy.id] = {
      success: false,
      message: error.response?.data?.detail || 'Test failed'
    }
  } finally {
    testingProxyIds.delete(proxy.id)
  }
}

const handleBatchTest = async () => {
  if (batchTesting.value || props.proxies.length === 0) return

  batchTesting.value = true

  // Test all proxies in parallel
  const testPromises = props.proxies.map(handleTestProxy)

  await Promise.all(testPromises)
  batchTesting.value = false
}
</script>
