## Iridium Icons

This repository provides Lucide icons for the [Iridium](https://github.com/iridiumgo/iridium) project.

## Refresh the bundled catalogue

Run the generator from the repository root:

```sh
go run .
```

The generator downloads the Lucide source zip, refreshes every icon under `icon/icons`,
and writes a compact Go catalogue backed by the shared icon renderer. The generated
icons keep the existing API:

```go
icons.House.Class("size-4").Component()
```

`icons.House` is still an `*icon.Icon`, so existing consumers should not need to
change normal icon usage.

## Generate only the icons an application uses

Add a generation directive in the consuming package:

```go
//go:generate go run github.com/iridiumgo/iridium-icons -icons=house,user,settings -out=icons_gen.go -package=icons
```

Run `go generate ./...`, then use the selected icons with the existing API:

```go
icons.House.Class("size-4").Component()
```

The generated file contains one small `*icon.Icon` declaration per selected icon. It
does not import the full `icon/icons` catalogue and does not require `templ generate`.
Applications should import their generated package instead of
`github.com/iridiumgo/iridium-icons/icon/icons`.

Flags:

- `-icons`: comma- or space-separated Lucide names, such as `circle-user`.
- `-out`: generated file path; defaults to `icon/icons/icons_gen.go`.
- `-package`: generated Go package name; defaults to `icons`.
- `-zip-source`: Lucide source zip URL for full catalogue refreshes.

All credit for the icon SVG data goes to the [LucideIcon](https://lucide.dev/) project (see license files).
