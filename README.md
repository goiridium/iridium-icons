## Iridium Icons

This repository provides Lucide icons for the [Iridium](https://github.com/iridiumgo/iridium) project.

## Generate only the icons an application uses

Add a generation directive in the consuming package:

```go
//go:generate go run github.com/iridiumgo/iridium-icons -icons=house,user,settings -out=icons_gen.go -package=icons
```

Run `go generate ./...`, then use the selected icons with the existing API:

```go
icons.House.Class("size-4").Component()
```

The generated file contains one immutable constant per selected icon. It does not import
the legacy `icon/icons` catalogue and does not require `templ generate`. Applications
should import their generated package instead of `github.com/iridiumgo/iridium-icons/icon/icons`.

Flags:

- `-icons`: comma- or space-separated Lucide names, such as `circle-user`.
- `-out`: generated file path; defaults to `icons/icons_gen.go`.
- `-package`: generated Go package name; defaults to `icons`.

The full catalogue remains available under `icon/icons` for backwards compatibility,
but importing it retains the original compilation and binary-size cost.

All credit for the icon SVG data goes to the [LucideIcon](https://lucide.dev/) project (see license files).
