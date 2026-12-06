import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SubscriptionDiscountCodes from '../SubscriptionDiscountCodes.vue'

// SubscriptionDiscountCodes.spec.ts exercises the administrator editor through
// its form controls and actual save payload. API doubles isolate persistence
// while preserving list refresh, policy editing, selected plans and browser
// timezone conversion before the independent code-management request.

// API responses provide one sale plan and an initially empty policy list;
// each test clears the save spy before observing its exact submitted values.
const api = vi.hoisted(() => ({
  getDiscountCodes: vi.fn().mockResolvedValue({ data: [] }),
  getPlans: vi.fn().mockResolvedValue({ data: [{ id: 7, name: 'Monthly' }] }),
  saveDiscountCode: vi.fn().mockResolvedValue({ data: {} }),
}))
vi.mock('@/api/admin/payment', () => ({ adminPaymentAPI: api }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('subscription discount administrator editor', () => {
  // The administrator creates an 88-percent code limited globally and per buyer.
  // Saving must preserve plan selection and an explicit UTC expiration instant.
  it('saves code rate, limits, plan scope and local deadline', async () => {
    api.saveDiscountCode.mockClear()
    const wrapper = mount(SubscriptionDiscountCodes, {
      global: {
        stubs: {
          SettingsCard: { template: '<section><slot name="actions"/><slot/></section>' },
          BaseDialog: {
            props: ['show'],
            template: '<div v-if="show"><slot/><slot name="footer"/></div>',
          },
          SettingToggleRow: true,
        },
      },
    })
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'payment.discountCodeCreate')!
      .trigger('click')
    await wrapper.get('#subscription-discount-code').setValue('save88')
    await wrapper.get('#subscription-discount-percent').setValue(88)
    await wrapper.get('#subscription-discount-max').setValue(10)
    await wrapper.get('#subscription-discount-user').setValue(2)
    await wrapper.get('#subscription-discount-expiry').setValue('2027-11-12T23:59')
    await wrapper.get('input[type="checkbox"]').setValue(true)
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(api.saveDiscountCode).toHaveBeenCalledWith(null, {
      code: 'SAVE88',
      pay_percent: 88,
      enabled: true,
      max_uses: 10,
      max_uses_per_user: 2,
      plan_ids: [7],
      expires_at: new Date('2027-11-12T23:59').toISOString(),
    })
    expect(wrapper.find('form').exists()).toBe(false)
    wrapper.unmount()
  })
})
