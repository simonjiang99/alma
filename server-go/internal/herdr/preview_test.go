package herdr

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/alma/server-go/internal/routetest"
)

func TestImagePreview(t *testing.T) {
	reg, s := setup(t)
	pic := routetest.Screenshot(t)
	name := strings.Repeat("0a", 16) + ".png"
	os.MkdirAll(filepath.Join(s.dir(), "images"), 0o755)
	if err := os.WriteFile(filepath.Join(s.dir(), "images", name), pic, 0o644); err != nil {
		t.Fatal(err)
	}
	const forGood = "private, max-age=31536000, immutable"
	w := want(t, reg, "GET", "/api/herdr/image/"+name+"?preview=600", "", "", 200)
	if w.Header().Get("X-Alma-Preview") != "small" || w.Header().Get("Cache-Control") != forGood || w.Body.Len() == 0 || w.Body.Len() > len(pic)/2 {
		t.Fatal(w.Header(), w.Body.Len(), len(pic))
	}
	w = want(t, reg, "GET", "/api/herdr/image/"+name, "", "", 200)
	if w.Header().Get("X-Alma-Preview") != "" || w.Header().Get("Cache-Control") != forGood || !bytes.Equal(w.Body.Bytes(), pic) {
		t.Fatal(w.Header(), w.Body.Len())
	}
	want(t, reg, "GET", "/api/herdr/image/"+strings.Repeat("0b", 16)+".png?preview=600", "", "", 404)
}
