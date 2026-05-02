import { emitter } from './modules/event-emitter.js'
import { state } from './state.js'
import { DataService } from './modules/data-service.js'
import { render } from './render.js'

// helper to update state + render once per event
function updateState(key, data) {
  state[key] = data
  render()
}

// ─── SUBSCRIPTIONS ───────────────────────────────

emitter.on('holidays:today', data => updateState('today', data))
emitter.on('holidays:nextHoliday', data => updateState('nextHoliday', data))
emitter.on('holidays:currentMonth', data => updateState('currentMonth', data))
emitter.on('holidays:nextMonth', data => updateState('nextMonth', data))
emitter.on('holidays:occasions', data => updateState('occasions', data))
emitter.on('holidays:days', data => updateState('days', data))
emitter.on('holidays:year', data => updateState('year', data))

// ─── BOOTSTRAP ───────────────────────────────────
render()

DataService.getToday()
DataService.getNextHoliday()
DataService.getCurrentMonth()
DataService.getNextMonth()
DataService.getOccasions()
DataService.getDays()
DataService.getYear()