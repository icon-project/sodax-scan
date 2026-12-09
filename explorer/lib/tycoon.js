// Tycoon mode link-out (seasonal, planned to be removed after January 2027).
// To remove: delete lib/tycoon.js, components/tycoon-link.js, test/tycoon.test.js and the
// "Tycoon mode link" block in app/globals.css; then drop the <TycoonLink /> line and its import in
// components/header.js, and the <TycoonReplayLink /> line and its import in app/(messages)/messages/[id]/page.js.
// Tycoon is a separate app. SODAX Scan only links to it: no iframe, no shared code.
// This is the ONE place the address lives.
//
// Optional override: NEXT_PUBLIC_TYCOON_URL.
//   unset            -> the default below
//   set to ''        -> kill switch, both links disappear (rebuild required, it is inlined at build time)
//   set to https URL -> that base (a trailing slash is ignored)
// Anything that is not an http(s) URL also hides the links, so a bad value can never render a
// javascript: or relative href.

export const DEFAULT_TYCOON_URL = 'https://tycoon.sodaxscan.com'

export function resolveTycoonBase(raw) {
    if (raw === undefined || raw === null) return DEFAULT_TYCOON_URL
    const base = String(raw).trim().replace(/\/+$/, '')
    return /^https?:\/\/[^\s/]+/i.test(base) ? base : null
}

// Next inlines process.env.NEXT_PUBLIC_* at build time, so keep the access literal.
export const TYCOON_BASE_URL = resolveTycoonBase(process.env.NEXT_PUBLIC_TYCOON_URL)

// Replay page for a transaction hash, intent hash or serial. Null when there is nothing to link.
export function tycoonReplayUrl(id, base = TYCOON_BASE_URL) {
    if (!base) return null
    const value = id === undefined || id === null ? '' : String(id).trim()
    if (!value) return null
    return `${base}/replay/${encodeURIComponent(value)}`
}

// The identifier a message row already carries, best first: intent hash (covers every leg of a
// swap), then source tx hash, then serial number.
export function tycoonReplayId(msg) {
    if (!msg) return null
    return msg.intent_tx_hash || msg.src_tx_hash || (msg.sn != null && msg.sn !== '' ? String(msg.sn) : null)
}
