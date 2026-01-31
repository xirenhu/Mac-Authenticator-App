<!-- @ts-ignore -->
<template>
  <div class="app-container">
    <div class="account" v-for="account in accounts" :key="account.label">
      <div class="label">{{ account.label }}</div>
      <div class="code-and-timer">
        <div class="code">{{ account.code }}</div>
        <div class="timer">
          <svg class="ring" viewBox="0 0 36 36">
            <circle class="bg" cx="18" cy="18" r="16" />
            <circle
                class="progress"
                cx="18"
                cy="18"
                r="16"
                :stroke-dasharray="circumference"
                :stroke-dashoffset="getDashOffset(account.ttl)"
                transform="rotate(180 18 18) scale(-1,1) translate(-36, 0)"
            />
          </svg>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { GetAccounts } from '../wailsjs/go/main/App'

const accounts = ref([])
const radius = 16
const circumference = 2 * Math.PI * radius

const updateAccounts = async () => {
  accounts.value = await GetAccounts()
}

const getDashOffset = (ttl) => {
  const percent = ttl / 30
  return (circumference * (1 - percent)).toFixed(2)
}

onMounted(() => {
  updateAccounts()
  setInterval(updateAccounts, 1000)
})
</script>

<style scoped>
.app-container {
  padding: 20px;
  background: #fff;
  font-family: sans-serif;
}

.account {
  border: 1px solid #e2e2e2;
  border-radius: 12px;
  padding: 15px;
  margin-bottom: 20px;
  background-color: #f8f9fa;
}

.label {
  font-weight: bold;
  font-size: 16px;
  margin-bottom: 8px;
}

.code-and-timer {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.code {
  font-family: monospace;
  font-size: 20px;
}

.timer {
  display: flex;
  justify-content: center;
  align-items: center;
}

.ring {
  width: 36px;
  height: 36px;
  transform: rotate(-90deg); /* Start at 12 o'clock */
}

.bg {
  fill: none;
  stroke: #e6e6e6;
  stroke-width: 2.5;
}

.progress {
  fill: none;
  stroke: #3e98c7;
  stroke-width: 2.5;
  stroke-linecap: round;
  transition: stroke-dashoffset 1s linear;
}
</style>
