# Desktop design

ICA Archives adapts the Tailwind Plus **Transmit** template supplied with this
project's design request (`tailwind-plus-transmit/transmit-js`). The sidebar,
vertical identity strip, typography, pastel waveform, editorial content rows,
and translucent bottom bar follow that template. The bottom bar displays profile
connection status and refresh controls. The archive cover uses the supplied
`frontend/assets/logo.jpg` with an “ICA Archives” text overlay at the bottom;
podcast imagery and audio functionality are not included.

The implementation lives in `frontend/index.html`, `frontend/styles.css`, and
`frontend/app.js`. It uses plain CSS equivalents of the template's Tailwind styles
and retains the existing Wails API bridge. The source template is unmodified.

- Template license: [Tailwind Plus license](licenses/tailwind-plus.md).
- `frontend/assets/waveform.svg` adapts the template's `Waveform.jsx` component.
- Satoshi by Indian Type Foundry is the template's font. The regular, medium, and
  bold WOFF2 files are bundled under `frontend/assets/fonts/`, sourced from the
  Fontshare stylesheet referenced by the template:
  <https://api.fontshare.com/v2/css?f[]=satoshi@700,500,400&display=swap>.
  Font information and licensing: <https://www.fontshare.com/fonts/satoshi>.

All visual assets load locally. The desktop app requires no frontend dependencies,
font CDN access, or separate web server at runtime. The layout supports narrow
windows, keyboard focus, reduced motion, and scrolling independent of the sidebar.

Individual destinations use the supplied destination-page reference: a wide image,
dark green title panel, three progress cards, and Overview/Challenges/Mastery/Unlocks
tabs. All trilogy campaign destinations, the three Sniper Assassin locations,
and ICA Facility use the supplied images in
`frontend/assets`. The UI omits image
banners for destinations without local artwork. Challenge filters collapse
behind the Filters button, and details open in a keyboard-dismissible dialog.
Unlocks remains blank; share and bookmark actions are not part of this change.
