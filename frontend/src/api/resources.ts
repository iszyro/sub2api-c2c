import { apiClient } from './client'

export interface PrivateResource {
  id: number
  name: string
  platform: string
  type: string
  source: 'user'
  group_ids: number[]
  status: string
  created_at: string
  allowed_models?: string[]
  last_used_at: string | null
}

export interface ResourceGroup {
  rate_multiplier?: number
  id: number
  name: string
  platform: string
  owner_user_id: number
  status?: string
  account_count?: number
  key_count?: number
}

export interface ResourcePlatform {
  id: string
  display_name: string
  gateway: string
  types: string[]
  modes: string[]
  default_mode: string
  oauth: boolean
}
export interface ResourceConnectionOptions {
  group_id?: number
  platform: string
  type: string
  account_mode?: string
  api_protocol?: string
  base_url?: string
  test_model?: string
  allowed_models?: string[]
  credentials?: Record<string, unknown>
}

export const resourceAPI = {
  async platforms(): Promise<ResourcePlatform[]> {
    return (await apiClient.get<ResourcePlatform[]>('/user/resources/platforms')).data
  },
  async startOAuth(input: { name: string; platform: string; redirect_uri?: string; oauth_type?: string; test_model?: string; allowed_models?: string[]; group_id?: number }): Promise<{ session_id: string; auth_url: string }> {
    return (await apiClient.post<{ session_id: string; auth_url: string }>('/user/resources/oauth/start', input)).data
  },
  async completeOAuth(sessionID: string, code: string): Promise<PrivateResource> {
    return (await apiClient.post<PrivateResource>('/user/resources/oauth/complete', { session_id: sessionID, code }, { timeout: 90000 })).data
  },
  async list(): Promise<PrivateResource[]> {
    return (await apiClient.get<PrivateResource[]>('/user/resources')).data
  },
  async create(name: string, apiKey: string, options?: ResourceConnectionOptions): Promise<PrivateResource> {
    return (await apiClient.post<PrivateResource>('/user/resources', { name, api_key: apiKey, ...options }, { timeout: 90000 })).data
  },
  async verify(id: number): Promise<void> {
    await apiClient.post(`/user/resources/${id}/verify`, undefined, { timeout: 90000 })
  },
  async setState(id: number, state: 'active' | 'paused' | 'revoked'): Promise<void> {
    await apiClient.patch(`/user/resources/${id}/state`, { state })
  },
  async remove(id: number): Promise<void> {
    await apiClient.delete(`/user/resources/${id}`)
  },
  async groups(): Promise<ResourceGroup[]> {
    return (await apiClient.get<ResourceGroup[]>('/user/resource-groups')).data
  },
  async createGroup(name: string, platform: string, rateMultiplier?: number): Promise<ResourceGroup> {
    return (await apiClient.post<ResourceGroup>('/user/resource-groups', { name, platform, ...(rateMultiplier === undefined ? {} : { rate_multiplier: rateMultiplier }) })).data
  },
  async renameGroup(id: number, name: string, rateMultiplier?: number): Promise<ResourceGroup> {
    return (await apiClient.patch<ResourceGroup>(`/user/resource-groups/${id}`, { name, ...(rateMultiplier === undefined ? {} : { rate_multiplier: rateMultiplier }) })).data
  },
  async deleteGroup(id: number): Promise<void> {
    await apiClient.delete(`/user/resource-groups/${id}`)
  },
  async assignGroup(id: number, groupID: number): Promise<void> {
    await apiClient.patch(`/user/resources/${id}/group`, { group_id: groupID })
  }
}
