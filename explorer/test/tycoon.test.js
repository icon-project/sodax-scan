import { describe, it, expect } from 'vitest'
import { DEFAULT_TYCOON_URL, TYCOON_BASE_URL, resolveTycoonBase, tycoonReplayUrl, tycoonReplayId, tycoonHomeUrl, withThemeParam, isPlainPrimaryClick } from '../lib/tycoon'
import { TycoonSegment, TycoonReplayAnchor } from '../components/tycoon-link'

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

describe('tycoonHomeUrl', () => {
    it('is the base with a trailing slash, null when disabled', () => {
        expect(tycoonHomeUrl()).toBe('https://tycoon.sodaxscan.com/')
        expect(tycoonHomeUrl('https://staging.example.com')).toBe('https://staging.example.com/')
        expect(tycoonHomeUrl(null)).toBeNull()
    })
})

describe('withThemeParam', () => {
    it('appends the three valid values', () => {
        for (const p of ['light', 'dark', 'system']) expect(withThemeParam('https://tycoon.sodaxscan.com/', p)).toBe(`https://tycoon.sodaxscan.com/?theme=${p}`)
    })
    it('leaves the url alone for anything else', () => {
        for (const p of ['Dark', '', null, undefined, 'blue', 'dark ']) expect(withThemeParam('https://t.example/', p)).toBe('https://t.example/')
    })
    it('keeps an existing query and hash, and replaces an existing theme param', () => {
        expect(withThemeParam('https://t.example/replay/0x1?a=1&b=2#x', 'dark')).toBe('https://t.example/replay/0x1?a=1&b=2&theme=dark#x')
        expect(withThemeParam('https://t.example/?theme=light&a=1', 'dark')).toBe('https://t.example/?a=1&theme=dark')
    })
    it('keeps the kill switch: null stays null', () => {
        expect(withThemeParam(null, 'dark')).toBeNull()
        expect(withThemeParam(tycoonReplayUrl('', null), 'dark')).toBeNull()
    })
    it('works on a replay url with an encoded id', () => {
        expect(withThemeParam(tycoonReplayUrl('a/b'), 'system')).toBe('https://tycoon.sodaxscan.com/replay/a%2Fb?theme=system')
    })
})

describe('isPlainPrimaryClick', () => {
    it('accepts a plain left click', () => {
        expect(isPlainPrimaryClick({ button: 0 })).toBe(true)
    })
    it('rejects middle, right, modifier and already-handled clicks', () => {
        for (const e of [{ button: 1 }, { button: 2 }, { button: 0, metaKey: true }, { button: 0, ctrlKey: true }, { button: 0, shiftKey: true }, { button: 0, altKey: true }, { button: 0, defaultPrevented: true }, null])
            expect(isPlainPrimaryClick(e)).toBe(false)
    })
})

// Components are plain functions returning elements; inspect props without mounting a DOM.
describe('TycoonSegment', () => {
    it('is a real same-tab anchor with an accessible name, not a radio', () => {
        const el = TycoonSegment({ href: 'https://tycoon.sodaxscan.com/' })
        expect(el.type).toBe('a')
        expect(el.props.href).toBe('https://tycoon.sodaxscan.com/')
        expect(el.props.target).toBeUndefined()
        expect(el.props.rel).toBeUndefined()
        expect(el.props.role).toBeUndefined()
        expect(el.props['aria-checked']).toBeUndefined()
        expect(el.props['aria-label']).toBe('Tycoon mode, a game view of live transactions')
        expect(el.props.className).toBe('tp-seg tp-link')
    })
    it('renders nothing when disabled', () => {
        expect(TycoonSegment({ href: null })).toBeNull()
    })
})

describe('TycoonReplayAnchor', () => {
    it('links to the replay in the same tab', () => {
        const el = TycoonReplayAnchor({ href: tycoonReplayUrl('0xintent') })
        expect(el.props.href).toBe('https://tycoon.sodaxscan.com/replay/0xintent')
        expect(el.props.target).toBeUndefined()
        expect(el.props.rel).toBeUndefined()
        expect(el.props.children).toBe('View in Tycoon mode')
    })
    it('renders nothing without a url', () => {
        expect(TycoonReplayAnchor({ href: null })).toBeNull()
    })
})
