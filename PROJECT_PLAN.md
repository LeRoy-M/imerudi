# Plan: E-Commerce Product Scraper

## Project Overview
- **Framework:** Fiber v3 (Go web framework)
- **Scraper:** Colly (Go scraping library)
- **Goal:** Build a product scraper with simple form UI where users can input a URL and get product details

## Tasks

### 1. Fix Static File Serving (Fiber v3)
- Change `static.New("../public")` to use proper path
- Update to: `app.Use("/", static.New("./public"))`

### 2. Create API Endpoint for Scraping
- Add POST `/api/scrape` endpoint that accepts a URL in JSON body
- Call the Colly scraper function and return product data as JSON
- Handle errors gracefully with proper HTTP status codes

### 3. Update Scraper Function
- Make scraper function return `[]Item` and `error` instead of printing
- Support common e-commerce selectors (generic)
- Add proper error handling

### 4. Rebuild Frontend UI
- Replace the bank withdrawal form with a simple scraper UI:
  - URL input field
  - "Scrape" button
  - Results area showing product cards (name, price, image)

### 5. Wire Frontend to API
- Add JavaScript to call `/api/scrape` on form submit
- Display loading state and results dynamically

## Dependencies
Already available:
- `github.com/gofiber/fiber/v3 v3.1.0`
- `github.com/gocolly/colly/v2 v2.3.0`

## Files to Modify
- `cmd/main.go` - Add API endpoint, fix static middleware
- `public/views/index.html` - Replace with scraper UI
- `public/static/styles/input.css` - Update styling
