<!-- App.vue -->
<template>
  <router-view />
  <Toast />
</template>

<script setup>
// 无需其他内容，路由控制由 router-view 负责
import {useRouter} from "vue-router";
import {useIdleTimeout} from "./composable/useIdleTimeout";
import {useLockStore} from './stores/useLockStore'
import {onMounted} from "vue";
import {HasPassword} from "../wailsjs/go/app/App"
import {startIdle} from "./composable/idleControl";
import {isUnlocked} from "./stores/lock";
import Toast from "./components/Toast.vue";

const router = useRouter()
const lockStore = useLockStore()

onMounted(async () => {
  const hasPassword = await HasPassword()
  if (hasPassword) {
    lockStore.forceStartupLock() // 跳转到启动锁页面
  }else {
    lockStore.unlock()  //直接解锁并启动idle计时器
    startIdle(router)
  }
})

const { start, stop } = useIdleTimeout(() => {
  if (isUnlocked.value) {
    console.log('[App.vue] Idle timeout - Lock triggered')
    isUnlocked.value = false
    router.replace({ name: 'LockScreen' })
  }
})

start()


</script>

<style>
/* 全局样式可以放在这里 */

</style>