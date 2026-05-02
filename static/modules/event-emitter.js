// modules/event-emitter.js

function createEmitter() {
  const listeners = new Map()

  // subscribe to event
  function on(event, callback) {
    if (!listeners.has(event)) {
      listeners.set(event, [])
    }
    listeners.get(event).push(callback)
  }

  // trigger event
  function emit(event, data) {
    if (!listeners.has(event)) return
    listeners.get(event).forEach(cb => cb(data))
  }

  // unsubscribe
  function off(event, callback) {
    if (!listeners.has(event)) return
    listeners.set(event, listeners.get(event).filter(cb => cb !== callback))
  }

  return { on, emit, off }
}

export const emitter = createEmitter()