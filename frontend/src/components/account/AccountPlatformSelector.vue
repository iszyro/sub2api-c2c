<template>
  <fieldset :disabled="disabled" class="space-y-4">
    <legend class="input-label mb-2">{{ t('admin.accounts.platform') }}</legend>
    <div v-for="group in groups" :key="group.id" class="space-y-2">
      <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t(`resources.platformGroups.${group.id}`) }}</p>
      <div
        class="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4"
        :data-testid="`platform-row-${group.id}`"
        :data-tour="group.id === 'primary' ? 'account-form-platform' : undefined"
      >
        <button
          v-for="provider in group.providers"
          :key="provider.id"
          type="button"
          :data-testid="`platform-button-${provider.id}`"
          :aria-pressed="modelValue === provider.id"
          :class="[
            'flex h-16 min-w-0 items-center gap-3 rounded-xl border px-3 py-2.5 text-left text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-60',
            modelValue === provider.id
              ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'
              : 'border-gray-200 bg-white text-gray-700 hover:border-primary-300 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200'
          ]"
          @click="emit('update:modelValue', provider.id)"
        >
          <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg" :class="platformAccountBadgeClass(provider.id)">
            <PlatformIcon :platform="provider.id" size="lg" />
          </span>
          <span class="min-w-0 flex-1 break-words line-clamp-2">{{ provider.display_name }}</span>
          <span v-if="modelValue === provider.id" class="h-2 w-2 shrink-0 rounded-full bg-primary-500" aria-hidden="true" />
        </button>
      </div>
    </div>
  </fieldset>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { platformAccountBadgeClass } from '@/utils/platformColors'
import { listPlatforms } from '@/constants/platformCatalog'

const props = withDefaults(defineProps<{
  modelValue: string
  allowedPlatforms?: string[]
  disabled?: boolean
}>(), { disabled: false })
const emit = defineEmits<{ 'update:modelValue': [platform: string] }>()
const { t } = useI18n()
const primary = [
  { id: 'anthropic', display_name: 'Anthropic' },
  { id: 'openai', display_name: 'OpenAI' },
  { id: 'gemini', display_name: 'Gemini' },
  { id: 'antigravity', display_name: 'Antigravity' },
  { id: 'grok', display_name: 'Grok' },
  { id: 'typesafe', display_name: 'TypeSafe / Jev' },
]
const cn = [
  { id: 'kimi', display_name: 'Kimi' },
  { id: 'zhipu', display_name: 'Zhipu GLM' },
  { id: 'deepseek', display_name: 'DeepSeek' },
  { id: 'minimax', display_name: 'MiniMax' },
]
const groups = computed(() => {
  const fixed = new Set([...primary, ...cn].map(provider => provider.id))
  return [
    { id: 'primary', providers: primary },
    { id: 'cn', providers: cn },
    { id: 'aggregators', providers: listPlatforms().filter(provider => provider.multi_protocol && !fixed.has(provider.id)) },
  ].map(group => ({
    ...group,
    providers: group.providers.filter(provider => !props.allowedPlatforms || props.allowedPlatforms.includes(provider.id)),
  })).filter(group => group.providers.length)
})
</script>
