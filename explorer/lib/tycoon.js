// Tycoon mode link-out (seasonal, planned to be removed after January 2027).
// To remove: delete lib/tycoon.js, components/tycoon-link.js, components/use-theme-pref.js, test/tycoon.test.js
// and the "Tycoon mode" blocks in app/globals.css (.tp-link, .tp-going, .tycoon-replay, .tycoon-cta); in
// components/theme-picker.js drop the fourth segment (TycoonSegment, `going`, the pageshow listener) and
// restore the three-segment width in .tp-root; remove the <TycoonReplayLink /> line and its import in
// app/(messages)/messages/[id]/page.js. (The ?theme= handling in lib/theme.js and lib/theme-script.js is
// independent and can stay.)
// Tycoon is a separate app. SODAX Scan only links to it: no iframe, no shared code.
// This is the ONE place the address lives.
//
// Contract with Tycoon: the header segment opens `${base}/?theme=<pref>`; the message page opens
// `${base}/replay/msg-<id>?theme=<pref>` where <id> is SODAX Scan's own positive integer message id
// (digits only, validated; anything else means no link). Tycoon reads and strips `theme`.
//
// Optional override: NEXT_PUBLIC_TYCOON_URL.
//   unset            -> the default below
//   set to ''        -> kill switch, both links disappear (rebuild required, it is inlined at build time)
//   set to https URL -> that base (a trailing slash is ignored)
// Anything that is not an http(s) URL also hides both links, so a bad value can never render a
// javascript: or relative href.

import { PREFS, extractThemeParam } from './theme'

export const DEFAULT_TYCOON_URL = 'https://tycoon.sodaxscan.com'

export function resolveTycoonBase(raw) {
    if (raw === undefined || raw === null) return DEFAULT_TYCOON_URL
    const base = String(raw).trim().replace(/\/+$/, '')
    return /^https?:\/\/[^\s/]+/i.test(base) ? base : null
}

// Next inlines process.env.NEXT_PUBLIC_* at build time, so keep the access literal.
export const TYCOON_BASE_URL = resolveTycoonBase(process.env.NEXT_PUBLIC_TYCOON_URL)

// Tycoon home. Null when the kill switch is on.
export function tycoonHomeUrl(base = TYCOON_BASE_URL) {
    return base ? `${base}/` : null
}

// Tells Tycoon the visitor's theme: appends ?theme=light|dark|system (or &theme=...) to a URL, keeping
// the path, any other query parameters and the hash, and replacing an existing `theme` parameter.
// Only the three exact values are accepted; anything else returns the URL unchanged. Null stays null.
export function withThemeParam(url, pref) {
    if (!url) return url ?? null
    if (!PREFS.includes(pref)) return url
    const hashAt = url.indexOf('#')
    const hash = hashAt >= 0 ? url.slice(hashAt) : ''
    const noHash = hashAt >= 0 ? url.slice(0, hashAt) : url
    const qAt = noHash.indexOf('?')
    const path = qAt >= 0 ? noHash.slice(0, qAt) : noHash
    const { search } = extractThemeParam(qAt >= 0 ? noHash.slice(qAt) : '')
    return `${path}${search ? `${search}&` : '?'}theme=${pref}${hash}`
}

// A click the browser should handle natively (new tab, new window, download, already handled): not a
// plain primary click. Only a plain one is intercepted for the slide animation.
export function isPlainPrimaryClick(e) {
    return Boolean(e) && !e.defaultPrevented && (e.button === undefined || e.button === 0) && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey
}

// The message id as the replay contract wants it: a positive integer, digits only, no leading zero
// (SODAX Scan's own message id, the `id` in /messages/<id> and in the API row; every message has one,
// whatever its action type). Returns the digit string, or null for anything else.
export function tycoonMessageId(raw) {
    if (typeof raw === 'number') return Number.isSafeInteger(raw) && raw > 0 ? String(raw) : null
    if (typeof raw !== 'string') return null
    return /^[1-9]\d*$/.test(raw) ? raw : null
}

// Replay page for a message: ${base}/replay/msg-<id>. Null when the id is not a positive integer or the
// kill switch is on.
export function tycoonReplayUrl(id, base = TYCOON_BASE_URL) {
    const msgId = tycoonMessageId(id)
    return base && msgId ? `${base}/replay/msg-${msgId}` : null
}

// Click-state logic of the picker's box link, kept pure (timers, navigation and the state setter are
// injected) so it is unit tested. A plain click slides the thumb (`going`), navigates after SLIDE_MS and,
// if the page is still here RESET_MS later (Stop, Esc, a 204 or a download), puts the thumb back.
// `cancel` (radio click, pagehide, pageshow, unmount) clears the timers and resets. A click while already
// going, a modified or middle click, a click on a link with a target, and reduced motion all return false:
// the caller must not preventDefault, so the native link does the work.
export const SLIDE_MS = 250
export const RESET_MS = 2000

export function createGoController({ setGoing, assign, reduced, setTimer = setTimeout, clearTimer = clearTimeout }) {
    let going = false
    let slideTimer = null
    let resetTimer = null
    function cancel() {
        clearTimer(slideTimer)
        clearTimer(resetTimer)
        slideTimer = resetTimer = null
        if (going) {
            going = false
            setGoing(false)
        }
    }
    function click(e, url) {
        if (going || !isPlainPrimaryClick(e) || (e.currentTarget && e.currentTarget.target) || reduced()) return false
        going = true
        setGoing(true)
        slideTimer = setTimer(() => {
            slideTimer = null
            assign(url)
            resetTimer = setTimer(cancel, RESET_MS)
        }, SLIDE_MS)
        return true
    }
    return { click, cancel }
}
