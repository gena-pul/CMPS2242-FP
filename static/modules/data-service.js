// modules/data-service.js
import { emitter } from './event-emitter.js'

const BASE = '/api/holidays'

async function fetchData(url, eventName, key) {
  try {
    const res = await fetch(url)
    if (!res.ok) throw new Error(`${res.status}`)

    const data = await res.json()
    emitter.emit(eventName, key ? data[key] : data)

  } catch (err) {
    console.error(`Error fetching ${url}:`, err.message)
  }
}

export const DataService = {
  getCurrentMonth() {
    fetchData(`${BASE}/current-month`, 'holidays:currentMonth', 'current_month_holidays')
  },

  getNextMonth() {
    fetchData(`${BASE}/next-month`, 'holidays:nextMonth', 'next_month_holidays')
  },

  getOccasions() {
    fetchData(`${BASE}/occasions`, 'holidays:occasions', 'occasions')
  },

  getDays() {
    fetchData(`${BASE}/days`, 'holidays:days', 'days')
  },

  getToday() {
    fetchData(`${BASE}/today`, 'holidays:today')
  },

  getNextHoliday() {
    fetchData(`${BASE}/next`, 'holidays:nextHoliday', 'next_holiday')
  },

  getYear() {
    fetchData(`${BASE}/year`, 'holidays:year', 'holidays_2026')
  },
}