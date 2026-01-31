<!-- @ts-ignore -->
<template>
  <div class="app-container">
    <!-- 悬浮操作按钮 -->
    <div class="fab-container">
      <transition-group name="fab" tag="div" class="fab-menu" v-if="showFabMenu">
        <button key="upload" class="fab-menu-item" @click="triggerUpload">
          📷 扫描二维码
        </button>
        <button key="export" class="fab-menu-item" @click="exportAccounts">
          💾 导出账号
        </button>
        <button key="set-password" class="fab-menu-item" @click="showPasswordModal = true">
          🔐 设置密码
        </button>
      </transition-group>

      <button class="fab-main" @click="toggleFabMenu">
        <svg class="fab-icon" viewBox="0 0 24 24">
          <path fill="currentColor" d="M19 13H13V19H11V13H5V11H11V5H13V11H19V13Z" />
        </svg>
      </button>
      <input ref="uploadInput" type="file" accept="image/*" @change="onFileSelected" style="display: none;" />
    </div>

    <!-- 账号列表 -->
    <div
        class="account-wrapper"
        v-for="account in accounts"
        :key="account.label"
        @touchstart="onTouchStart($event, account.label)"
        @touchmove="onTouchMove($event, account.label)"
        @touchend="onTouchEnd(account.label)"
        @mousedown="onMouseDown($event, account.label)"
        @mousemove="onMouseMove($event, account.label)"
        @mouseup="onMouseUp(account.label)"
    >
      <div class="account-container">
        <div class="account"
             :class="{ dragging: isDragging[account.label] }"
             :style="{ transform: getTransform(account.label) }"
             @mousedown="(e) => onMouseDown(e, account.label)"
             @mousemove="(e) => onMouseMove(e, account.label)"
             @mouseup="() => onMouseUp(account.label)"
             @mouseleave="() => onMouseUp(account.label)"
        >
          <div class="label">{{ account.label }}</div>
          <div class="code-and-timer">
            <div class="code" @dblclick="copyCode(account.code)"> {{ account.code }} </div>
            <div class="timer">
              <svg class="ring" viewBox="0 0 36 36">
                <path
                    class="progress"
                    :d="getArcPath(animatedTtls[account.label] || 0)"
                    :fill="(animatedTtls[account.label] || 0) <= 5 ? '#ff4e50' : '#3e98c7'"
                />
              </svg>
            </div>
          </div>
        </div>
        <button class="swipe-delete-btn" @click="deleteAccount(account.label)">删除</button>
      </div>
    </div>
  </div>
  <div v-if="showPasswordModal" class="modal-overlay">
    <div class="modal">
      <h2 class="modal-title">设置解锁密码</h2>

      <input
          type="password"
          v-model="password"
          placeholder="输入密码"
          class="modal-input"
      />
      <input
          type="password"
          v-model="confirmPassword"
          placeholder="确认密码"
          class="modal-input"
      />

      <p v-if="passwordError" class="modal-error">{{ passwordError }}</p>

      <div class="modal-actions">
        <button class="btn cancel" @click="showPasswordModal = false">取消</button>
        <button class="btn confirm" @click="handleSetPassword" :disabled="setting">
          {{ setting ? '设置中...' : '确定' }}
        </button>
      </div>
    </div>
  </div>
  <Toast ref="toastRef" />
</template>

<script setup>
import {ref, onMounted, onBeforeUnmount, nextTick} from 'vue'
import { GetAccounts, AddAccountByUri, DeleteAccount, ImportFromMigrationURI, DecodeQRCode, SetPassword } from '../../wailsjs/go/app/App'
import {useRouter} from "vue-router";
import {useExportStore} from "../stores/useExportStore";
import Toast from "./Toast.vue";

const toastRef = ref(null)
const router = useRouter()
const exportStore = useExportStore()

const dragOffset = ref({})     // 当前滑动偏移
const startX = ref({})
const isDragging = ref({})
const openSwipeLabel = ref(null)
const THRESHOLD = 60 // px
const DELETE_WIDTH = 80 // 删除按钮宽度

const showFabMenu = ref(false)
const uploadInput = ref(null)

//设置密码
const showPasswordModal = ref(false)
const password = ref('')
const confirmPassword = ref('')
const passwordError = ref('')
const setting = ref(false)

const onFileSelected = (event) => {
  const file = event.target.files[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = () => {
    // 用 localStorage 保存待裁剪图片
    localStorage.setItem('pending_qr', reader.result)
    router.push('/Cropper') // 跳转到裁剪页面
  }
  reader.readAsDataURL(file)

}

const handleSetPassword = async () => {
  if (password.value !== confirmPassword.value) {
    passwordError.value = '两次密码不一致'
    return
  }
  if (!password.value) {
    passwordError.value = '密码不能为空'
    return
  }

  setting.value = true
  try {
    await SetPassword(password.value)
    showPasswordModal.value = false
    password.value = ''
    confirmPassword.value = ''
    passwordError.value = ''
  } catch (e) {
    passwordError.value = '设置失败'
  } finally {
    setting.value = false
  }
}

// 浮动按钮
const toggleFabMenu = () => {
  showFabMenu.value = !showFabMenu.value
}

const triggerUpload = () => {
  uploadInput.value?.click()
  showFabMenu.value = false
}

// 双击复制验证码
const copyCode = async (code) => {
  try {
    await navigator.clipboard.writeText(code)
    alert('验证码已复制')
  } catch (err) {
    console.error('复制失败:', err)
    alert('复制失败')
  }
}

// 滑动逻辑
const onTouchStart = (e, label) => {
  startX.value[label] = e.touches[0].clientX
  closeOtherSwipes(label)
}
const onTouchMove = (e, label) => {
  const deltaX = e.touches[0].clientX - startX.value[label]
  dragOffset.value[label] = Math.min(0, Math.max(-DELETE_WIDTH, deltaX))
}
const onTouchEnd = (label) => {
  const offset = dragOffset.value[label] || 0
  if (offset < -THRESHOLD) {
    dragOffset.value[label] = -DELETE_WIDTH
    openSwipeLabel.value = label
  } else {
    dragOffset.value[label] = 0
    openSwipeLabel.value = null
  }
}

// 鼠标逻辑
const onMouseDown = (e, label) => {
  isDragging.value[label] = true
  startX.value[label] = e.clientX
  closeOtherSwipes(label)
}

const onMouseMove = (e, label) => {
  if (!isDragging.value[label]) return
  const delta = e.clientX - startX.value[label]
  dragOffset.value[label] = Math.min(0, Math.max(-DELETE_WIDTH, delta))
}


const onMouseUp = (label) => {
  if (!isDragging.value[label]) return

  isDragging.value[label] = false
  if (dragOffset.value[label] < -THRESHOLD) {
    dragOffset.value[label] = -DELETE_WIDTH
  } else {
    dragOffset.value[label] = 0
  }
}

// 关闭除当前以外的展开项
const closeOtherSwipes = (currentLabel) => {
  for (const label in dragOffset.value) {
    if (label !== currentLabel && dragOffset.value[label] === -DELETE_WIDTH) {
      dragOffset.value[label] = 0
    }
  }
  openSwipeLabel.value = null
}

// 点击空白区域关闭所有滑动
const onClickOutside = (e) => {
  let el = e.target
  while (el) {
    if (el.classList?.contains('account-wrapper')) return
    if (el.classList?.contains('fab-menu')) return
    if (el.classList?.contains('fab-menu-item')) return
    if (el.classList?.contains('fab-main')) return
    el = el.parentElement
  }
  // 关闭浮动菜单
  showFabMenu.value = false

  // 关闭滑动菜单
  for (const label in dragOffset.value) {
    dragOffset.value[label] = 0
  }
  openSwipeLabel.value = null
}

const getTransform = (label) => {
  return `translateX(${dragOffset.value[label] || 0}px)`
}


// 状态
const accounts = ref([])
const animatedTtls = ref({})  // 每个 account.label 的平滑 ttl 值

// 解析二维码图片（上传后触发）
const onUploadQRCode = async (base64Str) => {
  // 把裁剪后的二维码送到后端（gozxing）
  // const arrayBuffer = await blob.arrayBuffer()
  // const bytes = new Uint8Array(arrayBuffer)
  try {
    const uri = await DecodeQRCode(base64Str)
    if (uri.startsWith("otpauth-migration://")) {
      await ImportFromMigrationURI(uri);
    } else if (uri.startsWith("otpauth://totp/")) {
      await AddAccountByUri(uri);
    }
    await fetchAccounts();
  } catch (err) {
    window.showToast('未能识别二维码')
    alert("未能识别二维码");
    console.log(err);
  }




//   const file = event.target.files[0]
//   if (!file) return;
//
// // 直接转成 PNG 二进制
//   const arrayBuffer = await file.arrayBuffer()
//   const bytes = Array.from(new Uint8Array(arrayBuffer))
//
//   // 调用 Go 方法
//   const result = await DecodeQRCode(bytes) // Wails 绑定方法
//   if (result) {
//     console.log('识别到二维码：', result)
//   } else {
//     alert('未能识别二维码')
//   }






  // const reader = new FileReader()
  // reader.onload = async (e) => {
  //   const base64Image = e.target.result;   //包含data:image/png;base64, 前缀
  //   try {
  //     const uri = await DecodeQRCode(base64Image);
  //     if (uri.startsWith("otpauth-migration://")) {
  //       await ImportFromMigrationURI(uri);
  //     } else if (uri.startsWith("otpauth://totp/")) {
  //       await AddAccountByUri(uri);
  //     }
  //     await fetchAccounts();
  //   } catch (err) {
  //     alert("未能识别二维码");
  //     console.error(err);
  //   }
  // };
  //
  // reader.readAsDataURL(file);



  // const imageBitmap = await createImageBitmap(file)
  // const canvas = document.createElement('canvas')
  // canvas.width = imageBitmap.width
  // canvas.height = imageBitmap.height
  // const ctx = canvas.getContext('2d')
  // ctx.drawImage(imageBitmap, 0, 0)
  // const imageData = ctx.getImageData(0, 0, canvas.width, canvas.height)
  //
  // const qr = jsQR(imageData.data, imageData.width, imageData.height)
  // if (qr) {
  //   const uri = qr.data
  //
  //   if (uri.startsWith('otpauth-migration://')) {
  //     await ImportFromMigrationURI(uri)
  //   }else if (uri.startsWith('otpauth://totp/')) {
  //     await AddAccountByUri(uri)
  //   }
  //
  //   await fetchAccounts()
  // } else {
  //   alert('未能识别二维码')
  // }
}

// 删除账号
const deleteAccount = async (label) => {
  await DeleteAccount(label)
  await fetchAccounts()
}

// 导出账号
const exportAccounts = async () => {
  exportStore.setAllAccounts(accounts.value)
  await router.push({name: 'ExportAccountSelector'})
}

const radius = 16
const center = 18
const fullAngle = 2 * Math.PI

const polarToCartesian = (cx, cy, r, angleRad) => {
  return {
    x: cx + r * Math.cos(angleRad),
    y: cy + r * Math.sin(angleRad),
  }
}

const getArcPath = (ttl) => {
  const percent = ttl / 30
  const angle = fullAngle * percent

  if (angle <= 0) {
    return ''
  }

  const startAngle = -Math.PI / 2  // 从顶部开始
  const endAngle = startAngle - angle  // 逆时针

  const start = polarToCartesian(center, center, radius, startAngle)
  const end = polarToCartesian(center, center, radius, endAngle)

  const largeArcFlag = angle > Math.PI ? 1 : 0

  return `
    M ${center},${center}
    L ${start.x},${start.y}
    A ${radius},${radius} 0 ${largeArcFlag} 0 ${end.x},${end.y}
    Z
  `
}

// 更新真实 TTL 数据（每秒一次）
const fetchAccounts = async () => {
  const data = await GetAccounts()
  accounts.value = data

  // 初始化动画状态
  data.forEach(acc => {
    if (!(acc.label in animatedTtls.value)) {
      animatedTtls.value[acc.label] = acc.ttl
    }
  })

  data.forEach(acc => {
    if (!(acc.label in dragOffset.value)) {
      dragOffset.value[acc.label] = 0
    }
  })
}

// 平滑过渡 TTL（高帧率）
const animate = () => {
  const now = performance.now()

  requestAnimationFrame(() => {
    accounts.value.forEach(acc => {
      const label = acc.label
      const target = acc.ttl
      const current = animatedTtls.value[label]

      if (current !== undefined) {
        const diff = target - current
        // 使用缓动算法逼近目标值，越接近速度越慢
        animatedTtls.value[label] += diff * 0.2
      } else {
        // 初始化
        animatedTtls.value[label] = target
      }
    })

    animate()
  })
}

onMounted(async () => {
  await fetchAccounts()
  setInterval(fetchAccounts, 1000)
  animate()
  window.addEventListener('click', onClickOutside)

  const cropped = localStorage.getItem('cropped_qr')
  if (cropped) {
    // 取出 base64 部分
    const base64Str = cropped.split(',')[1]
    //console.log(base64Str)
    await onUploadQRCode(base64Str) // 调用后端解析
    localStorage.removeItem('cropped_qr')
  }

})

onBeforeUnmount(() => {
  window.removeEventListener('click', onClickOutside)
})

// function dataURLtoBlob(dataurl) {
//   const arr = dataurl.split(',')
//   const mimeMatch = arr[0].match(/:(.*?);/)
//   const mime = mimeMatch ? mimeMatch[1] : ''
//   const bstr = atob(arr[1])
//   let n = bstr.length
//   const u8arr = new Uint8Array(n)
//   while (n--) {
//     u8arr[n] = bstr.charCodeAt(n)
//   }
//   return new Blob([u8arr], { type: mime })
// }

</script>

<style scoped>
.app-container {
  padding: 16px;
  background: #fff;
  font-family: sans-serif;
}

.account-wrapper {
  position: relative;
  overflow: hidden;
}

.account-container {
  position: relative;
  height: 80px;
  overflow: hidden;
  margin-bottom: 16px;
}

.account {
  position: absolute;
  left: 0;
  top: 0;
  width: 100%;
  background-color: #fff;
  border-radius: 12px;
  border: 1px solid #e0e0e0;
  transition: transform 0.2s ease;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  z-index: 2;
  pointer-events: auto;
  overflow: hidden; /* ✅ 防止内容撑出 */
  display: flex;
  flex-direction: column;
  justify-content: center;
  height: 100%; /* ✅ 确保填满容器，不超过容器 */
  box-sizing: border-box; /* ✅ 避免 padding 导致溢出 */
  padding: 0 16px; /* ✅ 水平方向 padding，避免撑高 */
}

.account.dragging {
  transition: none !important;
}

.swipe-delete-btn {
  position: absolute;
  top: 50%;
  right: 10px;
  transform: translateY(-50%);
  width: 50px;
  height: 50px;
  background-color: #FF3B30; /* 蓝色背景 */
  color: white;
  border: none;
  font-size: 14px;
  border-radius: 50%; /* 圆形按钮 */
  cursor: pointer;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: auto;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.1);
}


.label {
  font-weight: bold;
  font-size: 16px;
  line-height: 1.2;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.code-and-timer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 4px;
}

.code {
  font-family: monospace;
  font-size: 22px;
  color: #007bff;
}

.timer {
  display: flex;
  justify-content: center;
  align-items: center;
}

.ring {
  width: 36px;
  height: 36px;
}

.progress {
  transition: d 0.2s ease-out; /* 可选：增强丝滑 */
}

/*以下是页面部分*/


.actions input[type="file"] {
  padding: 6px;
  border: 1px solid #ccc;
}

button {
  padding: 6px 12px;
  border-radius: 6px;
  background-color: #007bff;
  color: white;
  border: none;
  cursor: pointer;
}

button:hover {
  background-color: #0056b3;
}

.fab-container {
  position: fixed;
  bottom: 20px;
  right: 20px;
  z-index: 10;
}

.fab-main {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background-color: #007AFF;
  color: white;
  border: none;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.1);
  cursor: pointer;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 0;
  transition: transform 0.2s ease;
}

.fab-icon {
  width: 24px;
  height: 24px;
}

.fab-main:hover {
  transform: rotate(90deg);
}

.fab-menu {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  margin-bottom: 10px;
  position: absolute;
  bottom: 70px;
  right: 0;
}

.fab-menu-item {
  background-color: #ffffff;
  color: #333;
  padding: 8px 14px;
  margin-bottom: 8px;
  border-radius: 8px;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
  border: none;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s ease;
  white-space: nowrap;
}

.fab-menu-item:hover {
  background-color: #f0f0f0;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  z-index: 2000;
  width: 100vw;
  height: 100vh;
  background-color: rgba(0, 0, 0, 0.4);
  display: flex;
  justify-content: center;
  align-items: center;
  backdrop-filter: blur(5px);
}

.modal {
  background-color: #ffffff;
  border-radius: 16px;
  padding: 24px 20px;
  width: 100%;
  max-width: 360px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
  font-family: -apple-system, BlinkMacSystemFont, 'San Francisco', 'Helvetica Neue',
  Helvetica, Arial, sans-serif;
  box-sizing: border-box;
}

.modal-title {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 16px;
  text-align: center;
}

.modal-input {
  width: 100%;
  box-sizing: border-box;
  padding: 10px 12px;
  margin-bottom: 12px;
  font-size: 16px;
  border: 1px solid #ddd;
  border-radius: 8px;
  outline: none;
  transition: border-color 0.2s;
  background-color: #fff;
}

.modal-input:focus {
  border-color: #007aff;
}

.modal-error {
  color: #d93025;
  font-size: 14px;
  text-align: left;
  margin-bottom: 12px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.btn {
  padding: 8px 16px;
  font-size: 15px;
  border-radius: 8px;
  border: none;
  cursor: pointer;
  transition: all 0.2s;
}

.btn.cancel {
  background-color: #f2f2f2;
  color: #333;
}

.btn.cancel:hover {
  background-color: #e0e0e0;
}

.btn.confirm {
  background-color: #007aff;
  color: white;
}

.btn.confirm:hover {
  background-color: #0062d6;
}

</style>
