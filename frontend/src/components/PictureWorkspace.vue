<script setup>
import { ref, computed, watch } from 'vue'
import { FileImage, Check, RefreshCw, Copy } from 'lucide-vue-next'
import { ConvertToJPG, ConvertToPNG, ConvertToGIF, ConvertToICO, ConvertToBMP, ConvertToSVG, ConvertToWebP, ExportImage, ImageToBase64, Base64ToImage, CompressToSize, CropImage } from '../../wailsjs/go/handler/Picture'

const props = defineProps({
  activeCategory: String,
  activeFeature: String,
  activeTool: String
})

const isDragging = ref(false)
const uploadedImage = ref(null)
const convertedImage = ref(null)
const converting = ref(false)
const showConverted = ref(false)
const fileName = ref('')
const toast = ref('')

// 参数状态
const jpgQuality = ref(90)
const pngLevel = ref(6)
const gifColors = ref('256')
const icoSize = ref(32)
const targetKB = ref(100)

// SVG 转 PNG 状态
const svgText = ref('')
const svgOutWidth = ref(0)
const svgOutHeight = ref(0)

// 裁剪状态
const cropX = ref(0)
const cropY = ref(0)
const cropWidth = ref(100)
const cropHeight = ref(100)
const cropDragging = ref(false)
const cropDragStart = ref({ x: 0, y: 0 })
const cropImageEl = ref(null)
const cropImageNatural = ref({ width: 0, height: 0 })
const cropHandleResizing = ref('')
const cropHandleStart = ref({ x: 0, y: 0, cx: 0, cy: 0, cw: 0, ch: 0 })

// base64 相关状态
const base64Input = ref('')
const base64Error = ref('')
const copied = ref(false)

const currentLabel = computed(() => props.activeTool || '请选择功能')

// 功能类型判断
const isFormatFeature = computed(() => ['to-jpg','to-png','to-gif','to-ico','to-bmp','to-svg','to-webp'].includes(props.activeFeature))
const isSvgToPng = computed(() => props.activeFeature === 'svg-to-png')
const isCrop = computed(() => props.activeFeature === 'crop')
const isToBase64 = computed(() => props.activeFeature === 'to-base64')
const isFromBase64 = computed(() => props.activeFeature === 'from-base64')
const isCompressToSize = computed(() => props.activeFeature === 'compress-to-size')

// to-base64: 从已上传图片实时提取 base64
const rawBase64 = computed(() => {
  if (!uploadedImage.value) return ''
  const idx = uploadedImage.value.indexOf('base64,')
  return idx !== -1 ? uploadedImage.value.slice(idx + 7) : uploadedImage.value
})

const displayImage = computed(() => {
  if (showConverted.value && convertedImage.value) return convertedImage.value
  return uploadedImage.value
})

// 切换功能时还原到初始状态
watch(() => props.activeFeature, () => {
  resetImage()
})

function onDragOver(e) {
  e.preventDefault()
  isDragging.value = true
}
function onDragLeave() {
  isDragging.value = false
}
function onDrop(e) {
  e.preventDefault()
  isDragging.value = false
  const file = e.dataTransfer.files[0]
  if (file && file.type.startsWith('image/')) {
    loadImage(file)
  }
}
function onFileChange(e) {
  const file = e.target.files[0]
  if (file) loadImage(file)
}
function loadImage(file) {
  convertedImage.value = null
  showConverted.value = false
  base64Error.value = ''
  fileName.value = file.name
  const reader = new FileReader()
  reader.onload = (ev) => { uploadedImage.value = ev.target.result }
  reader.readAsDataURL(file)
}

function resetImage() {
  uploadedImage.value = null
  convertedImage.value = null
  showConverted.value = false
  fileName.value = ''
  base64Input.value = ''
  base64Error.value = ''
  copied.value = false
  svgText.value = ''
  svgOutWidth.value = 0
  svgOutHeight.value = 0
  cropX.value = 0
  cropY.value = 0
  cropWidth.value = 100
  cropHeight.value = 100
}

async function applyConversion() {
  if (isToBase64.value) {
    converting.value = true
    try {
      const result = await ImageToBase64(uploadedImage.value)
      convertedImage.value = result
      showConverted.value = true
    } catch (err) {
      alert('转换失败: ' + err)
    } finally {
      converting.value = false
    }
    return
  }

  if (isFromBase64.value) {
    if (!base64Input.value.trim()) return
    converting.value = true
    base64Error.value = ''
    try {
      const result = await Base64ToImage(base64Input.value.trim())
      uploadedImage.value = result
      convertedImage.value = result
      showConverted.value = true
      fileName.value = 'base64-image.png'
    } catch (err) {
      base64Error.value = '无效的 base64 图片数据'
    } finally {
      converting.value = false
    }
    return
  }

  if (isCompressToSize.value) {
    if (!uploadedImage.value) return
    converting.value = true
    try {
      const result = await CompressToSize(uploadedImage.value, targetKB.value)
      convertedImage.value = result
      showConverted.value = true
    } catch (err) {
      alert('压缩失败: ' + err)
    } finally {
      converting.value = false
    }
    return
  }

  // SVG 转 PNG（前端渲染）
  if (isSvgToPng.value) {
    if (!uploadedImage.value) return
    converting.value = true
    try {
      const img = new Image()
      await new Promise((resolve, reject) => {
        img.onload = resolve
        img.onerror = () => reject(new Error('SVG 渲染失败'))
        img.src = uploadedImage.value
      })
      const w = svgOutWidth.value > 0 ? svgOutWidth.value : img.naturalWidth
      const h = svgOutHeight.value > 0 ? svgOutHeight.value : img.naturalHeight
      if (w <= 0 || h <= 0) throw new Error('无法获取 SVG 尺寸，请确认 SVG 文件包含有效的 viewBox 或 width/height 属性')
      const canvas = document.createElement('canvas')
      canvas.width = w
      canvas.height = h
      const ctx = canvas.getContext('2d')
      ctx.drawImage(img, 0, 0, w, h)
      convertedImage.value = canvas.toDataURL('image/png')
      showConverted.value = true
    } catch (err) {
      alert('SVG 转换失败: ' + err.message)
    } finally {
      converting.value = false
    }
    return
  }

  // 裁剪图片
  if (isCrop.value) {
    if (!uploadedImage.value) return
    if (cropWidth.value <= 0 || cropHeight.value <= 0) {
      alert('裁剪宽高必须大于 0')
      return
    }
    converting.value = true
    try {
      const result = await CropImage(uploadedImage.value, cropX.value, cropY.value, cropWidth.value, cropHeight.value)
      convertedImage.value = result
      showConverted.value = true
    } catch (err) {
      alert('裁剪失败: ' + err)
    } finally {
      converting.value = false
    }
    return
  }

  // 格式转换
  if (!uploadedImage.value) return
  converting.value = true
  try {
    let result
    switch (props.activeFeature) {
      case 'to-jpg':
        result = await ConvertToJPG(uploadedImage.value, jpgQuality.value)
        break
      case 'to-png':
        result = await ConvertToPNG(uploadedImage.value)
        break
      case 'to-gif':
        result = await ConvertToGIF(uploadedImage.value)
        break
      case 'to-ico':
        result = await ConvertToICO(uploadedImage.value, icoSize.value)
        break
      case 'to-bmp':
        result = await ConvertToBMP(uploadedImage.value)
        break
      case 'to-svg':
        result = await ConvertToSVG(uploadedImage.value)
        break
      case 'to-webp':
        result = await ConvertToWebP(uploadedImage.value, jpgQuality.value)
        break
      default:
        throw new Error('不支持的功能')
    }
    convertedImage.value = result
    showConverted.value = true
  } catch (err) {
    alert('转换失败: ' + err)
  } finally {
    converting.value = false
  }
}

async function copyBase64() {
  const text = convertedImage.value || rawBase64.value
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  }
  toast.value = '已复制到剪贴板'
  setTimeout(() => { toast.value = '' }, 1500)
}

async function exportImage() {
  const img = convertedImage.value || uploadedImage.value
  if (!img) return

  const extMap = {
    'to-jpg': 'jpg', 'to-png': 'png', 'to-gif': 'gif',
    'to-ico': 'ico', 'to-bmp': 'bmp', 'to-svg': 'svg',
    'to-webp': 'webp', 'to-base64': 'txt', 'from-base64': 'png',
    'compress-to-size': 'jpg', 'svg-to-png': 'png', 'crop': 'png'
  }
  const ext = extMap[props.activeFeature] || 'png'
  const filename = `converted.${ext}`

  if (isToBase64.value) {
    try {
      const text = convertedImage.value || rawBase64.value
      const textB64 = btoa(text)
      await ExportImage('data:text/plain;base64,' + textB64, 'base64.txt')
    } catch (err) {
      alert('导出失败: ' + err)
    }
    return
  }

  try {
    await ExportImage(img, filename)
  } catch (err) {
    alert('导出失败: ' + err)
  }
}

function formatSize(base64) {
  if (!base64) return ''
  const idx = base64.indexOf('base64,')
  const data = idx !== -1 ? base64.slice(idx + 7) : base64
  const bytes = Math.round(data.length * 0.75)
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

const imageInfo = computed(() => {
  const parts = []
  if (uploadedImage.value && !isFromBase64.value) parts.push('原图 ' + formatSize(uploadedImage.value))
  if (convertedImage.value && !isToBase64.value) parts.push('结果 ' + formatSize(convertedImage.value))
  if (convertedImage.value && isToBase64.value) parts.push('Base64 长度 ' + convertedImage.value.length + ' 字符')
  return parts.join('  |  ')
})

// ── 裁剪交互 ──

function getCropImagePos(e) {
  const el = cropImageEl.value
  if (!el) return { x: 0, y: 0 }
  const img = el.querySelector('.crop-source-img')
  if (!img) return { x: 0, y: 0 }
  const rect = img.getBoundingClientRect()
  const scaleX = img.naturalWidth / rect.width
  const scaleY = img.naturalHeight / rect.height
  return {
    x: Math.round((e.clientX - rect.left) * scaleX),
    y: Math.round((e.clientY - rect.top) * scaleY)
  }
}

function clampCrop() {
  const maxW = cropImageNatural.value.width
  const maxH = cropImageNatural.value.height
  cropX.value = Math.max(0, Math.min(cropX.value, maxW - 1))
  cropY.value = Math.max(0, Math.min(cropY.value, maxH - 1))
  cropWidth.value = Math.max(10, Math.min(cropWidth.value, maxW - cropX.value))
  cropHeight.value = Math.max(10, Math.min(cropHeight.value, maxH - cropY.value))
}

function onCropImageLoad(e) {
  cropImageNatural.value = { width: e.target.naturalWidth, height: e.target.naturalHeight }
  cropX.value = 0
  cropY.value = 0
  cropWidth.value = e.target.naturalWidth
  cropHeight.value = e.target.naturalHeight
}

function onCropMouseDown(e) {
  if (e.target !== e.currentTarget) return
  e.preventDefault()
  const pos = getCropImagePos(e)
  cropDragStart.value = pos
  cropDragging.value = true
  cropX.value = Math.max(0, pos.x)
  cropY.value = Math.max(0, pos.y)
  cropWidth.value = 10
  cropHeight.value = 10
}

function onCropMouseMove(e) {
  if (!cropDragging.value) return
  const pos = getCropImagePos(e)

  if (cropHandleResizing.value) {
    const start = cropHandleStart.value
    const dx = pos.x - start.x
    const dy = pos.y - start.y
    switch (cropHandleResizing.value) {
      case 'se':
        cropWidth.value = Math.max(10, start.cw + dx)
        cropHeight.value = Math.max(10, start.ch + dy)
        break
      case 'nw':
        cropX.value = Math.max(0, start.cx + dx)
        cropY.value = Math.max(0, start.cy + dy)
        cropWidth.value = Math.max(10, start.cw - dx)
        cropHeight.value = Math.max(10, start.ch - dy)
        break
      case 'ne':
        cropY.value = Math.max(0, start.cy + dy)
        cropWidth.value = Math.max(10, start.cw + dx)
        cropHeight.value = Math.max(10, start.ch - dy)
        break
      case 'sw':
        cropX.value = Math.max(0, start.cx + dx)
        cropWidth.value = Math.max(10, start.cw - dx)
        cropHeight.value = Math.max(10, start.ch + dy)
        break
      case 'move':
        cropX.value = Math.max(0, Math.min(start.cx + dx, cropImageNatural.value.width - cropWidth.value))
        cropY.value = Math.max(0, Math.min(start.cy + dy, cropImageNatural.value.height - cropHeight.value))
        break
    }
    clampCrop()
  } else {
    // 拖拽新建选区
    const sx = cropDragStart.value.x
    const sy = cropDragStart.value.y
    cropX.value = Math.max(0, Math.min(sx, pos.x))
    cropY.value = Math.max(0, Math.min(sy, pos.y))
    cropWidth.value = Math.max(10, Math.abs(pos.x - sx))
    cropHeight.value = Math.max(10, Math.abs(pos.y - sy))
  }
}

function onCropMouseUp() {
  cropDragging.value = false
  cropHandleResizing.value = ''
}

function onCropOverlayMouseDown(e) {
  const pos = getCropImagePos(e)
  cropHandleStart.value = {
    x: pos.x, y: pos.y,
    cx: cropX.value, cy: cropY.value,
    cw: cropWidth.value, ch: cropHeight.value
  }
  cropHandleResizing.value = 'move'
  cropDragging.value = true
}

function onHandleMouseDown(e, handle) {
  e.stopPropagation()
  const pos = getCropImagePos(e)
  cropHandleStart.value = {
    x: pos.x, y: pos.y,
    cx: cropX.value, cy: cropY.value,
    cw: cropWidth.value, ch: cropHeight.value
  }
  cropHandleResizing.value = handle
  cropDragging.value = true
}

const cropOverlayStyle = computed(() => ({
  width: cropImageNatural.value.width + 'px',
  height: cropImageNatural.value.height + 'px'
}))

const cropBoxStyle = computed(() => ({
  left: cropX.value + 'px',
  top: cropY.value + 'px',
  width: cropWidth.value + 'px',
  height: cropHeight.value + 'px'
}))
</script>

<template>
  <main class="workspace">
    <div class="workspace-header">
      <span class="workspace-title">{{ currentLabel }}</span>
      <div class="header-actions" v-if="uploadedImage || (isFromBase64 && base64Input)">
        <button class="btn btn-ghost" @click="resetImage">重置</button>
        <button
          v-if="isFormatFeature || isCompressToSize || isFromBase64 || isSvgToPng || isCrop"
          class="btn btn-primary"
          :disabled="converting"
          @click="applyConversion"
        >
          {{ converting ? '处理中...' : (isFromBase64 ? '解码' : (isCompressToSize ? '压缩' : (isCrop ? '裁剪' : (isSvgToPng ? '转换' : '应用')))) }}
        </button>
        <button
          v-if="isToBase64 && !convertedImage"
          class="btn btn-primary"
          :disabled="converting"
          @click="applyConversion"
        >
          {{ converting ? '提取中...' : '提取Base64' }}
        </button>
        <button
          v-if="isToBase64 && convertedImage"
          class="btn btn-ghost"
          @click="copyBase64"
        >
          <Copy :size="14" />
          复制
        </button>
        <button class="btn btn-success" :disabled="!convertedImage && !(isToBase64 && rawBase64)" @click="exportImage">导出</button>
      </div>
    </div>

    <div class="workspace-body">
      <!-- from-base64: 文本输入区 -->
      <div class="upload-section" v-if="isFromBase64">
        <div class="base64-input-area">
          <textarea
            v-model="base64Input"
            class="base64-textarea"
            placeholder="在此粘贴 Base64 图片数据（支持 data:image 前缀或纯 Base64）"
            rows="4"
          ></textarea>
          <div class="base64-input-error" v-if="base64Error">{{ base64Error }}</div>
        </div>
      </div>

      <!-- 格式转换 / 压缩 / to-base64：文件选择 + 参数 -->
      <div class="upload-section" v-else-if="props.activeTool != ''">
        <!-- 未选择图片 -->
        <div
          v-if="!uploadedImage"
          class="drop-zone-inline"
          :class="{ dragging: isDragging }"
          @dragover="onDragOver"
          @dragleave="onDragLeave"
          @drop="onDrop"
        >
          <span class="drop-text">拖拽图片到此处，或</span>
          <label class="btn btn-primary btn-sm">
            选择图片
            <input type="file" accept="image/*" hidden @change="onFileChange" />
          </label>
        </div>

        <!-- 已选择图片：文件信息 + 参数 -->
        <div v-else class="file-bar">
          <div class="file-info">
            <FileImage class="file-icon" :size="18" />
            <span class="file-name">{{ fileName }}</span>
            <span class="file-size">{{ formatSize(uploadedImage) }}</span>
          </div>
          <div class="params-inline">
            <!-- to-jpg -->
            <template v-if="activeFeature === 'to-jpg'">
              <label class="param-label-inline">质量</label>
              <input class="param-range-inline" type="range" min="1" max="100" v-model.number="jpgQuality" />
              <span class="param-val">{{ jpgQuality }}</span>
            </template>
            <!-- to-png -->
            <template v-else-if="activeFeature === 'to-png'">
              <label class="param-label-inline">压缩</label>
              <input class="param-range-inline" type="range" min="0" max="9" v-model.number="pngLevel" />
              <span class="param-val">{{ pngLevel }}</span>
            </template>
            <!-- to-gif -->
            <template v-else-if="activeFeature === 'to-gif'">
              <label class="param-label-inline">颜色</label>
              <select class="param-select-inline" v-model="gifColors">
                <option>256</option>
                <option>128</option>
                <option>64</option>
                <option>32</option>
              </select>
            </template>
            <!-- to-svg -->
            <template v-else-if="activeFeature === 'to-svg'">
              <span class="param-tip-inline">转换为 SVG 矢量格式</span>
            </template>
            <!-- to-webp -->
            <template v-else-if="activeFeature === 'to-webp'">
              <label class="param-label-inline">质量</label>
              <input class="param-range-inline" type="range" min="1" max="100" v-model.number="jpgQuality" />
              <span class="param-val">{{ jpgQuality }}</span>
            </template>
            <!-- to-bmp -->
            <template v-else-if="activeFeature === 'to-bmp'">
              <span class="param-tip-inline">BMP 无压缩位图</span>
            </template>
            <!-- to-ico -->
            <template v-else-if="activeFeature === 'to-ico'">
              <label class="param-label-inline">尺寸</label>
              <select class="param-select-inline" v-model.number="icoSize">
                <option :value="16">16×16</option>
                <option :value="32">32×32</option>
                <option :value="48">48×48</option>
                <option :value="64">64×64</option>
                <option :value="128">128×128</option>
                <option :value="256">256×256</option>
              </select>
            </template>
            <!-- compress-to-size -->
            <template v-else-if="activeFeature === 'compress-to-size'">
              <label class="param-label-inline">目标大小</label>
              <input class="param-input-inline" type="number" min="1" max="10240" v-model.number="targetKB" />
              <span class="param-val">KB</span>
            </template>
            <!-- svg-to-png -->
            <template v-else-if="activeFeature === 'svg-to-png'">
              <span class="param-tip-inline">自动使用 SVG 原始尺寸渲染为 PNG</span>
            </template>
            <!-- crop -->
            <template v-else-if="activeFeature === 'crop'">
              <label class="param-label-inline">X</label>
              <input class="param-input-inline crop-num" type="number" min="0" v-model.number="cropX" />
              <label class="param-label-inline">Y</label>
              <input class="param-input-inline crop-num" type="number" min="0" v-model.number="cropY" />
              <label class="param-label-inline">宽</label>
              <input class="param-input-inline crop-num" type="number" min="1" v-model.number="cropWidth" />
              <label class="param-label-inline">高</label>
              <input class="param-input-inline crop-num" type="number" min="1" v-model.number="cropHeight" />
            </template>
          </div>
          <label class="btn btn-ghost btn-sm">
            重新选图
            <input type="file" accept="image/*" hidden @change="onFileChange" />
          </label>
        </div>
      </div>

      <!-- from-base64: 解码结果 -->
      <div class="result-section" v-if="isFromBase64 && uploadedImage">
        <div class="compare-panel single-panel">
          <div class="compare-header">
            解码结果
            <Check v-if="convertedImage" class="compare-badge" :size="14" />
          </div>
          <div class="compare-body">
            <img v-if="uploadedImage" :src="uploadedImage" class="compare-img" />
            <div v-else class="compare-empty">
              <RefreshCw class="empty-icon" :size="28" />
              <span>点击"解码"查看图片</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 裁剪：拖拽选区预览 -->
      <div class="crop-section" v-if="isCrop && uploadedImage">
        <div
          class="crop-container"
          ref="cropImageEl"
          @mousemove="onCropMouseMove"
          @mouseup="onCropMouseUp"
          @mouseleave="onCropMouseUp"
        >
          <img
            :src="uploadedImage"
            class="crop-source-img"
            @load="onCropImageLoad"
            @mousedown="onCropMouseDown"
            draggable="false"
          />
          <div
            class="crop-overlay"
            :style="cropOverlayStyle"
            @mousedown.prevent="onCropOverlayMouseDown"
          >
            <div class="crop-box" :style="cropBoxStyle">
              <div class="crop-handle nw" @mousedown.stop="onHandleMouseDown($event, 'nw')"></div>
              <div class="crop-handle ne" @mousedown.stop="onHandleMouseDown($event, 'ne')"></div>
              <div class="crop-handle sw" @mousedown.stop="onHandleMouseDown($event, 'sw')"></div>
              <div class="crop-handle se" @mousedown.stop="onHandleMouseDown($event, 'se')"></div>
            </div>
          </div>
        </div>
      </div>

      <!-- to-base64: 文本结果 -->
      <div class="base64-result-section" v-if="isToBase64 && uploadedImage">
        <div class="base64-result-header">
          <span>Base64 编码结果</span>
          <span class="base64-result-size">{{ (convertedImage || rawBase64).length }} 字符</span>
        </div>
        <div class="base64-result-body">
          <textarea
            readonly
            class="base64-output"
            :value="convertedImage || rawBase64"
          ></textarea>
        </div>
      </div>

      <!-- 格式转换 / 压缩 / svg-to-png / crop：结果对比 -->
      <div class="result-section" v-if="(isFormatFeature || isCompressToSize || isSvgToPng) && uploadedImage || (isCrop && convertedImage)">
        <!-- 原图 -->
        <div class="compare-panel">
          <div class="compare-header">原图</div>
          <div class="compare-body">
            <img :src="uploadedImage" class="compare-img" />
          </div>
        </div>
        <!-- 转换结果 -->
        <div class="compare-panel">
          <div class="compare-header">
            {{ isCompressToSize ? '压缩结果' : '转换结果' }}
            <Check v-if="convertedImage" class="compare-badge" :size="14" />
          </div>
          <div class="compare-body">
            <img v-if="convertedImage" :src="convertedImage" class="compare-img" />
            <div v-else class="compare-empty">
              <RefreshCw class="empty-icon" :size="28" />
              <span>点击"{{ isCompressToSize ? '压缩' : '应用' }}"开始{{ isCompressToSize ? '压缩' : '转换' }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部工具栏 -->
      <div class="bottom-bar" v-if="uploadedImage || (isFromBase64 && base64Input)">
        <button class="btn btn-ghost" @click="resetImage">清除</button>
        <div class="image-info">
          <span>{{ imageInfo }}</span>
        </div>
      </div>

      <!-- toast -->
      <div class="toast" v-if="toast">{{ toast }}</div>

      <div class="empty-state" v-if="!uploadedImage && !(isFromBase64 && base64Input)">
        <div class="empty-hint">
          <p v-if="props.activeTool === ''">请选择左侧功能开始使用</p>
        </div>
      </div>
    </div>
  </main>
</template>

<style scoped>
/* ===== 上方：文件选择区 ===== */
.upload-section {
  background: #fff;
  border-bottom: 1px solid #e8e8e8;
  flex-shrink: 0;
}

.drop-zone-inline {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 14px 20px;
  border: 2px dashed #d0d0d0;
  margin: 8px 12px;
  border-radius: 8px;
  transition: border-color 0.2s, background 0.2s;
}

.drop-zone-inline.dragging {
  border-color: #07c160;
  background: #f0faf4;
}

.drop-text {
  font-size: 13px;
  color: #888;
}

.file-bar {
  display: flex;
  align-items: center;
  padding: 8px 20px;
  gap: 16px;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
}

.file-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  color: #999;
}

.file-name {
  font-size: 13px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-size {
  font-size: 12px;
  color: #999;
  flex-shrink: 0;
}

.params-inline {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.param-label-inline {
  font-size: 12px;
  color: #666;
  flex-shrink: 0;
}

.param-range-inline {
  width: 80px;
  accent-color: #07c160;
}

.param-input-inline {
  width: 80px;
  padding: 3px 6px;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  font-size: 12px;
  outline: none;
}

.param-val {
  font-size: 12px;
  color: #07c160;
  font-weight: 500;
  min-width: 24px;
}

.param-select-inline {
  padding: 3px 6px;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  font-size: 12px;
  outline: none;
  background: #fff;
}

.param-tip-inline {
  font-size: 12px;
  color: #aaa;
}

/* ===== from-base64 输入区 ===== */
.base64-input-area {
  padding: 10px 16px;
}

.base64-textarea {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  font-size: 13px;
  font-family: monospace;
  resize: vertical;
  outline: none;
  color: #333;
  background: #fafafa;
}

.base64-textarea:focus {
  border-color: #07c160;
  background: #fff;
}

.base64-input-error {
  color: #e74c3c;
  font-size: 12px;
  margin-top: 6px;
}

/* ===== to-base64 结果区 ===== */
.base64-result-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 12px;
  overflow: hidden;
}

.base64-result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 4px 8px;
  font-size: 12px;
  color: #666;
}

.base64-result-size {
  color: #07c160;
  font-weight: 500;
}

.base64-result-body {
  flex: 1;
  overflow: hidden;
}

.base64-output {
  width: 100%;
  height: 100%;
  padding: 12px;
  border: 1px solid #e8e8e8;
  border-radius: 8px;
  font-family: monospace;
  font-size: 12px;
  resize: none;
  outline: none;
  background: #fafafa;
  color: #333;
  word-break: break-all;
}

/* ===== 下方：结果对比区 ===== */
.result-section {
  flex: 1;
  display: flex;
  gap: 12px;
  padding: 12px;
  overflow: hidden;
}

.compare-panel {
  flex: 1;
  background: #fff;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: 0 1px 4px rgba(0,0,0,0.08);
}

.compare-panel.single-panel {
  max-width: 100%;
}

.compare-header {
  padding: 10px 14px;
  font-size: 12px;
  color: #666;
  border-bottom: 1px solid #f0f0f0;
  display: flex;
  align-items: center;
  gap: 6px;
}

.compare-badge {
  width: 14px;
  height: 14px;
  color: #07c160;
  flex-shrink: 0;
}

.compare-body {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: #f8f8f8;
  background-image: linear-gradient(45deg, #e8e8e8 25%, transparent 25%),
    linear-gradient(-45deg, #e8e8e8 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #e8e8e8 75%),
    linear-gradient(-45deg, transparent 75%, #e8e8e8 75%);
  background-size: 16px 16px;
  background-position: 0 0, 0 8px, 8px -8px, -8px 0px;
}

.compare-img {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
}

.compare-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #bbb;
  font-size: 13px;
}

.empty-icon {
  width: 28px;
  height: 28px;
  color: #ccc;
}

/* ===== 底部工具栏 ===== */
.bottom-bar {
  height: 40px;
  background: #fff;
  border-top: 1px solid #e8e8e8;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  flex-shrink: 0;
}

.image-info {
  font-size: 12px;
  color: #999;
}

/* ===== Toast ===== */
.toast {
  position: fixed;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0,0,0,0.75);
  color: #fff;
  padding: 8px 20px;
  border-radius: 6px;
  font-size: 13px;
  z-index: 100;
}

.btn-success {
  background: #1aad19;
  color: #fff;
}

/* ===== 裁剪样式 ===== */
.crop-section {
  flex: 1;
  display: flex;
  overflow: hidden;
  background: #f0f0f0;
}

.crop-container {
  flex: 1;
  position: relative;
  overflow: auto;
  display: flex;
  align-items: flex-start;
  justify-content: flex-start;
}

.crop-source-img {
  display: block;
  user-select: none;
  -webkit-user-drag: none;
}

.crop-overlay {
  position: absolute;
  top: 0;
  left: 0;
  pointer-events: none;
  box-shadow: 0 0 0 9999px rgba(0, 0, 0, 0.5);
}

.crop-box {
  position: absolute;
  box-shadow: 0 0 0 2px #07c160, inset 0 0 0 1px rgba(7, 193, 96, 0.3);
  pointer-events: auto;
  cursor: move;
}

.crop-handle {
  position: absolute;
  width: 12px;
  height: 12px;
  background: #fff;
  border: 2px solid #07c160;
  border-radius: 2px;
}

.crop-handle.nw { top: -6px; left: -6px; cursor: nw-resize; }
.crop-handle.ne { top: -6px; right: -6px; cursor: ne-resize; }
.crop-handle.sw { bottom: -6px; left: -6px; cursor: sw-resize; }
.crop-handle.se { bottom: -6px; right: -6px; cursor: se-resize; }

/* ===== 裁剪参数紧凑输入框 ===== */
.crop-num {
  width: 56px;
}
</style>
