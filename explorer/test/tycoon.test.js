import { describe, it, expect } from 'vitest'
import { DEFAULT_TYCOON_URL, TYCOON_BASE_URL, resolveTycoonBase, tycoonReplayUrl, tycoonReplayId } from '../lib/tycoon'
import { TycoonLink, TycoonReplayLink } from '../components/tycoon-link'

describe('resolveTycoonBase', () => {
    it('defaults when unset', () => {
        expect(resolveTycoonBase(undefined)).toBe(DEFAULT_TYCOON_URL)
        expect(TYCOON_BASE_URL).toBe(DEFAULT_TYCOON_URL)
    })
    it('empty string is the kill switch', () => {
        expect(resolveTycoonBase('')).toBeNull()
        expect(resolveTycoonBase('   ')).toBeNull()
    })
    it('accepts an http(s) override and drops trailing slashes', () => {
        expect(resolveTycoonBase('https://staging.example.com/')).toBe('https://staging.example.com')
    })
    it('rejects anything that is not an http(s) URL', () => {
        for (const bad of ['javascript:alert(1)', '/relative', 'tycoon.sodaxscan.com', 'https://']) expect(resolveTycoonBase(bad)).toBeNull()
    })
})

describe('tycoonReplayUrl', () => {
    it('builds the replay URL', () => {
        expect(tycoonReplayUrl('0xabc')).toBe('https://tycoon.sodaxscan.com/replay/0xabc')
    })
    it('url-encodes the identifier', () => {
        expect(tycoonReplayUrl('a/b?c#d e')).toBe('https://tycoon.sodaxscan.com/replay/a%2Fb%3Fc%23d%20e')
    })
    it('accepts a numeric serial', () => {
        expect(tycoonReplayUrl(42)).toBe('https://tycoon.sodaxscan.com/replay/42')
    })
    it('returns null for an empty id or a disabled base', () => {
        for (const v of ['', '  ', null, undefined]) expect(tycoonReplayUrl(v)).toBeNull()
        expect(tycoonReplayUrl('0xabc', null)).toBeNull()
    })
})

describe('tycoonReplayId', () => {
    it('prefers intent hash, then source tx hash, then serial', () => {
        expect(tycoonReplayId({ intent_tx_hash: '0xi', src_tx_hash: '0xs', sn: 3 })).toBe('0xi')
        expect(tycoonReplayId({ intent_tx_hash: null, src_tx_hash: '0xs', sn: 3 })).toBe('0xs')
        expect(tycoonReplayId({ src_tx_hash: null, sn: 3 })).toBe('3')
        expect(tycoonReplayId({ sn: 0 })).toBe('0')
    })
    it('returns null when nothing is present', () => {
        expect(tycoonReplayId({ sn: null })).toBeNull()
        expect(tycoonReplayId(null)).toBeNull()
    })
})

// Components are plain functions returning elements; inspect props without mounting a DOM.
describe('TycoonLink', () => {
    it('is an external new-tab anchor with an accessible name', () => {
        const el = TycoonLink({})
        expect(el.type).toBe('a')
        expect(el.props.href).toBe('https://tycoon.sodaxscan.com')
        expect(el.props.target).toBe('_blank')
        expect(el.props.rel).toBe('noopener noreferrer')
        expect(el.props['aria-label']).toBe('Open Tycoon mode, a game view of live transactions, in a new tab')
    })
    it('renders nothing when disabled', () => {
        expect(TycoonLink({ href: null })).toBeNull()
    })
})

describe('TycoonReplayLink', () => {
    it('links to the replay of the intent hash, in a new tab', () => {
        const el = TycoonReplayLink({ msg: { intent_tx_hash: '0xintent', src_tx_hash: '0xsrc' } })
        expect(el.props.href).toBe('https://tycoon.sodaxscan.com/replay/0xintent')
        expect(el.props.target).toBe('_blank')
        expect(el.props.rel).toBe('noopener noreferrer')
        expect(el.props.children).toBe('View in Tycoon mode')
    })
    it('renders nothing without an identifier', () => {
        expect(TycoonReplayLink({ msg: { sn: null } })).toBeNull()
    })
})
