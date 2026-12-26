# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Everyone at one company, with mixed technical skill. It must work for the least technical person.

The main situation is two colleagues, each on their own phone or computer, who need to pass a file from one to the other now. Each sees the other's device in a list, one taps it and the other accepts. One person moving a file between their own devices is also supported, but comes second.

## Product Purpose

Instasend sends files between two devices, and does nothing else. It is an internal company tool, not a public product and not a competitor to one.

It succeeds when two people can send files to each other in both directions without an account, an install or help.

## Positioning

Files go directly from one device to the other and are never stored on a server. The company runs its own tool instead of trusting an outside service.

## Operating Context

- Typical files are reports and contact lists (PDF, XLSX, CSV, VCF), rarely over 50 MB. Contact lists are personal data.
- Both devices are on the same Wi-Fi, with the page open on each.
- The code may be read aloud, shown on screen or sent through a chat app.
- Browsers: Safari on iOS, Chrome on Android and desktop.
- It currently runs on Render's free plan, where the first load after 15 idle minutes can take about a minute.

## Capabilities and Constraints

**Works today**
- Every page lists the other devices with Instasend open on the same network, by device type and ID. Tapping one asks to connect, and that device must accept. If both people tap each other, they connect right away.
- Every page shows a 6-digit ID, a 6-character password and a QR code. When the list does not show a device, the other one enters the code or scans it with the phone's Camera app, and the first device must accept.
- Either device sends one file at a time in each direction. The receiver accepts each file first.
- The receiver holds at most 100 MB, including files not yet marked as saved.
- Received files stay on the page until the user marks them as saved, because the browser cannot report when saving finishes.
- A code stays valid for 10 minutes, even if the person showing it switches apps, locks the phone or reloads. Repeated wrong passwords block the sender's network or change the password.
- The screen stays on while devices are connected, where the browser allows it.
- The interface is in Vietnamese and English. It follows the browser's language until the person switches it, and each device has its own language.

**Decided, not built yet**
- Next: a device stays in the list for as long as its page is open. Today it leaves when its code expires after 10 minutes.
- Planned: choosing several files at once.

**Not in the product**
- Accounts, history, server storage, native apps, text or clipboard sharing.
- Names for devices. People compare the device type and ID.
- Different subnets, VPN and 4G are postponed.

**Undecided**
- Whether the company accepts Render for real contact lists, or moves the app to its own server. Until then, only fake files are used.

**Terms in the interface:** ID, Password, Chấp nhận / Từ chối (Accept / Decline, for a connection), Nhận / Không nhận (Receive / Don't receive, for a file), Tải về (Download), Đã lưu (I've saved it).

## Brand Commitments

The name is Instasend. There is no logo, brand color or other brand asset.

## Evidence on Hand

- Live app: https://instasend-lwnd.onrender.com
- The product owner confirmed sending in both directions between a MacBook and an iPhone, and saving a 100 MB file on the iPhone.
- There are no user studies, testimonials or usage numbers. Do not invent any.

## Product Principles

1. **One job.** If it does not help send a file between two devices, leave it out.
2. **Obvious to the least technical person.** No one should need networking knowledge to use it or to recover from an error.
3. **Two people, two screens.** Each person always knows what to do next and what the other person is being asked to do.
4. **Nothing happens without consent.** People accept a connection, then accept each file.
5. **Never lose a file silently.** Say when a file is complete, when it is not, and when it will be gone.

## Accessibility & Inclusion

- Everything works by keyboard, with a visible focus ring.
- Every input and icon-only button has an accessible name.
- Errors and other useful text can be selected and copied.
- No formal standard, such as a WCAG level, has been chosen.
