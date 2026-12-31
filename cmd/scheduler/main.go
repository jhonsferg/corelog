// Command scheduler runs only the periodic jobs of CoreLog. It exposes only /health and /ready on
// WORKER_HTTP_ADDR (default :8081) and ignores ROLE and RUNTIMES.
package main

import "github.com/jhonsferg/corelog/cmd/internal/app"

func main() {
	app.Main(app.SchedulerSelection())
}
