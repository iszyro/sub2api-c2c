<template>
  <AppLayout>
    <div class="mx-auto max-w-5xl space-y-6">
      <div class="flex items-start justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">{{ t('resources.title') }}</h1>
          <p class="mt-2 text-sm text-gray-500">{{ t('resources.description') }}</p>
        </div>
        <div class="flex gap-3">
          <button class="btn btn-secondary" :disabled="busy || loading" @click="load">{{ t('common.refresh') }}</button>
          <button class="btn btn-primary" data-testid="connect-resource" :disabled="!platforms.length" @click="showConnect = true">{{ t('resources.addAccount') }}</button>
        </div>
      </div>

      <div v-if="error" role="alert" class="rounded-lg bg-red-50 p-4 text-sm text-red-700 dark:bg-red-950 dark:text-red-200">{{ error }}</div>
      <div v-if="notice" role="status" class="rounded-lg bg-green-50 p-4 text-sm text-green-700 dark:bg-green-950 dark:text-green-200">{{ notice }}</div>

      <BaseDialog :show="showConnect" :title="t('resources.addAccount')" width="wide" @close="closeConnect">
        <form v-if="showConnect" id="connect-resource-form" class="space-y-5" @submit.prevent="create">
          <div v-if="error" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</div>
          <ol v-if="usesBrowserOAuth" class="flex gap-4 text-sm" :aria-label="t('resources.browserOAuth')">
            <li :class="connectionStep === 1 ? 'font-semibold text-primary-600' : 'text-gray-500'">1. {{ t('admin.accounts.oauth.authMethod') }}</li>
            <li :class="connectionStep === 2 ? 'font-semibold text-primary-600' : 'text-gray-500'">2. {{ t('resources.browserOAuth') }}</li>
          </ol>
          <div v-show="connectionStep === 1" class="space-y-6">
            <AccountPlatformSelector v-model="platform" :allowed-platforms="platforms.map(provider => provider.id)" :disabled="busy || !platforms.length" />
            <section class="resource-section">
              <h3 class="resource-section-title">{{ t('resources.accountDetails') }}</h3>
              <div class="grid gap-4 sm:grid-cols-2">
                <label class="resource-field">
                  <span>{{ t('resources.name') }}</span>
                  <input v-model="name" class="input w-full" maxlength="100" required :placeholder="t('resources.namePlaceholder')" :disabled="busy" />
                </label>
                <label class="resource-field">
                  <span>{{ t('resources.authType') }}</span>
                  <select v-model="authType" class="input w-full" data-testid="resource-auth-type" :disabled="busy">
                    <option v-for="type in selectedProvider?.types || []" :key="type" :value="type">{{ authTypeLabel(type) }}</option>
                  </select>
                </label>
              </div>
              <div class="grid gap-4 sm:grid-cols-2">
                <label class="resource-field">
                  <span>{{ t('resources.group') }}</span>
                  <select v-model="selectedGroupID" class="input w-full" data-testid="resource-group" :disabled="busy">
                    <option v-for="group in matchingGroups" :key="group.id" :value="group.id">{{ group.name }}</option>
                    <option :value="0">{{ t('resources.newGroup') }}</option>
                  </select>
                </label>
                <label v-if="selectedGroupID === 0" class="resource-field">
                  <span>{{ t('resources.groupName') }}</span>
                  <input v-model="newGroupName" class="input w-full" maxlength="100" required :disabled="busy" />
                </label>
              </div>
              <p class="text-xs leading-5 text-gray-500">{{ t('resources.groupHelp') }}</p>
            </section>
            <section class="resource-section">
              <h3 class="resource-section-title">{{ t('resources.connectionDetails') }}</h3>
              <div class="grid gap-4 sm:grid-cols-2">
                <label v-if="selectedProvider?.modes.length" class="resource-field">
                  <span>{{ t('resources.accountMode') }}</span>
                  <select v-model="accountMode" class="input w-full" data-testid="resource-account-mode" :disabled="busy">
                    <option v-for="mode in selectedProvider.modes" :key="mode" :value="mode">{{ mode }}</option>
                  </select>
                </label>
                <label v-if="selectedProvider?.modes.length && authType === 'apikey'" class="resource-field">
                  <span>{{ t('resources.protocol') }}</span>
                  <select v-model="apiProtocol" class="input w-full" :disabled="busy">
                    <option value="">{{ t('resources.defaultProtocol') }}</option>
                    <option value="adaptive">Adaptive</option>
                    <option value="chat_completions">Chat Completions</option>
                    <option value="responses">Responses</option>
                    <option value="anthropic">Anthropic</option>
                  </select>
                </label>
                <template v-if="authType === 'apikey' || authType === 'upstream'">
                  <label class="resource-field sm:col-span-2">
                    <span>API Key</span>
                    <input v-model="upstreamKey" class="input w-full font-mono" type="password" autocomplete="new-password" maxlength="32768" required :placeholder="t('resources.keyPlaceholder')" :disabled="busy" />
                  </label>
                  <label class="resource-field sm:col-span-2">
                    <span>{{ t('resources.baseURL') }}</span>
                    <input v-model="upstreamBaseURL" class="input w-full" type="url" placeholder="https://…" :disabled="busy" />
                  </label>
                </template>
                <label v-if="authType === 'oauth'" class="resource-field" :class="platform === 'gemini' ? '' : 'sm:col-span-2'">
                  <span>{{ t('resources.oauthMethod') }}</span>
                  <select v-model="oauthMethod" class="input w-full" data-testid="resource-oauth-method" :disabled="busy">
                    <option value="browser">{{ t('resources.browserOAuth') }}</option>
                    <option value="import">{{ t('resources.importCredentials') }}</option>
                  </select>
                </label>
                <label v-if="usesBrowserOAuth && platform === 'gemini'" class="resource-field">
                  <span>{{ t('resources.geminiOAuthType') }}</span>
                  <select v-model="geminiOAuthType" class="input w-full" :disabled="busy">
                    <option value="code_assist">Code Assist</option><option value="google_one">Google One</option><option value="ai_studio">AI Studio</option>
                  </select>
                </label>
                <label v-if="!usesBrowserOAuth && authType !== 'apikey' && authType !== 'upstream'" class="resource-field sm:col-span-2">
                  <span>{{ t('resources.credentialsJSON') }}</span>
                  <textarea v-model="credentialJSON" class="input min-h-32 w-full font-mono" autocomplete="off" required :disabled="busy" />
                </label>
              </div>
            </section>
            <section class="resource-section" data-testid="resource-model-access">
              <div>
                <h3 class="resource-section-title">{{ t('resources.openModels') }}</h3>
                <p class="mt-1 text-sm text-gray-500">{{ t('resources.openModelsHelp') }}</p>
              </div>
              <div class="grid grid-cols-2 gap-3">
                <label v-for="mode in ['all', 'selected']" :key="mode" class="flex cursor-pointer items-center gap-2 rounded-lg border p-3 text-sm" :class="modelAccess === mode ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-gray-200 dark:border-dark-600'">
                  <input v-model="modelAccess" type="radio" name="resource-model-access" :value="mode" :disabled="busy" />
                  {{ t(mode === 'all' ? 'resources.allModels' : 'resources.selectedModels') }}
                </label>
              </div>
              <fieldset v-if="modelAccess === 'selected'" :disabled="busy" class="min-w-0">
                <ModelWhitelistSelector v-model="allowedModels" :platform="platform" :show-sync-button="false" />
              </fieldset>
            </section>
            <details class="resource-section">
              <summary class="cursor-pointer text-sm font-medium text-gray-700 dark:text-gray-200">{{ t('resources.advancedSettings') }}</summary>
              <div class="grid gap-4 sm:grid-cols-2">
                <label class="resource-field" :class="usesBrowserOAuth && platform !== 'anthropic' && platform !== 'antigravity' ? '' : 'sm:col-span-2'">
                  <span>{{ t('resources.testModel') }}</span>
                  <input v-model="testModel" class="input w-full" maxlength="200" :disabled="busy" />
                </label>
                <label v-if="usesBrowserOAuth && platform !== 'anthropic' && platform !== 'antigravity'" class="resource-field">
                  <span>{{ t('resources.redirectURI') }}</span>
                  <input v-model="redirectURI" class="input w-full" type="url" :disabled="busy" />
                </label>
              </div>
            </details>
          </div>
          <template v-if="usesBrowserOAuth && connectionStep === 2">
            <OAuthAuthorizationFlow
              :key="platform + ':' + authType"
              ref="oauthFlow"
              add-method="oauth"
              :platform="platform"
              :auth-url="oauthURL"
              :session-id="oauthSession"
              :loading="busy"
              :show-help="false"
              :show-proxy-warning="false"
              :show-cookie-option="false"
              :show-project-id="false"
              :preserve-callback-url="true"
              @generate-url="startOAuth"
            />
            <p class="text-sm text-gray-500">{{ t('resources.oauthInstructions') }}</p>
          </template>
          <p class="rounded-lg bg-gray-50 p-3 text-xs leading-5 text-gray-500 dark:bg-dark-900/50">{{ t('resources.scope') }}</p>
        </form>
        <template #footer>
          <div v-if="showConnect" class="flex justify-end gap-3">
            <button v-if="connectionStep === 2" class="btn btn-secondary" type="button" :disabled="busy" @click="backToConnection">{{ t('common.back') }}</button>
            <button class="btn btn-secondary" type="button" :disabled="busy" @click="closeConnect">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" type="submit" form="connect-resource-form" :disabled="busy || !platforms.length || (usesBrowserOAuth && connectionStep === 2 && !oauthSession)">{{ usesBrowserOAuth && connectionStep === 1 ? t('common.next') : t('resources.connect') }}</button>
          </div>
        </template>
      </BaseDialog>

      <div v-if="loading" role="status" class="p-6 text-center text-gray-500">{{ t('common.loading') }}</div>
      <p v-else-if="resources.length === 0" class="p-6 text-center text-gray-500">{{ t('resources.empty') }}</p>
      <div v-else class="space-y-3">
        <article v-for="resource in resources" :key="resource.id" class="card flex flex-wrap items-center justify-between gap-4 p-5">
          <div>
            <h2 class="flex items-center gap-2 font-medium"><span class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg" :class="platformAccountBadgeClass(resource.platform)"><PlatformIcon :platform="resource.platform" size="lg" /></span>{{ resource.name }}</h2>
              <p v-if="resource.allowed_models?.length" class="mt-1 text-xs text-gray-500">{{ t('resources.openModels') }}: {{ resource.allowed_models.join(', ') }}</p>
            <p class="mt-1 text-sm text-gray-500">{{ platformLabel(resource.platform) }} · {{ authTypeLabel(resource.type) }} · {{ statusLabel(resource.status) }}</p>
            <label class="mt-3 flex flex-wrap items-center gap-2 text-sm">
              <span class="text-gray-500">{{ t('resources.group') }}</span>
              <select class="input max-w-xs" :value="resource.group_ids?.[0] || ''" :disabled="busy || resource.status === 'revoked'" @change="assignGroup(resource, $event)">
                <option value="" disabled>{{ t('resources.selectGroup') }}</option>
                <option v-for="group in groups.filter(item => item.platform === resource.platform && (!item.status || item.status === 'active'))" :key="group.id" :value="group.id">{{ group.name }}</option>
              </select>
            </label>
            <p class="mt-1 text-xs text-gray-500">{{ t('resources.lastUsed') }}: {{ resource.last_used_at ? new Date(resource.last_used_at).toLocaleString() : '—' }}</p>
          </div>
          <div class="flex flex-wrap gap-2">
            <template v-if="resource.status !== 'revoked'">
              <button class="btn btn-secondary" :disabled="busy" @click="verify(resource)">{{ t('resources.verify') }}</button>
              <button class="btn btn-secondary" :disabled="busy" @click="toggle(resource)">{{ resource.status === 'active' ? t('resources.pause') : t('resources.resume') }}</button>
              <RouterLink class="btn btn-primary" to="/keys">{{ t('resources.useGroupKey') }}</RouterLink>
              <button class="btn btn-secondary" :disabled="busy" @click="revoke(resource)">{{ t('resources.revoke') }}</button>
            </template>
            <button class="btn btn-secondary" :disabled="busy" @click="remove(resource)">{{ t('common.delete') }}</button>
          </div>
        </article>
      </div>

    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import AccountPlatformSelector from '@/components/account/AccountPlatformSelector.vue'
import OAuthAuthorizationFlow from '@/components/account/OAuthAuthorizationFlow.vue'
import ModelWhitelistSelector from '@/components/account/ModelWhitelistSelector.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { platformAccountBadgeClass } from '@/utils/platformColors'
import { resourceAPI, type PrivateResource, type ResourcePlatform, type ResourceGroup } from '@/api/resources'

const { t } = useI18n()
const resources = ref<PrivateResource[]>([])
const loading = ref(false)
const busy = ref(false)
const showConnect = ref(false)
const connectionStep = ref(1)
const oauthFlow = ref<InstanceType<typeof OAuthAuthorizationFlow> | null>(null)
const modelAccess = ref('all')
const allowedModels = ref<string[]>([])
const selectedModels = computed(() => modelAccess.value === 'selected' ? [...new Set(allowedModels.value.map(model => model.trim()))] : undefined)
const name = ref('')
const upstreamKey = ref('')
const platforms = ref<ResourcePlatform[]>([])
const groups = ref<ResourceGroup[]>([])
const selectedGroupID = ref(0)
const newGroupName = ref('')
const matchingGroups = computed(() => groups.value.filter(group => group.platform === platform.value && (!group.status || group.status === 'active')))
const platform = ref('openai')
const authType = ref('apikey')
const accountMode = ref('')
const apiProtocol = ref('')
const upstreamBaseURL = ref('')
const credentialJSON = ref('')
const testModel = ref('')
const oauthMethod = ref('browser')
const redirectURI = ref('')
const geminiOAuthType = ref('code_assist')
const oauthSession = ref('')
const oauthURL = ref('')
const selectedProvider = computed(() => platforms.value.find(provider => provider.id === platform.value))
const usesBrowserOAuth = computed(() => authType.value === 'oauth' && oauthMethod.value === 'browser')
function closeConnect() {
  if (busy.value) return
  clearSecrets(); modelAccess.value = 'all'; allowedModels.value = []; name.value = ''; error.value = ''; connectionStep.value = 1; showConnect.value = false
}
function backToConnection() { clearSecrets(); error.value = ''; connectionStep.value = 1 }
function clearSecrets() { upstreamKey.value = ''; credentialJSON.value = ''; oauthFlow.value?.reset(); oauthSession.value = ''; oauthURL.value = '' }
watch(platform, () => {
  clearSecrets(); modelAccess.value = 'all'; allowedModels.value = []; upstreamBaseURL.value = ''; apiProtocol.value = ''; testModel.value = ''; redirectURI.value = ''
  authType.value = selectedProvider.value?.types[0] || 'apikey'
  accountMode.value = selectedProvider.value?.default_mode || ''
  selectedGroupID.value = matchingGroups.value[0]?.id || 0
  newGroupName.value = t('resources.defaultGroupName', { platform: platformLabel(platform.value) })
})
watch([authType, oauthMethod], clearSecrets)
watch([name, redirectURI, geminiOAuthType, testModel, modelAccess, selectedGroupID, newGroupName, () => allowedModels.value.join('\n')], () => {
  oauthFlow.value?.reset(); oauthSession.value = ''; oauthURL.value = ''
})
function authTypeLabel(type: string) { return t(`resources.authTypes.${type}`) }
function validateModels() {
  if (selectedGroupID.value === 0 && !newGroupName.value.trim()) { error.value = t('resources.groupNameRequired'); return false }
  if (selectedModels.value && (!selectedModels.value.length || selectedModels.value.length > 200 || selectedModels.value.some(model => !model || model.length > 200 || /[\s*]/.test(model)))) {
    error.value = t('resources.selectModelsRequired'); return false
  }
  if (selectedModels.value && testModel.value.trim() && !selectedModels.value.includes(testModel.value.trim())) { error.value = t('resources.testModelMustBeAllowed'); return false }
  return true
}
function platformLabel(id: string) { return platforms.value.find(provider => provider.id === id)?.display_name || id }

const error = ref('')
const notice = ref('')

function statusLabel(status: string) {
  return ['active', 'paused', 'revoked'].includes(status) ? t(`resources.${status}`) : t('resources.unavailable')
}
function errorMessage(err: unknown): string {
  const detail = err as { response?: { data?: { message?: string } }; message?: string }
  return detail.response?.data?.message || detail.message || t('resources.failed')
}
async function load() {
  loading.value = true
  try { resources.value = await resourceAPI.list() } catch (err) { error.value = errorMessage(err) }
  finally { loading.value = false }
}
async function run(action: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  error.value = ''; notice.value = ''
  try { await action(); await load() } catch (err) { error.value = errorMessage(err) }
  finally { busy.value = false }
}
async function ensureGroup(): Promise<number> {
  if (selectedGroupID.value > 0) return selectedGroupID.value
  const group = await resourceAPI.createGroup(newGroupName.value.trim(), platform.value)
  groups.value.push(group)
  selectedGroupID.value = group.id
  return group.id
}
async function assignGroup(resource: PrivateResource, event: Event) {
  const groupID = Number((event.target as HTMLSelectElement).value)
  if (!groupID) return
  await run(async () => { await resourceAPI.assignGroup(resource.id, groupID) })
}
async function startOAuth() {
  if (busy.value || !validateModels()) return
  if (!name.value.trim()) { error.value = t('admin.accounts.enterAccountName'); return }
  oauthFlow.value?.reset(); oauthSession.value = ''; oauthURL.value = ''
  await run(async () => {
    const groupID = await ensureGroup()
    const result = await resourceAPI.startOAuth({ group_id: groupID, name: name.value, platform: platform.value, redirect_uri: redirectURI.value || undefined, oauth_type: geminiOAuthType.value, test_model: testModel.value.trim() || undefined, allowed_models: selectedModels.value })
    oauthSession.value = result.session_id; oauthURL.value = result.auth_url; oauthFlow.value?.reset()
  })
}
async function create() {
  if (busy.value || !validateModels()) return
  if (usesBrowserOAuth.value && connectionStep.value === 1) {
    if (!name.value.trim()) { error.value = t('admin.accounts.enterAccountName'); return }
    error.value = ''; connectionStep.value = 2; return
  }
  if (usesBrowserOAuth.value && (!oauthSession.value || !oauthFlow.value?.authCode.trim())) {
    error.value = t('resources.callbackCode'); return
  }
  const secret = upstreamKey.value
  const rawJSON = credentialJSON.value
  const session = oauthSession.value
  const code = oauthFlow.value?.authCode || ''
  upstreamKey.value = ''; credentialJSON.value = ''; oauthFlow.value?.reset()
  await run(async () => {
    if (usesBrowserOAuth.value) {
      try { await resourceAPI.completeOAuth(session, code) }
      finally { oauthSession.value = ''; oauthURL.value = '' }
    } else {
      let credentials: Record<string, unknown> | undefined
      if (authType.value !== 'apikey' && authType.value !== 'upstream') {
        const parsed: unknown = JSON.parse(rawJSON)
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) throw new Error(t('resources.invalidCredentials'))
        credentials = parsed as Record<string, unknown>
        if (authType.value === 'service_account' && credentials.type === 'service_account' && !credentials.service_account_json) credentials = { service_account_json: rawJSON }
      }
      const groupID = await ensureGroup()
      await resourceAPI.create(name.value, secret, { group_id: groupID, platform: platform.value, type: authType.value, account_mode: accountMode.value || undefined, api_protocol: apiProtocol.value || undefined, base_url: upstreamBaseURL.value || undefined, test_model: testModel.value.trim() || undefined, allowed_models: selectedModels.value, credentials })
    }
    name.value = ''; connectionStep.value = 1; showConnect.value = false; notice.value = t('resources.connected')
  })
}

async function verify(resource: PrivateResource) {
  await run(async () => { await resourceAPI.verify(resource.id); notice.value = t('resources.verified') })
}
async function toggle(resource: PrivateResource) {
  await run(async () => { await resourceAPI.setState(resource.id, resource.status === 'active' ? 'paused' : 'active') })
}
async function revoke(resource: PrivateResource) {
  if (!window.confirm(t('resources.confirmRevoke'))) return
  await run(async () => { await resourceAPI.setState(resource.id, 'revoked') })
}
async function remove(resource: PrivateResource) {
  if (!window.confirm(t('resources.confirmDelete'))) return
  await run(async () => { await resourceAPI.remove(resource.id) })
}
onMounted(async () => {
  try {
    const [providers, ownedGroups] = await Promise.all([resourceAPI.platforms(), resourceAPI.groups()])
    platforms.value = providers
    groups.value = ownedGroups
    if (!selectedProvider.value && platforms.value.length) platform.value = platforms.value[0].id
    accountMode.value = selectedProvider.value?.default_mode || ''
    selectedGroupID.value = matchingGroups.value[0]?.id || 0
    newGroupName.value = t('resources.defaultGroupName', { platform: platformLabel(platform.value) })
  } catch (err) { error.value = errorMessage(err) }
  await load()
})
</script>

<style scoped>
.resource-section { @apply space-y-4 rounded-xl border border-gray-200 p-4 dark:border-dark-600; }
.resource-section-title { @apply text-sm font-semibold text-gray-900 dark:text-white; }
.resource-field { @apply flex min-w-0 flex-col gap-2 text-sm font-medium text-gray-700 dark:text-gray-200; }
</style>
