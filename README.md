# 🇧🇿 Belize Holidays API

A simple REST API that provides public holiday data for Belize (2026).  
Built using Go, PostgreSQL, and a lightweight frontend using the Observer Pattern.

---
## Flow 
[Data Service] ────(fetch & emit)────> [Event Emitter] 
                                            │
                                      (subscribers)
                                            ▼
                                     [State Updated]
                                     [Render Called]
                                     
---

##  Features

- Get holidays for the current month
- Get holidays for next month
- Get all holidays for 2026
- Get all occasions, dates, and days
- Check if today is a holiday
- Get the next upcoming holiday

---

##  Tech Stack

- Go (net/http)
- PostgreSQL
- Vanilla JavaScript (Observer Pattern)
- HTML/CSS

---

## API Endpoints

| Endpoint | Description |
|--------|------------|
| `/api/holidays/current-month` | First 2 holidays in current month |
| `/api/holidays/this-month` | All holidays this month |
| `/api/holidays/next-month` | All holidays next month |
| `/api/holidays/next` | Next upcoming holiday |
| `/api/holidays/today` | Check if today is a holiday |
| `/api/holidays/occasions` | List of all occasions |
| `/api/holidays/dates` | List of all dates |
| `/api/holidays/days` | List of all days |
| `/api/holidays/year` | All holidays for 2026 |
|  `/api/health` | Checks health |

---

##  How to Run

1. Clone the repo  
2. Set up PostgreSQL and run migrations + seed data  
3. Run the server:

```bash
go run ./cmd/api