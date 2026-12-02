<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">{{ t('userGroups.title') }}</h1>
          <p class="mt-2 text-sm text-gray-500">{{ t('userGroups.description') }}</p>
        </div>
        <div class="flex gap-3">
          <button class="btn btn-secondary" :disabled="loading || busy" @click="load">{{ t('common.refresh') }}</button>
          <button class="btn btn-primary" data-testid="create-group" :disabled="!platforms.length || busy" @click="openCreate">{{ t('userGroups.create') }}</button>
        </div>
      </div>
      <p v-if="error && !showForm && !deleting" role="alert" class="rounded-lg bg-red-50 p-4 text-sm text-red-700 dark:bg-red-950 dark:text-red-200">{{ error }}</p>
      <p v-if="notice" role="status" class="rounded-lg bg-green-50 p-3 text-sm text-green-700 dark:bg-green-950 dark:text-green-200">{{ notice }}</p>
      <div class="card overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 p-4 dark:border-dark-600">
          <div class="flex gap-1 rounded-lg bg-gray-100 p-1 dark:bg-dark-900" :aria-label="t('userGroups.source')">
            <button v-for="tab in tabs" :key="tab" type="button" :data-testid="`groups-tab-${tab}`" :aria-pressed="filter === tab" :class="['rounded-md px-3 py-2 text-sm font-medium', filter === tab ? 'bg-white text-primary-700 shadow-sm dark:bg-dark-700 dark:text-primary-300' : 'text-gray-500']" @click="filter = tab">{{ t(`userGroups.${tab}`) }}</button>
          </div>
          <input v-model="search" type="search" class="input w-full sm:w-64" :aria-label="t('userGroups.search')" :placeholder="t('userGroups.search')" />
        </div>
        <div v-if="loading" role="status" class="p-12 text-center text-sm text-gray-500">{{ t('common.loading') }}</div>
        <div v-else-if="!visibleGroups.length" class="space-y-2 p-12 text-center">
          <p class="font-medium text-gray-700 dark:text-gray-200">{{ t('userGroups.empty') }}</p>
          <p class="text-sm text-gray-500">{{ search ? t('userGroups.noMatch') : t('userGroups.emptyHelp') }}</p>
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="bg-gray-50 text-xs text-gray-500 dark:bg-dark-900/50">
              <tr><th class="px-5 py-3">{{ t('userGroups.name') }}</th><th class="px-4 py-3">{{ t('userGroups.platform') }}</th><th class="px-4 py-3">{{ t('userGroups.rate') }}</th><th class="px-4 py-3">{{ t('userGroups.source') }}</th><th v-if="showOwnedCounts" class="px-4 py-3">{{ t('userGroups.accounts') }}</th><th v-if="showOwnedCounts" class="px-4 py-3">{{ t('userGroups.keys') }}</th><th class="px-4 py-3 text-right">{{ t('userGroups.actions') }}</th></tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
              <tr v-for="group in visibleGroups" :key="group.id" :data-testid="`group-row-${group.id}`">
                <td class="min-w-48 px-5 py-4"><p class="font-medium text-gray-900 dark:text-white">{{ group.name }}</p><p v-if="group.description" class="mt-1 max-w-md text-xs text-gray-500">{{ group.description }}</p><span v-if="group.status && group.status !== 'active'" class="mt-1 inline-block text-xs text-amber-600">{{ t('userGroups.inactive') }}</span></td>
                <td class="px-4 py-4"><span class="inline-flex items-center gap-2 rounded-lg px-2 py-1 text-xs font-medium" :class="platformAccountBadgeClass(group.platform)"><PlatformIcon :platform="group.platform" />{{ platformLabel(group.platform) }}</span></td>
                <td class="px-4 py-4" :data-testid="`group-rate-${group.id}`"><GroupBadge name="" :rate-multiplier="group.rate_multiplier" :user-rate-multiplier="userRates[group.id]" :subscription-type="group.subscription_type" :peak-rate-enabled="group.peak_rate_enabled" :peak-start="group.peak_start" :peak-end="group.peak_end" :peak-rate-multiplier="group.peak_rate_multiplier" always-show-rate /></td>
                <td class="px-4 py-4 text-gray-500">{{ t(group.owned ? 'userGroups.mine' : 'userGroups.platformGroups') }}</td>
                <td v-if="showOwnedCounts" class="px-4 py-4 text-gray-600 dark:text-gray-300" :data-testid="`group-accounts-${group.id}`">{{ group.owned ? group.account_count || 0 : '—' }}</td>
                <td v-if="showOwnedCounts" class="px-4 py-4 text-gray-600 dark:text-gray-300" :data-testid="`group-keys-${group.id}`">{{ group.owned ? group.key_count || 0 : '—' }}</td>
                <td class="px-4 py-4 text-right">
                  <div v-if="group.owned" class="flex justify-end gap-3 whitespace-nowrap">
                    <button class="text-primary-600 hover:underline disabled:opacity-50" :data-testid="`rename-group-${group.id}`" :disabled="busy" @click="openRename(group)">{{ t('userGroups.edit') }}</button>
                    <button class="text-red-600 hover:underline disabled:cursor-not-allowed disabled:opacity-40" :data-testid="`delete-group-${group.id}`" :disabled="busy || inUse(group)" :title="inUse(group) ? t('userGroups.inUse') : t('common.delete')" @click="openDelete(group)">{{ t('common.delete') }}</button>
                  </div>
                  <span v-else class="text-xs text-gray-400">{{ t('userGroups.readOnly') }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="border-t border-gray-200 px-5 py-3 text-xs leading-5 text-gray-500 dark:border-dark-600">{{ t('userGroups.ownershipHelp') }}</p>
      </div>
    </div>
    <BaseDialog :show="showForm" :title="t(editing ? 'userGroups.edit' : 'userGroups.create')" @close="closeForm">
      <form id="user-group-form" class="space-y-5" @submit.prevent="save">
        <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
        <label class="block space-y-2 text-sm font-medium"><span>{{ t('userGroups.name') }}</span><input v-model="name" class="input w-full" maxlength="100" required :disabled="busy" data-testid="group-name" /></label>
        <label v-if="!editing" class="block space-y-2 text-sm font-medium"><span>{{ t('userGroups.platform') }}</span><select v-model="platform" class="input w-full" :disabled="busy" data-testid="group-platform"><option v-for="provider in platforms" :key="provider.id" :value="provider.id">{{ provider.display_name }}</option></select></label>
        <label class="block space-y-2 text-sm font-medium"><span>{{ t('userGroups.rate') }}</span><input v-model.number="rate" type="number" min="0" step="any" required class="input w-full" :disabled="busy" data-testid="group-rate" /><span class="block text-xs font-normal leading-5 text-gray-500">{{ t('userGroups.rateHelp') }}</span></label>
        <p class="text-sm leading-6 text-gray-500">{{ t(editing ? 'userGroups.renameHelp' : 'userGroups.createHelp') }}</p>
      </form>
      <template #footer><button class="btn btn-secondary" :disabled="busy" @click="closeForm">{{ t('common.cancel') }}</button><button class="btn btn-primary" type="submit" form="user-group-form" :disabled="busy || !name.trim() || (!editing && !platform)">{{ t(busy ? 'common.submitting' : 'common.save') }}</button></template>
    </BaseDialog>
    <BaseDialog :show="!!deleting" :title="t('userGroups.deleteTitle')" width="narrow" @close="closeDelete">
      <p v-if="error" role="alert" class="mb-3 text-sm text-red-600">{{ error }}</p>
      <p class="text-sm leading-6 text-gray-600 dark:text-gray-300">{{ t('userGroups.deleteConfirm', { name: deleting?.name || '' }) }}</p>
      <template #footer><button class="btn btn-secondary" :disabled="busy" @click="closeDelete">{{ t('common.cancel') }}</button><button class="btn btn-primary bg-red-600 hover:bg-red-700" :disabled="busy" data-testid="confirm-delete-group" @click="remove">{{ t('common.delete') }}</button></template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { resourceAPI, type ResourceGroup, type ResourcePlatform } from '@/api/resources'
import { userGroupsAPI } from '@/api/groups'
import { platformAccountBadgeClass, platformLabel } from '@/utils/platformColors'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { Group } from '@/types'

type Row = { id: number; name: string; platform: string; owned: boolean; description?: string | null; status?: string; account_count?: number; key_count?: number; rate_multiplier?: number; subscription_type?: Group['subscription_type']; peak_rate_enabled?: boolean; peak_start?: string; peak_end?: string; peak_rate_multiplier?: number }
const { t } = useI18n()
const tabs = ['all', 'mine', 'platformGroups'] as const
const filter = ref<typeof tabs[number]>('all')
const owned = ref<ResourceGroup[]>([])
const available = ref<Group[]>([])
const platforms = ref<ResourcePlatform[]>([])
const loading = ref(false)
const busy = ref(false)
const error = ref('')
const notice = ref('')
const search = ref('')
const showForm = ref(false)
const editing = ref<Row | null>(null)
const deleting = ref<Row | null>(null)
const name = ref('')
const platform = ref('openai')
const rate = ref(0)
const userRates = ref<Record<number, number>>({})
const visibleGroups = computed(() => {
  const rows: Row[] = [...owned.value.map(group => ({ ...group, owned: true })), ...available.value.filter(group => !group.owner_user_id).map(group => ({ ...group, owned: false }))]
  const query = search.value.trim().toLowerCase()
  return rows.filter(group => (filter.value === 'all' || (filter.value === 'mine') === group.owned) && (!query || `${group.name} ${group.description || ''} ${platformLabel(group.platform)}`.toLowerCase().includes(query)))
})
const showOwnedCounts = computed(() => visibleGroups.value.some(group => group.owned))
const inUse = (group: Row) => (group.account_count || 0) > 0 || (group.key_count || 0) > 0
async function load() {
  loading.value = true
  error.value = ''
  try {
    const [mine, publicGroups, providers, rates] = await Promise.all([resourceAPI.groups(), userGroupsAPI.getAvailable(), resourceAPI.platforms(), userGroupsAPI.getUserGroupRates()])
    owned.value = mine; available.value = publicGroups; platforms.value = providers; userRates.value = rates
  } catch (err) { error.value = extractApiErrorMessage(err, t('userGroups.failed')) }
  finally { loading.value = false }
}
function openCreate() { if (busy.value) return; editing.value = null; name.value = ''; rate.value = 0; platform.value = platforms.value.find(item => item.id === 'openai')?.id || platforms.value[0]?.id || ''; error.value = ''; showForm.value = true }
function openRename(group: Row) { if (!group.owned || busy.value) return; editing.value = group; name.value = group.name; rate.value = group.rate_multiplier ?? 0; error.value = ''; showForm.value = true }
function closeForm() { if (!busy.value) { showForm.value = false; error.value = '' } }
function openDelete(group: Row) { if (!group.owned || inUse(group) || busy.value) return; error.value = ''; deleting.value = group }
function closeDelete() { if (!busy.value) { deleting.value = null; error.value = '' } }
async function save() {
  if (busy.value || !name.value.trim()) return
  if (typeof rate.value !== 'number' || !Number.isFinite(rate.value) || rate.value < 0) { error.value = t('userGroups.invalidRate'); return }
  busy.value = true; error.value = ''; notice.value = ''
  try {
    if (editing.value) await resourceAPI.renameGroup(editing.value.id, name.value.trim(), rate.value)
    else await resourceAPI.createGroup(name.value.trim(), platform.value, rate.value)
    showForm.value = false; notice.value = t('userGroups.saved'); await load()
  } catch (err) { error.value = extractApiErrorMessage(err, t('userGroups.failed')) }
  finally { busy.value = false }
}
async function remove() {
  if (busy.value || !deleting.value?.owned || inUse(deleting.value)) return
  busy.value = true; error.value = ''; notice.value = ''
  try { await resourceAPI.deleteGroup(deleting.value.id); deleting.value = null; notice.value = t('userGroups.deleted'); await load() }
  catch (err) { error.value = extractApiErrorMessage(err, t('userGroups.failed')) }
  finally { busy.value = false }
}
onMounted(load)
</script>
