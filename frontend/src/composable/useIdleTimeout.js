import {onMounted, onBeforeUnmount} from "vue";

let timeoutId = null

const timeoutDuration = 10 * 60 * 1000

export function useIdleTimeout(callback, timeout = timeoutDuration) {
    console.log('[Idle] useIdleTimeout hook setup')

    const resetTimer = () => {
        clearTimeout(timeoutId)
        timeoutId = setTimeout(() => {
            console.log('[Idle] timeout callback fired')
            callback()
        }, timeout)
    }

    const activityEvents = ['mousemove', 'keydown', 'mousedown', 'touchstart']

    const start = () => {
        console.log('[Idle] start listening to user activity')
        activityEvents.forEach(e => window.addEventListener(e, resetTimer))
        resetTimer()
    }

    const stop = () => {
        console.log('[Idle] stop listening to user activity')
        activityEvents.forEach(e => window.removeEventListener(e, resetTimer))
        clearTimeout(timeoutId)
    }

    return { start, stop, reset: resetTimer }
}