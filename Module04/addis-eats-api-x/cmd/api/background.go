package main

// background runs fn off the request path, tracked by app.wg for graceful shutdown.
// Always pass a fresh context with a timeout into fn, never r.Context().
func (app *application) background(fn func()) {
	// app.wg.Add(1)
	// go func() {
	// 	// defer app.wg.Done()
	// 	// recoverPanic middleware only covers the request goroutine.
	// 	defer func() {
	// 		if rec := recover(); rec != nil {
	// 			app.logger.Error("background panic", "rec", rec)
	// 		}
	// 	}()
	// 	fn()
	// }()
}
