// The badge's and the menu's look, inside their closed shadow roots, so that the site's styles
// never reach them and theirs never reach the site. The admin app's colors.
//
// The hosts are plain span and div elements in the page, which the page's rules for span and div
// would reach: each `:host` rule is !important, which wins over any rule of the page, !important
// or inline included, and `all: initial` first resets whatever the page could set on the host.
//
// Every text is drawn as generated content, `content: attr(data-text)` (see `text` in dom.ts):
// the page's window.find, which searches the rendered text, closed roots included, does not
// search generated content, while screen readers read it.

export const badgeCss = `
/* Raised in its stacking context: sites lay transparent links and overlays over their title
   blocks, which would take the badge's clicks. The size of its button whatever the title block's
   layout: a flex column (Trakt's) or a grid would stretch the host, and a press on the stretched
   part would miss the button. */
:host { all: initial !important; display: inline-flex !important; vertical-align: middle !important; margin: 0 8px !important; position: relative !important; z-index: 2147483000 !important; width: fit-content !important; height: fit-content !important; }
:host([data-floating]) { position: fixed !important; right: 20px !important; bottom: 20px !important; z-index: 2147483646 !important; margin: 0 !important; }
[data-text]::before { content: attr(data-text); }
button.badge {
  all: unset; box-sizing: border-box; display: inline-flex; align-items: center; gap: 6px;
  height: 24px; padding: 0 9px 0 6px; border-radius: 12px; cursor: pointer;
  background: #1c1a21; border: 1px solid rgb(255 255 255 / 0.16); color: #f4f2f7;
  font: 600 13px/1 system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif; letter-spacing: 0;
  box-shadow: 0 1px 2px rgb(0 0 0 / 0.25); white-space: nowrap;
}
:host([data-floating]) button.badge { height: 32px; padding: 0 12px 0 9px; border-radius: 16px; font-size: 14px; box-shadow: 0 4px 16px rgb(0 0 0 / 0.35); }
button.badge:hover { background: #29262f; }
button.badge:focus-visible { outline: 2px solid #6970ff; outline-offset: 2px; }
svg.logo { width: 16px; height: 16px; flex: none; }
/* One box in every state: the page sees the host's size, which must not tell when a lookup
   starts or ends. Only colors change, inside the closed root. */
.dot { box-sizing: border-box; width: 9px; height: 9px; border-radius: 50%; flex: none; border: 1px solid transparent; background-clip: padding-box; }
.dot[data-state='found'] { background-color: #5b63f6; box-shadow: 0 0 0 2px rgb(91 99 246 / 0.3); }
.dot[data-state='missing'], .dot[data-state='signedOut'], .dot[data-state='traktOff'], .dot[data-state='idle'] { background-color: #8d8a96; }
.dot[data-state='unreachable'] { background-color: #f3c46e; }
.dot[data-state='error'] { background-color: #ff958c; }
.dot[data-state='looking'] { border: 2px solid rgb(255 255 255 / 0.25); border-top-color: #f4f2f7; }
`

export const menuCss = `
/* A box of no size at the viewport's corner, whose panel the menu places: the page sees the host,
   not the panel's size. */
:host { all: initial !important; display: block !important; position: fixed !important; z-index: 2147483647 !important; top: 0 !important; left: 0 !important; width: 0 !important; height: 0 !important; overflow: visible !important; }
[data-text]::before { content: attr(data-text); }
.menu {
  position: absolute; top: 0; left: 0;
  box-sizing: border-box; width: 280px; max-height: min(480px, calc(100vh - 24px)); overflow: auto;
  padding: 6px; border-radius: 12px; background: rgb(40 37 47 / 0.98); color: #f4f2f7;
  border: 1px solid rgb(255 255 255 / 0.1); box-shadow: 0 12px 40px rgb(0 0 0 / 0.45);
  font: 400 14px/1.4 system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif; text-align: left;
}
.head { padding: 8px 10px 10px; border-bottom: 1px solid rgb(255 255 255 / 0.08); margin-bottom: 4px; }
.title { font-weight: 650; font-size: 15px; line-height: 1.3; overflow-wrap: anywhere; }
.sub { color: rgb(244 242 247 / 0.65); font-size: 13px; margin-top: 2px; }
.note { padding: 8px 10px; color: rgb(244 242 247 / 0.8); }
.hint { padding: 4px 10px 8px; color: rgb(244 242 247 / 0.6); font-size: 13px; }
.code { padding: 2px 10px 6px; font: 700 30px/1.2 ui-monospace, 'SF Mono', Menlo, Consolas, monospace; letter-spacing: 0.14em; color: #f4f2f7; }
.code[data-covered] { padding: 4px 10px 8px; font: 600 13px/1.4 system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif; letter-spacing: 0; color: #f3c46e; }
.row {
  all: unset; box-sizing: border-box; display: flex; align-items: center; gap: 10px; width: 100%;
  min-height: 36px; padding: 7px 10px; border-radius: 8px; cursor: pointer; color: #f4f2f7;
  font: inherit;
}
.row:hover, .row:focus-visible { background: #f1eff8; color: #1c1a21; outline: none; }
.row[aria-disabled='true'] { cursor: default; opacity: 0.6; }
.row .label { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.row .end { flex: none; opacity: 0.7; }
.row svg { width: 16px; height: 16px; flex: none; }
.row[data-done] { color: #7fe0b0; }
.row[data-done]:hover, .row[data-done]:focus-visible { color: #12663f; }
.row[data-failed] { color: #ff958c; }
.row[data-failed]:hover, .row[data-failed]:focus-visible { color: #b42d22; }
.row.primary { background: #5b63f6; color: #fff; justify-content: center; margin-top: 4px; }
.row.primary:hover, .row.primary:focus-visible { background: #6970ff; color: #fff; }
.sep { height: 1px; background: rgb(255 255 255 / 0.08); margin: 4px 0; }
.spinner { display: inline-block; width: 12px; height: 12px; border-radius: 50%; border: 2px solid rgb(255 255 255 / 0.25); border-top-color: #f4f2f7; animation: spin 0.8s linear infinite; vertical-align: -2px; margin-right: 8px; }
@keyframes spin { to { transform: rotate(360deg); } }
form { display: flex; gap: 6px; padding: 6px 4px; }
input {
  all: unset; box-sizing: border-box; flex: 1; min-width: 0; height: 34px; padding: 0 10px;
  border-radius: 8px; background: rgb(255 255 255 / 0.09); color: #f4f2f7; font: inherit;
}
input:focus-visible { outline: 2px solid #6970ff; }
form .row { width: auto; flex: none; }
`

/**
 * The line shown instead of the badge in the page's world (see PageWorldNotice), as inline styles,
 * each !important, after `all: initial`: no rule of the page outweighs them. One line the badge's
 * height, where the badge would sit, so that the site's bars cover it no more than the badge.
 */
export const noticeStyle: Readonly<Record<string, string>> = {
  all: 'initial',
  display: 'inline-block',
  position: 'relative',
  'z-index': '2147483000',
  'vertical-align': 'middle',
  margin: '0 8px',
  'box-sizing': 'border-box',
  height: '24px',
  padding: '0 9px',
  'border-radius': '12px',
  border: '1px solid #f3c46e',
  background: '#1c1a21',
  color: '#f4f2f7',
  font: "600 13px/22px system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif",
  'letter-spacing': '0',
  'white-space': 'nowrap',
  cursor: 'help',
}

/** The same line at the bottom right, when the page has no place for it. */
export const noticeFloatingStyle: Readonly<Record<string, string>> = {
  ...noticeStyle,
  position: 'fixed',
  right: '20px',
  bottom: '20px',
  'z-index': '2147483646',
  margin: '0',
}

/** Applies a style sheet to a shadow root: adopted where the browser allows it, else a style element. */
export function applyStyle(root: ShadowRoot, css: string): void {
  try {
    const sheet = new CSSStyleSheet()
    sheet.replaceSync(css)
    root.adoptedStyleSheets = [sheet]
  } catch {
    const style = document.createElement('style')
    style.textContent = css
    root.append(style)
  }
}
