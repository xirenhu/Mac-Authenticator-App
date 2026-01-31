import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useIdleTimeout } from '../composable/useIdleTimeout'
import { useRouter } from 'vue-router'

export const useLockStore = defineStore('lock', () => {
    const isLocked = ref(false)
    const isUnlocked = ref(false)
    let idleStop = null
    const router = useRouter()

    // 启动时调用，强制跳到启动锁页
    function forceStartupLock() {
        isLocked.value = true
        isUnlocked.value = false
        router.replace({ name: 'StartupLock' })
    }

    // 正常解锁（指纹或密码成功）后调用
    function unlock() {
        isLocked.value = false
        isUnlocked.value = true

        // 启动10分钟超时锁定
        const { stop } = useIdleTimeout(() => {
            lock()  // 超时后再次锁定
        })
        idleStop = stop
    }

    // 手动锁定（或超时触发）
    function lock() {
        isLocked.value = true
        isUnlocked.value = false
        if (idleStop) idleStop() // 停止旧计时器
        router.replace({ name: 'LockScreen' })
    }

    return {
        isLocked,
        isUnlocked,
        forceStartupLock,
        lock,
        unlock
    }
})
