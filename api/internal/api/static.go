package api

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	indexName          = "index.html"
	assetsPrefix       = "/assets/"
	immutableCache     = "public, max-age=31536000, immutable"
	notFoundMessage    = "not found"
	gzipSuffix         = ".gz"
	gzipCoding         = "gzip"
	headerCacheControl = "Cache-Control"
	headerVary         = "Vary"
	headerEncoding     = "Content-Encoding"
	headerContentType  = "Content-Type"
	headerAccept       = "Accept-Encoding"
)

func RegisterStatic(
	router *gin.Engine,
	staticFS fs.FS,
) {
	fileServer := http.FileServer(http.FS(staticFS))

	router.NoRoute(func(c *gin.Context) {
		urlPath := c.Request.URL.Path
		if isAPIPath(urlPath) {
			c.JSON(http.StatusNotFound, gin.H{"error": notFoundMessage})
			return
		}
		name := serveName(c, staticFS, urlPath)
		if strings.HasPrefix(urlPath, assetsPrefix) && c.Request.URL.Path != "/" {
			c.Header(headerCacheControl, immutableCache)
		}
		preferGzipSibling(c, staticFS, name)
		fileServer.ServeHTTP(c.Writer, c.Request)
	})
}

func isAPIPath(
	urlPath string,
) bool {
	apiPrefixes := []string{"/api/", "/v0/", "/v1/"}
	return slices.ContainsFunc(apiPrefixes, func(prefix string) bool {
		return strings.HasPrefix(urlPath, prefix)
	})
}

func serveName(
	c *gin.Context,
	staticFS fs.FS,
	urlPath string,
) (
	name string,
) {
	name = strings.TrimPrefix(urlPath, "/")
	if name == "" {
		return indexName
	}
	if _, err := fs.Stat(staticFS, name); err != nil {
		c.Request.URL.Path = "/"
		return indexName
	}
	return name
}

func preferGzipSibling(
	c *gin.Context,
	staticFS fs.FS,
	name string,
) {
	info, err := fs.Stat(staticFS, name+gzipSuffix)
	if err != nil || info.IsDir() {
		return
	}
	c.Header(headerVary, headerAccept)
	if !acceptsGzip(c.Request) {
		return
	}
	if ctype := mime.TypeByExtension(path.Ext(name)); ctype != "" {
		c.Header(headerContentType, ctype)
	}
	c.Header(headerEncoding, gzipCoding)
	c.Request.URL.Path = "/" + name + gzipSuffix
}

func acceptsGzip(
	r *http.Request,
) bool {
	for _, part := range strings.Split(r.Header.Get(headerAccept), ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(coding), gzipCoding) {
			continue
		}
		quality := strings.ReplaceAll(strings.TrimSpace(params), " ", "")
		disabledQuality := []string{"q=0", "q=0.0", "q=0.00", "q=0.000"}
		return !slices.Contains(disabledQuality, quality)
	}
	return false
}
