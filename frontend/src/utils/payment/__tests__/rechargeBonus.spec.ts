import { describe, expect, it } from 'vitest'
import { quoteRechargeBonus } from '../rechargeBonus'

// rechargeBonus.spec.ts checks tier selection and both upstream benefit modes
// against known payment and credit amounts. Deadline and currency cases protect
// checkout previews from promising expired benefits or using balance precision
// for the gateway's discounted principal.

describe('recharge offers', () => {
  // A fractional percentage can acquire division residue before multiplication.
  // The preview must keep the backend's half-cent rounding for the free credit and total.
  it('rounds fractional percentage bonuses like the backend', () => {
    expect(quoteRechargeBonus([{ min_amount: 0, bonus_percent: 1.15 }], 10, 1, 'bonus', 2)).toEqual(
      { payBase: 10, credited: 10.12, bonus: 0.12, percent: 1.15 },
    )
  })
  // Each amount exercises a tier boundary or an amount between configured tiers.
  // The discount reduces payment while total credit includes its free portion.
  it.each([
    [49.99, 49.99, 0],
    [50, 49, 1],
    [100, 97, 3],
    [499.99, 484.99, 15],
    [500, 480, 20],
    [1000, 950, 50],
    [2000, 1900, 100],
  ])('quotes %s as %s with %s free credit', (amount, pay, bonus) => {
    const tiers = [
      { min_amount: 50, bonus_percent: 2 },
      { min_amount: 100, bonus_percent: 3 },
      { min_amount: 500, bonus_percent: 4 },
      { min_amount: 1000, bonus_percent: 5 },
    ]
    expect(quoteRechargeBonus(tiers, amount, 1, 'discount', 2)).toMatchObject({
      payBase: pay,
      credited: amount,
      bonus,
    })
  })

  // A custom threshold combines a personal multiplier with either upstream mode.
  // This prevents UI code from assuming four fixed tiers or granting the bonus twice.
  it('supports arbitrary tiers, bonus mode and personal multipliers', () => {
    const tiers = [{ min_amount: 37, bonus_percent: 12.5 }]
    expect(quoteRechargeBonus(tiers, 40, 2, 'discount', 2)).toEqual({
      payBase: 35,
      credited: 80,
      bonus: 10,
      percent: 12.5,
    })
    expect(quoteRechargeBonus(tiers, 40, 2, 'bonus', 2)).toEqual({
      payBase: 40,
      credited: 90,
      bonus: 10,
      percent: 12.5,
    })
  })

  // Expiration is exclusive at its exact instant and currency scales vary.
  // Tiny discounts follow upstream's fallback when rounding produces no usable reduction.
  it('matches deadline and currency rounding rules', () => {
    const tiers = [{ min_amount: 0, bonus_percent: 5 }]
    expect(quoteRechargeBonus(tiers, 101, 1, 'discount', 0).payBase).toBe(96)
    expect(quoteRechargeBonus(tiers, 1.005, 1, 'discount', 3).payBase).toBe(0.955)
    expect(quoteRechargeBonus(tiers, 0.01, 1, 'discount', 2).bonus).toBe(0)
    const deadline = '2027-11-12T23:59:00+08:00'
    const now = Date.parse(deadline)
    expect(quoteRechargeBonus(tiers, 100, 1, 'discount', 2, deadline, now - 1).payBase).toBe(95)
    expect(quoteRechargeBonus(tiers, 100, 1, 'discount', 2, deadline, now).payBase).toBe(100)
  })
})
