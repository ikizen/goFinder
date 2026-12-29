# goFinder English

An English-language fork of [goFinder](https://github.com/aoyamashou/goFinder) by
[aoyamashou](https://github.com/aoyamashou), built with
[MyGo](https://mygo.egoist.dev/docs). All original design, code and credit belong
to the upstream project; this fork only maintains the English translation and
packaging identity described below.

## Scope

- English UI strings and matching English UI test expectations.
- Application name **goFinder English** with the distinct bundle identifier
  `io.github.ikizen.gofinder.english`.
- Upstream automatic updates are disabled: the updater plugin is not enabled
  and `mygo.json` has no upstream update configuration, so upstream releases
  cannot overwrite this build.
- The fork stays text- and packaging-focused; file-operation behavior and
  existing macOS file-manager defaults are not changed by this translation.
- The fallback bundle identifier used when running outside an app bundle is
  kept consistent with `mygo.json` (`io.github.ikizen.gofinder.english`).

## Verification

Verified locally on macOS (Apple Silicon):

- `go test ./...` — all packages pass, including the GUI tests and the
  English-string regression test.
- `gofmt -l gui internal` — no output.
- `go vet ./...` — pass.
- `go tool mygo vet .` — pass.
- `go tool mygo vet ./gui` — pass.

## Build

```sh
go tool mygo build -platform darwin/arm64 -sign - -skip-notarize .
```

The build succeeded and produced:

- `build/darwin-arm64/goFinder English.app`
- `build/darwin-arm64/gofinder-english-0.18.27-arm64.dmg`

Artifact inspection:

- Executable: `build/darwin-arm64/goFinder English.app/Contents/MacOS/goFinder English`
  — Mach-O 64-bit executable arm64.
- `CFBundleIdentifier`: `io.github.ikizen.gofinder.english`
- `CFBundleName` / `CFBundleDisplayName`: `goFinder English`
- `LSMinimumSystemVersion`: `12.0`
- Signed ad-hoc and built with `-skip-notarize`, so it is not notarized.

The app was not installed or launched during verification.
