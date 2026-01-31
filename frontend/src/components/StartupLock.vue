<template>
  <div class="lock-screen">
    <div class="lock-content">
      <h2 class="title">欢迎回来</h2>
      <p class="subtitle">请输入密码以解锁</p>

      <input
          class="password-input"
          type="password"
          v-model="password"
          placeholder="请输入密码"
          @keyup.enter="verifyPassword"
      />

      <button class="unlock-btn" @click="verifyPassword">解锁</button>

      <p v-if="error" class="error">{{ error }}</p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { VerifyPassword } from '../../wailsjs/go/app/App'
import { useLockStore } from '../stores/useLockStore'
import {isUnlocked} from "../stores/lock";
import {startIdle} from "../composable/idleControl";

const password = ref('')
const error = ref('')
const router = useRouter()
const lockStore = useLockStore()

const verifyPassword = async () => {
  const ok = await VerifyPassword(password.value)
  if (ok) {
    lockStore.unlock()
    isUnlocked.value = true
    startIdle(router)
    await router.replace({ name: 'AccountList' })
  } else {
    error.value = '密码错误，请重试'
  }
}
</script>

<style scoped>
.lock-screen {
  height: 100vh;
  background-color: #f5f5f7;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: -apple-system, BlinkMacSystemFont, 'San Francisco', 'Helvetica Neue',
  Helvetica, Arial, sans-serif;
  padding: 20px;
}

.lock-content {
  text-align: center;
  background: white;
  padding: 32px 28px;
  border-radius: 18px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 360px;
}

.title {
  font-size: 1.6rem;
  margin-bottom: 8px;
  color: #111;
}

.subtitle {
  font-size: 1rem;
  margin-bottom: 24px;
  color: #555;
}

.password-input {
  width: 100%;
  padding: 12px 14px;
  font-size: 16px;
  border-radius: 12px;
  border: 1px solid #ccc;
  outline: none;
  box-sizing: border-box;
  transition: border 0.2s;
}
.password-input:focus {
  border-color: #007aff;
}

.unlock-btn {
  margin-top: 20px;
  width: 100%;
  padding: 12px 0;
  background-color: #007aff;
  color: white;
  border: none;
  border-radius: 12px;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.3s;
}
.unlock-btn:hover {
  background-color: #005fc4;
}

.error {
  color: #e53935;
  font-size: 0.9rem;
  margin-top: 16px;
}
</style>
