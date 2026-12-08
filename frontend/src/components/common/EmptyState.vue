<template>
  <UEmpty variant="naked" :title="title || message || t('common.noData')" :description="description" :icon="icon || 'i-lucide-inbox'">
    <template v-if="$slots.icon" #leading><slot name="icon" /></template>
    <template v-if="actionText || $slots.action" #actions>
      <slot name="action">
        <UButton :to="actionTo" :icon="actionIcon ? 'i-lucide-plus' : undefined" @click="!actionTo && emit('action')">{{ actionText }}</UButton>
      </slot>
    </template>
  </UEmpty>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Component } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import UButton from '@nuxt/ui/components/Button.vue'
import UEmpty from '@nuxt/ui/components/Empty.vue'

const { t } = useI18n()

interface Props {
  icon?: Component | string
  title?: string
  description?: string
  actionText?: string
  actionTo?: RouteLocationRaw
  actionIcon?: boolean
  message?: string
}

withDefaults(defineProps<Props>(), {
  description: '',
  actionIcon: true
})

const emit = defineEmits<{ action: [] }>()
</script>
