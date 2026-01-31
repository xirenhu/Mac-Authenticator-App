
import { useIdleTimeout } from './useIdleTimeout'
import { isUnlocked } from '../stores/lock'

// let idleStop = null
//
// export function startIdle(router) {
//     if (idleStop) idleStop()
//     const { stop } = useIdleTimeout(() => {
//         if (isUnlocked.value) {
//             isUnlocked.value = false
//             router.replace({ name: 'LockScreen' })
//         }
//     })
//     idleStop = stop
// }

export function startIdle(router, timeout) {
    const { start } = useIdleTimeout(() => {
        if (isUnlocked.value) {
            console.log('[IdleManager] timeout - navigating to Lock')
            isUnlocked.value = false
            router.replace({ name: 'LockScreen' })
        }
    }, timeout)

    start()
}