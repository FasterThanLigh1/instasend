# Instasend

Send files between two devices on the same Wi-Fi, without an account. Files go directly from one device to the other. The server only helps the two devices find each other.

**Use it now: https://instasend-lwnd.onrender.com**

After 15 minutes without use, the next load can take about a minute. For now, send only fake files, not real contact lists.

## How to use it

1. Open the page on both devices, on the same Wi-Fi.
2. On one device, scan the other device's QR code with the Camera app, or enter its ID and password.
3. On the other device, press **Accept**.
4. Press **Choose a file** to send one. The receiver presses **Receive**, then **Download**.
5. Once the file is on the device, the receiver presses **I've saved it** to remove it from the page.

Both devices can send and receive, one file at a time in each direction. Keep the page open on both until the files are saved.

## Limits

- The receiving device holds at most 100 MB, including files not yet marked **I've saved it**.
- A code expires after 10 minutes if no device connects.
- Devices on different networks, VPN and 4G are not supported yet. Guest Wi-Fi often blocks devices from connecting to each other.
- The interface is in Vietnamese and English.

## Run it locally

You need Go 1.27 and Node 24.

```sh
(cd web && npm ci && npm run build)
(cd server && go run .)
```

Open the address the server prints on both devices. If it prints several, use the Wi-Fi one, which usually starts with `192.168.`. This runs over HTTP, so send only fake files.

Or run it with Docker, then open `http://<your computer's Wi-Fi IP>:8080`:

```sh
docker build -t instasend .
docker run --rm -p 8080:8080 instasend
```

## Deploy to Render

The live version updates after each push to `main`. To set up a new one:

1. On Render, choose **New → Blueprint** and connect this repo. Render reads its settings from `render.yaml`.
2. Open the `https://….onrender.com` address Render gives you.

Run only one instance, because rooms are kept in memory.

| Environment variable | Meaning | Default |
| --- | --- | --- |
| `PORT` | The server's port | `8080` |
| `CLIENT_IP_HEADER` | The header that holds the client's real IP. Set it only if the proxy in front always overwrites this header. | Empty: use the connection's IP |

## Checks

```sh
(cd server && go vet ./... && go test -race ./...)
(cd web && npm test && npm run typecheck)
```

## Project structure

- `server/`: the Go server. It keeps rooms in memory and embeds the built frontend.
- `web/`: the frontend, with Vue 3, TypeScript, Tailwind and shadcn-vue.
- `openspec/specs/`: how each feature behaves.
- `PRODUCT.md`: the product's users, scope and principles.
- `CLAUDE.md`: the coding rules.
