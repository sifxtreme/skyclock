// skyclock: an 800x480 PNG for the Waveshare 7" LCD. The background is the
// real sky colour for the sun's altitude over the house; a 24-hour band draws
// the sun's path with the five prayers on it. Go port of skyclock.py.
//
//	skyclock render out.png [--at 2026-10-13T18:05]
//	skyclock serve 8000 [host]   # GET / page, /sky.png (fresh each time), /healthz
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "time/tzdata"
)

type canvasResult struct{ img *image.RGBA }

func imageUniform(c rgb) image.Image {
	return image.NewUniform(color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
}

func pngBytes(r *canvasResult) []byte {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, r.img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Prayer Sky</title>
<style>
  html, body { margin: 0; height: 100%; background: #0b1026; }
  body { display: flex; align-items: center; justify-content: center; }
  img { width: 100%; max-width: 1200px; height: auto; display: block; }
</style></head>
<body><img id="sky" src="/sky.png" alt="Prayer times over the sky right now">
<script>
  // Same 30 s cadence as the wall panel.
  setInterval(() => { document.getElementById("sky").src = "/sky.png?t=" + Date.now(); }, 30000);
</script></body></html>
`

func main() {
	fs, err := loadFonts()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fonts:", err)
		os.Exit(1)
	}
	cmd := "render"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	if cmd == "serve" {
		port, host := 8000, "0.0.0.0"
		if len(os.Args) > 2 {
			port, _ = strconv.Atoi(os.Args[2])
		}
		if len(os.Args) > 3 {
			host = os.Args[3]
		}
		mux := http.NewServeMux()
		send := func(w http.ResponseWriter, ctype string, body []byte) {
			w.Header().Set("Content-Type", ctype)
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.Header().Set("Cache-Control", "no-store")
			w.Write(body)
		}
		mux.HandleFunc("/sky.png", func(w http.ResponseWriter, r *http.Request) {
			send(w, "image/png", pngBytes(fs.render(time.Now())))
		})
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { send(w, "text/plain", []byte("ok")) })
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			send(w, "text/html; charset=utf-8", []byte(page))
		})
		addr := fmt.Sprintf("%s:%d", host, port)
		fmt.Printf("serving http://%s/\n", addr)
		logged := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(os.Stderr, "%s \"%s %s\"\n", time.Now().In(tz).Format("2006-01-02 15:04:05"), r.Method, r.URL.RequestURI())
			mux.ServeHTTP(w, r)
		})
		if err := http.ListenAndServe(addr, logged); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	out := "sky.png"
	if len(os.Args) > 2 {
		out = os.Args[2]
	}
	now := time.Now()
	for i, a := range os.Args {
		if a == "--at" && i+1 < len(os.Args) {
			layout := "2006-01-02T15:04"
			if len(os.Args[i+1]) > 16 {
				layout = "2006-01-02T15:04:05"
			}
			t, err := time.ParseInLocation(layout, os.Args[i+1], tz)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			now = t
		}
	}
	if err := os.WriteFile(out, pngBytes(fs.render(now)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}
