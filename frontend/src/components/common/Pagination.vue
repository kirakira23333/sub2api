<template>
  <div class="border-t border-default bg-default px-4 py-3 text-sm text-toned sm:px-6">
    <div class="flex items-center justify-between sm:hidden">
      <UButton color="neutral" variant="outline" :aria-label="t('pagination.previous')" :disabled="page <= 1" @click="goToPage(page - 1)">{{ t('pagination.previous') }}</UButton>
      {{ t(totalIsLowerBound ? 'pagination.pageOfAtLeast' : 'pagination.pageOf', { page, total: totalPages }) }}
      <UButton color="neutral" variant="outline" :aria-label="t('pagination.next')" :disabled="page >= totalPages" @click="goToPage(page + 1)">{{ t('pagination.next') }}</UButton>
    </div>
    <div class="hidden flex-wrap items-center justify-between gap-3 sm:flex">
      <div class="flex flex-wrap items-center gap-4">
        <p>{{ t('pagination.showing') }} {{ fromItem }} {{ t('pagination.to') }} {{ toItem }} {{ t(totalIsLowerBound ? 'pagination.ofAtLeast' : 'pagination.of') }} {{ total }} {{ t('pagination.results') }}</p>
        <label v-if="showPageSizeSelector" class="flex items-center gap-2">
          {{ t('pagination.perPage') }}
          <Select class="w-20" :aria-label="t('pagination.perPage')" :model-value="pageSize" :options="pageSizeSelectOptions" @update:model-value="handlePageSizeChange" />
        </label>
        <div v-if="showJump" class="flex items-center gap-2">
          <label class="flex items-center gap-2">
            {{ t('pagination.jumpTo') }}
            <UInput v-model="jumpPage" class="w-20" type="number" min="1" :max="totalPages" :placeholder="t('pagination.jumpPlaceholder')" @keyup.enter="submitJump" />
          </label>
          <UButton variant="ghost" @click="submitJump">{{ t('pagination.jumpAction') }}</UButton>
        </div>
      </div>
      <UPagination :page="page" :items-per-page="pageSize" :total="total" show-edges size="sm" @update:page="goToPage" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import UButton from '@nuxt/ui/components/Button.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import UPagination from '@nuxt/ui/components/Pagination.vue'
import Select from './Select.vue'
import { getConfiguredTablePageSizeOptions, normalizeTablePageSize } from '@/utils/tablePreferences'
import { setPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()

interface Props {
  total: number
  totalIsLowerBound?: boolean
  page: number
  pageSize: number
  pageSizeOptions?: number[]
  showPageSizeSelector?: boolean
  showJump?: boolean
}

interface Emits {
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
}

const props = withDefaults(defineProps<Props>(), {
  totalIsLowerBound: false,
  pageSizeOptions: () => getConfiguredTablePageSizeOptions(),
  showPageSizeSelector: true,
  showJump: false
})

const emit = defineEmits<Emits>()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))

const fromItem = computed(() => {
  if (props.total === 0) return 0
  return (props.page - 1) * props.pageSize + 1
})

const toItem = computed(() => {
  const to = props.page * props.pageSize
  return to > props.total ? props.total : to
})

const pageSizeSelectOptions = computed(() => {
  const options = Array.from(
    new Set([
      ...props.pageSizeOptions,
      normalizeTablePageSize(props.pageSize)
    ])
  ).sort((a, b) => a - b)

  return options.map((size) => ({
    value: size,
    label: String(size)
  }))
})

const jumpPage = ref('')

const goToPage = (newPage: number) => {
  if (newPage >= 1 && newPage <= totalPages.value && newPage !== props.page) {
    emit('update:page', newPage)
  }
}

const handlePageSizeChange = (value: string | number | boolean | null) => {
  if (value === null || typeof value === 'boolean') return
  const newPageSize = normalizeTablePageSize(typeof value === 'string' ? parseInt(value, 10) : value)
  setPersistedPageSize(newPageSize)
  emit('update:pageSize', newPageSize)
}

const submitJump = () => {
  const value = String(jumpPage.value).trim()
  if (!value) return
  const pageNum = Number.parseInt(value, 10)
  if (Number.isNaN(pageNum)) return
  const nextPage = Math.min(Math.max(pageNum, 1), totalPages.value)
  jumpPage.value = ''
  goToPage(nextPage)
}
</script>
