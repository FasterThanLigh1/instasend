# Project Rules

Instasend is an internal company web app that does one thing: send files between devices without an account. Device B picks device A from a list of nearby devices, scans its QR code or enters its ID and password. Device A accepts, and files go over WebRTC.

- `/server`: Go signaling server over WebSocket. It embeds the built frontend with `go:embed`.
- `/web`: Vue 3, TypeScript, Vite and Tailwind. `web/src/components/ui` holds shadcn-vue components, edited to fit this app.
- `Dockerfile` and `render.yaml`: the image and the Render service. Render provides HTTPS.

Scope, limits and roadmap are in `docs/Plan web truyền file giữa các thiết bị, không đăng nhập.md`. Read it before planning a feature.

## Never assume, confirm with the PO
Never assume requirements, behavior, naming, scope or design decisions. When anything is unclear or not stated, stop and ask the Product Owner (PO) before writing code.

## Human readability first
Write code for people to read:
- Use descriptive names for variables, functions and types.
- Keep functions small and focused on one job.
- Prefer plain, explicit code over clever or overly terse code.
- Keep the structure flat and easy to follow.
- Give fixed values a named constant with its unit, such as `DEBOUNCE_MS`.

## Comments
- No unnecessary, long or hard-to-read comments. Let clear names and structure explain the code.
- Allowed: doc comments (Go doc comments, `/** */`), a short one-line comment for a "why" the code cannot show, and `shortcut: <the limit>, <when to upgrade>` notes.

## UI design
- Avoid unnecessary secondary labels and descriptions. Let the layout do the explaining.
- Banned: decorative gradients, nested cards and hype copy.
- Give each screen one clear primary action, and never show the same action twice.
- Keep controls in the same place when the view or mode changes.
- Take colors from the theme variables in `web/src/style.css`, and use Lucide for icons.
- Build controls from the components in `web/src/components/ui`. Add a missing one with `npx shadcn-vue add <name>`, and delete the parts the app does not use.
- Write interface text in the user's words, without internal names or raw technical output.
- Keep all interface text in `web/src/texts`, in both Vietnamese and English.

## UI behavior
- Show what the app is doing, and confirm when it is done. Disable conflicting actions while it is busy.
- Give every empty state a next step.
- Show an error next to what caused it, say how to fix it, and keep what the user typed.
- Never discard unsaved work without asking.
- If an action has a keyboard shortcut, show it in menus and tooltips.
- Everything works by keyboard, with a visible focus ring. Every input and icon-only button has an accessible name.
- Let users select and copy errors and other useful text.

## Architecture
- The Go server owns rooms, passwords, limits and expiry. The frontend sends what the user wants to do and draws what the server returns.
- File contents never go through the signaling server. They travel over the WebRTC DataChannel, directly between devices on the same Wi-Fi. Other subnets, VPN and 4G come later. There is no TURN relay yet.
- Keep room state in memory only. There is no database.
- Keep WebSocket handlers thin: they translate between messages and plain Go packages that can be tested without a connection.
- Put all signaling messages in one typed frontend module. Its types match the Go structs, which use camelCase `json` tags.
- Keep WebRTC and file transfer logic in plain TypeScript modules, outside Vue components.
- Buttons and shortcuts for the same action run the same code.

## File transfer
- Read and send files in chunks. The sender never loads a whole file into memory.
- Respect DataChannel backpressure with `bufferedAmount` and `bufferedAmountLowThreshold`.
- Send file metadata first, and transfer only after the receiver accepts.
- The receiver keeps files in memory, at most 100 MB in total including files not saved yet. It rejects larger transfers and stops if more bytes arrive than the metadata declared.
- Free received files when the user confirms they are saved or the session ends. Never free them right after the download click: the browser does not report when saving finishes.

## Errors and data safety
- Go functions that can fail return an `error`. Never ignore one, and send the client an error code. The page turns it into text the user can understand.
- No `panic` outside tests and server startup.
- A bad message or lost connection affects only its own room, never the whole server.
- Offer a received file for download only when it is complete.

## Security and privacy
- Keep a strict Content Security Policy, and ask only for the browser permissions the app uses.
- Validate every client message on the server. Client-side limits can be bypassed.
- Rate limit room creation and joining.
- Device A must accept before device B joins.
- Put the QR secret after `#` in the URL, and never log passwords or secrets.
- Never commit secrets. Read them from environment variables.
- Use public or synthetic data in tests and examples, never real personal data.

## Tests
- Test logic in plain Go and TypeScript modules, not through the UI.
- Run the Go tests, the frontend tests and the type check before calling work done. Report failures as they are.
