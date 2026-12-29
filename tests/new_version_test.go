//go:build linux

package tests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"webtyp.com/pwa"
	pwabuild "webtyp.com/pwa/buildassets"
)

// browserOwnCheck is longer than Chrome takes to look for a new version by itself after opening a page: published before
// that, the test would pass without the page ever asking.
const browserOwnCheck = 4 * time.Second

// openPage stands for the app: it says which version it shows, tells when a new one is ready and, as the button does,
// lets it take over. It asks for a new version only when the server tells it to ("look").
const openPage = `<!DOCTYPE html><title>app</title><script src="/script.js"></script><script>
const say = (what) => fetch("/say", {method: "POST", body: what});
addEventListener("READY", async () => {
  await say("notice in VERSION");
  (await navigator.serviceWorker.getRegistration()).waiting.postMessage({type: "SKIP"});
});
navigator.serviceWorker.ready.then(async () => {
  if (!navigator.serviceWorker.controller) return location.reload();
  await say("open VERSION");
  await fetch("/look"); // answers once the new version is published
  dispatchEvent(new Event("LOOK"));
});
</script>`

// TestOpenPageLearnsOfANewVersion: a page that stays open hears of a version published meanwhile, and shows it once
// the person accepts.
func TestOpenPageLearnsOfANewVersion(t *testing.T) {
	browser := ""
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			browser = p
			break
		}
	}
	if browser == "" {
		t.Skip("no Chrome or Chromium installed")
	}

	workers := map[string]pwabuild.Worker{}
	var script string
	for _, v := range []string{"v1", "v2"} {
		app, w := generate(t, validConfig(), validIcons(), []pwabuild.Asset{{URL: "/", Revision: v}})
		workers[v], script = w, app.RegisterScript
	}
	var published atomic.Value
	published.Store("v1")
	said := make(chan string, 20)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		page := strings.NewReplacer("READY", pwa.EventUpdateReady, "SKIP", pwa.MessageSkipWaiting,
			"LOOK", pwa.EventLookForUpdate, "VERSION", published.Load().(string)).Replace(openPage)
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("/script.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		_, _ = io.WriteString(w, script)
	})
	mux.HandleFunc(pwa.ServiceWorkerPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Header().Set("Cache-Control", pwa.CacheControl(pwa.ServiceWorkerPath))
		_, _ = w.Write(workers[published.Load().(string)].Script)
	})
	mux.HandleFunc("/look", func(http.ResponseWriter, *http.Request) {
		time.Sleep(browserOwnCheck)
		published.Store("v2")
	})
	mux.HandleFunc("/say", func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		said <- string(b)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	profile, err := os.MkdirTemp("", "pwa-new-version-")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(browser, "--headless=new", "--no-sandbox", "--disable-gpu", "--no-first-run",
		"--user-data-dir="+profile, "--remote-debugging-port=0", srv.URL)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // Chrome starts several processes: all are stopped together
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		for i := 0; i < 20 && os.RemoveAll(profile) != nil; i++ { // its child processes may still be writing
			time.Sleep(100 * time.Millisecond)
		}
	}()

	timeout := time.After(30 * time.Second)
	for _, want := range []string{"open v1", "notice in v1", "open v2"} {
		select {
		case got := <-said:
			if got != want {
				t.Fatalf("the page said %q, want %q", got, want)
			}
		case <-timeout:
			t.Fatalf("the page never said %q", want)
		}
	}
}
