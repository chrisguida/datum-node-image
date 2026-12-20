package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPluginsApp(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if err := loadLocales(); err != nil {
		t.Fatal(err)
	}
	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	a := &App{
		cfg: config{
			PluginsCatalogFile: write("plugins.json", `{"offered":{
				"shoal":{"name":"shoal","title":"Shoal","description":"A pool with no operator.","page":8442,"memoryMB":600},
				"stream":{"name":"stream","title":"Lightning Stream","page":8443}
			},"enabled":["stream"]}`),
			PluginsFile:       filepath.Join(dir, "plugins"),
			ImageInfoFile:     write("image.json", `{"version":"v2026.12.1","rev":"abc","variant":"generic"}`),
			UpdateRequestFile: filepath.Join(dir, "update-request"),
			UpdaterUnit:       "node-updater-test-does-not-exist.service",
		},
		tmpl:     tmpl,
		sessions: newSessions(),
		limiter:  newLimiter(),
	}
	a.state.SetupDone = true
	return a, dir
}

func TestPluginsView(t *testing.T) {
	a, _ := testPluginsApp(t)
	v := a.pluginsView("en", "box.example")
	if v.Error != "" || len(v.Plugins) != 2 {
		t.Fatalf("view: %+v", v)
	}
	// sorted by title; the running plugin is chosen while the owner has not chosen
	if v.Plugins[0].Name != "stream" || !v.Plugins[0].Running || !v.Plugins[0].Chosen {
		t.Errorf("stream: %+v", v.Plugins[0])
	}
	if v.Plugins[0].PageURL != "https://box.example:8443/" {
		t.Errorf("page url %q", v.Plugins[0].PageURL)
	}
	if v.Plugins[1].Name != "shoal" || v.Plugins[1].Running || v.Plugins[1].Chosen || v.Plugins[1].PageURL != "" {
		t.Errorf("shoal: %+v", v.Plugins[1])
	}
	if v.Pending || !v.CanApply {
		t.Errorf("pending %v can apply %v", v.Pending, v.CanApply)
	}

	// the owner chose shoal only: both differ from what runs
	if err := os.WriteFile(a.cfg.PluginsFile, []byte("shoal\n\nBAD NAME\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	v = a.pluginsView("en", "box.example")
	if !v.Pending || v.Plugins[0].Chosen || !v.Plugins[1].Chosen {
		t.Errorf("after choice: %+v", v)
	}
}

func TestPluginsViewDroppedAndUnknownRelease(t *testing.T) {
	a, dir := testPluginsApp(t)
	os.WriteFile(a.cfg.PluginsCatalogFile, []byte(`{"offered":{},"enabled":["old"]}`), 0o644)
	os.WriteFile(filepath.Join(dir, "image.json"), []byte(`{"version":"unknown","variant":"generic"}`), 0o644)
	v := a.pluginsView("en", "h")
	if len(v.Unknown) != 1 || v.Unknown[0] != "old" || v.CanApply {
		t.Errorf("view: %+v", v)
	}
}

func postPlugins(a *App, form url.Values) *httptest.ResponseRecorder {
	form.Set("csrf", "tok0123456789abcdef")
	form.Set("action", "apply")
	req := httptest.NewRequest(http.MethodPost, "/plugins", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "csrf", Value: "tok0123456789abcdef"})
	w := httptest.NewRecorder()
	a.handlePlugins(w, req)
	return w
}

func TestApplyPluginsRefusesUnknown(t *testing.T) {
	a, _ := testPluginsApp(t)
	w := postPlugins(a, url.Values{"plugin": {"shoal", "evil"}})
	if !strings.Contains(w.Body.String(), "not offered") {
		t.Errorf("no refusal in page")
	}
	if _, err := os.Stat(a.cfg.PluginsFile); err == nil {
		t.Errorf("plugins file written for an unknown plugin")
	}
	if _, err := os.Stat(a.cfg.UpdateRequestFile); err == nil {
		t.Errorf("update requested for an unknown plugin")
	}
}

func TestApplyPluginsWritesChoiceAndRequest(t *testing.T) {
	a, _ := testPluginsApp(t)
	// systemctl start of a missing unit fails here; the files are written before it
	if w := postPlugins(a, url.Values{"plugin": {"stream", "shoal", "shoal"}}); w.Code == http.StatusSeeOther {
		t.Errorf("redirected although the updater did not start")
	}
	b, err := os.ReadFile(a.cfg.PluginsFile)
	if err != nil || string(b) != "shoal\nstream\n" {
		t.Errorf("plugins file %q %v", b, err)
	}
	b, err = os.ReadFile(a.cfg.UpdateRequestFile)
	if err != nil || string(b) != "v2026.12.1\n" {
		t.Errorf("request %q %v", b, err)
	}
	// nothing chosen: an empty file, which switches every plugin off
	postPlugins(a, url.Values{})
	if b, _ := os.ReadFile(a.cfg.PluginsFile); len(b) != 0 {
		t.Errorf("plugins file after none chosen: %q", b)
	}
}

func TestAPISession(t *testing.T) {
	a, _ := testPluginsApp(t)
	tok := a.sessions.create()
	for _, c := range []struct {
		cookie string
		want   int
	}{{tok, 204}, {"nope", 401}, {"", 401}} {
		req := httptest.NewRequest(http.MethodGet, "/api/session", nil)
		if c.cookie != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: c.cookie})
		}
		w := httptest.NewRecorder()
		a.handleAPISession(w, req)
		if w.Code != c.want {
			t.Errorf("cookie %q: %d, want %d", c.cookie, w.Code, c.want)
		}
	}
	a.state.SetupDone = false
	req := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: tok})
	w := httptest.NewRecorder()
	a.handleAPISession(w, req)
	if w.Code != 401 {
		t.Errorf("before setup: %d", w.Code)
	}
}

func TestPluginsPageRenders(t *testing.T) {
	a, _ := testPluginsApp(t)
	req := httptest.NewRequest(http.MethodGet, "/plugins", nil)
	w := httptest.NewRecorder()
	a.handlePlugins(w, req)
	body := w.Body.String()
	for _, want := range []string{"Lightning Stream", "Shoal", `value="shoal"`, "https://", "Apply and rebuild"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}
