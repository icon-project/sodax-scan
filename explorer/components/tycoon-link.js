'use client'
import { tycoonReplayUrl, withThemeParam } from '@/lib/tycoon'
import { useThemePref } from '@/components/use-theme-pref'

// Tycoon mode link-out. Plain anchors, no fetch: if tycoon.sodaxscan.com is down the click fails
// and nothing on this site is affected. Both open in the same tab. The href carries ?theme=<pref>
// once the page has mounted (so Tycoon can match the visitor's theme); before that, and without
// JavaScript, it is the bare address.
// Remove: see the removal steps at the top of lib/tycoon.js.

export const TYCOON_LABEL = 'Tycoon mode, a game view of live transactions'

function BoxIcon() {
    return (
        <svg className="tp-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.75} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
            <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9z M12 12l8-4.5 M12 12v9 M12 12L4 7.5" />
        </svg>
    )
}

// Fourth segment of the theme picker (components/theme-picker.js): a real link styled as a segment.
// Not a radio: it does not change the theme. Pure (no hooks), so tests can inspect its props.
export function TycoonSegment({ href, onClick }) {
    if (!href) return null
    return (
        <a className="tp-seg tp-link" href={href} aria-label={TYCOON_LABEL} title="Tycoon mode" onClick={onClick}>
            <BoxIcon />
        </a>
    )
}

// Quiet secondary link on the message detail page (same tab).
export function TycoonReplayAnchor({ href }) {
    if (!href) return null
    return (
        <a className="tycoon-replay hover:underline underline-offset-2 text-sm pr-2 text-fg-muted" href={href} aria-label="View this transaction in Tycoon mode">
            View in Tycoon mode
        </a>
    )
}

// `id` is the numeric SODAX Scan message id, validated on the server (tycoonMessageId in the page), so no
// message data reaches the client. The link is /replay/msg-<id>.
export function TycoonReplayLink({ id }) {
    const pref = useThemePref()
    const base = tycoonReplayUrl(id)
    return <TycoonReplayAnchor href={withThemeParam(base, pref)} />
}
