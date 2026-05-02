package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"
)

// Messages for today check
const (
	msgHolidayTrue  = "Congratulations. You deserve a break."
	msgHolidayFalse = "I know you need a break, but hold on a bit longer."
)

// ─── 1. Current Month Holidays ──────────────────────────────────────────────
// GET /api/holidays/current-month

func (app *application) getCurrentMonth(w http.ResponseWriter, r *http.Request) {

	now := time.Now()
	year := now.Year()
	month := now.Month()

	query := `
		SELECT day, date, occasion
		FROM holidays
		WHERE EXTRACT(YEAR FROM date) = $1
		AND EXTRACT(MONTH FROM date) = $2
		ORDER BY date
		LIMIT 2`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, year, month)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var day string
		var date time.Time
		var occasion string

		err := rows.Scan(&day, &date, &occasion)
		if err != nil {
			app.serverError(w, err)
			return
		}

		holidays = append(holidays, Holiday{
			Day:      day,
			Date:     date,
			Occasion: occasion,
		})
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"current_month_holidays": holidays}, nil)
}

// ─── 2. Occasions for 2026 ─────────────────────────────────────────────────
// GET /api/holidays/occasions

func (app *application) getOccasions(w http.ResponseWriter, r *http.Request) {

	query := `SELECT occasion FROM holidays WHERE year = 2026 ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var occasions []string

	for rows.Next() {
		var occ string
		if err := rows.Scan(&occ); err != nil {
			app.serverError(w, err)
			return
		}
		occasions = append(occasions, occ)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"occasions": occasions}, nil)
}

// ─── 3. All Dates ───────────────────────────────────────────────────────────
// GET /api/holidays/dates

func (app *application) getDates(w http.ResponseWriter, r *http.Request) {

	query := `SELECT date FROM holidays ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var dates []time.Time

	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			app.serverError(w, err)
			return
		}
		dates = append(dates, d)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"dates": dates}, nil)
}

// ─── 4. All Days ───────────────────────────────────────────────────────────
// GET /api/holidays/days

func (app *application) getDays(w http.ResponseWriter, r *http.Request) {

	query := `SELECT day FROM holidays ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var days []string

	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			app.serverError(w, err)
			return
		}
		days = append(days, d)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"days": days}, nil)
}

// ─── 5. Is Today a Holiday ────────────────────────────────────────────────
// GET /api/holidays/today

func (app *application) isTodayHoliday(w http.ResponseWriter, r *http.Request) {

	today := time.Now().Truncate(24 * time.Hour)

	query := `
		SELECT id, day, date, year, occasion
		FROM holidays
		WHERE date = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var h Holiday

	err := app.db.QueryRowContext(ctx, query, today).Scan(
		&h.ID, &h.Day, &h.Date, &h.Year, &h.Occasion,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.writeJSON(w, http.StatusOK, envelope{
				"is_holiday": false,
				"message":    msgHolidayFalse,
			}, nil)
			return
		}
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{
		"is_holiday": true,
		"message":    msgHolidayTrue,
		"holiday":    h,
	}, nil)
}

// ─── 6. Next Holiday ───────────────────────────────────────────────────────
// GET /api/holidays/next

func (app *application) getNextHoliday(w http.ResponseWriter, r *http.Request) {

	today := time.Now().Truncate(24 * time.Hour)

	query := `
		SELECT id, day, date, year, occasion
		FROM holidays
		WHERE date > $1
		ORDER BY date
		LIMIT 1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var h Holiday

	err := app.db.QueryRowContext(ctx, query, today).Scan(
		&h.ID, &h.Day, &h.Date, &h.Year, &h.Occasion,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.writeJSON(w, http.StatusOK, envelope{"message": "No upcoming holidays found"}, nil)
			return
		}
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"next_holiday": h}, nil)
}

// ─── 7. This Month ─────────────────────────────────────────────────────────
// GET /api/holidays/this-month

func (app *application) getThisMonth(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	year := now.Year()
	month := now.Month()

	query := `
		SELECT day, date, occasion
		FROM holidays
		WHERE EXTRACT(YEAR FROM date) = $1
		AND EXTRACT(MONTH FROM date) = $2
		ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, year, month)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var day string
		var date time.Time
		var occasion string

		if err := rows.Scan(&day, &date, &occasion); err != nil {
			app.serverError(w, err)
			return
		}

		holiday := Holiday{
			Day:      day,
			Date:     date,
			Occasion: occasion,
		}
		holidays = append(holidays, holiday)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"this_month_holidays": holidays}, nil)
}

// ─── 8. Next Month ─────────────────────────────────────────────────────────
// GET /api/holidays/next-month

func (app *application) getNextMonth(w http.ResponseWriter, r *http.Request) {

	now := time.Now()
	nextMonth := now.AddDate(0, 1, 0)

	query := `
		SELECT id, day, date, year, occasion
		FROM holidays
		WHERE EXTRACT(YEAR FROM date) = $1
		AND EXTRACT(MONTH FROM date) = $2
		ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, nextMonth.Year(), nextMonth.Month())
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		if err := rows.Scan(&h.ID, &h.Day, &h.Date, &h.Year, &h.Occasion); err != nil {
			app.serverError(w, err)
			return
		}
		holidays = append(holidays, h)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"next_month_holidays": holidays}, nil)
}

// ─── 9. Year (2026 only) ──────────────────────────────────────────────────
// GET /api/holidays/year

func (app *application) getYear(w http.ResponseWriter, r *http.Request) {

	query := `
		SELECT id, day, date, year, occasion
		FROM holidays
		WHERE year = 2026
		ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		if err := rows.Scan(&h.ID, &h.Day, &h.Date, &h.Year, &h.Occasion); err != nil {
			app.serverError(w, err)
			return
		}
		holidays = append(holidays, h)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"holidays_2026": holidays}, nil)
}
