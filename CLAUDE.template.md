# Project Rules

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
- Allowed: doc comments (`///`, `//!`, `/** */`), a short one-line comment for a "why" the code cannot show, and `shortcut: <the limit>, <when to upgrade>` notes.

## UI design
- Avoid unnecessary secondary labels and descriptions. Let the layout do the explaining.
- Banned: decorative gradients, nested cards and hype copy.
- Give each screen one clear primary action, and never show the same action twice.
- Keep controls in the same place when the view or mode changes.
- Take colors from shared theme variables, and draw all icons in one style.
- Write interface text in the user's words, without internal names or raw technical output.

## UI behavior
- Show what the app is doing, and confirm when it is done. Disable conflicting actions while it is busy.
- Give every empty state a next step.
- Show an error next to what caused it, say how to fix it, and keep what the user typed.
- Never discard unsaved work without asking.
- Show keyboard shortcuts in menus and tooltips.
- Everything works by keyboard, with a visible focus ring. Every input and icon-only button has an accessible name.
- Let users select and copy errors and other useful text.

## Tauri architecture
- Rust owns the state and the rules. The frontend sends what the user wants to do and draws what Rust returns.
- Keep commands thin: they translate between the webview and plain Rust modules that can be tested without a window.
- Put every `invoke` call in one typed frontend module. Its types match the Rust structs, which use `#[serde(rename_all = "camelCase")]`.
- Menu items, shortcuts and buttons for the same action run the same code.

## Errors and data safety
- Commands that can fail return a `Result` with a message the user can understand.
- No `unwrap()` or `expect()` outside tests and app startup.
- Write app data files to a temporary file, then rename it over the old one.
- A missing or corrupt settings file never stops the app: use the defaults, and warn if it was corrupt.

## Security and privacy
- Grant only the Tauri permissions the app uses, and keep a strict Content Security Policy.
- Use public or synthetic data in tests and examples, never real personal data.

## Tests
- Test logic in plain Rust and TypeScript modules, not through the UI.
- Run the Rust tests, the frontend tests and the type check before calling work done. Report failures as they are.
