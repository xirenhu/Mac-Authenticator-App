<template>
  <div class="flex flex-col h-screen bg-gray-50 dark:bg-gray-900">
    <!-- 裁剪区域 -->
    <div class="flex-1 relative cropper-container">
      <Cropper
          ref="cropperRef"
          :src="imageSrc"
          :stencil-props="{ aspectRatio: 1, movable: true, resizable: true }"
          :transformations="{}"
          :wheel-resize="false"
          :resize-image="false"
          class="w-full h-full ios-cropper"
          image-restriction="stencil"
      />
    </div>

    <!-- 底部按钮 -->
    <div class="cropper-footer">
      <button class="btn-cancel" @click="cancelCrop">取消</button>
      <button class="btn-confirm" @click="cropImage">裁剪并保存</button>
    </div>
  </div>
</template>

<script setup>
import {ref, onMounted} from 'vue'
import { useRouter} from 'vue-router'
import {Cropper} from 'vue-advanced-cropper'
import 'vue-advanced-cropper/dist/style.css';


const router = useRouter()
const imageSrc = ref('')
const cropperRef = ref(null)

onMounted(() => {
  // 从 localStorage 取待裁剪图片
  imageSrc.value = localStorage.getItem('pending_qr')

  if (!imageSrc.value) {
    router.back()
  }

})


function cropImage() {
  const cropper = cropperRef.value
  if (!cropper) return
  const { canvas } = cropper.getResult()
  if (canvas) {
    const croppedDataUrl = canvas.toDataURL('image/png')
    localStorage.setItem('cropped_qr', croppedDataUrl)
    localStorage.removeItem('pending_qr')
    router.push('/')
  }
}

function cancelCrop() {
  localStorage.removeItem('pending_qr')
  router.back()
}
</script>

<style scoped>
/* 半透明背景 */
.ios-cropper .vue-advanced-cropper__background {
  filter: brightness(0.4);
}

/* 裁剪框：白色细边 + 圆角 + 蒙层 */
.ios-cropper .vue-advanced-cropper__stencil {
  border: 2px solid rgba(255, 255, 255, 0.9);
  border-radius: 16px;
  box-shadow: 0 0 0 10000px rgba(0, 0, 0, 0.5);
}

/* 去掉四角的控制点 */
.ios-cropper .vue-advanced-cropper__stencil-handler {
  display: none;
}

.cropper-container {
  padding-bottom: 76px; /* 留出底部按钮的高度 + 间距，避免遮挡 */
}

/* 固定底部按钮 */
.cropper-footer {
  position: fixed;
  bottom: 0;
  left: 0;
  width: 100%;
  box-sizing: border-box; /* 新增 */
  display: flex;
  gap: 12px;
  padding: 16px;
  border-top: 1px solid rgba(0, 0, 0, 0.08);
  background: var(--bg-color, #fff);
  z-index: 100;
}

/* 取消按钮 */
.btn-cancel {
  flex: 1;
  height: 44px;
  border-radius: 12px;
  background: rgba(142, 142, 147, 0.12);
  border: 1px solid rgba(0, 0, 0, 0.08);
  color: #1c1c1e;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s ease;
}
.btn-cancel:hover {
  background: rgba(142, 142, 147, 0.18);
}

/* 确认按钮 */
.btn-confirm {
  flex: 1;
  height: 44px;
  border-radius: 12px;
  background: linear-gradient(90deg, #007aff, #0a84ff);
  border: none;
  color: #fff;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  transition: background 0.2s ease;
}
.btn-confirm:hover {
  background: linear-gradient(90deg, #006fe0, #0a78ff);
}

</style>