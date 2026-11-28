package main

import (
	"bytes"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var downloadPage = template.Must(template.ParseFS(webContent, "web/download.html"))
var unavailablePage = readAsset("download-unavailable.html")

func acceptsHTML(accept string) bool {
	for _, value := range strings.Split(accept, ",") {
		kind, params, err := mime.ParseMediaType(strings.TrimSpace(value))
		if err != nil || kind != "text/html" {
			continue
		}
		if quality, ok := params["q"]; ok {
			q, err := strconv.ParseFloat(quality, 64)
			if err != nil || !(q > 0 && q <= 1) {
				continue
			}
		}
		return true
	}
	return false
}

func serveDownloadPage(w http.ResponseWriter, r *http.Request, id string, m metadata) {
	data := struct {
		Filename, Size, ExpiresAt, DownloadURL, ZipURL, PlayURL string
	}{
		Filename:    m.Filename,
		Size:        fmt.Sprintf("%d bytes", m.Size),
		ExpiresAt:   m.ExpiresAt.UTC().Format(time.RFC1123),
		DownloadURL: "/download/" + id + "/" + url.PathEscape(m.Filename),
	}
	if videoContentType(m.Filename) != "" {
		data.PlayURL = "/" + id + "?play=1"
	}
	if strings.EqualFold(filepath.Ext(m.Filename), ".ipa") {
		data.ZipURL = "/download/" + id + "/" + url.PathEscape(m.Filename+".zip")
	}
	var body bytes.Buffer
	if err := downloadPage.Execute(&body, data); err != nil {
		http.Error(w, "Could not display download page", http.StatusInternalServerError)
		return
	}
	writeDownloadHTML(w, r, http.StatusOK, body.Bytes())
}

func serveUnavailableDownload(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("filename") != "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Add("Vary", "Accept")
	query := r.URL.Query()
	streaming := query.Get("play") == "1" && query.Get("stream") == "1"
	if r.Header.Get("Range") != "" || query.Get("download") == "1" ||
		streaming || !acceptsHTML(r.Header.Get("Accept")) {
		http.NotFound(w, r)
		return
	}
	// After cleanup, an expired link and an unknown ID look the same.
	writeDownloadHTML(w, r, http.StatusNotFound, unavailablePage)
}

func writeDownloadHTML(w http.ResponseWriter, r *http.Request, status int, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		w.Write(body)
	}
}
