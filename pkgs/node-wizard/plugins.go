package main

// The Plugins page: optional software the release offers (data/plugins.nix, installed as
// /etc/datum-node-image/plugins.json), switched on or off by the owner. The wizard writes the
// chosen names to a file and starts the updater for the release the box already runs; the
// updater builds that release with those plugins and switches to it (modules/node-updater.nix).
//
// Also /api/session, which other pages on this box (plugins behind their own HTTPS port) ask
// through nginx auth_request to reuse the owner's sign-in: 204 when the request's session
// cookie is signed in, 401 otherwise.

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var pluginNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// /etc/datum-node-image/plugins.json
type pluginInfo struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Page        int    `json:"page"`
	MemoryMB    int    `json:"memoryMB"`
	Homepage    string `json:"homepage"`
	Rev         string `json:"rev"`
}

type pluginsFile struct {
	Offered map[string]pluginInfo `json:"offered"`
	Enabled []string              `json:"enabled"` // built into the running system
}

func (a *App) pluginsInfo() (pluginsFile, error) {
	var pf pluginsFile
	if a.cfg.PluginsCatalogFile == "" {
		return pf, errors.New("no plugin list configured")
	}
	err := readJSONFile(a.cfg.PluginsCatalogFile, &pf)
	if pf.Offered == nil {
		pf.Offered = map[string]pluginInfo{}
	}
	return pf, err
}

// chosenPlugins is what the owner last asked for; ok is false when they never chose (the
// running system's list then stands).
func (a *App) chosenPlugins() (names []string, ok bool) {
	b, err := os.ReadFile(a.cfg.PluginsFile)
	if err != nil {
		return nil, false
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); pluginNamePattern.MatchString(l) {
			names = append(names, l)
		}
	}
	return names, true
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

type pluginView struct {
	pluginInfo
	Running bool // built into the running system
	Chosen  bool // the owner's choice (what the next build has)
	PageURL string
}

type pluginsView struct {
	Error   string
	Plugins []pluginView
	Pending bool // the choice differs from what runs
	// the updater, as on the Update page
	Status        updaterStatus
	StateLabel    string
	UpdaterActive bool
	CanApply      bool   // the running release is known, so it can be rebuilt
	Version       string // the release that is rebuilt
	Unknown       []string
}

func (a *App) pluginsView(lang, host string) *pluginsView {
	v := &pluginsView{}
	pf, err := a.pluginsInfo()
	if err != nil {
		v.Error = err.Error()
	}
	chosen, ok := a.chosenPlugins()
	if !ok {
		chosen = pf.Enabled
	}
	for _, p := range pf.Offered {
		pv := pluginView{pluginInfo: p, Running: contains(pf.Enabled, p.Name), Chosen: contains(chosen, p.Name)}
		if pv.Title == "" {
			pv.Title = p.Name
		}
		if p.Page > 0 && pv.Running {
			pv.PageURL = "https://" + host + ":" + strconv.Itoa(p.Page) + "/"
		}
		if pv.Running != pv.Chosen {
			v.Pending = true
		}
		v.Plugins = append(v.Plugins, pv)
	}
	// running plugins this release no longer offers: shown, so the owner knows a rebuild drops them
	for _, n := range pf.Enabled {
		if _, ok := pf.Offered[n]; !ok {
			v.Unknown = append(v.Unknown, n)
		}
	}
	sort.Slice(v.Plugins, func(i, j int) bool { return strings.ToLower(v.Plugins[i].Title) < strings.ToLower(v.Plugins[j].Title) })

	img := a.imageInfo()
	v.Version = img.Version
	v.CanApply = releaseTagPattern.MatchString(img.Version) && img.Variant != "unknown"
	st, _, running := a.updaterStatus(lang)
	v.Status, v.UpdaterActive = st, running
	v.StateLabel = stateLabel(lang, st.State)
	return v
}

func (a *App) handlePlugins(w http.ResponseWriter, r *http.Request) {
	pd := a.page(w, r)
	if r.Method == http.MethodPost {
		if !a.csrfOK(r) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if r.FormValue("action") == "apply" && a.doApplyPlugins(r, &pd) {
			// post/redirect/get: the page reloads itself when the rebuild ends, and a reload of
			// the POST's answer would send the form again and start another rebuild
			http.Redirect(w, r, "/plugins?started=1", http.StatusSeeOther)
			return
		}
	} else if r.URL.Query().Get("started") == "1" {
		pd.Notice = pd.T("plugins_started")
	}
	pd.Plugins = a.pluginsView(pd.Lang, pd.Host)
	a.render(w, "plugins", pd)
}

// doApplyPlugins saves the owner's choice and rebuilds the running release with it; true when
// the updater was started.
func (a *App) doApplyPlugins(r *http.Request, pd *pageData) bool {
	pf, err := a.pluginsInfo()
	if err != nil {
		pd.Error = err.Error()
		return false
	}
	if err := r.ParseForm(); err != nil {
		pd.Error = pd.T("err_plugins")
		return false
	}
	var names []string
	for _, n := range r.Form["plugin"] {
		if _, ok := pf.Offered[n]; !ok || !pluginNamePattern.MatchString(n) {
			pd.Error = pd.T("err_plugins")
			return false
		}
		if !contains(names, n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	img := a.imageInfo()
	if !releaseTagPattern.MatchString(img.Version) || img.Variant == "unknown" {
		pd.Error = pd.T("err_plugins_release")
		return false
	}
	if a.updaterRunning() {
		pd.Error = pd.T("err_update_running")
		return false
	}
	body := strings.Join(names, "\n")
	if body != "" {
		body += "\n"
	}
	if err := atomicWrite(a.cfg.PluginsFile, []byte(body), 0o644); err != nil {
		pd.Error = pd.T("err_write")
		return false
	}
	if err := atomicWrite(a.cfg.UpdateRequestFile, []byte(img.Version+"\n"), 0o644); err != nil {
		pd.Error = pd.T("err_write")
		return false
	}
	if err := systemctl("start", "--no-block", a.cfg.UpdaterUnit); err != nil {
		pd.Error = fmt.Sprintf(pd.T("err_start_update"), err)
		return false
	}
	return true
}

// handleAPISession answers nginx auth_request for plugin pages: no redirects, no body.
func (a *App) handleAPISession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if a.setupDone() && a.authed(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusUnauthorized)
}
