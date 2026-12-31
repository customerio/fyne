package glfw

import (
	"runtime"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/app"
	"fyne.io/fyne/v2/internal/async"
	"fyne.io/fyne/v2/internal/cache"
	"fyne.io/fyne/v2/internal/driver/common"
	"fyne.io/fyne/v2/internal/goos"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/internal/scale"
)

type funcData struct {
	f    func()
	done chan struct{} // Zero allocation signalling channel
}

const defaultFrameInterval = time.Second / 60

// channel for queuing functions on the main thread
var (
	funcQueue = newMainQueue()
	running   atomic.Bool
)

// Arrange that main.main runs on main thread.
func init() {
	runtime.LockOSThread()
	async.SetMainGoroutine()
}

// force a function f to run on the main thread
func runOnMain(f func()) {
	runOnMainWithWait(f, true)
}

// force a function f to run on the main thread and specify if we should wait for it to return
func runOnMainWithWait(f func(), wait bool) {
	// If we are on main before app run just execute - otherwise add it to the main queue and wait.
	// We also need to run it as-is if the app is in the process of shutting down as the queue will be stopped.
	if !running.Load() && async.IsMainGoroutine() {
		f()
		return
	}

	if !wait {
		if !funcQueue.post(funcData{f: f}) {
			f()
		}
		return
	}

	done := common.DonePool.Get()
	defer common.DonePool.Put(done)
	if !funcQueue.post(funcData{f: f, done: done}) {
		f()
		return
	}
	<-done
}

func decideRepaint(visible, ready bool, checkDirtyAndClear func() bool) bool {
	return visible && ready && checkDirtyAndClear()
}

func (d *gLDriver) drawSingleFrame() {
	refreshed, unpainted := false, false
	for _, win := range d.AllWindows() {
		w, _ := win.(*window)
		if w.closing {
			continue
		}

		if decideRepaint(w.visible, w.frame.ready(), w.canvas.CheckDirtyAndClear) {
			w.RunWithContext(func() {
				if w.driver.repaintWindow(w) {
					refreshed = true
				}
			})
			w.updateAccessibility()
		} else if w.cacheWalkDue() {
			if w.visible && w.frame.ready() {
				w.markCacheAlive()
				continue
			}
			// The window has not painted for a while and cannot now: it is
			// hidden, or its compositor is not showing it. No repaint will
			// free what its content has replaced, so do that here.
			w.RunWithContext(func() {
				w.canvas.FreeDirtyTextures()
			})
			unpainted = true
		}
	}
	if unpainted {
		cache.CleanUnpainted(d.markCachesAlive)
	}
	cache.Clean(refreshed)
}

// cacheWalkDue reports whether the window was last walked long enough ago that
// what it shows would soon expire from the caches.
func (w *window) cacheWalkDue() bool {
	threshold := time.Now().Add(10*time.Second - cache.ValidDuration)
	return w.lastWalkedTime.Before(threshold)
}

func (w *window) markCacheAlive() {
	w.canvas.WalkTrees(nil, func(node *common.RenderCacheNode, _ fyne.Position) {
		_ = cache.GetCanvasForObject(node.Obj())
		if wid, ok := node.Obj().(fyne.Widget); ok {
			_, _ = cache.CachedRenderer(wid)
		}
	})
	w.lastWalkedTime = time.Now()
}

// markCachesAlive marks what every open window shows, whether or not its own
// walk is due.
func (d *gLDriver) markCachesAlive() {
	for _, win := range d.AllWindows() {
		if w, _ := win.(*window); !w.closing {
			w.markCacheAlive()
		}
	}
}

func (*gLDriver) applyThemeToWindow(w fyne.Window) {
	if win, ok := w.(*window); ok {
		win.setDarkMode()
	}
}

func (d *gLDriver) runGL() (quitEarly bool) {
	if !running.CompareAndSwap(false, true) {
		return false
	}
	if d.quitBeforeRun.Load() {
		running.Store(false)
		// Later DoAndWait callers then run on their own goroutine instead of waiting on a loop that never starts.
		funcQueue.stop()
		return true
	}

	d.init()
	if d.trayStart != nil {
		d.trayStart()
	}

	fyne.CurrentApp().Settings().AddListener(func(set fyne.Settings) {
		painter.ClearFontCache()
		cache.ResetThemeCaches()
		app.ApplySettingsWithCallback(set, fyne.CurrentApp(), func(w fyne.Window) {
			d.applyThemeToWindow(w)
			c, ok := w.Canvas().(*glCanvas)
			if !ok {
				return
			}
			c.applyThemeOutOfTreeObjects()
			c.reloadScale()
		})
	})

	if f := fyne.CurrentApp().Lifecycle().(*app.Lifecycle).OnStarted(); f != nil {
		f()
	}

	d.runLoop(defaultFrameInterval)
	d.Terminate()

	// as we are shutting down make sure we drain the pending funcQueue and close it out.
	// This comes before the OnStopped hook is queued: the event goroutine
	// then always finds the queue stopped and runs the hook itself.
	funcQueue.stop()

	l, _ := fyne.CurrentApp().Lifecycle().(*app.Lifecycle)
	if f := l.OnStopped(); f != nil {
		l.QueueEvent(f)
	}
	return false
}

func (d *gLDriver) stepFrame() {
	d.pollEvents()
	for i := 0; i < len(d.windows); i++ {
		w, _ := d.windows[i].(*window)
		w.ensurePositionProcessed()

		if w.viewport == nil {
			continue
		}

		if w.viewport.ShouldClose() {
			d.destroyWindow(w, i)
			i-- // Trailing windows are moved forward one step.
			continue
		}

		expand := w.shouldExpand
		fullScreen := w.fullScreen

		if expand && !fullScreen {
			w.fitContent()
			shouldExpand := w.shouldExpand
			w.shouldExpand = false
			view := w.viewport

			if shouldExpand && runtime.GOOS != goos.JavaScript {
				view.SetSize(w.shouldWidth, w.shouldHeight)
			}
		}
	}

	d.animation.TickAnimations()
	d.drawSingleFrame()
}

func (d *gLDriver) destroyWindow(w *window, index int) {
	w.visible = false
	w.viewport.Destroy()
	w.destroy(d)

	if index < len(d.windows)-1 {
		copy(d.windows[index:], d.windows[index+1:])
	}
	d.windows[len(d.windows)-1] = nil
	d.windows = d.windows[:len(d.windows)-1]

	if len(d.windows) == 0 {
		d.Quit()
	}
}

func (*gLDriver) repaintWindow(w *window) bool {
	canvas := w.canvas
	freed := false
	if canvas.EnsureMinSize() {
		w.shouldExpand = true
	}
	freed = canvas.FreeDirtyTextures() > 0

	updateGLContext(w)
	canvas.paint(canvas.Size())
	w.placeTextInputCaretAfterPaint()

	view := w.viewport
	visible := w.visible

	if view != nil && visible {
		w.frame.requestFrame()
		view.SwapBuffers()
	}

	// mark that we have walked the window and don't
	// need to walk it again to mark caches alive
	w.lastWalkedTime = time.Now()
	return freed
}

// refreshWindow requests that the specified window be redrawn
func refreshWindow(w *window) {
	w.canvas.SetDirty()
}

func updateGLContext(w *window) {
	canvas := w.canvas
	size := canvas.Size()

	// On X11 the framebuffer size is a live query and may differ from the canvas
	// until the resize callback has run, so pass the real drawable size.
	fbWidth, fbHeight := w.viewport.GetFramebufferSize()
	if fbWidth <= 0 || fbHeight <= 0 {
		fbWidth = int(float32(scale.ToScreenCoordinate(canvas, size.Width)) * canvas.texScale)
		fbHeight = int(float32(scale.ToScreenCoordinate(canvas, size.Height)) * canvas.texScale)
	}

	canvas.Painter().SetFrameBufferScale(canvas.texScale)
	canvas.Painter().SetOutputSize(fbWidth, fbHeight)
}
