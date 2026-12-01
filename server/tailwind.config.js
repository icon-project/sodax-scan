/** @type {import('tailwindcss').Config} */
module.exports = {
    darkMode: 'class',
    content: ['./templates/**/*.html', './static/app.js', './*.go'],
    theme: {
        extend: {
            fontFamily: {
                sans: ['var(--font-inter)', 'ui-sans-serif', 'system-ui', 'sans-serif'],
                display: ['var(--font-shrikhand)', 'cursive'],
                'serif-heading': ['var(--font-inria-serif)', 'Georgia', 'serif']
            },
            colors: {
                'cherry-soda': '#A55C55',
                'cherry-dark': '#964D48',
                'cherry-on-cherry': '#C36C65',
                'cherry-plus': '#AD635C',
                'cherry-bright': '#CC9E9A',
                'cherry-brighter': '#E3BEBB',
                'yellow-dark': '#ECC100',
                'yellow-soda': '#FFD92F',
                'soda-on-soda': '#F6E799',
                gray: {
                    50: '#F8F3F3',
                    100: '#F0EAEB',
                    200: '#EDE6E6',
                    300: '#D7CDCB',
                    400: '#B9ACAB',
                    500: '#8E7E7D',
                    600: '#6B5C5B',
                    700: '#483434',
                    800: '#322424',
                    900: '#1D1414'
                },
                'cream-cherry': '#E5D5D4',
                'cream-white': '#EDE6E6',
                'light-cream': '#F0EAEB',
                'almost-white': '#F8F3F3',
                'vibrant-white': '#F9F7F5',
                chalk: '#FBFBFB',
                charcoal: '#1D1414',
                espresso: '#483434',
                'clay-dark': '#6B5C5B',
                clay: {
                    DEFAULT: '#8E7E7D',
                    light: '#B9ACAB'
                },
                'cherry-grey': '#D7CDCB',
                error: {
                    base: '#FAECEC',
                    lighter: '#F5DBDB',
                    light: '#D8696C',
                    DEFAULT: '#CE4446',
                    dark: '#A73639'
                },
                success: {
                    base: '#E6F8EC',
                    lighter: '#CEF0DC',
                    light: '#6DD696',
                    DEFAULT: '#0ABA51',
                    dark: '#089541'
                },
                surface: 'rgb(var(--surface) / <alpha-value>)',
                header: 'rgb(var(--header) / <alpha-value>)',
                raised: 'rgb(var(--raised) / <alpha-value>)',
                sunken: 'rgb(var(--sunken) / <alpha-value>)',
                subtle: 'rgb(var(--subtle) / <alpha-value>)',
                hover: 'rgb(var(--hover) / <alpha-value>)',
                selected: 'rgb(var(--selected) / <alpha-value>)',
                'menu-selected': 'rgb(var(--menu-selected) / <alpha-value>)',
                line: 'rgb(var(--line) / <alpha-value>)',
                'line-control': 'rgb(var(--line-control) / <alpha-value>)',
                'line-strong': 'rgb(var(--line-strong) / <alpha-value>)',
                fg: 'rgb(var(--fg) / <alpha-value>)',
                'fg-muted': 'rgb(var(--fg-muted) / <alpha-value>)',
                'fg-subtle': 'rgb(var(--fg-subtle) / <alpha-value>)',
                'fg-disabled': 'rgb(var(--fg-disabled) / <alpha-value>)',
                accent: 'rgb(var(--accent) / <alpha-value>)',
                focus: 'rgb(var(--focus) / <alpha-value>)',
                tint: 'rgb(var(--tint) / <alpha-value>)',
                skeleton: 'rgb(var(--skeleton) / <alpha-value>)',
                footer: 'rgb(var(--footer) / <alpha-value>)',
                'trend-up': 'rgb(var(--trend-up) / <alpha-value>)',
                'trend-down': 'rgb(var(--trend-down) / <alpha-value>)',
                'st-executed': 'rgb(var(--st-executed) / <alpha-value>)',
                'st-executed-fg': 'rgb(var(--st-executed-fg) / <alpha-value>)',
                'st-executed-dot': 'rgb(var(--st-executed-dot) / <alpha-value>)',
                'st-failed': 'rgb(var(--st-failed) / <alpha-value>)',
                'st-failed-fg': 'rgb(var(--st-failed-fg) / <alpha-value>)',
                'st-failed-dot': 'rgb(var(--st-failed-dot) / <alpha-value>)',
                'st-rollbacked': 'rgb(var(--st-rollbacked) / <alpha-value>)',
                'st-rollbacked-fg': 'rgb(var(--st-rollbacked-fg) / <alpha-value>)',
                'st-rollbacked-dot': 'rgb(var(--st-rollbacked-dot) / <alpha-value>)',
                'st-delivered': 'rgb(var(--st-delivered) / <alpha-value>)',
                'st-delivered-fg': 'rgb(var(--st-delivered-fg) / <alpha-value>)',
                'st-delivered-dot': 'rgb(var(--st-delivered-dot) / <alpha-value>)',
                'st-attested': 'rgb(var(--st-attested) / <alpha-value>)',
                'st-attested-fg': 'rgb(var(--st-attested-fg) / <alpha-value>)',
                'st-attested-dot': 'rgb(var(--st-attested-dot) / <alpha-value>)',
                'st-fallback': 'rgb(var(--st-fallback) / <alpha-value>)',
                'st-fallback-fg': 'rgb(var(--st-fallback-fg) / <alpha-value>)',
                'st-fallback-dot': 'rgb(var(--st-fallback-dot) / <alpha-value>)',
                'st-pending': 'rgb(var(--st-pending) / <alpha-value>)',
                'st-pending-fg': 'rgb(var(--st-pending-fg) / <alpha-value>)',
                'st-pending-border': 'rgb(var(--st-pending-border) / <alpha-value>)',
                cherry: {
                    DEFAULT: '#A55C55',
                    hover: '#964D48',
                    clicked: '#C36C65',
                    disabled: '#D7CDCB',
                    bright: '#CC9E9A',
                    brighter: '#E3BEBB'
                },
                soda: {
                    DEFAULT: '#ECC100',
                    bright: '#FFD92F',
                    clicked: '#F6E799'
                },
                'brand-grey': '#DBD7D7',
                'light-grey': '#EDEBEB'
            },
            borderRadius: {
                micro: '2px',
                xsmall: '4px',
                small: '8px',
                medium: '12px',
                regular: '16px',
                large: '24px',
                xlarge: '32px'
            },
            boxShadow: {
                card: 'var(--shadow-card)',
                overlay: 'var(--shadow-overlay)'
            },
            animation: {
                'infinite-scroll': 'infinite-scroll 25s linear infinite'
            },
            keyframes: {
                'infinite-scroll': {
                    from: { transform: 'translateX(0)' },
                    to: { transform: 'translateX(-100%)' }
                }
            },
            screens: {
                '3xl': '1920px'
            }
        }
    },
    plugins: []
}
