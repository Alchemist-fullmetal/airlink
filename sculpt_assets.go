package main

var sculptAssets = map[string]string{
	"sculpt/restoration.css":         "text/css",
	"sculpt/desktop.js":              "application/javascript",
	"sculpt/controls.css":            "text/css",
	"sculpt/actions.js":              "application/javascript",
	"sculpt/smart.js":                "application/javascript",
	"sculpt/motion.js":               "application/javascript",
	"sculpt/remote.js":               "application/javascript",
	"sculpt/glass.css":               "text/css",
	"sculpt/icon-192.png":            "image/png",
	"sculpt/logo.svg":                "image/svg+xml",
	"sculpt/optics.js":               "application/javascript",
	"sculpt/transitions.js":          "application/javascript",
	"sculpt/manifest.webmanifest":    "application/manifest+json",
	"sculpt/host.css":                "text/css",
	"sculpt/app-icon.svg":            "image/svg+xml",
	"sculpt/files.js":                "application/javascript",
	"sculpt/sound-bank.js":           "application/javascript",
	"sculpt/essence.css":             "text/css",
	"sculpt/sound.js":                "application/javascript",
	"sculpt/icon-512.png":            "image/png",
	"sculpt/essence.js":              "application/javascript",
	"sculpt/media.js":                "application/javascript",
	"sculpt/app.js":                  "application/javascript",
	"sculpt/continuum.css":           "text/css",
	"sculpt/centre.js":               "application/javascript",
	"sculpt/client.js":               "application/javascript",
	"sculpt/glass.js":                "application/javascript",
	"sculpt/components.js":           "application/javascript",
	"sculpt/backend.js":              "application/javascript",
	"sculpt/vendor/react.min.js":     "application/javascript",
	"sculpt/vendor/react-dom.min.js": "application/javascript",
}

// Build the immutable GET allowlist once, not on every asset request.
var publicAssets = func() map[string]string {
	assets := map[string]string{"": "text/html; charset=utf-8", "style.css": "text/css", "app.js": "application/javascript", "react.js": "application/javascript", "react-dom.js": "application/javascript", "icon.svg": "image/svg+xml", "baseline.json": "application/json", "legacy.html": "text/html; charset=utf-8", "legacy.js": "application/javascript"}
	for k, v := range sculptAssets {
		assets[k] = v
	}
	return assets
}()
