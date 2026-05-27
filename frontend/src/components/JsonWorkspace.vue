<script setup>
import { ref, computed, watch } from 'vue'
import { Copy, Trash2, Play, CheckCircle2 } from 'lucide-vue-next'
import LineEditor from './LineEditor.vue'
import yaml from 'js-yaml'
import * as toml from 'smol-toml'

const props = defineProps({
  activeCategory: String,
  activeFeature: String,
  activeTool: String
})

// ── 输入状态 ──
const inputText = ref('')
const inputTextB = ref('')
const output = ref('')
const error = ref('')
const processing = ref(false)
const copied = ref(false)

const currentLabel = computed(() => props.activeTool || '请选择功能')
const isDiff = computed(() => props.activeFeature === 'json-diff')
const isValidator = computed(() => props.activeFeature === 'json-validator')
const isGoStruct = computed(() => props.activeFeature === 'json-to-go')

const showOutput = computed(() =>
  output.value || error.value
)

const inputPlaceholder = computed(() => {
  if (isGoStruct.value) {
    return '{\n  "name": "Alice",\n  "age": 30,\n  "items": [{"id": 1}]\n}'
  }
  return '粘贴 JSON 文本...'
})

// ── 切换功能时重置 ──
watch(() => props.activeFeature, () => {
  inputText.value = ''
  inputTextB.value = ''
  output.value = ''
  error.value = ''
  copied.value = false
})

// ── 核心处理 ──
function process() {
  error.value = ''
  output.value = ''
  processing.value = true

  try {
    switch (props.activeFeature) {
      case 'json-formatter': return formatJson()
      case 'json-minifier': return minifyJson()
      case 'json-validator': return validateJson()
      case 'json-diff': return diffJson()
      case 'json-to-xml': return jsonToXml()
      case 'xml-to-json': return xmlToJson()
      case 'json-to-go': return jsonToGo()
      case 'json-to-yaml': return jsonToYaml()
      case 'json-to-toml': return jsonToToml()
      case 'yaml-to-toml': return yamlToToml()
      case 'toml-to-yaml': return tomlToYaml()
      default:
        error.value = '未知功能'
    }
  } catch (e) {
    error.value = e.message || String(e)
  } finally {
    processing.value = false
  }
}

function clear() {
  inputText.value = ''
  inputTextB.value = ''
  output.value = ''
  error.value = ''
}

async function copyOutput() {
  const text = output.value || error.value
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch {
    // fallback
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

// ── JSON 格式化 ──
function formatJson() {
  const obj = JSON.parse(inputText.value)
  output.value = JSON.stringify(obj, null, 2)
}

// ── JSON 压缩 ──
function minifyJson() {
  const obj = JSON.parse(inputText.value)
  output.value = JSON.stringify(obj)
}

// ── JSON 校验 ──
function validateJson() {
  if (!inputText.value.trim()) {
    error.value = '请输入 JSON 文本'
    return
  }
  const err = scanJsonError(inputText.value)
  if (err) {
    const lines = inputText.value.split('\n')
    const errLine = lines[err.line - 1] || ''
    const col = Math.min(err.col, errLine.length + 1)
    const marker = ' '.repeat(Math.max(0, col - 1)) + '^'
    error.value = `JSON 语法错误（第 ${err.line} 行，第 ${col} 列）\n\n${errLine}\n${marker}\n\n${err.msg}`
    return
  }
  output.value = '✓ JSON 格式正确'
}

// 自写 JSON 语法扫描器，返回首个错误的 {line, col, msg}，无错误返回 null
function scanJsonError(text) {
  let i = 0, line = 1, col = 1
  const stack = [] // 'object' | 'array'
  let expect = 'value' // 'value' | 'key' | 'colon' | 'comma'

  function err(msg) { return { line, col, msg } }

  function skipWs() {
    while (i < text.length) {
      const ch = text[i]
      if (ch === ' ' || ch === '\t' || ch === '\r') { i++; col++ }
      else if (ch === '\n') { i++; line++; col = 1 }
      else break
    }
  }

  function parseString() {
    if (i >= text.length || text[i] !== '"') return err('缺少开头的双引号')
    i++; col++
    while (i < text.length) {
      const ch = text[i]
      if (ch === '\\') {
        i++; col++
        if (i >= text.length) return err('字符串未闭合')
        i++; col++
      } else if (ch === '"') {
        i++; col++; return null // 字符串结束
      } else if (ch === '\n' || ch === '\r') {
        return err('字符串中不允许换行，是否用了单引号？')
      } else {
        i++; col++
      }
    }
    return err('字符串未闭合')
  }

  function parseLiteral(word, type) {
    for (let j = 0; j < word.length; j++) {
      if (i + j >= text.length || text[i + j] !== word[j]) {
        return err(`无效值，期望 ${type}`)
      }
    }
    i += word.length; col += word.length
    return null
  }

  function parseNumber() {
    const start = i
    if (text[i] === '-') { i++; col++ }
    if (i >= text.length) return err('数字不完整')
    if (text[i] === '0') { i++; col++ }
    else if (text[i] >= '1' && text[i] <= '9') {
      while (i < text.length && text[i] >= '0' && text[i] <= '9') { i++; col++ }
    } else {
      return err('数字格式错误')
    }
    if (text[i] === '.') {
      i++; col++
      if (i >= text.length || text[i] < '0' || text[i] > '9') return err('小数部分不完整')
      while (i < text.length && text[i] >= '0' && text[i] <= '9') { i++; col++ }
    }
    if (text[i] === 'e' || text[i] === 'E') {
      i++; col++
      if (text[i] === '+' || text[i] === '-') { i++; col++ }
      if (i >= text.length || text[i] < '0' || text[i] > '9') return err('指数部分不完整')
      while (i < text.length && text[i] >= '0' && text[i] <= '9') { i++; col++ }
    }
    return null
  }

  function parseValue() {
    skipWs()
    if (i >= text.length) {
      return stack.length > 0 ? err('未闭合的 ' + (stack[stack.length-1] === 'object' ? '}' : ']')) : err('JSON 不完整')
    }
    const ch = text[i]
    if (ch === '"') return parseString() || null
    if (ch === '{') {
      i++; col++; stack.push('object'); expect = 'key'
      return parseObject()
    }
    if (ch === '[') {
      i++; col++; stack.push('array'); expect = 'value'
      return parseArray()
    }
    if (ch === 't') return parseLiteral('true', 'true')
    if (ch === 'f') return parseLiteral('false', 'false')
    if (ch === 'n') return parseLiteral('null', 'null')
    if (ch === '-' || (ch >= '0' && ch <= '9')) return parseNumber()
    if (ch === "'") return err('JSON 必须用双引号，不是单引号')
    return err(`非法的字符 '${ch}'`)
  }

  function parseObject() {
    skipWs()
    if (i >= text.length) return err('未闭合的 }')
    if (text[i] === '}') {
      if (expect === 'key') return err('多余的尾随逗号')
      i++; col++; stack.pop()
      return null
    }
    if (expect === 'comma') return err("缺少逗号 ','")
    if (expect === 'key') {
      if (text[i] !== '"') return err('属性名必须用双引号包裹')
      const keyErr = parseString()
      if (keyErr) return keyErr
      skipWs()
      if (i >= text.length || text[i] !== ':') return err("缺少冒号 ':'")
      i++; col++
      expect = 'value'
    }
    const valErr = parseValue()
    if (valErr) return valErr
    skipWs()
    if (i < text.length && text[i] === ',') {
      i++; col++; expect = 'key'
      return parseObject()
    }
    if (i < text.length && text[i] === '}') {
      i++; col++; stack.pop()
      return null
    }
    return err("期望 ',' 或 '}'")
  }

  function parseArray() {
    skipWs()
    if (i >= text.length) return err('未闭合的 ]')
    if (text[i] === ']') {
      if (expect === 'value') return err('多余的尾随逗号')
      i++; col++; stack.pop()
      return null
    }
    if (expect === 'comma') return err("缺少逗号 ','")
    const valErr = parseValue()
    if (valErr) return valErr
    skipWs()
    if (i < text.length && text[i] === ',') {
      i++; col++; expect = 'value'
      return parseArray()
    }
    if (i < text.length && text[i] === ']') {
      i++; col++; stack.pop()
      return null
    }
    return err("期望 ',' 或 ']'")
  }

  const rootErr = parseValue()
  if (rootErr) return rootErr
  skipWs()
  if (i < text.length) {
    const ch = text[i]
    if (ch === ',') return err('多余的逗号')
    if (ch === '}' || ch === ']') return err('多余的 ' + ch)
    return err(`多余的字符 '${ch}'`)
  }
  return null
}

// ── JSON Diff ──
function diffJson() {
  if (!inputText.value.trim() || !inputTextB.value.trim()) {
    error.value = '请填写左右两侧的 JSON 文本'
    return
  }
  // 先分别格式化再逐行对比
  let linesA, linesB
  try {
    const a = JSON.parse(inputText.value)
    linesA = JSON.stringify(a, null, 2).split('\n')
  } catch {
    linesA = inputText.value.split('\n')
  }
  try {
    const b = JSON.parse(inputTextB.value)
    linesB = JSON.stringify(b, null, 2).split('\n')
  } catch {
    linesB = inputTextB.value.split('\n')
  }

  const maxLen = Math.max(linesA.length, linesB.length)
  let added = 0, removed = 0

  // 简单行级对比
  for (let i = 0; i < maxLen; i++) {
    const a = linesA[i] || ''
    const b = linesB[i] || ''
    if (a === b) continue
    if (a && !b) removed++
    else if (!a && b) added++
    else { removed++; added++ }
  }

  if (added === 0 && removed === 0) {
    output.value = '两个 JSON 完全相同'
  } else {
    output.value = `差异统计：${added} 行新增，${removed} 行删除`

    // 附加具体差异
    let detail = ''
    for (let i = 0; i < maxLen; i++) {
      const a = (linesA[i] || '').trim()
      const b = (linesB[i] || '').trim()
      if (a !== b) {
        if (a) detail += `- ${linesA[i]}\n`
        if (b) detail += `+ ${linesB[i]}\n`
      }
    }
    if (detail) output.value += '\n\n--- 差异详情 ---\n' + detail
  }
}

// ── JSON → XML ──
let _xmlParser = null
let _xmlBuilder = null

async function ensureXmlModules() {
  if (!_xmlParser || !_xmlBuilder) {
    const mod = await import('fast-xml-parser')
    _xmlParser = new mod.XMLParser({ ignoreAttributes: false })
    _xmlBuilder = new mod.XMLBuilder({ format: true, ignoreAttributes: false })
  }
}

function getXmlParser() {
  if (!_xmlParser) throw new Error('XML 模块未加载')
  return _xmlParser
}

function getXmlBuilder() {
  if (!_xmlBuilder) throw new Error('XML 模块未加载')
  return _xmlBuilder
}

async function jsonToXml() {
  await ensureXmlModules()
  const obj = JSON.parse(inputText.value)
  const wrapper = wrapJsonForXml(obj)
  output.value = getXmlBuilder().build(wrapper)
}

// ── XML → JSON ──
async function xmlToJson() {
  await ensureXmlModules()
  if (!inputText.value.trim()) throw new Error('请输入 XML 文本')
  const result = getXmlParser().parse(inputText.value)
  const unwrapped = unwrapXmlJson(result)
  output.value = JSON.stringify(unwrapped, null, 2)
}

function wrapJsonForXml(obj) {
  // 如果已经是 { root: ... } 结构直接用，否则包装
  const keys = Object.keys(obj)
  if (keys.length === 1 && typeof obj[keys[0]] === 'object') return obj
  return { root: obj }
}

function unwrapXmlJson(obj) {
  const keys = Object.keys(obj)
  if (keys.length === 1) {
    const val = obj[keys[0]]
    if (typeof val === 'object' && !Array.isArray(val)) return val
  }
  return obj
}

// ── JSON → YAML ──
function jsonToYaml() {
  const obj = JSON.parse(inputText.value)
  output.value = yaml.dump(obj, { indent: 2, lineWidth: -1 })
}

// ── JSON → TOML ──
function jsonToToml() {
  const obj = JSON.parse(inputText.value)
  output.value = toml.stringify(obj)
}

// ── YAML → TOML ──
function yamlToToml() {
  const obj = yaml.load(inputText.value)
  output.value = toml.stringify(obj)
}

// ── TOML → YAML ──
function tomlToYaml() {
  const obj = toml.parse(inputText.value)
  output.value = yaml.dump(obj, { indent: 2, lineWidth: -1 })
}

// ── JSON → Go 结构体 ──
function jsonToGo() {
  const obj = JSON.parse(inputText.value)
  const subStructs = []
  const main = buildGoStruct(obj, 'AutoGenerated', '', subStructs)
  output.value = main + '\n' + subStructs.join('')
}

function buildGoStruct(obj, name, indent, subStructs) {
  if (obj === null || obj === undefined) return 'interface{}'
  if (typeof obj !== 'object' || obj === null) return goTypeOf(obj)

  if (Array.isArray(obj)) {
    if (obj.length === 0) return '[]interface{}'
    // 合并数组中所有对象的 key，生成一个覆盖所有字段的结构体
    const merged = {}
    for (const item of obj) {
      if (item && typeof item === 'object' && !Array.isArray(item)) {
        Object.assign(merged, item)
      }
    }
    if (Object.keys(merged).length > 0) {
      const itemName = name + 'Item'
      const itemStruct = buildGoStruct(merged, itemName, indent, subStructs)
      subStructs.push(itemStruct)
      return '[]' + toPascalCase(itemName)
    }
    return '[]' + goTypeOf(obj[0] || null)
  }

  let structDef = ''
  structDef += `${indent}type ${toPascalCase(name)} struct {\n`

  for (const [key, val] of Object.entries(obj)) {
    const fieldName = toPascalCase(key)
    const jsonTag = key

    if (Array.isArray(val)) {
      if (val.length > 0 && val[0] !== null && typeof val[0] === 'object' && !Array.isArray(val[0])) {
        const subName = name + toPascalCase(key)
        // 收集子结构体（只需生成一次，去重用）
        const existing = subStructs.find(s => s.includes(`type ${toPascalCase(subName)} struct`))
        if (!existing) {
          const merged = {}
          for (const item of val) {
            if (item && typeof item === 'object' && !Array.isArray(item)) {
              Object.assign(merged, item)
            }
          }
          const subDef = buildGoStruct(merged, subName, '', subStructs)
          subStructs.push(subDef)
        }
        structDef += `${indent}\t${fieldName} []${toPascalCase(subName)} \`json:"${jsonTag}"\`\n`
      } else {
        const itemType = val.length > 0 ? goTypeOf(val[0]) : 'interface{}'
        structDef += `${indent}\t${fieldName} []${itemType} \`json:"${jsonTag}"\`\n`
      }
    } else if (val !== null && typeof val === 'object') {
      const subName = name + toPascalCase(key)
      const existing = subStructs.find(s => s.includes(`type ${toPascalCase(subName)} struct`))
      if (!existing) {
        const subDef = buildGoStruct(val, subName, '', subStructs)
        subStructs.push(subDef)
      }
      structDef += `${indent}\t${fieldName} ${toPascalCase(subName)} \`json:"${jsonTag}"\`\n`
    } else {
      structDef += `${indent}\t${fieldName} ${goTypeOf(val)} \`json:"${jsonTag}"\`\n`
    }
  }
  structDef += `${indent}}\n`
  return structDef
}

function goTypeOf(val) {
  if (val === null || val === undefined) return 'interface{}'
  const t = typeof val
  if (t === 'number') return Number.isInteger(val) ? 'int64' : 'float64'
  if (t === 'boolean') return 'bool'
  if (t === 'string') return 'string'
  return 'interface{}'
}

function toPascalCase(str) {
  return str
    .replace(/[^a-zA-Z0-9_\u4e00-\u9fff]/g, '_')
    .split(/[_-]+/)
    .filter(Boolean)
    .map(w => w.charAt(0).toUpperCase() + w.slice(1))
    .join('')
}
</script>

<template>
  <main class="workspace">
    <!-- ── 头部 ── -->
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

    <!-- ── 主体 ── -->
    <div class="workspace-body">
      <!-- Diff 模式：双面板输入 -->
      <div v-if="isDiff" class="diff-input-section">
        <div class="diff-input-panel">
          <div class="panel-label">JSON A（原始）</div>
          <LineEditor
            v-model="inputText"
            placeholder='{"name": "Alice", "age": 30}'
          />
        </div>
        <div class="diff-input-panel">
          <div class="panel-label">JSON B（对比）</div>
          <LineEditor
            v-model="inputTextB"
            placeholder='{"name": "Alice", "age": 31}'
          />
        </div>
      </div>

      <!-- 单面板输入 -->
      <div v-else-if="props.activeTool != ''" class="single-input-section">
        <LineEditor
          v-model="inputText"
          :placeholder="inputPlaceholder"
        />
      </div>

      <!-- 操作栏 -->
      <div class="action-bar" v-if="props.activeTool != ''">
        <button
          class="btn btn-primary"
          :disabled="!inputText.trim() && !(isDiff && inputTextB.trim())"
          @click="process"
        >
          <Play :size="14" />
          <span>{{ processing ? '处理中...' : '应用' }}</span>
        </button>
        <button v-if="!showOutput" class="btn btn-ghost" @click="clear">
          <Trash2 :size="14" />
          <span>清空</span>
        </button>
      </div>

      <!-- 输出区 -->
      <div v-if="showOutput" class="output-section">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else-if="isValidator" class="output-badge output-badge-ok">
            <CheckCircle2 :size="14" />
            正确
          </span>
          <span v-else class="output-badge output-badge-ok">结果</span>
        </div>
        <pre class="output-content" :class="{ 'output-error': error }">{{ error || output }}</pre>
      </div>

      <!-- 空状态 -->
      <div v-else class="empty-state">
        <div class="empty-hint">
          <slot name="empty">
            <p v-if="props.activeTool != ''">在输入框中粘贴 JSON 文本，点击「应用」开始处理</p>
            <p v-else>请选择左侧功能开始使用</p>
          </slot>
        </div>
      </div>
      
    </div>
  </main>
</template>

<style scoped>
.single-input-section {
  flex-shrink: 0;
  padding: 12px;
  display: flex;
  flex-direction: column;
}
.single-input-section .line-editor {
  min-height: 240px;
}

.diff-input-section {
  display: flex;
  gap: 12px;
  padding: 12px;
  flex-shrink: 0;
  height: 50%;
}

.diff-input-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.panel-label {
  font-size: 12px;
  color: #888;
  margin-bottom: 6px;
  padding-left: 2px;
}
</style>
