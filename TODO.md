# TODO

In suggested order. Items marked (verified) were reproduced or checked against the live service on 2026-12-28; the rest come from reading the code. Completed items were tested locally, but nothing since the Chromium change has been built as an image or run on a mirror.

## 1. Make it build again

- [x] **Get a working Chromium image.** Pinned to 145 from Debian's snapshot archive, so the pin will not disappear.
- [x] **Add `server/.dockerignore`.**
- [ ] **Test the kiosk on a real Pi 3.** GPU rendering was only checked locally, with Mesa limited to OpenGL ES 2.0. A few `eglCreateContext` errors in the kiosk logs are normal; `Exiting GPU process due to errors during initialization` means it has fallen back to software.
- [ ] **Commit the environment sensor work in `../mirror-2024-balena`**, or confirm `mirror-2026` replaces it. Its kiosk changes are not needed: that Chromium version loses GPU rendering, and the decoder flag has no effect.

## 2. Fix visible bugs

- [x] **Overground disruptions.** TfL no longer recognises `london-overground` and returns a 404 (verified). The error object is treated as data, so the mirror always shows "There are disruptions on this line". Use `suffragette` for Wanstead Park in `App/index.tsx`.
- [x] **Check `response.ok` in `ArrivalsData.ts`**, so API errors are handled as failures.
- [x] **Keep the last good arrivals when a refresh fails.** One failed request currently blanks the list for a minute. Show an "updated at" note when data is old.
- [x] **Summer time.** `WeatherData.ts` adds the UTC offset and then formats in the browser's timezone. In BST the hourly forecast is an hour out if the browser is on London time; if it is on UTC, the clock and trains are an hour out instead. Set `TZ=Europe/London` for the kiosk (with `tzdata` installed) and remove the manual offset.
- [x] **Tailscale hostname.** `networking/run.sh` reads and logs `TAILSCALE_HOSTNAME` but never passes `--hostname`.
- [x] **Small display fixes.** Freezing rain has no icon, "CLOUDY" is in capitals, trains under two minutes away are hidden although the comment says one, and the list is blank instead of "No arrivals" when every train is filtered out.

## 3. Make it configurable per mirror

- [x] **Move stations, lines, coordinates and screen rotation out of the code** into Balena device variables. See "Per-mirror settings" in `AGENTS.md`.

## 4. Add a safety net

- [x] **Type-check in the build** by adding a `typecheck` script and running it from `make lint`. It passes today (verified).
- [x] **Add a few Vitest tests** for the arrivals and weather processing, including API errors and BST.
- [x] **Add a React error boundary per widget**, so one crash does not blank the whole mirror.
- [x] **Add a CI workflow** that runs lint, tests and the build.

## 5. Simplify and update

- [x] **Share one polling hook.** Three hooks repeat the same fetch and interval code. Refresh weather every 10 to 15 minutes instead of every minute.
- [x] **Fix asset caching.** The `Cache-Control` middleware is registered after the assets route, so the header is never sent (verified). Move it before the route.
- [x] **Exit when the server cannot start.** If the port is taken, `listenAndServe` logs the error and then waits forever, so the container never restarts. Handle `SIGTERM` here too.
- [x] **Remove unused code and packages:** `getDisruptions`, commented-out blocks, `postcss.config.js`, `postcss-preset-env`, `autoprefixer`, `ts-node`, `@swc-jotai/react-refresh`. Add `@openmeteo/sdk` as a direct dependency, since it is imported.
- [x] **Replace `go-logging`** (the version in use is from 2016) with the standard library's `log/slog`.
- [x] **Build the UI once per image.** `make deps`, `make assets` and `make dist` each build it.
- [x] **Update toolchains.** The Dockerfile uses Go 1.22 and Node 20, while the devcontainer uses Go 1.25 and Node 24. Now Go 1.25, Node 24 and Yarn everywhere.
- [ ] **Plan a move off the `balenalib` base image.** The tag in use was last updated in May 2025 (verified). `debian:bookworm-slim` is the obvious replacement, and is still updated. Do one service at a time, testing each on a Pi: `server` first, then `networking`, `kiosk` and `weston`. Replace `install_packages` with `apt-get`, install `ca-certificates` and `procps` (the run scripts use `pkill`), and for `weston` replace the udev setup that `UDEV=1` enables.
