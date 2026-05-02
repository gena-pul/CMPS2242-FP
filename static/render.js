import { state } from './state.js'

// ─── HELPERS ─────────────────────────────────────

function formatDate(dateStr) {
  const date = new Date(dateStr)
  return date.toLocaleDateString('en-US', {
    weekday: 'long',
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}

// ─── COMPONENTS ──────────────────────────────────

function renderToday() {
  if (!state.today) return `<p class="loading">Loading today...</p>`

  if (state.today.is_holiday) {
    return `
      <div class="card success">
        <h3>🎉 Today is a Holiday!</h3>
        <p><b>${state.today.holiday.occasion}</b></p>
        <p>${state.today.message}</p>
      </div>
    `
  }

  return `
    <div class="card danger">
      <h3>📅 Not a holiday today</h3>
      <p>${state.today.message}</p>
    </div>
  `
}

function renderNextHoliday() {
  if (!state.nextHoliday) return `<p class="loading">Loading next holiday...</p>`

  return `
    <div class="card">
      <h3>⏭ Next Holiday</h3>
      <p><b>${state.nextHoliday.occasion}</b></p>
      <p>${formatDate(state.nextHoliday.date)}</p>
    </div>
  `
}

function renderHolidayItem(item) {
  return `
    <div class="item">
      <span>${item.occasion}</span>
      <span>${formatDate(item.date)}</span>
      <span>${item.day}</span>
    </div>
  `
}

function renderList(title, items) {
  if (!items) return `<p class="loading">Loading...</p>`

  if (items.length === 0) {
    return `<div class="card"><h3>${title}</h3><p>No data</p></div>`
  }

  return `
    <div class="card">
      <h3>${title}</h3>
      ${items.map(renderHolidayItem).join('')}
    </div>
  `
}

function renderSimpleItem(item) {
  return `
    <div class="item">
      <span>${item}</span>
    </div>
  `
}

function renderSimpleList(title, items) {
  if (!items) return `<p class="loading">Loading...</p>`

  if (items.length === 0) {
    return `<div class="card"><h3>${title}</h3><p>No data</p></div>`
  }

  return `
    <div class="card">
      <h3>${title}</h3>
      ${items.map(renderSimpleItem).join('')}
    </div>
  `
}

// ─── MAIN RENDER ─────────────────────────────────

export function render() {
  const app = document.querySelector('#app')
  if (!app) return

  // global loading state - check primary endpoints
  if (!state.today || !state.nextHoliday) {
    app.innerHTML = `<p class="loading">Loading dashboard...</p>`
    return
  }

  app.innerHTML = `
    <section>
      ${renderToday()}
      ${renderNextHoliday()}
    </section>

    <section>
      ${renderList("This Month", state.currentMonth)}
      ${renderList("Next Month", state.nextMonth)}
    </section>

    <section>
      ${renderSimpleList("Occasions", state.occasions)}
      ${renderSimpleList("Days", state.days)}
      ${renderList("All 2026 Holidays", state.year)}
    </section>
  `
}