# 🌙 ☄️ Moonshot

A beautiful cross-platform flashing tool.

## Why?

- Community frustration with existing flashing tools.
- We have unique ideas that we want to implement in the future, ex: selecting distro images from within the app.
- For fun.

## Development

Moonshot uses [MyGo Native UI](https://mygo.egoist.dev/) and [shadcn-mygo](https://shadcn-mygo.com/). The UI is written in Go. There is no webview or JavaScript build.

Install Go 1.27.3 or newer and run the project's pinned MyGo CLI:

```sh
go tool mygo doctor
go tool mygo dev
```

On Linux, install GTK 4, a Vulkan driver, `pkexec`, `umount` and `eject`. Windows requests administrator access at startup. On Linux and macOS, only the flash helper runs elevated.

The components under `pkg/` are checked in. To add one, run `shadcn-mygo add <component>`. Keep the local theme changes when prompted about overwriting files.

## Building

Run `go tool mygo build` to produce packages for your platform in `dist/`. On a Mac, `go tool mygo build -platform darwin/universal` creates a universal app and a DMG for Intel and Apple silicon.

## "Moonshot"?

See the Suisei song with the same title.
