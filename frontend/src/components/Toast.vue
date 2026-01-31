<template>
  <div v-if="visible" class="toast">{{ message }}</div>
</template>

<script setup>
import { ref } from 'vue'

const visible = ref(false)
const message = ref('')

function showToast(msg) {
  message.value = msg
  visible.value = true
  setTimeout(() => (visible.value = false), 3000)
}

// 通过全局事件或外部调用触发
window.showToast = showToast
</script>

<style scoped>
.toast {
  position: fixed;
  bottom: 80px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0, 0, 0, 0.75);
  color: white;
  padding: 10px 20px;
  border-radius: 8px;
  z-index: 9999;
  user-select: none;
}
</style>