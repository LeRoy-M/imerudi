package main

import (
	"embed"
	"fmt"
	"imerudi/internal/middleware"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"time"
)

//go:generate pnpm run build

//go:embed web/static/*
var static embed.FS

type Item struct {
	Name   string `json:"name"`
	Price  string `json:"price"`
	ImgUrl string `json:"imgurl"`
}

// type ScrapeRequest struct {
// 	URL string `json:"url"`
// }

// type ScrapeResponse struct {
// 	Success bool   `json:"success"`
// 	Data    []Item `json:"data,omitempty"`
// 	Error   string `json:"error,omitempty"`
// }

// func isHTMX(c fiber.Ctx) bool {
// 	return c.Get("HX-Request") == "true" || strings.Contains(c.Get("Accept"), "text/html")
// }

// func scrapeProduct(url string) ([]Item, error) {
// 	c := colly.NewCollector()

// 	var items []Item

// 	c.OnHTML("body", func(h *colly.HTMLElement) {
// 		name := h.ChildText("h1")
// 		if name == "" {
// 			name = h.ChildText("h1.product-title, h1#title, h1[itemprop=name]")
// 		}

// 		price := h.ChildText(".a-price-whole, .price, [itemprop=price]")
// 		if price == "" {
// 			price = h.ChildText("span.a-price-whole")
// 		}

// 		imgUrl := h.ChildAttr("img", "src")
// 		if imgUrl == "" {
// 			imgUrl = h.ChildAttr("img[itemprop=image]", "src")
// 		}

// 		if name != "" || price != "" || imgUrl != "" {
// 			item := Item{
// 				Name:   name,
// 				Price:  price,
// 				ImgUrl: imgUrl,
// 			}
// 			items = append(items, item)
// 		}
// 	})

// 	err := c.Visit(url)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return items, nil
// }

// func renderHTMXResponse(items []Item, errMsg string) string {
// 	if errMsg != "" {
// 		return `<div class="bg-red-50 text-red-700 p-4 rounded-lg mb-4">` + errMsg + `</div>`
// 	}

// 	if len(items) == 0 {
// 		return `<div class="bg-red-50 text-red-700 p-4 rounded-lg mb-4">No products found</div>`
// 	}

// 	var html strings.Builder
// 	html.WriteString(`<h2 class="text-xl font-semibold text-gray-800 mb-4">Results</h2>`)
// 	html.WriteString(`<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">`)

// 	for _, item := range items {
// 		imgHtml := ""
// 		if item.ImgUrl != "" {
// 			imgHtml = `<img src="` + item.ImgUrl + `" alt="` + item.Name + `" class="w-full h-48 object-contain bg-gray-50" />`
// 		} else {
// 			imgHtml = `<div class="w-full h-48 flex items-center justify-center bg-gray-100 text-gray-400">No Image</div>`
// 		}

// 		name := item.Name
// 		if name == "" {
// 			name = "Unknown Product"
// 		}
// 		price := item.Price
// 		if price == "" {
// 			price = "Price not available"
// 		}

// 		html.WriteString(`
// 			<div class="border border-gray-200 rounded-lg overflow-hidden hover:-translate-y-1 hover:shadow-lg transition-all duration-300">
// 				` + imgHtml + `
// 				<div class="p-4">
// 					<h3 class="text-base text-gray-800 mb-2 line-clamp-2">` + name + `</h3>
// 					<p class="text-xl font-bold text-indigo-500">` + price + `</p>
// 				</div>
// 			</div>
// 		`)
// 	}

// 	html.WriteString(`</div>`)
// 	return html.String()
// }

func init() {
	_, jsonLogger := os.LookupEnv("JSON_LOGGER")
	_, debug := os.LookupEnv("DEBUG")

	var progamLevel slog.Level

	if debug {
		progamLevel = slog.LevelDebug
	}

	if jsonLogger {
		jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: progamLevel,
		})
		slog.SetDefault(slog.New(jsonHandler))
	} else {
		textHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: progamLevel,
		})
		slog.SetDefault(slog.New(textHandler))
	}

	slog.Info("Logger initialized", slog.Bool("debug", debug))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	addr := ":" + port

	mux := http.NewServeMux()

	// use embedded filesystem rooted at given path
	fs, err := fs.Sub(static, "web/static")
	if err != nil {
		slog.Error("Failed to create sub filesystem", "error", err)
	}

	// serve files from the above embedded directory
	fileServer := http.FileServer(http.FS(fs))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		data, err := static.ReadFile("web/static/img/favicon.ico")
		if err != nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.Write(data)
	})

	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		data, err := static.ReadFile("web/static/robots.txt")
		if err != nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.Write(data)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "plain/text")
		w.Write([]byte(`OK`))
	})

	chain := &middleware.Chain{}
	chain.Use(middleware.RecoverMiddleware)
	wrappedMux := chain.Then(mux)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      wrappedMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	slog.Info("Server listening", "addr", addr)

	if err := server.ListenAndServe(); err != nil {
		slog.Error("Server failed to start", "error", err)
	}

	// app.Post("/api/scrape", func(c fiber.Ctx) error {
	// 	var req ScrapeRequest
	// 	if err := c.Bind().Body(&req); err != nil {
	// 		if isHTMX(c) {
	// 			return c.Type("html").SendString(renderHTMXResponse(nil, "Invalid request body"))
	// 		}
	// 		return c.JSON(ScrapeResponse{
	// 			Success: false,
	// 			Error:   "Invalid request body",
	// 		})
	// 	}

	// 	if req.URL == "" {
	// 		if isHTMX(c) {
	// 			return c.Type("html").SendString(renderHTMXResponse(nil, "URL is required"))
	// 		}
	// 		return c.JSON(ScrapeResponse{
	// 			Success: false,
	// 			Error:   "URL is required",
	// 		})
	// 	}

	// 	items, err := scrapeProduct(req.URL)
	// 	if err != nil {
	// 		if isHTMX(c) {
	// 			return c.Type("html").SendString(renderHTMXResponse(nil, err.Error()))
	// 		}
	// 		return c.JSON(ScrapeResponse{
	// 			Success: false,
	// 			Error:   err.Error(),
	// 		})
	// 	}

	// 	if isHTMX(c) {
	// 		return c.Type("html").SendString(renderHTMXResponse(items, ""))
	// 	}

	// 	return c.JSON(ScrapeResponse{
	// 		Success: true,
	// 		Data:    items,
	// 	})
	// })

	// log.Fatal(app.Listen(":3000"))
}
