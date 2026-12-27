// landingCatalog.spec.ts checks that the custom home page only advertises models,
// protocols and rates present in the public marketplace response.
import { describe, expect, it } from 'vitest'
import type { MarketplaceGroup, MarketplaceModel } from '@/api/marketplace.types'
import type { ProtocolID } from '@/api/protocols.types'
import {
  landingGroupRows,
  landingRoutes,
  landingVendors,
  modelForProtocol,
} from '../landingCatalog'

function model(id: string, protocols: ProtocolID[], native: ProtocolID[] = protocols) {
  return { id, protocols, native_protocols: native } as MarketplaceModel
}

function group(id: number, models: MarketplaceModel[], extra: Partial<MarketplaceGroup> = {}) {
  return {
    id,
    name: `group-${id}`,
    display_brand: 'openai',
    sort_order: id,
    rate_multiplier: 0.3,
    models,
    model_count: models.length,
    ...extra,
  } as MarketplaceGroup
}

const catalog = [
  group(2, [
    model('claude-a', ['anthropic_messages', 'openai_chat_completions']),
    model('claude-b', ['anthropic_messages']),
  ]),
  group(1, [
    model('deepseek-a', ['openai_chat_completions', 'anthropic_messages']),
    model('gpt-image-1', ['openai_images_generations']),
    model('gpt-a', ['openai_responses']),
  ]),
]

describe('landing catalog', () => {
  it('lists each developer once in the preferred order', () => {
    expect(landingVendors(catalog)).toEqual(['Anthropic', 'OpenAI', 'DeepSeek'])
  })

  it('routes each developer through a text protocol and prefers featured models', () => {
    expect(landingRoutes(catalog, ['claude-b'])).toEqual([
      { vendor: 'Anthropic', model: 'claude-b', protocol: 'anthropic_messages' },
      { vendor: 'OpenAI', model: 'gpt-a', protocol: 'openai_responses' },
      { vendor: 'DeepSeek', model: 'deepseek-a', protocol: 'openai_chat_completions' },
    ])
  })

  it('advertises nothing while the catalog is empty', () => {
    expect(landingRoutes([], [])).toEqual([])
    expect(modelForProtocol([], [], 'openai_responses')).toBeNull()
  })

  it('keeps image models out of conversation samples, even when featured', () => {
    const images = group(1, [
      { ...model('gpt-image-a', ['openai_responses']), output_modalities: ['image'] },
      model('gpt-image-b', ['openai_responses', 'openai_images_generations']),
      {
        ...model('gpt-image-c', ['openai_responses']),
        pricing: { pricing_mode: 'image', price_status: 'priced' },
      },
      model('gpt-text', ['openai_responses']),
    ])
    const featured = ['gpt-image-a', 'gpt-image-b', 'gpt-image-c']

    expect(modelForProtocol([images], featured, 'openai_responses')).toBe('gpt-text')
    expect(landingRoutes([images], featured).map((route) => route.model)).toEqual(['gpt-text'])
  })

  it('offers no model for a protocol the catalog cannot serve', () => {
    expect(modelForProtocol(catalog, [], 'gemini_generate_content')).toBeNull()
  })

  it('orders group rows, limits their models and honors hidden rates', () => {
    const many = Array.from({ length: 7 }, (_, index) => model(`gpt-${index}`, []))
    const rows = landingGroupRows(
      [group(2, many), group(1, [model('gpt-x', [])], { hide_rate_multiplier: true })],
      ['gpt-6'],
    )

    expect(rows.map((row) => row.id)).toEqual([1, 2])
    expect(rows[0]?.rate).toBeNull()
    expect(rows[1]).toMatchObject({ rate: 0.3, hiddenModelCount: 2 })
    expect(rows[1]?.models[0]).toBe('gpt-6')
  })
})
