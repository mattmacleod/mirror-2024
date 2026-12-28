package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lpar/gzipped/v2"
	"github.com/mattmacleod/mirror-2024/config"
)

type viteManifest map[string]viteManifestEntry
type viteManifestEntry struct {
	File           string   `json:"file"`
	Name           string   `json:"name"`
	Src            string   `json:"src"`
	IsEntry        bool     `json:"isEntry"`
	IsDynamicEntry bool     `json:"isDynamicEntry"`
	Imports        []string `json:"imports"`
	DynamicImports []string `json:"dynamicImports"`
	CSS            []string `json:"css"`
	Assets         []string `json:"assets"`
}

// Add root redirect and UI handler
func (s *Server) addUIHandler() {
	s.router.GET("", handleUIRedirect)
	s.router.GET("/ui/*path", handleUI(getUIConfig()))
}

func handleUIRedirect(c *gin.Context) {
	c.Redirect(302, "/ui")
}

func handleUI(config map[string]interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(200, "index.tmpl", config)
	}
}

func getUITemplate(scriptTags string) string {
	return fmt.Sprintf(`
    <!DOCTYPE html>
    <html>
      <head>
        <script>window.config={{.}}</script>
        %s
        <title>Mirror</title>
			</head>
      <body>
        <div id='AppRoot' class='AppRoot'></div>
      </body>
    </html>
  `, scriptTags)
}

// getUIConfig returns the settings that are passed to the browser. The type of
// this is declared in js/config.ts.
func getUIConfig() map[string]interface{} {
	latitude, longitude := config.Coordinates()

	return map[string]interface{}{
		"env":             config.Env(),
		"calendarEnabled": config.CalendarURL() != "",
		"latitude":        latitude,
		"longitude":       longitude,
		"stations":        config.Stations(),
	}
}

//go:embed all:assets
var staticServer embed.FS

// Handle requests for static assets – HTML home page, config, and assets
func (s *Server) addStaticHandler() {
	// If we are in release mode, we need to load the Vite manifest to
	// determine the correct hashed filenames for the assets. In development
	// mode, we can just leave that to the Vite server.
	scriptTags := `
		<script type="module">
			import RefreshRuntime from 'http://localhost:5173/assets/@react-refresh'
			RefreshRuntime.injectIntoGlobalHook(window)
			window.$RefreshReg$ = () => {}
			window.$RefreshSig$ = () => (type) => type
			window.__vite_plugin_react_preamble_installed__ = true
		</script>
		<script type="module" src="http://localhost:5173/assets/@vite/client"></script>
		<script type="module" src="http://localhost:5173/assets/index.tsx"></script>
	`

	if config.Env() == "release" {
		manifest, err := staticServer.ReadFile("assets/.vite/manifest.json")
		if err != nil {
			slog.Error("failed to read manifest file", "error", err)
			os.Exit(1)
		}

		scriptTags = manifestToScriptTags(manifest)
	}

	// Serve the UI template
	tmpl := template.Must(template.New("index.tmpl").Parse(getUITemplate(scriptTags)))
	s.router.SetHTMLTemplate(tmpl)

	// Add cache control headers that allow files under the assets path to be
	// cached forever (we use hashed filenames for assets, so they can be cached
	// indefinitely). This must come before the route, or it won't apply to it.
	s.router.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/assets/") {
			c.Writer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		c.Next()
	})

	// Serve the static assets
	s.router.GET("/assets/*path", gin.WrapH(gzipped.FileServer(gzipped.FS(staticServer))))
}

// See https://vitejs.dev/guide/backend-integration.html – comments from that
// page are included below for reference.
func manifestToScriptTags(data []byte) string {
	// Parse the manifest JSON
	manifest := make(viteManifest)
	err := json.Unmarshal(data, &manifest)
	if err != nil {
		slog.Error("failed to parse manifest JSON", "error", err)
		os.Exit(1)
	}

	// Extract our entry point
	var scriptTags strings.Builder
	entryPoint := manifest["index.tsx"]

	// A <link rel="stylesheet"> tag for each file in the entry point chunk's css
	// list
	for _, css := range entryPoint.CSS {
		scriptTags.WriteString(fmt.Sprintf(`<link rel="stylesheet" href="/assets/%s">`, css))
	}

	// Recursively follow all chunks in the entry point's imports list and include
	// a <link rel="stylesheet"> tag for each CSS file of each imported chunk.
	var addCSSImports func(chunk viteManifestEntry)
	addCSSImports = func(chunk viteManifestEntry) {
		for _, importName := range chunk.Imports {
			importChunk := manifest[importName]
			for _, css := range importChunk.CSS {
				scriptTags.WriteString(fmt.Sprintf(`<link rel="stylesheet" href="/assets/%s">`, css))
			}
			addCSSImports(importChunk)
		}
	}
	addCSSImports(entryPoint)

	// A tag for the file key of the entry point chunk (<script type="module"> for
	// JavaScript, or <link rel="stylesheet"> for CSS)
	scriptTags.WriteString(fmt.Sprintf(`<script type="module" src="/assets/%s"></script>`, entryPoint.File))

	// Optionally, <link rel="modulepreload"> tag for the file of each imported
	// JavaScript chunk, again recursively following the imports starting from the
	// entry point chunk.
	var addJSImports func(chunk viteManifestEntry)
	addJSImports = func(chunk viteManifestEntry) {
		for _, importName := range chunk.Imports {
			importChunk := manifest[importName]
			scriptTags.WriteString(fmt.Sprintf(`<link rel="modulepreload" href="/assets/%s">`, importChunk.File))
			addJSImports(importChunk)
		}
	}
	addJSImports(entryPoint)

	// Return the script tags
	return scriptTags.String()
}
