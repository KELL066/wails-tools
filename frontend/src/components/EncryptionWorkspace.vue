<script setup>
import { ref, computed, watch } from 'vue'
import { Copy, Trash2, Hash, Lock, Key } from 'lucide-vue-next'
import LineEditor from './LineEditor.vue'
import { MD5, SHA1, SHA256, Encrypt, Decrypt, GenerateRSAKeyPair } from '../../wailsjs/go/handler/Encryption'

const props = defineProps({
  activeCategory: String,
  activeFeature: String,
  activeTool: String
})

// ── 状态 ──
const inputText = ref('')
const keyText = ref('')
const output = ref('')
const error = ref('')
const copied = ref(false)

// 哈希算法选择
const hashAlgorithm = ref('MD5') // MD5 | SHA1 | SHA256

// 加解密
const aesEncryptMode = ref('encrypt') // encrypt | decrypt
const aesAlgorithm = ref('AES')       // AES | TripleDES | RC4 | Rabbit

// RSA
const rsaBits = ref(2048)             // 1024 | 2048 | 4096
const rsaPrivateKey = ref('')
const rsaPublicKey = ref('')

const currentLabel = computed(() => props.activeTool || '请选择功能')
const isHash = computed(() => props.activeFeature === 'hash')
const isAes = computed(() => props.activeFeature === 'aes')
const isRsa = computed(() => props.activeFeature === 'rsa')

const showOutput = computed(() => output.value || error.value)

const canProcess = computed(() => {
  if (isAes.value) return inputText.value.trim() && keyText.value.trim()
  return inputText.value.trim()
})

watch(() => props.activeFeature, () => {
  inputText.value = ''
  keyText.value = ''
  output.value = ''
  error.value = ''
  rsaPrivateKey.value = ''
  rsaPublicKey.value = ''
})

// ── 处理 ──
async function process() {
  error.value = ''
  output.value = ''

  try {
    if (isHash.value) await computeHash()
    else if (isAes.value) await runAes()
    else if (isRsa.value) await generateRSA()
  } catch (e) {
    error.value = e.message || String(e)
  }
}

// ── 哈希（调用 Go 后端）──
async function computeHash() {
  const text = inputText.value
  switch (hashAlgorithm.value) {
    case 'MD5':
      output.value = await MD5(text)
      break
    case 'SHA1':
      output.value = `SHA1: ${await SHA1(text)}`
      break
    case 'SHA256':
      output.value = `SHA256: ${await SHA256(text)}`
      break
  }
}

// ── RSA 密钥对生成 ──
async function generateRSA() {
  const result = await GenerateRSAKeyPair(rsaBits.value)
  rsaPrivateKey.value = result.privateKey
  rsaPublicKey.value = result.publicKey
}

// ── 加解密（调用 Go 后端）──
async function runAes() {
  const alg = aesAlgorithm.value
  if (aesEncryptMode.value === 'encrypt') {
    const result = await Encrypt(inputText.value, keyText.value, alg)
    output.value = `${alg} 加密:\n${result}`
  } else {
    const result = await Decrypt(inputText.value, keyText.value, alg)
    output.value = `${alg} 解密:\n${result}`
  }
}

// ── 复制 ──
async function copyOutput() {
  const text = output.value || error.value
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  }
}

async function copyRSA(text) {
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
}

function clear() {
  inputText.value = ''
  keyText.value = ''
  output.value = ''
  error.value = ''
  rsaPrivateKey.value = ''
  rsaPublicKey.value = ''
}

</script>

<template>
  <main class="workspace">
    <!-- 头部 -->
    <div class="workspace-header">
      <span class="workspace-title">{{ currentLabel }}</span>
      <div class="header-actions" v-if="showOutput">
        <button class="btn btn-sm btn-ghost" @click="copyOutput">
          <Copy :size="14" />
          <span>{{ copied ? '已复制' : '复制结果' }}</span>
        </button>
        <button class="btn btn-sm btn-ghost" @click="clear">
          <Trash2 :size="14" />
          <span>清空</span>
        </button>
      </div>
    </div>

    <div class="workspace-body">
      <!-- 参数区 -->
      <div class="params-bar" v-if="props.activeTool != ''">
        <!-- 哈希算法选择 -->
        <template v-if="isHash">
          <span class="params-label">算法</span>
          <label class="radio-item" v-for="alg in ['MD5','SHA1','SHA256']" :key="alg">
            <input type="radio" :value="alg" v-model="hashAlgorithm" />
            <span>{{ alg }}</span>
          </label>
        </template>

        <!-- RSA 模式 -->
        <template v-if="isRsa">
          <span class="params-label">密钥位数</span>
          <label class="radio-item" v-for="b in [1024,2048,4096]" :key="b">
            <input type="radio" :value="b" v-model.number="rsaBits" />
            <span>{{ b }}位</span>
          </label>
        </template>

        <!-- AES 模式切换 -->
        <template v-if="isAes">
          <span class="params-label">加密/解密</span>
          <label class="radio-item">
            <input type="radio" value="encrypt" v-model="aesEncryptMode" />
            <span>加密</span>
          </label>
          <label class="radio-item">
            <input type="radio" value="decrypt" v-model="aesEncryptMode" />
            <span>解密</span>
          </label>

          <span class="params-sep"></span>
          <span class="params-label">算法</span>
          <label class="radio-item" v-for="alg in ['AES','TripleDES','RC4','Rabbit']" :key="alg">
            <input type="radio" :value="alg" v-model="aesAlgorithm" />
            <span>{{ alg }}</span>
          </label>
        </template>
      </div>

      <!-- 输入区 -->
      <div v-if="!isRsa && props.activeTool != ''" class="input-area">
        <LineEditor
          v-model="inputText"
          :placeholder="isAes && aesEncryptMode === 'decrypt' ? '粘贴密文...' : '输入文本...'"
        />
      </div>

      <!-- 密钥 -->
      <div v-if="isAes" class="key-bar">
        <Lock :size="14" class="key-icon" />
        <input
          v-model="keyText"
          class="key-input"
          type="text"
          placeholder="输入密码"
          spellcheck="false"
        />
      </div>

      <!-- 操作栏 -->
      <div class="action-bar" v-if="props.activeTool!=''">
        <button
          class="btn btn-primary"
          :disabled="!isRsa && !canProcess"
          @click="process"
        >
          <Hash v-if="isHash" :size="14" />
          <Key v-else-if="isRsa" :size="14" />
          <Lock v-else :size="14" />
          <span>{{ isRsa ? '生成密钥对' : isAes ? (aesEncryptMode === 'encrypt' ? '加密' : '解密') : '计算哈希' }}</span>
        </button>
        <button v-if="!showOutput" class="btn btn-ghost" @click="clear">
          <Trash2 :size="14" />
          <span>清空</span>
        </button>
      </div>

      <!-- RSA 输出：双面板 -->
      <div v-if="isRsa && (rsaPrivateKey || rsaPublicKey)" class="rsa-output">
        <div class="rsa-panel rsa-pub">
          <div class="rsa-panel-header">
            <Key :size="14" />
            <span>公钥 (PUBLIC KEY)</span>
            <button class="btn btn-xs btn-ghost" @click="copyRSA(rsaPublicKey)">复制</button>
          </div>
          <pre class="rsa-content">{{ rsaPublicKey }}</pre>
        </div>
        <div class="rsa-panel rsa-priv">
          <div class="rsa-panel-header">
            <Key :size="14" />
            <span>私钥 (PRIVATE KEY)</span>
            <button class="btn btn-xs btn-ghost" @click="copyRSA(rsaPrivateKey)">复制</button>
          </div>
          <pre class="rsa-content">{{ rsaPrivateKey }}</pre>
        </div>
      </div>

      <!-- 输出区 -->
      <div v-else-if="showOutput" class="output-section">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else class="output-badge output-badge-ok">
            <Hash v-if="isHash" :size="14" />
            <Lock v-else :size="14" />
            结果
          </span>
        </div>
        <pre class="output-content" :class="{ 'output-error': error }">{{ error || output }}</pre>
      </div>

      <!-- 空状态 -->
      <div v-else class="empty-state">
        <p v-if="isRsa">点击「生成密钥对」创建 RSA 证书</p>
        <p v-else-if="props.activeTool === ''">请选择左侧功能开始使用</p>
        <p v-else>输入文本，点击按钮开始</p>
      </div>
    </div>
  </main>
</template>

<style scoped>
/* ── 参数栏 ── */
.params-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: #fff;
  border-bottom: 1px solid #eee;
  flex-shrink: 0;
}

.params-label {
  font-size: 12px;
  color: #888;
  flex-shrink: 0;
}

.radio-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #555;
  cursor: pointer;
}

.radio-item input[type="radio"] {
  accent-color: #07c160;
}

.params-sep {
  width: 1px;
  height: 18px;
  background: #e0e0e0;
  margin: 0 4px;
}

.params-select {
  padding: 3px 8px;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  font-size: 12px;
  outline: none;
  background: #fff;
}

.checkbox-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #555;
  cursor: pointer;
}

.checkbox-item input[type="checkbox"] {
  accent-color: #07c160;
}

.param-range {
  width: 80px;
  accent-color: #07c160;
}

.param-val {
  font-size: 12px;
  color: #07c160;
  font-weight: 500;
  min-width: 24px;
}

.param-num {
  width: 52px;
  padding: 2px 6px;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  font-size: 12px;
  text-align: center;
  outline: none;
}
.param-num:focus {
  border-color: #07c160;
}

/* ── 密钥栏 ── */
.key-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 16px 12px;
  flex-shrink: 0;
}

.key-icon {
  color: #999;
  flex-shrink: 0;
}

.key-input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  font-size: 13px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  outline: none;
  transition: border-color 0.15s;
}

.key-input:focus {
  border-color: #07c160;
}

.key-input::placeholder {
  color: #bbb;
}

/* ── RSA 输出 ── */
.rsa-output {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px;
  overflow: hidden;
}

.rsa-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 4px rgba(0,0,0,0.08);
}

.rsa-pub {
  flex: 0 0 auto;
  max-height: 200px;
}

.rsa-panel-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid #f0f0f0;
  font-size: 12px;
  color: #666;
}

.rsa-content {
  flex: 1;
  margin: 0;
  padding: 14px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 11px;
  line-height: 1.5;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
  color: #333;
  background: #fafafa;
}

</style>
