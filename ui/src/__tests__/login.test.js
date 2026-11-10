import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { setActivePinia, createPinia } from 'pinia'

vi.mock('../api', () => ({
  default: {
    get: vi.fn().mockResolvedValue({ data: { mode: 'dev' } }),
    post: vi.fn(),
    interceptors: { request: { use: vi.fn() }, response: { use: vi.fn() } },
  },
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ name: 'login', path: '/login' }),
}))

import Login from '../views/Login.vue'
import api from '../api'
import { useAuthStore } from '../stores/auth'

describe('Login.vue', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    vi.clearAllMocks()
  })

  it('mounts without crashing', () => {
    const wrapper = mount(Login)
    expect(wrapper.exists()).toBe(true)
  })

  it('renders the sign-in heading', () => {
    const wrapper = mount(Login)
    expect(wrapper.text()).toContain('Sign in')
  })

  it('renders username and password inputs', () => {
    const wrapper = mount(Login)
    const inputs = wrapper.findAll('input')
    expect(inputs.length).toBeGreaterThanOrEqual(2)
    expect(inputs[0].attributes('type')).toBe('text')
    expect(inputs[1].attributes('type')).toBe('password')
  })

  it('renders submit button', () => {
    const wrapper = mount(Login)
    const btn = wrapper.find('button[type="submit"]')
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toContain('Sign in')
  })

  it('submits an invitation code when registering', async () => {
    api.post.mockResolvedValueOnce({ data: { token: 'registration-token', user_id: 'registered-user-id' } })
    const wrapper = mount(Login)
    expect(wrapper.find('#invite-code').exists()).toBe(false)
    await wrapper.findAll('button[type="button"]')[1].trigger('click')
    await wrapper.get('input[autocomplete="name"]').setValue('Farm Operator')
    await wrapper.get('input[type="email"]').setValue('operator@example.com')
    await wrapper.get('input[type="password"]').setValue('test-password')
    await wrapper.get('#invite-code').setValue('  gr33n-test-invitation  ')
    await wrapper.get('form').trigger('submit')
    expect(api.post).toHaveBeenCalledWith('/auth/register', {
      email: 'operator@example.com',
      password: 'test-password',
      full_name: 'Farm Operator',
      invite_code: 'gr33n-test-invitation',
    })
    expect(useAuthStore().userId).toBe('registered-user-id')
    expect(localStorage.getItem('gr33n_user_id')).toBe('registered-user-id')
  })
})
