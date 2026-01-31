<template>
  <div class="export-container">
    <h2 class="title">选择要导出的账号</h2>

    <div class="account-list">
      <label
          v-for="acc in accounts"
          :key="acc.label"
          class="account-item"
      >
        <input
            type="checkbox"
            v-model="selectedLabels"
            :value="acc.label"
        />
        <span class="label-text">{{ acc.issuer || acc.label }}</span>
      </label>
    </div>

    <div class="actions">
      <button @click="toggleSelectAll" class="btn secondary">
        {{ allSelected ? '取消全选' : '全选' }}
      </button>

      <button
          :disabled="selectedLabels.length === 0"
          @click="nextStep"
          class="btn primary"
      >
        下一步
      </button>

      <button @click="goBack" class="btn danger">
        取消
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import {useExportStore} from "../stores/useExportStore";

const router = useRouter()
const store = useExportStore()

// 你可以从父组件或全局 store 中传入
const accounts = computed(() => store.allAccounts)// 所有账号数据
// 示例数据结构：[{ label: 'Google', secret: 'xxxx', issuer: 'Google' }, ...]

const selectedLabels = ref([])
const allSelected = computed(() => selectedLabels.value.length === accounts.value.length)

const toggleSelectAll = () => {
  selectedLabels.value = allSelected.value
      ? []
      : accounts.value.map(acc => acc.label)
}

const nextStep = () => {
  const selected = accounts.value.filter(acc => selectedLabels.value.includes(acc.label))
  store.setSelectedAccounts(selected)
  router.push({ name: 'ExportQRCode'})
}

const goBack = () => {
  router.push({ name: 'AccountList' })
}
</script>

<style scoped>
.export-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  padding-top: 16px;
  padding-bottom: 80px;
  box-sizing: border-box;
  background: #f9f9f9;
}

.title {
  text-align: center;
  font-size: 20px;
  margin-bottom: 12px;
  color: #333;
}

.account-list {
  flex: 1;
  overflow-y: auto;
  padding: 0 16px;
}

.account-item {
  display: flex;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #eaeaea;
}

.label-text {
  margin-left: 10px;
  font-size: 16px;
}

/* ✅ 固定底部操作栏 */
.actions {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 12px 16px calc(12px + env(safe-area-inset-bottom));
  background: #fff;
  border-top: 1px solid #ddd;
  display: flex;
  justify-content: space-between;
  gap: 12px;
  box-shadow: 0 -2px 8px rgba(0, 0, 0, 0.05);
  z-index: 1000;
}

/* ✅ 按钮样式统一 */
.btn {
  flex: 1;
  padding: 12px;
  font-size: 15px;
  border: none;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.btn.primary {
  background-color: #007aff;
  color: #fff;
}

.btn.primary:disabled {
  background-color: #aacfff;
  cursor: not-allowed;
}

.btn.secondary {
  background-color: #f0f0f0;
  color: #333;
}

.btn.danger {
  background-color: #ff3b30;
  color: #fff;
}
</style>