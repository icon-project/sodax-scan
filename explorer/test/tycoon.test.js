import { describe, it, expect, vi } from 'vitest'
import { DEFAULT_TYCOON_URL, TYCOON_BASE_URL, resolveTycoonBase, tycoonReplayUrl, tycoonReplayId, tycoonHomeUrl, withThemeParam, isPlainPrimaryClick, createGoController, SLIDE_MS, RESET_MS } from '../lib/tycoon'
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

describe('createGoController (picker click state)', () => {
    function setup({ reduced = false } = {}) {
        vi.useFakeTimers()
        const setGoing = vi.fn()
        const assign = vi.fn()
        const ctl = createGoController({ setGoing, assign, reduced: () => reduced })
        const click = (over = {}) => ctl.click({ button: 0, currentTarget: {}, ...over }, 'https://t.example/?theme=dark')
        return { setGoing, assign, ctl, click }
    }
    const done = () => vi.useRealTimers()

    it('normal click: intercepts, slides, navigates after SLIDE_MS, resets after RESET_MS if still here', () => {
        const { setGoing, assign, click } = setup()
        expect(click()).toBe(true)
        expect(setGoing).toHaveBeenLastCalledWith(true)
        vi.advanceTimersByTime(SLIDE_MS - 1)
        expect(assign).not.toHaveBeenCalled()
        vi.advanceTimersByTime(1)
        expect(assign).toHaveBeenCalledWith('https://t.example/?theme=dark')
        expect(setGoing).toHaveBeenLastCalledWith(true)
        vi.advanceTimersByTime(RESET_MS)
        expect(setGoing).toHaveBeenLastCalledWith(false)
        done()
    })
    it('after a timeout reset the next click works again', () => {
        const { assign, click } = setup()
        click()
        vi.advanceTimersByTime(SLIDE_MS + RESET_MS)
        expect(click()).toBe(true)
        vi.advanceTimersByTime(SLIDE_MS)
        expect(assign).toHaveBeenCalledTimes(2)
        done()
    })
    it('a second click while going is not intercepted (native link) and starts no second timer', () => {
        const { assign, click } = setup()
        expect(click()).toBe(true)
        expect(click()).toBe(false)
        vi.advanceTimersByTime(SLIDE_MS + 10)
        expect(assign).toHaveBeenCalledTimes(1)
        done()
    })
    it('a radio click (cancel) while going cancels the pending navigation and resets', () => {
        const { setGoing, assign, ctl, click } = setup()
        click()
        vi.advanceTimersByTime(100)
        ctl.cancel()
        expect(setGoing).toHaveBeenLastCalledWith(false)
        vi.advanceTimersByTime(SLIDE_MS + RESET_MS)
        expect(assign).not.toHaveBeenCalled()
        expect(click()).toBe(true)
        done()
    })
    it('cancel after the navigation started (pageshow or pagehide) resets and stops the reset timer', () => {
        const { setGoing, ctl, click } = setup()
        click()
        vi.advanceTimersByTime(SLIDE_MS)
        ctl.cancel()
        expect(setGoing).toHaveBeenLastCalledWith(false)
        const calls = setGoing.mock.calls.length
        vi.advanceTimersByTime(RESET_MS * 2)
        expect(setGoing.mock.calls.length).toBe(calls)
        done()
    })
    it('cancel when idle does nothing', () => {
        const { setGoing, ctl } = setup()
        ctl.cancel()
        expect(setGoing).not.toHaveBeenCalled()
        done()
    })
    it('reduced motion, modified, middle and targeted clicks are left to the browser', () => {
        const r = setup({ reduced: true })
        expect(r.click()).toBe(false)
        done()
        const s = setup()
        expect(s.click({ ctrlKey: true })).toBe(false)
        expect(s.click({ metaKey: true })).toBe(false)
        expect(s.click({ button: 1 })).toBe(false)
        expect(s.click({ currentTarget: { target: '_blank' } })).toBe(false)
        expect(s.setGoing).not.toHaveBeenCalled()
        done()
    })
})
