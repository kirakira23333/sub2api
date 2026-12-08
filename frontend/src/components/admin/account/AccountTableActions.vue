<template>
  <div class="flex flex-wrap items-center gap-3">
    <slot name="before"></slot>
    <UButton color="neutral" variant="outline" @click="$emit('refresh')" :disabled="loading" class="justify-center">
      <Icon name="refresh" size="md" :class="[loading ? 'animate-spin' : '']" />
    </UButton>
    <slot name="after"></slot>
    <slot name="beforeCreate"></slot>
    <UButton @click="$emit('create')" class="justify-center">{{ t('admin.accounts.createAccount') }}</UButton>
    <slot name="afterCreate"></slot>
  </div>
</template>

<script setup lang="ts">
import UButton from '@nuxt/ui/components/Button.vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps(['loading'])
defineEmits(['refresh', 'create'])

const { t } = useI18n()
</script>
