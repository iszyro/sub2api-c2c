import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import GroupsView from '../GroupsView.vue'

const api = vi.hoisted(() => ({ groups: vi.fn(), platforms: vi.fn(), createGroup: vi.fn(), renameGroup: vi.fn(), deleteGroup: vi.fn(), getAvailable: vi.fn(), getUserGroupRates: vi.fn() }))
vi.mock('@/api/resources', () => ({ resourceAPI: api }))
vi.mock('@/api/groups', () => ({ userGroupsAPI: api }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/common/GroupBadge.vue', () => ({ default: { props: ['rateMultiplier', 'userRateMultiplier'], template: '<span>{{ userRateMultiplier ?? rateMultiplier }}x</span>' } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
function render() {
  return mount(GroupsView, { global: { stubs: { GroupBadge: { props: ['rateMultiplier', 'userRateMultiplier'], template: '<span>{{ userRateMultiplier ?? rateMultiplier }}x</span>' }, BaseDialog: { props: ['show', 'title'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' } } } })
}
describe('user group management', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.groups.mockResolvedValue([
      { id: 11, name: 'My OpenAI', platform: 'openai', owner_user_id: 7, status: 'active', rate_multiplier: 0.5, account_count: 0, key_count: 0 },
      { id: 12, name: 'In use', platform: 'openai', owner_user_id: 7, status: 'active', account_count: 1, key_count: 0 },
    ])
    api.getAvailable.mockResolvedValue([
      { id: 1, name: 'Platform OpenAI', platform: 'openai', status: 'active', rate_multiplier: 2, account_count: 9876, key_count: 5432 },
      { id: 11, name: 'My OpenAI', platform: 'openai', owner_user_id: 7 },
      { id: 13, name: 'Another user private group', platform: 'openai', owner_user_id: 8 },
    ])
    api.getUserGroupRates.mockResolvedValue({ 1: 1.5 })
    api.platforms.mockResolvedValue([{ id: 'openai', display_name: 'OpenAI' }])
    api.createGroup.mockResolvedValue({ id: 15 })
    api.renameGroup.mockResolvedValue({ id: 11 })
    api.deleteGroup.mockResolvedValue(undefined)
  })
  it('shows platform groups as read only and never exposes other private groups', async () => {
    const wrapper = render(); await flushPromises()
    const platform = wrapper.get('[data-testid="group-row-1"]')
    expect(platform.text()).toContain('userGroups.readOnly')
    expect(wrapper.get('[data-testid="group-rate-1"]').text()).toContain('1.5x')
    expect(wrapper.get('[data-testid="group-rate-11"]').text()).toContain('0.5x')
    expect(platform.findAll('button')).toHaveLength(0)
    expect(wrapper.get('[data-testid="group-accounts-1"]').text()).toBe('—')
    expect(wrapper.get('[data-testid="group-keys-1"]').text()).toBe('—')
    expect(platform.text()).not.toContain('9876')
    expect(platform.text()).not.toContain('5432')
    expect(wrapper.find('[data-testid="group-row-13"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid="group-row-11"]')).toHaveLength(1)
    expect(wrapper.get('[data-testid="delete-group-12"]').attributes('disabled')).toBeDefined()
  })
  it('allows a first-time user to create their own group', async () => {
    api.groups.mockResolvedValue([])
    const wrapper = render(); await flushPromises()
    await wrapper.get('[data-testid="create-group"]').trigger('click')
    await wrapper.get('[data-testid="group-name"]').setValue('  First group  ')
    await wrapper.get('#user-group-form').trigger('submit'); await flushPromises()
    expect(api.createGroup).toHaveBeenCalledWith('First group', 'openai', 0)
  })
  it('edits the name and multiplier of an owned group', async () => {
    const wrapper = render(); await flushPromises()
    await wrapper.get('[data-testid="rename-group-11"]').trigger('click')
    expect(wrapper.find('[data-testid="group-platform"]').exists()).toBe(false)
    await wrapper.get('[data-testid="group-name"]').setValue('Renamed group')
    expect(wrapper.get<HTMLInputElement>('[data-testid="group-rate"]').element.value).toBe('0.5')
    await wrapper.get('[data-testid="group-rate"]').setValue('1.25')
    await wrapper.get('#user-group-form').trigger('submit'); await flushPromises()
    expect(api.renameGroup).toHaveBeenCalledWith(11, 'Renamed group', 1.25)
    expect(api.createGroup).not.toHaveBeenCalled()
  })
  it('rejects negative billing multipliers before sending an update', async () => {
    const wrapper = render(); await flushPromises()
    await wrapper.get('[data-testid="rename-group-11"]').trigger('click')
    await wrapper.get('[data-testid="group-rate"]').setValue('-1')
    await wrapper.get('#user-group-form').trigger('submit'); await flushPromises()
    expect(api.renameGroup).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toContain('userGroups.invalidRate')
  })
  it('deletes an unused owned group only after confirmation', async () => {
    const wrapper = render(); await flushPromises()
    await wrapper.get('[data-testid="delete-group-11"]').trigger('click')
    expect(api.deleteGroup).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="confirm-delete-group"]').trigger('click'); await flushPromises()
    expect(api.deleteGroup).toHaveBeenCalledWith(11)
  })
  it('keeps a deletion error visible when associations changed on the server', async () => {
    api.deleteGroup.mockRejectedValue({ message: 'Group has active API keys' })
    const wrapper = render(); await flushPromises()
    await wrapper.get('[data-testid="delete-group-11"]').trigger('click')
    await wrapper.get('[data-testid="confirm-delete-group"]').trigger('click'); await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('Group has active API keys')
    expect(wrapper.find('[data-testid="confirm-delete-group"]').exists()).toBe(true)
  })
  it('filters by ownership and search without offering platform mutations', async () => {
    const wrapper = render(); await flushPromises()
    await wrapper.get('[data-testid="groups-tab-platformGroups"]').trigger('click')
    expect(wrapper.find('[data-testid="group-row-11"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="group-accounts-1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="group-keys-1"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('userGroups.accounts')
    expect(wrapper.text()).not.toContain('userGroups.keys')
    expect(wrapper.get('[data-testid="group-row-1"]').findAll('button')).toHaveLength(0)
    await wrapper.get('input[type="search"]').setValue('No such group')
    expect(wrapper.text()).toContain('userGroups.noMatch')
  })
})
