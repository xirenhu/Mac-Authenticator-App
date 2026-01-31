<template>
  <div class="qr-page">
    <h2 class="title">导入账号二维码</h2>

    <div class="qr-container">
      <canvas ref="canvas" width="256" height="256" />
      <p class="tip">使用 Google Authenticator 或兼容 App 扫码导入</p>
    </div>

    <div class="footer">
      <button class="btn primary" @click="goBack">关闭</button>
    </div>
  </div>
</template>

<script setup>
import {ref, watch, nextTick, defineExpose, onMounted} from 'vue'
import { ExportToMigrationURI } from '../../wailsjs/go/app/App'
import {useRouter} from "vue-router";
import {useExportStore} from "../stores/useExportStore";
import QRCode from 'qrcode'

const canvas = ref(null)
const router = useRouter()
const store = useExportStore()

onMounted(async () => {
  const labels = store.selectedAccounts.map(acc => acc.label)
  const uri = await ExportToMigrationURI(labels)
  if (uri && canvas.value) {
    await QRCode.toCanvas(canvas.value, uri, { width: 256 })
  }
})

const goBack = () => {
  router.push({name: 'AccountList'})
}


// const props = defineProps({
//   uri: String,
//   show: Boolean,
// })
//
// const emit = defineEmits(['close'])
//
// const drawQRCode = async (uri) => {
//   await nextTick()
//   if (canvas.value && uri) {
//     const ctx = canvas.value.getContext('2d')
//     if (ctx) ctx.clearRect(0, 0, canvas.value.width, canvas.value.height)
//     await QRCode.toCanvas(canvas.value, uri, { width: 256 })
//   }
// }
//
// //暴露给父组件调用
// defineExpose({ init: drawQRCode})

// watch(() => props.show, async (val) => {
//   if (val) {
//     await nextTick()
//     if (canvas.value && props.uri) {
//       const ctx = canvas.value.getContext('2d')
//       if (ctx) ctx.clearRect(0, 0, canvas.value.width, canvas.value.height)
//
//       await QRCode.toCanvas(canvas.value, props.uri, { width: 256 })
//     }
//   }
// })
</script>

<style scoped>
.qr-page {
  display: flex;
  flex-direction: column;
  height: 100vh;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  background: #f9f9f9;
  padding-top: 24px;
  padding-bottom: 80px;
  box-sizing: border-box;
  overscroll-behavior: none;
  overflow: hidden;
}

.title {
  text-align: center;
  font-size: 20px;
  color: #333;
  margin-bottom: 20px;
}

.qr-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
  padding: 0 16px;
}

.tip {
  margin-top: 12px;
  font-size: 14px;
  color: #666;
}

/* ✅ 固定底部按钮 */
.footer {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 12px 16px calc(12px + env(safe-area-inset-bottom));
  background: #fff;
  border-top: 1px solid #ddd;
  box-shadow: 0 -2px 8px rgba(0, 0, 0, 0.05);
  z-index: 1000;
}

.btn {
  width: 100%;
  padding: 12px;
  font-size: 16px;
  border: none;
  border-radius: 10px;
  background-color: #007aff;
  color: #fff;
  cursor: pointer;
}

/* 禁用页面滚动和回弹 */
html, body {
  overflow: hidden;
  height: 100%;
  margin: 0;
  padding: 0;
}
</style>