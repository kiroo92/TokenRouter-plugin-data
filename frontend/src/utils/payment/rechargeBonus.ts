import type { RechargeBonusMode, RechargeBonusTier } from '@/api/payment.types'
import { calculateRechargeCredit } from './rechargeCredit'

/**
 * rechargeBonus.ts previews Sub2API's tiered bonus and discount rules for checkout.
 * The original purchase amount selects the highest qualifying threshold. Bonus
 * mode adds free balance, while discount mode reduces the payment principal and
 * preserves the original credit calculated with the buyer's effective multiplier.
 *
 * The free portion is included in total credit, so displaying it never schedules
 * another balance grant. Currency rounding precedes fees in discount mode; balance
 * amounts retain two decimals. An optional deadline removes benefits from new
 * previews. Order creation remains authoritative and persists its own calculation,
 * including when the campaign expires between preview and submission.
 */

/** RechargeBonusQuote keeps paid principal separate from credited and free balance. */
export interface RechargeBonusQuote {
  // payBase uses payment currency before fees. credited and bonus use balance
  // units, with bonus already included in credited and percent identifying the
  // effective benefit after rounding.
  payBase: number // Principal before channel fees.
  credited: number // Total credited balance units.
  bonus: number // Free portion of credited units.
  percent: number // Applied tier percentage points.
}

/**
 * rechargeCampaignActive checks the optional deadline against the supplied clock.
 * Blank deadlines permit ongoing campaigns; invalid dates disable benefits so a
 * malformed response cannot show a campaign that backend checkout would reject.
 */
export function rechargeCampaignActive(endsAt: string | undefined, now: number): boolean {
  return !endsAt || now < Date.parse(endsAt)
}

/**
 * quoteRechargeBonus calculates the benefit using the highest qualifying threshold.
 * It accepts unsorted rows from older clients and defaults absent mode to bonus.
 * Empty, expired, or nonproductive tiers leave the ordinary purchase unchanged.
 *
 * Discount mode rounds payment principal in its currency before calculating paid
 * credit, and subtracts that credit from the original total to identify the free
 * portion. Bonus mode adds a rounded percentage of the ordinary credited balance.
 * The caller adds channel fees to payBase and submits the original amount.
 */
export function quoteRechargeBonus(
  tiers: RechargeBonusTier[] | undefined,
  amount: number,
  multiplier: number,
  mode: RechargeBonusMode | undefined,
  currencyDigits: number,
  endsAt?: string,
  now = Date.now(),
): RechargeBonusQuote {
  const base = calculateRechargeCredit(amount, multiplier)
  const quote = { payBase: amount, credited: base, bonus: 0, percent: 0 }
  if (!rechargeCampaignActive(endsAt, now) || !Number.isFinite(amount) || amount <= 0) return quote
  let matched: RechargeBonusTier | undefined
  for (const tier of tiers ?? []) {
    // Match upstream tolerance near thresholds while keeping the largest qualifying minimum.
    if (amount + 1e-9 >= tier.min_amount && (!matched || tier.min_amount > matched.min_amount)) {
      matched = tier
    }
  }
  const percent = matched?.bonus_percent ?? 0
  if (!Number.isFinite(percent) || percent <= 0 || percent > 1000) return quote
  if (mode === 'discount') {
    if (percent >= 100) return quote
    // Integer percentage units avoid subtraction noise before exact decimal multiplication.
    const payBase = calculateRechargeCredit(
      amount,
      (10000 - Math.round(percent * 100)) / 10000,
      currencyDigits,
    )
    if (payBase <= 0 || payBase >= amount) return quote
    quote.payBase = payBase
    // Both balances are already rounded; subtract integer cents to preserve their difference.
    quote.bonus = Math.max(
      0,
      (Math.round(base * 100) - Math.round(calculateRechargeCredit(payBase, multiplier) * 100)) /
        100,
    )
  } else {
    // Convert hundredth-percent units to a decimal rate without division residue at half-cent ties.
    const bonus = calculateRechargeCredit(base, Math.round(percent * 100) / 10000)
    if (bonus <= 0) return quote
    quote.bonus = bonus
    // Add already-rounded balances in cents so the displayed total matches the order snapshot.
    quote.credited = (Math.round(base * 100) + Math.round(bonus * 100)) / 100
  }
  quote.percent = percent
  return quote
}
