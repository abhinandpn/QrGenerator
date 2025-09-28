package api

import (
	"bytes"
	"io"
	"net/http"
	"strconv"

	"github.com/abhinandpn/QrGenerator/internal/qr"
)

// GenerateHandler - QR without logo
func GenerateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Only GET/POST allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.URL.Query().Get("text")
	if text == "" {
		http.Error(w, "text parameter is required", http.StatusBadRequest)
		return
	}

	size := 400
	if s := r.URL.Query().Get("size"); s != "" {
		if si, err := strconv.Atoi(s); err == nil {
			size = si
		}
	}

	pngBytes, err := qr.Generate(text, size, nil)
	if err != nil {
		http.Error(w, "failed to generate QR: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Write(pngBytes)
}

// GenerateWithLogoHandler - QR with logo
func GenerateWithLogoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	if text == "" {
		http.Error(w, "text is required", http.StatusBadRequest)
		return
	}

	size := 400
	if s := r.FormValue("size"); s != "" {
		if si, err := strconv.Atoi(s); err == nil {
			size = si
		}
	}

	var logoReader io.Reader
	file, _, err := r.FormFile("logo")
	if err == nil {
		defer file.Close()
		buf := new(bytes.Buffer)
		io.Copy(buf, file)
		logoReader = bytes.NewReader(buf.Bytes())
	} else {
		http.Error(w, "logo file is required", http.StatusBadRequest)
		return
	}

	pngBytes, err := qr.Generate(text, size, logoReader)
	if err != nil {
		http.Error(w, "failed to generate QR: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Write(pngBytes)
}
