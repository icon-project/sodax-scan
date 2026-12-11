import { describe, it, expect, vi } from 'vitest'
import vm from 'node:vm'
import { STORAGE_KEY, THEME_COLORS, normalizePref, resolveTheme, readStoredPref, writeStoredPref, prefForKey, applyTheme, extractThemeParam } from '../lib/theme'
import { THEME_SCRIPT } from '../lib/theme-script'

function fakeStorage(initial = {}, { throws = false } = {}) {
    const data = { ...initial }
    const guard = () => {
        if (throws) throw new Error('blocked')
    }
    return {
        getItem: (k) => (guard(), k in data ? data[k] : null),
        setItem: (k, v) => (guard(), void (data[k] = String(v))),
        removeItem: (k) => (guard(), void delete data[k]),
        data
    }
}

function fakeRoot() {
    const classes = new Set()
    return {
        classes,
        dataset: {},
        style: {},
        classList: { toggle: (c, on) => (on ? classes.add(c) : classes.delete(c)) }
    }
}

describe('normalizePref', () => {
    it('keeps light/dark and treats everything else as system', () => {
        expect(normalizePref('light')).toBe('light')
        expect(normalizePref('dark')).toBe('dark')
        for (const v of ['system', '', null, undefined, 'blue', 'DARK']) expect(normalizePref(v)).toBe('system')
    })
})

describe('resolveTheme', () => {
    it('explicit prefs ignore the OS', () => {
        expect(resolveTheme('light', true)).toBe('light')
        expect(resolveTheme('dark', false)).toBe('dark')
    })
    it('system follows the OS', () => {
        expect(resolveTheme('system', true)).toBe('dark')
        expect(resolveTheme('system', false)).toBe('light')
        expect(resolveTheme(null, true)).toBe('dark')
    })
})

describe('storage', () => {
    it('a missing key is system', () => {
        expect(readStoredPref(fakeStorage())).toBe('system')
    })
    it('round-trips light and dark', () => {
        const s = fakeStorage()
        expect(writeStoredPref(s, 'dark')).toBe(true)
        expect(s.data[STORAGE_KEY]).toBe('dark')
        expect(readStoredPref(s)).toBe('dark')
        writeStoredPref(s, 'light')
        expect(readStoredPref(s)).toBe('light')
    })
    it('choosing system removes the key', () => {
        const s = fakeStorage({ [STORAGE_KEY]: 'dark' })
        expect(writeStoredPref(s, 'system')).toBe(true)
        expect(STORAGE_KEY in s.data).toBe(false)
    })
    it('garbage stored values read as system', () => {
        expect(readStoredPref(fakeStorage({ [STORAGE_KEY]: 'purple' }))).toBe('system')
    })
    it('never throws when storage is blocked', () => {
        const s = fakeStorage({}, { throws: true })
        expect(readStoredPref(s)).toBe('system')
        expect(writeStoredPref(s, 'dark')).toBe(false)
    })
})

describe('prefForKey (radiogroup keys)', () => {
    it('arrows wrap through light, dark, system', () => {
        expect(prefForKey('light', 'ArrowRight')).toBe('dark')
        expect(prefForKey('dark', 'ArrowDown')).toBe('system')
        expect(prefForKey('system', 'ArrowRight')).toBe('light')
        expect(prefForKey('light', 'ArrowLeft')).toBe('system')
        expect(prefForKey('system', 'ArrowUp')).toBe('dark')
    })
    it('Home/End jump, other keys are ignored', () => {
        expect(prefForKey('dark', 'Home')).toBe('light')
        expect(prefForKey('dark', 'End')).toBe('system')
        expect(prefForKey('dark', 'a')).toBeNull()
        expect(prefForKey('dark', 'Tab')).toBeNull()
    })
})

describe('applyTheme', () => {
    it('writes class, data-theme-pref, color-scheme and the theme-color meta', () => {
        const root = fakeRoot()
        const meta = { content: '', setAttribute: vi.fn((k, v) => (meta.content = v)) }
        expect(applyTheme(root, 'system', true, meta)).toBe('dark')
        expect(root.classes.has('dark')).toBe(true)
        expect(root.dataset.themePref).toBe('system')
        expect(root.style.colorScheme).toBe('dark')
        expect(meta.content).toBe(THEME_COLORS.dark)
        expect(applyTheme(root, 'light', true, meta)).toBe('light')
        expect(root.classes.has('dark')).toBe(false)
        expect(root.style.colorScheme).toBe('light')
        expect(meta.content).toBe(THEME_COLORS.light)
    })
})

// The inline script is a hand-minimised copy of readStoredPref + applyTheme:
// run it in a sandbox and require the same result as the real functions.
describe('THEME_SCRIPT parity with lib/theme.js', () => {
    function runScript(stored, systemDark, { storageThrows = false } = {}) {
        const root = fakeRoot()
        const meta = { content: THEME_COLORS.light, setAttribute: (k, v) => (meta.content = v) }
        const storage = fakeStorage(stored === null ? {} : { [STORAGE_KEY]: stored }, { throws: storageThrows })
        const ctx = {
            localStorage: storage,
            window: { matchMedia: () => ({ matches: systemDark }) },
            document: { documentElement: root, querySelector: (sel) => (sel === 'meta[name="theme-color"]' ? meta : null) }
        }
        vm.runInNewContext(THEME_SCRIPT, ctx)
        return { dark: root.classes.has('dark'), pref: root.dataset.themePref, scheme: root.style.colorScheme, color: meta.content }
    }
    const cases = [
        [null, false],
        [null, true],
        ['light', true],
        ['dark', false],
        ['dark', true],
        ['purple', true]
    ]
    for (const [stored, systemDark] of cases) {
        it(`stored=${stored} systemDark=${systemDark}`, () => {
            const pref = readStoredPref(fakeStorage(stored === null ? {} : { [STORAGE_KEY]: stored }))
            const root = fakeRoot()
            const meta = { setAttribute: (k, v) => (meta.content = v) }
            const theme = applyTheme(root, pref, systemDark, meta)
            expect(runScript(stored, systemDark)).toEqual({ dark: theme === 'dark', pref: root.dataset.themePref, scheme: root.style.colorScheme, color: meta.content })
        })
    }
    it('falls back to system when storage throws', () => {
        expect(runScript('dark', true, { storageThrows: true })).toMatchObject({ pref: 'system', dark: true })
        expect(runScript('dark', false, { storageThrows: true })).toMatchObject({ pref: 'system', dark: false })
    })
})

describe('extractThemeParam', () => {
    it('reads the three exact values and strips the parameter', () => {
        for (const v of ['light', 'dark', 'system']) expect(extractThemeParam(`?theme=${v}`)).toEqual({ pref: v, search: '', found: true })
    })
    it('keeps other parameters byte for byte', () => {
        expect(extractThemeParam('?a=1&theme=dark&b=x%20y+z')).toEqual({ pref: 'dark', search: '?a=1&b=x%20y+z', found: true })
        expect(extractThemeParam('?theme=light&q=a&q=b')).toEqual({ pref: 'light', search: '?q=a&q=b', found: true })
    })
    it('ignores but still strips any other value', () => {
        for (const v of ['Dark', 'blue', '', 'dark%20', 'light ']) expect(extractThemeParam(`?x=1&theme=${v}`)).toEqual({ pref: null, search: '?x=1', found: true })
        expect(extractThemeParam('?theme')).toEqual({ pref: null, search: '', found: true })
    })
    it('uses the first theme parameter and strips all of them', () => {
        expect(extractThemeParam('?theme=dark&theme=light')).toEqual({ pref: 'dark', search: '', found: true })
        expect(extractThemeParam('?theme=x&theme=dark&a=1')).toEqual({ pref: null, search: '?a=1', found: true })
    })
    it('does not touch similar names or an empty search', () => {
        expect(extractThemeParam('?themed=dark&mytheme=dark')).toEqual({ pref: null, search: '?themed=dark&mytheme=dark', found: false })
        expect(extractThemeParam('')).toEqual({ pref: null, search: '', found: false })
        expect(extractThemeParam(undefined)).toEqual({ pref: null, search: '', found: false })
    })
})

describe('THEME_SCRIPT handoff (?theme=) parity with extractThemeParam', () => {
    function run(search, { stored = null, systemDark = false, path = '/messages/5', hash = '', storageThrows = false } = {}) {
        const root = fakeRoot()
        const storage = fakeStorage(stored === null ? {} : { [STORAGE_KEY]: stored }, { throws: storageThrows })
        const replaced = []
        const ctx = {
            localStorage: storage,
            location: { search, pathname: path, hash },
            history: { state: { s: 1 }, replaceState: (st, t, url) => replaced.push([st, url]) },
            window: { matchMedia: () => ({ matches: systemDark }) },
            document: { documentElement: root, querySelector: () => null }
        }
        vm.runInNewContext(THEME_SCRIPT, ctx)
        return { pref: root.dataset.themePref, dark: root.classList && root.classes.has('dark'), data: storage.data, replaced }
    }
    it('applies and stores light/dark exactly like a picker choice, then strips the parameter', () => {
        for (const v of ['light', 'dark']) {
            const r = run(`?theme=${v}&a=1`, { stored: v === 'light' ? 'dark' : 'light', hash: '#h' })
            expect(r.pref).toBe(v)
            expect(r.dark).toBe(v === 'dark')
            expect(r.data[STORAGE_KEY]).toBe(v)
            expect(r.replaced).toEqual([[{ s: 1 }, '/messages/5?a=1#h']])
        }
    })
    it('system removes the stored value and follows the OS', () => {
        const r = run('?theme=system', { stored: 'dark', systemDark: false })
        expect(r.pref).toBe('system')
        expect(r.dark).toBe(false)
        expect(STORAGE_KEY in r.data).toBe(false)
        expect(r.replaced).toEqual([[{ s: 1 }, '/messages/5']])
    })
    it('an invalid value is ignored (stored preference wins) but still stripped', () => {
        const r = run('?theme=blue&x=2', { stored: 'dark' })
        expect(r.pref).toBe('dark')
        expect(r.data[STORAGE_KEY]).toBe('dark')
        expect(r.replaced).toEqual([[{ s: 1 }, '/messages/5?x=2']])
    })
    it('does not touch the address without a theme parameter', () => {
        const r = run('?a=1', { stored: 'dark' })
        expect(r.replaced).toEqual([])
        expect(r.pref).toBe('dark')
    })
    it('still applies the theme when storage is blocked', () => {
        const r = run('?theme=dark', { storageThrows: true })
        expect(r.pref).toBe('dark')
        expect(r.dark).toBe(true)
    })
    it('still applies and stores the theme when replaceState throws', () => {
        const root = fakeRoot()
        const storage = fakeStorage()
        vm.runInNewContext(THEME_SCRIPT, {
            localStorage: storage,
            location: { search: '?theme=dark', pathname: '/', hash: '' },
            history: { state: null, replaceState: () => { throw new Error('SecurityError') } },
            window: { matchMedia: () => ({ matches: false }) },
            document: { documentElement: root, querySelector: () => null }
        })
        expect(root.dataset.themePref).toBe('dark')
        expect(root.classes.has('dark')).toBe(true)
        expect(storage.data[STORAGE_KEY]).toBe('dark')
    })
    it('still applies and stores the theme when history is missing', () => {
        const root = fakeRoot()
        const storage = fakeStorage()
        vm.runInNewContext(THEME_SCRIPT, {
            localStorage: storage,
            location: { search: '?theme=light', pathname: '/', hash: '' },
            window: { matchMedia: () => ({ matches: true }) },
            document: { documentElement: root, querySelector: () => null }
        })
        expect(root.dataset.themePref).toBe('light')
        expect(root.classes.has('dark')).toBe(false)
        expect(storage.data[STORAGE_KEY]).toBe('light')
    })
    it('matches the pure function on the resulting address', () => {
        for (const search of ['?theme=dark', '?a=1&theme=light&b=2', '?theme=zzz&c=3', '?theme=system&theme=dark']) {
            const pure = extractThemeParam(search)
            const r = run(search)
            expect(r.replaced[0][1]).toBe('/messages/5' + pure.search)
            if (pure.pref) expect(r.pref).toBe(pure.pref)
        }
    })
})
