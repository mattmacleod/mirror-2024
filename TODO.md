# TODO

In suggested order. Items marked (verified) were reproduced or checked against the live service on 2026-12-28; the rest come from reading the code.

## 1. Make it build again

- [ ] **Bring over the kiosk fixes from `../mirror-2024-balena`.** That copy has uncommitted changes to `kiosk/Dockerfile` and `kiosk/src/run.sh`: a newer Chromium, plus `--use-cmd-decoder=validating` for the Pi 3 GPU. Confirm they worked on a device.
- [ ] **Fix the Chromium pin.** Version 130 is no longer in Debian's bookworm repos, and neither is the 149 pinned in the other copy (verified). Debian drops old versions, so any exact pin will break again. Either leave it unpinned and test each build, or keep a known-good built image.
- [ ] **Add a `.dockerignore`** covering `node_modules`, `build`, `dist` and `server/assets`. `COPY .` currently copies local build output into the image. Check that the Balena CLI picks it up (`--multi-dockerignore` for per-service files).

## 2. Fix visible bugs

- [ ] **Overground disruptions.** TfL no longer recognises `london-overground` and returns a 404 (verified). The error object is treated as data, so the mirror shows "There are undefined disruptions on this line". Use `suffragette` for Wanstead Park in `App/index.tsx`.
- [ ] **Check `response.ok` in `ArrivalsData.ts`**, so API errors are handled as failures.
- [ ] **Keep the last good arrivals when a refresh fails.** One failed request currently blanks the list for a minute. Show an "updated at" note when data is old.
- [ ] **Summer time.** `WeatherData.ts` adds the UTC offset and then formats in the browser's timezone. In BST the hourly forecast is an hour out if the browser is on London time; if it is on UTC, the clock and trains are an hour out instead. Set `TZ=Europe/London` for the kiosk (with `tzdata` installed) and remove the manual offset.
- [ ] **Tailscale hostname.** `networking/run.sh` reads and logs `TAILSCALE_HOSTNAME` but never passes `--hostname`.
- [ ] **Small display fixes.** Freezing rain has no icon, "CLOUDY" is in capitals, trains under two minutes away are hidden although the comment says one, and the list is blank instead of "No arrivals" when every train is filtered out.

## 3. Make it configurable per mirror

- [ ] **Move stations, lines, coordinates and screen rotation out of the code** into Balena device variables. The server already injects `window.config` into the page, so the UI settings can go through that.

## 4. Add a safety net

- [ ] **Type-check in the build** by adding a `typecheck` script and running it from `make lint`. It passes today (verified).
- [ ] **Add a few Vitest tests** for the arrivals and weather processing, including API errors and BST.
- [ ] **Add a React error boundary per widget**, so one crash does not blank the whole mirror.
- [ ] **Add a CI workflow** that runs lint, tests and the build.

## 5. Simplify and update

- [ ] **Share one polling hook.** Three hooks repeat the same fetch and interval code. Refresh weather every 10 to 15 minutes instead of every minute.
- [ ] **Fix asset caching.** The `Cache-Control` middleware is registered after the assets route, so the header is never sent (verified). Move it before the route.
- [ ] **Exit when the server cannot start.** If the port is taken, `listenAndServe` logs the error and then waits forever, so the container never restarts. Handle `SIGTERM` here too.
- [ ] **Remove unused code and packages:** `getDisruptions`, commented-out blocks, `postcss.config.js`, `postcss-preset-env`, `autoprefixer`, `ts-node`, `@swc-jotai/react-refresh`. Add `@openmeteo/sdk` as a direct dependency, since it is imported.
- [ ] **Replace `go-logging`** (the version in use is from 2016) with the standard library's `log/slog`.
- [ ] **Build the UI once per image.** `make deps`, `make assets` and `make dist` each build it.
- [ ] **Update toolchains.** The Dockerfile uses Go 1.22 and Node 20, while the devcontainer uses Go 1.25 and Node 24. Choose Yarn or pnpm; the devcontainer installs pnpm but the Makefile uses Yarn.
- [ ] **Plan a move off the `balenalib` base image.** The tag in use was last updated in May 2025 (verified).
