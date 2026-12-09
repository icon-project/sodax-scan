import { TYCOON_BASE_URL, tycoonReplayUrl, tycoonReplayId } from '@/lib/tycoon'

// Tycoon mode link-out. Plain anchors, no state, no fetch: if tycoon.sodaxscan.com is down
// the click fails in the new tab and nothing on this site is affected.
// Remove: see the removal steps at the top of lib/tycoon.js. Styles: .tycoon-link and .tycoon-replay in globals.css.

const NEW_TAB = { target: '_blank', rel: 'noopener noreferrer' }

function GameIcon() {
    return (
        <svg className="tycoon-link-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.75} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
            <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9z M12 12l8-4.5 M12 12v9 M12 12L4 7.5" />
        </svg>
    )
}

// Header pill, next to the theme picker. Label is hidden below md (icon only) to keep the header on one row.
export function TycoonLink({ href = TYCOON_BASE_URL }) {
    if (!href) return null
    return (
        <a className="tycoon-link" href={href} aria-label="Open Tycoon mode, a game view of live transactions, in a new tab" {...NEW_TAB}>
            <GameIcon />
            <span className="tycoon-link-label">Tycoon</span>
        </a>
    )
}

// Quiet secondary link on the message detail page.
export function TycoonReplayLink({ msg }) {
    const href = tycoonReplayUrl(tycoonReplayId(msg))
    if (!href) return null
    return (
        <a className="tycoon-replay hover:underline underline-offset-2 text-sm pr-2 text-fg-muted" href={href} aria-label="View this transaction in Tycoon mode, opens in a new tab" {...NEW_TAB}>
            View in Tycoon mode
        </a>
    )
}
