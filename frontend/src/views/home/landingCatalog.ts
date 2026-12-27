// landingCatalog.ts derives the custom home page's vendor strip, request routes and
// group rate rows from the public marketplace response, so the page only advertises
// models that the gateway currently offers.
import type { MarketplaceGroup, MarketplaceModel } from '@/api/marketplace.types'
import type { ProtocolID } from '@/api/protocols.types'
import { modelAuthor } from './modelAuthor'

// LandingRoute describes one upstream card in the request routing scene.
export interface LandingRoute {
  vendor: string // Developer name, also used to select brand artwork.
  model: string // Request model identifier.
  protocol: ProtocolID // Client protocol used for the sample request.
}

// LandingGroupRow describes one marketplace group in the rate table.
export interface LandingGroupRow {
  id: number // Group identifier.
  name: string // Configured group name.
  brand: string // Brand used to select artwork.
  models: string[] // Leading model identifiers.
  hiddenModelCount: number // Models omitted from the row.
  rate: number | null // Billing multiplier; null when the group hides it.
}

const MAX_ROUTES = 5
const MAX_ROW_MODELS = 5
const MAX_GROUP_ROWS = 6

// VENDOR_ORDER places the most requested developers first; others keep catalog order.
const VENDOR_ORDER = ['Anthropic', 'OpenAI', 'Google', 'DeepSeek', 'Moonshot AI']

// VENDOR_PROTOCOLS names the protocol each developer's own clients speak.
const VENDOR_PROTOCOLS: Record<string, ProtocolID> = {
  Anthropic: 'anthropic_messages',
  OpenAI: 'openai_responses',
  Google: 'gemini_generate_content',
}

const TEXT_PROTOCOLS: ProtocolID[] = [
  'openai_chat_completions',
  'openai_responses',
  'anthropic_messages',
  'gemini_generate_content',
]

/** sortedGroups returns non-empty groups in their configured display order. */
function sortedGroups(groups: MarketplaceGroup[]): MarketplaceGroup[] {
  return groups
    .filter((group) => group.models.length > 0)
    .sort((left, right) => left.sort_order - right.sort_order || left.id - right.id)
}

/** orderedModels lists every catalog model with featured identifiers first. */
function orderedModels(groups: MarketplaceGroup[], featuredIds: string[]): MarketplaceModel[] {
  const models = sortedGroups(groups).flatMap((group) => group.models)
  const featured = featuredIds.flatMap((id) => models.filter((model) => model.id === id))
  return [...featured, ...models]
}

/**
 * answersText reports whether a model can serve a conversation sample. Image
 * models are also listed under text protocols, and some carry no modality data,
 * so the billing mode and image endpoints are checked as well.
 */
function answersText(model: MarketplaceModel): boolean {
  const mode = model.pricing?.pricing_mode
  if (mode === 'image' || mode === 'video') return false
  if (model.protocols?.includes('openai_images_generations')) return false
  return !model.output_modalities?.length || model.output_modalities.includes('text')
}

/** vendorRank orders known developers ahead of the rest. */
function vendorRank(vendor: string): number {
  const index = VENDOR_ORDER.indexOf(vendor)
  return index === -1 ? VENDOR_ORDER.length : index
}

/** landingVendors lists the developers that have at least one public model. */
export function landingVendors(groups: MarketplaceGroup[]): string[] {
  const vendors = new Set<string>()
  for (const model of orderedModels(groups, [])) {
    const vendor = modelAuthor(model.id, model.author)
    if (vendor) vendors.add(vendor)
  }
  return [...vendors].sort((left, right) => vendorRank(left) - vendorRank(right))
}

/**
 * routeProtocol picks the developer's own protocol when the model offers it, then
 * a protocol served without conversion, then any requestable text protocol.
 */
function routeProtocol(model: MarketplaceModel, vendor: string): ProtocolID | undefined {
  const offered = model.protocols ?? []
  const own = VENDOR_PROTOCOLS[vendor]
  if (own && offered.includes(own)) return own
  const native = model.native_protocols ?? []
  return (
    TEXT_PROTOCOLS.find((protocol) => native.includes(protocol)) ??
    TEXT_PROTOCOLS.find((protocol) => offered.includes(protocol))
  )
}

/** landingRoutes builds one sample route per developer, preferring featured models. */
export function landingRoutes(groups: MarketplaceGroup[], featuredIds: string[]): LandingRoute[] {
  const routes = new Map<string, LandingRoute>()
  for (const model of orderedModels(groups, featuredIds)) {
    const vendor = modelAuthor(model.id, model.author)
    if (!vendor || routes.has(vendor) || !answersText(model)) continue
    const protocol = routeProtocol(model, vendor)
    if (protocol) routes.set(vendor, { vendor, model: model.id, protocol })
  }
  return [...routes.values()]
    .sort((left, right) => vendorRank(left.vendor) - vendorRank(right.vendor))
    .slice(0, MAX_ROUTES)
}

/** landingGroupRows summarizes the first marketplace groups for the rate table. */
export function landingGroupRows(
  groups: MarketplaceGroup[],
  featuredIds: string[],
): LandingGroupRow[] {
  return sortedGroups(groups)
    .slice(0, MAX_GROUP_ROWS)
    .map((group) => {
      const ids = group.models.map((model) => model.id)
      const ordered = [...new Set([...featuredIds.filter((id) => ids.includes(id)), ...ids])]
      return {
        id: group.id,
        name: group.name,
        brand: group.display_brand,
        models: ordered.slice(0, MAX_ROW_MODELS),
        hiddenModelCount: Math.max(0, ordered.length - MAX_ROW_MODELS),
        rate: group.hide_rate_multiplier ? null : group.rate_multiplier,
      }
    })
}

/** modelForProtocol returns the first conversation model that accepts a protocol. */
export function modelForProtocol(
  groups: MarketplaceGroup[],
  featuredIds: string[],
  protocol: ProtocolID,
): string | null {
  const model = orderedModels(groups, featuredIds).find(
    (item) => answersText(item) && item.protocols?.includes(protocol),
  )
  return model?.id ?? null
}
