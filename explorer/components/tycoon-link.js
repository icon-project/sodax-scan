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

export const TYCOON_REPLAY_LABEL = 'Watch it in Tycoon mode'

// Little delivery truck. Its own colour is the button's chip text colour (yellow on espresso); on hover
// the whole icon drives off to the right and a new one rolls in from the left (see .tycoon-cta in
// globals.css). Decorative: the label carries the meaning.
function TruckIcon() {
    return (
        <svg className="tycoon-cta-truck" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" focusable="false">
            <rect x="1.5" y="6" width="12" height="9" rx="1.5" />
            <path d="M14.5 9h4l3 3.2V15h-7z" />
            <circle className="tycoon-cta-wheel" cx="6.5" cy="16.5" r="2.4" stroke="rgb(72 52 52)" strokeWidth="1.4" />
            <circle className="tycoon-cta-wheel" cx="17.5" cy="16.5" r="2.4" stroke="rgb(72 52 52)" strokeWidth="1.4" />
        </svg>
    )
}

// The message page's call to action: a chunky yellow-soda button in the hero (same tab, plain anchor).
export function TycoonReplayAnchor({ href }) {
    if (!href) return null
    return (
        <a className="tycoon-replay tycoon-cta" href={href}>
            <span className="tycoon-cta-chip">
                <TruckIcon />
            </span>
            <span className="tycoon-cta-label">{TYCOON_REPLAY_LABEL}</span>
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
