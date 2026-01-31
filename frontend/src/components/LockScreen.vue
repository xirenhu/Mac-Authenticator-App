<template>
  <div class="lock-screen">
    <div class="lock-content">
      <h2>已锁定</h2>
      <p v-if="!showPassword">请验证指纹或输入密码解锁</p>

      <button
          v-if="!showPassword"
          @click="tryUnlock"
          class="unlock-btn"
          :disabled="loading"
      >
        {{ loading ? '验证中...' : '使用指纹解锁' }}
      </button>

      <div v-if="showPassword" class="password-box">
        <input
            type="password"
            v-model="password"
            placeholder="请输入解锁密码"
            @keyup.enter="verifyPassword"
        />
        <button @click="verifyPassword" :disabled="loading">
          {{ loading ? '验证中...' : '解锁' }}
        </button>
        <transition name="fade">
          <p v-if="error" class="error">{{ error }}</p>
        </transition>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import {UnlockWithTouchID, VerifyPassword} from "../../wailsjs/go/app/App";
import {useLockStore} from "../stores/useLockStore";

const router = useRouter()
const showPassword = ref(false)
const password = ref('')
const error = ref('')
const loading = ref(false)
const lockStore = useLockStore()

const tryUnlock = async () => {
  loading.value = true
  try {
    const result = await UnlockWithTouchID()
    if (result) {
      await router.push({name: 'AccountList'})
      lockStore.unlock()
    } else {
      showPassword.value = true
    }
  } catch {
    showPassword.value = true
  } finally {
    loading.value = false
  }
}

const verifyPassword = async () => {
  loading.value = true
  // 在此处调用 Go 后端验证密码
  try {
    const ok = await VerifyPassword(password.value)
    if (ok) {
      await router.push({name: 'AccountList'})
      lockStore.unlock()
    } else {
      error.value = '密码错误'
    }
  } catch {
    error.value = '验证失败'
  } finally {
    loading.value = false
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
  font-family: -apple-system, BlinkMacSystemFont, sans-serif;
}

.lock-content {
  text-align: center;
  padding: 2.5rem 2rem;
  background: white;
  border-radius: 16px;
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.08);
  width: 320px;
}

.unlock-btn,
.password-box button {
  margin-top: 1.2rem;
  padding: 0.6rem 1rem;
  background-color: #007aff;
  color: white;
  border: none;
  border-radius: 10px;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.3s;
}
.unlock-btn:disabled,
.password-box button:disabled {
  background-color: #aacbfa;
  cursor: not-allowed;
}

.password-box {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
  margin-top: 1.2rem;
}
.password-box input {
  padding: 0.6rem;
  border: 1px solid #ccc;
  border-radius: 10px;
  font-size: 1rem;
}
.error {
  color: red;
  font-size: 0.9rem;
  margin-top: 0.3rem;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
