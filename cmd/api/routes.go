package main

import "net/http"

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/holidays/current-month", app.getCurrentMonth)
	mux.HandleFunc("GET /api/holidays/occasions", app.getOccasions)
	mux.HandleFunc("GET /api/holidays/dates", app.getDates)
	mux.HandleFunc("GET /api/holidays/days", app.getDays)
	mux.HandleFunc("GET /api/holidays/today", app.isTodayHoliday)
	mux.HandleFunc("GET /api/holidays/next", app.getNextHoliday)
	mux.HandleFunc("GET /api/holidays/this-month", app.getThisMonth)
	mux.HandleFunc("GET /api/holidays/next-month", app.getNextMonth)
	mux.HandleFunc("GET /api/holidays/year", app.getYear)
	mux.HandleFunc("GET /api/health", app.health)

	// -------- Static Files & SPA Entry Point ---------
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})

	return mux
}
