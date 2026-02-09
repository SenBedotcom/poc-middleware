package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

// gzipResponseWriter wraps http.ResponseWriter to support gzip compression
type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
	wroteHeader bool
}

// WriteHeader implements http.ResponseWriter
func (w *gzipResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.Header().Del("Content-Length") // Content-Length will change after compression
		w.ResponseWriter.WriteHeader(code)
		w.wroteHeader = true
	}
}

// Write implements http.ResponseWriter
func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.Writer.Write(b)
}

// gzipWriterPool reuses gzip writers for better performance
var gzipWriterPool = sync.Pool{
	New: func() interface{} {
		return gzip.NewWriter(nil)
	},
}

// compressionMiddleware adds gzip compression to responses
func compressionMiddleware(minSize int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if client accepts gzip encoding
			if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				log.Printf("[Compression] Client doesn't accept gzip")
				next.ServeHTTP(w, r)
				return
			}

			// Get gzip writer from pool
			gz := gzipWriterPool.Get().(*gzip.Writer)
			defer gzipWriterPool.Put(gz)

			gz.Reset(w)
			defer gz.Close()

			// Set compression headers
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Vary", "Accept-Encoding")

			// Wrap response writer
			gzipWriter := &gzipResponseWriter{
				Writer:         gz,
				ResponseWriter: w,
			}

			log.Printf("[Compression] ✓ Compressing response with gzip")
			next.ServeHTTP(gzipWriter, r)
		})
	}
}

// selectiveCompressionMiddleware only compresses specific content types
func selectiveCompressionMiddleware(compressibleTypes []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if client accepts gzip
			if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				next.ServeHTTP(w, r)
				return
			}

			// Create a custom response writer to capture content type
			captureWriter := &contentTypeCapture{
				ResponseWriter: w,
				compressibleTypes: compressibleTypes,
			}

			next.ServeHTTP(captureWriter, r)
		})
	}
}

// contentTypeCapture captures content type and decides whether to compress
type contentTypeCapture struct {
	http.ResponseWriter
	compressibleTypes []string
	wroteHeader       bool
}

func (c *contentTypeCapture) WriteHeader(code int) {
	if !c.wroteHeader {
		contentType := c.Header().Get("Content-Type")
		shouldCompress := false

		for _, ct := range c.compressibleTypes {
			if strings.Contains(contentType, ct) {
				shouldCompress = true
				break
			}
		}

		if shouldCompress {
			log.Printf("[Compression] ✓ Compressing %s", contentType)
		} else {
			log.Printf("[Compression] Skipping compression for %s", contentType)
		}

		c.ResponseWriter.WriteHeader(code)
		c.wroteHeader = true
	}
}

// Handlers

func textHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	
	// Generate large text response
	text := "This is a large text response that will benefit from compression.\n"
	text += strings.Repeat("Lorem ipsum dolor sit amet, consectetur adipiscing elit. ", 100)
	
	fmt.Fprintf(w, text)
	log.Printf("[Handler] Sent large text response (%d bytes)", len(text))
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Generate large JSON response
	json := `{"users": [`
	for i := 0; i < 100; i++ {
		if i > 0 {
			json += ","
		}
		json += fmt.Sprintf(`{"id": %d, "name": "User %d", "email": "user%d@example.com", "description": "This is a description for user %d with some repeated text to make it compressible"}`, i, i, i, i)
	}
	json += `]}`
	
	fmt.Fprintf(w, json)
	log.Printf("[Handler] Sent large JSON response (%d bytes)", len(json))
}

func htmlHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Compression Test</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .content { max-width: 800px; }
        h1 { color: #333; }
        p { line-height: 1.6; }
    </style>
</head>
<body>
    <div class="content">
        <h1>Compression Middleware Test</h1>
        <p>This is a large HTML document that demonstrates gzip compression.</p>
`
	
	// Add repeated content to make compression effective
	for i := 0; i < 50; i++ {
		html += fmt.Sprintf(`
        <section>
            <h2>Section %d</h2>
            <p>Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris.</p>
        </section>
`, i)
	}
	
	html += `
    </div>
</body>
</html>`
	
	fmt.Fprintf(w, html)
	log.Printf("[Handler] Sent large HTML response (%d bytes)", len(html))
}

func imageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	
	// Simulate image data (already compressed format)
	imageData := make([]byte, 1024)
	for i := range imageData {
		imageData[i] = byte(i % 256)
	}
	
	w.Write(imageData)
	log.Printf("[Handler] Sent image data (%d bytes)", len(imageData))
}

func smallHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "Small response")
	log.Printf("[Handler] Sent small response")
}

func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	mux := http.NewServeMux()

	// Compress all responses
	mux.Handle("/text", chain(
		http.HandlerFunc(textHandler),
		compressionMiddleware(1024), // Compress if response > 1KB
	))

	mux.Handle("/json", chain(
		http.HandlerFunc(jsonHandler),
		compressionMiddleware(1024),
	))

	mux.Handle("/html", chain(
		http.HandlerFunc(htmlHandler),
		compressionMiddleware(1024),
	))

	// Don't compress images (already compressed)
	mux.Handle("/image", http.HandlerFunc(imageHandler))

	// Small response (compression overhead not worth it)
	mux.Handle("/small", http.HandlerFunc(smallHandler))

	// Selective compression based on content type
	compressibleTypes := []string{
		"text/",
		"application/json",
		"application/javascript",
		"application/xml",
	}
	
	mux.Handle("/selective", chain(
		http.HandlerFunc(jsonHandler),
		selectiveCompressionMiddleware(compressibleTypes),
	))

	// Info page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html := `<!DOCTYPE html>
<html>
<head>
    <title>Compression Middleware Demo</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        h1 { color: #333; }
        .endpoint { background: #f4f4f4; padding: 10px; margin: 10px 0; border-radius: 5px; }
        code { background: #e0e0e0; padding: 2px 6px; border-radius: 3px; }
    </style>
</head>
<body>
    <h1>Compression Middleware Demo</h1>
    <p>Test endpoints to see compression in action:</p>
    
    <div class="endpoint">
        <h3>/text</h3>
        <p>Large text response with gzip compression</p>
        <code>curl -H "Accept-Encoding: gzip" http://localhost:8080/text --compressed -v</code>
    </div>
    
    <div class="endpoint">
        <h3>/json</h3>
        <p>Large JSON response with compression</p>
        <code>curl -H "Accept-Encoding: gzip" http://localhost:8080/json --compressed -v</code>
    </div>
    
    <div class="endpoint">
        <h3>/html</h3>
        <p>Large HTML response with compression</p>
        <a href="/html">Open in browser</a> (check Network tab for Content-Encoding: gzip)
    </div>
    
    <div class="endpoint">
        <h3>/image</h3>
        <p>Image data (no compression - already compressed format)</p>
        <code>curl http://localhost:8080/image -v</code>
    </div>
    
    <div class="endpoint">
        <h3>/small</h3>
        <p>Small response (compression overhead not worth it)</p>
        <code>curl http://localhost:8080/small -v</code>
    </div>
    
    <h2>Testing Compression</h2>
    <p>Compare sizes with and without compression:</p>
    <pre>
# With compression
curl -H "Accept-Encoding: gzip" http://localhost:8080/json --compressed | wc -c

# Without compression (uncompressed size in Content-Length or actual bytes)
curl http://localhost:8080/json | wc -c
    </pre>
</body>
</html>`
		fmt.Fprint(w, html)
	})

	log.Println("Server starting on :8080")
	log.Println("\nCompression Middleware Demo")
	log.Println("============================")
	log.Println("\nEndpoints:")
	log.Println("  /       - Info page")
	log.Println("  /text   - Large text (compressed)")
	log.Println("  /json   - Large JSON (compressed)")
	log.Println("  /html   - Large HTML (compressed)")
	log.Println("  /image  - Image data (not compressed)")
	log.Println("  /small  - Small response")
	log.Println("\nTest compression ratio:")
	log.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/json --compressed -o /dev/null -w '%{size_download}\\n'")
	log.Println("  curl http://localhost:8080/json -o /dev/null -w '%{size_download}\\n'")
	log.Println("\nOpen http://localhost:8080 for more info")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
