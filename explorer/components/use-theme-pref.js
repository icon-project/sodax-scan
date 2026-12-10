'use client'
import { useEffect, useState } from 'react'
import { PREF_EVENT, readPref } from '@/lib/theme-client'

// The visitor's stored theme preference ('light' | 'dark' | 'system'), or null until mounted so the
// server HTML and the first client render match. Follows the picker in this tab (PREF_EVENT) and
// changes made in another tab (storage). Used to tell Tycoon the theme (see lib/tycoon.js).
// `enabled` false (Tycoon kill switch): no state read, no listeners.
export function useThemePref(enabled = true) {
    const [pref, setPref] = useState(null)
    useEffect(() => {
        if (!enabled) return undefined
        const sync = () => setPref(readPref())
        sync()
        window.addEventListener(PREF_EVENT, sync)
        window.addEventListener('storage', sync)
        return () => {
            window.removeEventListener(PREF_EVENT, sync)
            window.removeEventListener('storage', sync)
        }
    }, [enabled])
    return pref
}
