//go:build wasm

package pwa

import (
	"strings"
	"testing"
	"time"

	"webtyp.com/dom"
	"webtyp.com/js"
)

// The button is not in the page until a new version waits; then it is, and pressing it with nothing waiting (another
// tab already applied it) takes it away again.
func TestUpdatePrompt_ShowsOnlyWhileAVersionWaits(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "prompt-root")
	doc.Get("body").Call("appendChild", root)
	defer root.Call("remove")
	dom.Render("prompt-root", UpdatePrompt())

	waitUntil := func(shown bool) {
		t.Helper()
		for i := 0; i < 100; i++ {
			if strings.Contains(root.Get("innerText").String(), "New version") == shown {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("button shown = %v, want %v; page = %q", !shown, shown, root.Get("innerHTML").String())
	}
	waitUntil(false)
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New(EventUpdateReady))
	waitUntil(true)
	root.Call("querySelector", "button").Call("click")
	waitUntil(false)
}
