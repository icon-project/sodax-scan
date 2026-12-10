import { STORAGE_KEY, DARK_QUERY, THEME_COLORS } from './theme'

// Blocking inline script for <head> (rendered by components/theme-head.js in all
// three root layouts). It runs before first paint, so the server HTML is never
// painted in the wrong theme. Mirrors readStoredPref + applyTheme in lib/theme.js
// (hand-minimised because it cannot import); test/theme.test.js runs it against
// the real functions to keep the two in lockstep. Never adds the cross-fade class.
//
// Also the Tycoon handoff (extractThemeParam in lib/theme.js): a ?theme=light|dark|system
// parameter is applied and stored like a picker choice (system removes the key), then every
// `theme` parameter is removed from the address with history.replaceState (path, other
// parameters and hash kept). Any other value is ignored but still stripped.
export const THEME_SCRIPT = `(function(){try{var p=null,q=null;try{var l=location.search;if(l.indexOf("theme")>-1){var a=l.slice(1).split("&"),k=[],f=0;for(var i=0;i<a.length;i++){if(/^theme(=|$)/.test(a[i])){if(!f){f=1;var t=a[i].slice(6);if(t==="light"||t==="dark"||t==="system")q=t}}else k.push(a[i])}if(f){var s=k.join("&");history.replaceState(history.state,"",location.pathname+(s?"?"+s:"")+location.hash)}}}catch(e){}if(q){p=q;try{if(q==="system")localStorage.removeItem(${JSON.stringify(STORAGE_KEY)});else localStorage.setItem(${JSON.stringify(STORAGE_KEY)},q)}catch(e){}}else{try{p=localStorage.getItem(${JSON.stringify(STORAGE_KEY)})}catch(e){}}if(p!=="light"&&p!=="dark")p="system";var d=p==="dark"||(p==="system"&&window.matchMedia(${JSON.stringify(DARK_QUERY)}).matches);var h=document.documentElement;h.classList.toggle("dark",d);h.dataset.themePref=p;h.style.colorScheme=d?"dark":"light";var m=document.querySelector('meta[name="theme-color"]');if(m)m.setAttribute("content",d?${JSON.stringify(THEME_COLORS.dark)}:${JSON.stringify(THEME_COLORS.light)})}catch(e){}})()`
