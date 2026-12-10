'use client'
import { useEffect, useRef, useState } from 'react'
import { prefForKey } from '@/lib/theme'
import { choosePref, readPref, watchTheme } from '@/lib/theme-client'
import { REDUCED_MOTION_QUERY } from '@/lib/theme'
import { TYCOON_BASE_URL, tycoonHomeUrl, withThemeParam, createGoController } from '@/lib/tycoon'
import { TycoonSegment } from '@/components/tycoon-link'
import { useThemePref } from '@/components/use-theme-pref'

// Light / Dark / System segmented pill (docs/design-audit/dark-mode-spec.md 3).
// The thumb position and the active icon colour are pure CSS on
// html[data-theme-pref] (set by the inline head script), so they are right at
// first paint with no JS; React state only drives aria-checked / roving tabindex
// after mount. Styles live in globals.css (.tp-*).

const ICON_PROPS = { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 1.75, strokeLinecap: 'round', strokeLinejoin: 'round', 'aria-hidden': true, focusable: false }

function SunIcon({ className }) {
    return (
        <svg {...ICON_PROPS} className={className}>
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v2 M12 20v2 M4.93 4.93l1.41 1.41 M17.66 17.66l1.41 1.41 M2 12h2 M20 12h2 M4.93 19.07l1.41-1.41 M17.66 6.34l1.41-1.41" />
        </svg>
    )
}

function MoonIcon({ className }) {
    return (
        <svg {...ICON_PROPS} className={className}>
            <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
        </svg>
    )
}

function MonitorIcon({ className }) {
    return (
        <svg {...ICON_PROPS} className={className}>
            <rect x="3" y="4" width="18" height="12" rx="2" />
            <path d="M8 20h8 M12 16v4" />
        </svg>
    )
}

const OPTIONS = [
    { value: 'light', label: 'Light', Icon: SunIcon },
    { value: 'dark', label: 'Dark', Icon: MoonIcon },
    { value: 'system', label: 'System', Icon: MonitorIcon }
]

export default function ThemePicker({ tycoonBase = TYCOON_BASE_URL }) {
    // Server and first client render: System (matches the CSS default). The real
    // preference is read after mount, so there is no hydration mismatch.
    const [pref, setPref] = useState('system')
    const [popped, setPopped] = useState(null)
    const [going, setGoing] = useState(false)
    const buttons = useRef({})
    const go = useRef(null)
    const home = tycoonHomeUrl(tycoonBase)
    const livePref = useThemePref(Boolean(home))
    // Bare address until mounted (no JS: it still works); then it carries the visitor's theme.
    const href = home && withThemeParam(home, livePref)

    useEffect(() => {
        setPref(readPref())
        return watchTheme(setPref)
    }, [])

    // Only with the Tycoon segment (kill switch: no state, no listeners). The controller owns the slide
    // and reset timers; any pagehide or pageshow (Back, bfcache restore) puts the thumb back on the
    // real theme, and a bfcache restore also re-reads the preference.
    useEffect(() => {
        if (!home) return undefined
        go.current = createGoController({
            setGoing,
            assign: (url) => window.location.assign(url),
            reduced: () => window.matchMedia(REDUCED_MOTION_QUERY).matches
        })
        const onHide = () => go.current.cancel()
        const onShow = (e) => {
            go.current.cancel()
            if (e.persisted) setPref(readPref())
        }
        window.addEventListener('pagehide', onHide)
        window.addEventListener('pageshow', onShow)
        return () => {
            window.removeEventListener('pagehide', onHide)
            window.removeEventListener('pageshow', onShow)
            go.current.cancel()
            go.current = null
        }
    }, [home])

    // Plain click: slide the thumb to the box, then navigate in the same tab. Anything else (modified or
    // middle click, reduced motion, a second click while going) is left to the browser.
    function goTycoon(e) {
        if (go.current?.click(e, e.currentTarget.href)) e.preventDefault()
    }

    function select(value, { focus = false } = {}) {
        go.current?.cancel()
        setPref(choosePref(value))
        setPopped(value)
        if (focus) buttons.current[value]?.focus()
    }

    function onKeyDown(e) {
        if (e.altKey || e.ctrlKey || e.metaKey) return
        const next = prefForKey(pref, e.key)
        if (!next) return
        e.preventDefault()
        select(next, { focus: true })
    }

    return (
        <div className={`tp-root${home ? ' tp-has-link' : ''}${going ? ' tp-going' : ''}`}>
            <span className="tp-thumb" aria-hidden="true" />
            <div className="tp-group" role="radiogroup" aria-label="Theme" onKeyDown={onKeyDown}>
            {OPTIONS.map(({ value, label, Icon }) => {
                const checked = pref === value
                return (
                    <button
                        key={value}
                        ref={(el) => (buttons.current[value] = el)}
                        type="button"
                        role="radio"
                        aria-checked={checked}
                        aria-label={label}
                        title={label}
                        tabIndex={checked ? 0 : -1}
                        data-value={value}
                        className="tp-seg"
                        onClick={() => select(value)}
                    >
                        <Icon className={`tp-icon${popped === value ? ' icon-pop' : ''}${popped === value && value === 'dark' ? ' tp-moon-in' : ''}`} />
                    </button>
                )
            })}
            </div>
            <TycoonSegment href={href} onClick={goTycoon} />
        </div>
    )
}
