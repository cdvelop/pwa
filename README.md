# pwa
<img src="docs/img/badges.svg">

Build-time generator of `manifest.webmanifest` and `sw.js` for webtyp applications (`pwa/buildassets`), plus the page-side update signal and prompt.

## Overview

`pwa` makes a webtyp application installable and able to start without network. The root package (`webtyp.com/pwa`) holds only data (`Config`) and protocol/naming constants (`protocol.go`, `naming.go`); the page code is in the same package and the generator in its own:

1. **Build time** (`webtyp.com/pwa/buildassets`): Converts a list of shell assets with content hashes into `manifest.webmanifest`, `sw.js`, `<head>` tags, and the registration script. `webtyp/sitec` calls `buildassets.New` and `App.ServiceWorker` when a project declares `PWA() pwa.Config`.
2. **Run time** (`webtyp.com/pwa`): Runs in the browser page to detect when a new application version is ready (`pwa.OnReady`), trigger update activation when agreed (`pwa.Apply`), and render the update prompt (`pwa.UpdatePrompt`).

## API Summary

| I want to… | Use |
|---|---|
| Manifest, `<head>` tags and register script | `app, err := buildassets.New(cfg, icons)` |
| Service worker for the hashed shell | `worker, err := app.ServiceWorker(shell)` |
| Know when a new version is waiting | `pwa.OnReady(fn)` |
| Switch to the waiting version | `pwa.Apply()` |
| Showing the update | Nothing: `layout/app` already puts `pwa.UpdatePrompt()` in the header of every app |
| Ask the server for a new version now | `pwa.LookForUpdate()` (`layout/app` does it when the server comes back) |
| Name a file by its content / pick its `Cache-Control` | `buildassets.HashedName`, `pwa.IsHashedName`, `pwa.CacheControl` |

> **Note:** `webtyp/sitec` calls both steps when a project declares `PWA() pwa.Config`; a project
> never calls them by hand. The order matters and the types enforce it: insert `app.HeadTags` into
> the HTML and `app.RegisterScript` into the main script **before** hashing them, because the
> service worker precaches the final files.

## Examples

### 1. Build Time: `buildassets.New` and `App.ServiceWorker` (called by `sitec`)

```go
package main

import (
	"fmt"
	"log"

	"webtyp.com/pwa"
	pwabuild "webtyp.com/pwa/buildassets"
)

func main() {
	cfg := pwa.Config{
		Name:            "Clínica Monjitas",
		ShortName:       "Monjitas",
		ThemeColor:      "#0055ff",
		BackgroundColor: "#ffffff",
	}

	icons := []pwabuild.Icon{
		{URL: "/icon-192.png", Sizes: "192x192", Type: "image/png"},
		{URL: "/icon-512.png", Sizes: "512x512", Type: "image/png"},
	}

	app, err := pwabuild.New(cfg, icons)
	if err != nil {
		log.Fatal(err)
	}
	// Insert app.HeadTags into every HTML page and append app.RegisterScript to the main
	// script, then hash the final files:
	shell := []pwabuild.Asset{
		{URL: "/", Revision: "a1b2c3d4"},
		{URL: "/style.3f9a1c2b.css", Revision: "3f9a1c2b"},
		{URL: "/client.9a8b7c6d.wasm", Revision: "9a8b7c6d"},
	}
	worker, err := app.ServiceWorker(shell)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("version %s\n", worker.Version)
	// Serve app.Manifest at pwa.ManifestPath and worker.Script at pwa.ServiceWorkerPath.
}
```

### 2. Run Time: `pwa.OnReady` and `pwa.Apply` (in browser page code)

```go
package main

import (
	"log"

	"webtyp.com/pwa"
)

func main() {
	pwa.OnReady(func() {
		log.Println("A new version is ready!")
		// Notify user / show update prompt UI
		if err := pwa.Apply(); err != nil {
			log.Printf("Failed to apply update: %v", err)
		}
	})
}
```
