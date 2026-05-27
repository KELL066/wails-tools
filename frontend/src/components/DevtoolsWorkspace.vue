<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { Copy, Trash2, Play, CheckCircle2, RefreshCw, Download } from 'lucide-vue-next'
import LineEditor from './LineEditor.vue'
import QRCode from 'qrcode'
import * as Devtools from '../../wailsjs/go/handler/Devtools'

const props = defineProps({
  activeCategory: String,
  activeFeature: String,
  activeTool: String
})

// ── 通用状态 ──
const inputText = ref('')
const inputTextB = ref('')   // 正则测试的测试文本 / 进制转换的源值
const output = ref('')
const error = ref('')
const copied = ref(false)

// ── 时间戳 ──
const tsMode = ref('ts2date') // ts2date | date2ts

// ── Base64 / URL / HTML 实体 ──
const encodeMode = ref('encode') // encode | decode

// ── 随机字符串 ──
const randLen = ref(16)
const randUpper = ref(true)
const randLower = ref(true)
const randNumber = ref(true)
const randSpecial = ref(false)

// ── 颜色转换 ──
const colorFormat = ref('hex') // hex | rgb | hsl

// ── 进制转换 ──
const numFrom = ref(10)   // 源进制
const numTo = ref(16)     // 目标进制

// ── 正则测试 ──
const regexPattern = ref('')
const regexFlags = ref('g')
const regexMatches = ref([])

// ── 文本统计 ──
const textStats = ref(null)

// ── 二维码 ──
const qrSvgContent = ref('')
const qrMargin = ref(2)
const qrSize = ref(320)
const qrFgColor = ref('#000000')
const qrBgColor = ref('#ffffff')
const qrErrorLevel = ref('M')

// ── JWT 解析 ──
const jwtHeader = ref(null)
const jwtPayload = ref(null)

// ── 文本比较 ──
const diffInputA = ref('')
const diffInputB = ref('')
const diffResult = ref([])

// ── Crontab 表达式 ──
const cronMinute = ref('*')
const cronHour = ref('*')
const cronDay = ref('*')
const cronMonth = ref('*')
const cronWeekday = ref('*')

// ── 日期计算 ──
const dateCalcDays = ref(0)
const dateCalcOp = ref('add') // add | subtract

// ── Git备忘录参数 ──
const gitRepoUrl = ref('')
const gitBranch = ref('')
const toast = ref('')

// ── Git备忘录数据 ──
const gitRepoCommands = [
  { cmd: 'git init', desc: '初始化仓库' },
  { cmd: 'git clone <url>', desc: '克隆远程仓库' },
  { cmd: 'git remote add origin <url>', desc: '关联远程仓库' },
  { cmd: 'git remote -v', desc: '查看远程仓库地址' },
  { cmd: 'git remote set-url origin <url>', desc: '修改远程仓库地址' },
]
const gitBranchCommands = [
  { cmd: 'git branch', desc: '查看本地分支' },
  { cmd: 'git branch -a', desc: '查看所有分支（含远程）' },
  { cmd: 'git branch <name>', desc: '创建分支' },
  { cmd: 'git checkout <branch>', desc: '切换分支' },
  { cmd: 'git checkout -b <name>', desc: '创建并切换分支' },
  { cmd: 'git merge <branch>', desc: '合并分支到当前分支' },
  { cmd: 'git branch -d <name>', desc: '删除本地分支' },
  { cmd: 'git push origin --delete <name>', desc: '删除远程分支' },
  { cmd: 'git push -u origin <branch>', desc: '推送分支并设置上游' },
]
const gitCommitCommands = [
  { cmd: 'git status', desc: '查看工作区状态' },
  { cmd: 'git add <file>', desc: '添加文件到暂存区' },
  { cmd: 'git add .', desc: '添加所有变更到暂存区' },
  { cmd: 'git commit -m "msg"', desc: '提交暂存区变更' },
  { cmd: 'git commit -am "msg"', desc: '添加所有追踪文件并提交' },
  { cmd: 'git log --oneline -20', desc: '查看最近 20 条提交' },
  { cmd: 'git log --graph --oneline', desc: '图形化查看提交历史' },
  { cmd: 'git diff', desc: '查看工作区变更' },
  { cmd: 'git diff --staged', desc: '查看暂存区变更' },
  { cmd: 'git show <commit>', desc: '查看某次提交详情' },
]
const gitUndoCommands = [
  { cmd: 'git checkout -- <file>', desc: '撤销工作区文件修改' },
  { cmd: 'git reset HEAD <file>', desc: '撤销暂存区文件' },
  { cmd: 'git reset --soft HEAD~1', desc: '撤销最近一次提交（保留变更）' },
  { cmd: 'git reset --hard HEAD~1', desc: '撤销最近一次提交（丢弃变更）' },
  { cmd: 'git revert <commit>', desc: '创建反向提交来撤销' },
  { cmd: 'git stash', desc: '暂存当前工作区变更' },
  { cmd: 'git stash pop', desc: '恢复最近一次暂存' },
  { cmd: 'git stash list', desc: '查看暂存列表' },
  { cmd: 'git clean -fd', desc: '删除未追踪的文件和目录' },
]
const gitTagStashCommands = [
  { cmd: 'git tag', desc: '查看所有标签' },
  { cmd: 'git tag v1.0.0', desc: '创建轻量标签' },
  { cmd: 'git tag -a v1.0.0 -m "msg"', desc: '创建附注标签' },
  { cmd: 'git push origin --tags', desc: '推送所有标签到远程' },
  { cmd: 'git tag -d v1.0.0', desc: '删除本地标签' },
  { cmd: 'git pull origin <branch>', desc: '拉取远程分支并合并' },
  { cmd: 'git fetch origin', desc: '获取远程更新（不合并）' },
  { cmd: 'git rebase <branch>', desc: '变基到目标分支' },
  { cmd: 'git cherry-pick <commit>', desc: '摘取某次提交到当前分支' },
]

// ── Git 命令自动补全 ──
const gitRepoName = computed(() => {
  const url = gitRepoUrl.value.trim()
  if (!url) return ''
  // 从 URL 提取仓库名: git@github.com:user/repo.git → repo
  const match = url.match(/[/:]([^/]+?)(?:\.git)?$/)
  return match ? match[1] : ''
})

function fillGitCmd(cmd) {
  const repo = gitRepoUrl.value.trim()
  const branch = gitBranch.value.trim()
  const name = gitRepoName.value
  let result = cmd
  if (repo) result = result.replace(/<url>/g, repo)
  if (branch) {
    result = result.replace(/<branch>/g, branch)
    result = result.replace(/<name>/g, branch)
  }
  return result
}

const gitRepoFilled = computed(() => gitRepoCommands.map(item => ({ ...item, cmd: fillGitCmd(item.cmd) })))
const gitBranchFilled = computed(() => gitBranchCommands.map(item => ({ ...item, cmd: fillGitCmd(item.cmd) })))
const gitCommitFilled = computed(() => gitCommitCommands.map(item => ({ ...item, cmd: fillGitCmd(item.cmd) })))
const gitUndoFilled = computed(() => gitUndoCommands.map(item => ({ ...item, cmd: fillGitCmd(item.cmd) })))
const gitTagStashFilled = computed(() => gitTagStashCommands.map(item => ({ ...item, cmd: fillGitCmd(item.cmd) })))

// ── 计算属性 ──
const currentLabel = computed(() => props.activeTool || '请选择功能')
const isRegexTest = computed(() => props.activeFeature === 'regex-test')
const isUuidGen = computed(() => props.activeFeature === 'uuid-gen')
const isRandomStr = computed(() => props.activeFeature === 'random-string')
const isTextStats = computed(() => props.activeFeature === 'text-stats')
const isNumberBase = computed(() => props.activeFeature === 'number-base')
const isColorConvert = computed(() => props.activeFeature === 'color-convert')
const isJwtParser = computed(() => props.activeFeature === 'jwt-parser')
const isQrCode = computed(() => props.activeFeature === 'qr-code')
const isTextDiff = computed(() => props.activeFeature === 'text-diff')
const isCronGen = computed(() => props.activeFeature === 'cron-gen')
const isGitCheatsheet = computed(() => props.activeFeature === 'git-cheatsheet')

const showOutput = computed(() => output.value || error.value || regexMatches.value.length > 0 || textStats.value || jwtHeader.value || qrSvgContent.value || diffResult.value.length > 0)
const showParams = computed(() => ['uuid-gen', 'random-string', 'cron-gen', 'git-cheatsheet'].includes(props.activeFeature))

const canProcess = computed(() => {
  if (isRegexTest.value) return regexPattern.value.trim()
  if (isTextDiff.value) return diffInputA.value.trim() || diffInputB.value.trim()
  if (showParams.value) return true
  return inputText.value.trim()
})

// ── 切换功能时重置 ──
watch(() => props.activeFeature, () => {
  inputText.value = ''
  inputTextB.value = ''
  output.value = ''
  error.value = ''
  copied.value = false
  encodeMode.value = 'encode'
  tsMode.value = 'ts2date'
  colorFormat.value = 'hex'
  numFrom.value = 10
  numTo.value = 16
  regexMatches.value = []
  textStats.value = null
  regexPattern.value = ''
  regexFlags.value = 'g'
  jwtHeader.value = null
  jwtPayload.value = null
  qrSvgContent.value = ''
  diffInputA.value = ''
  diffInputB.value = ''
  diffResult.value = []
  cronMinute.value = '*'
  cronHour.value = '*'
  cronDay.value = '*'
  cronMonth.value = '*'
  cronWeekday.value = '*'
  gitRepoUrl.value = ''
  gitBranch.value = ''
})

// ── 核心处理 ──
async function process() {
  error.value = ''
  output.value = ''
  regexMatches.value = []
  textStats.value = null
  jwtHeader.value = null
  jwtPayload.value = null
  qrSvgContent.value = ''
  diffResult.value = []
  copied.value = false

  try {
    switch (props.activeFeature) {
      case 'timestamp-converter':
        output.value = await Devtools.ConvertTimestamp(inputText.value.trim(), tsMode.value)
        break
      case 'base64':
        output.value = await Devtools.ConvertBase64(inputText.value, encodeMode.value)
        break
      case 'url-encode':
        output.value = await Devtools.ConvertUrl(inputText.value, encodeMode.value)
        break
      case 'unicode':
        output.value = await Devtools.ConvertUnicode(inputText.value)
        break
      case 'html-entity':
        output.value = await Devtools.ConvertHtmlEntity(inputText.value, encodeMode.value)
        break
      case 'uuid-gen':
        output.value = await Devtools.GenerateUuid()
        break
      case 'random-string':
        output.value = await Devtools.GenerateRandomString(randLen.value, randUpper.value, randLower.value, randNumber.value, randSpecial.value)
        break
      case 'color-convert':
        output.value = await Devtools.ConvertColor(inputText.value.trim(), colorFormat.value)
        break
      case 'number-base': {
        const val = inputTextB.value.trim() || inputText.value.trim()
        output.value = await Devtools.ConvertNumberBase(val, numFrom.value)
        break
      }
      case 'regex-test':
        runRegexTest()
        break
      case 'text-stats': {
        textStats.value = await Devtools.CalcTextStats(inputText.value)
        break
      }
      case 'jwt-parser': {
        const res = await Devtools.ParseJwt(inputText.value.trim())
        if (res.error) { error.value = res.error; break }
        jwtHeader.value = res.header
        jwtPayload.value = res.payload
        break
      }
      case 'qr-code':
        await generateQrCode()
        break
      case 'cron-gen': {
        const res = await Devtools.GenerateCron(cronMinute.value, cronHour.value, cronDay.value, cronMonth.value, cronWeekday.value)
        output.value = [
          `表达式: ${res.expression}`,
          '',
          `📖 含义: ${res.desc}`,
          '',
          '⏰ 接下来 5 次执行时间:',
          ...res.nextRuns.map((d, i) => `   ${i + 1}. ${d}`),
        ].join('\n')
        break
      }
      case 'text-diff': {
        diffResult.value = await Devtools.ComputeDiff(diffInputA.value, diffInputB.value)
        break
      }
      default:
        error.value = '未知功能'
    }
  } catch (e) {
    error.value = e.message || String(e)
  }
}

function clear() {
  inputText.value = ''
  inputTextB.value = ''
  output.value = ''
  error.value = ''
  regexMatches.value = []
  textStats.value = null
  jwtHeader.value = null
  jwtPayload.value = null
  qrSvgContent.value = ''
  diffInputA.value = ''
  diffInputB.value = ''
  diffResult.value = []
}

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

async function copyToClipboard(text) {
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

async function copyMatch(match) {
  try {
    await navigator.clipboard.writeText(match)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = match
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  }
}

// ── 正则测试 ──
function runRegexTest() {
  const testStr = inputTextB.value.trim() || inputText.value.trim()
  if (!regexPattern.value.trim()) throw new Error('请输入正则表达式')

  let flags = regexFlags.value || 'g'
  if (!flags.includes('g') && !flags.includes('d')) flags += 'g'

  let regex
  try {
    regex = new RegExp(regexPattern.value, flags)
  } catch (e) {
    throw new Error(`正则表达式错误: ${e.message}`)
  }

  const results = []
  let match
  while ((match = regex.exec(testStr)) !== null) {
    results.push({
      index: match.index,
      text: match[0],
      groups: match.length > 1 ? match.slice(1) : []
    })
    if (!regex.global) break
  }

  if (results.length === 0) {
    error.value = '没有匹配结果'
    return
  }

  regexMatches.value = results
  inputTextB.value = testStr
}

// ── 二维码生成 ──
async function generateQrCode() {
  const text = inputText.value.trim()
  if (!text) throw new Error('请输入要生成二维码的文本')
  if (text.length > 2000) throw new Error('文本过长（最大 2000 字符）')

  try {
    const svg = await QRCode.toString(text, {
      type: 'svg',
      width: qrSize.value,
      margin: qrMargin.value,
      color: { dark: qrFgColor.value, light: qrBgColor.value },
      errorCorrectionLevel: qrErrorLevel.value
    })
    qrSvgContent.value = svg
  } catch (e) {
    throw new Error('二维码生成失败: ' + e.message)
  }
}

function downloadQrSvg() {
  const svg = qrSvgContent.value
  if (!svg) return
  const blob = new Blob([svg], { type: 'image/svg+xml' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'qrcode.svg'
  a.click()
  URL.revokeObjectURL(url)
  toast.value = 'SVG 已下载'
  setTimeout(() => (toast.value = ''), 1500)
}

function downloadQrPng() {
  const svg = qrSvgContent.value
  if (!svg) return
  const svgBlob = new Blob([svg], { type: 'image/svg+xml' })
  const url = URL.createObjectURL(svgBlob)
  const img = new Image()
  img.onload = () => {
    const canvas = document.createElement('canvas')
    canvas.width = img.width
    canvas.height = img.height
    const ctx = canvas.getContext('2d')
    ctx.drawImage(img, 0, 0)
    canvas.toBlob((blob) => {
      if (!blob) return
      const pngUrl = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = pngUrl
      a.download = 'qrcode.png'
      a.click()
      URL.revokeObjectURL(pngUrl)
      toast.value = 'PNG 已下载'
      setTimeout(() => (toast.value = ''), 1500)
    }, 'image/png')
    URL.revokeObjectURL(url)
  }
  img.src = url
}

</script>

<template>
  <main class="workspace">
    <!-- 标题栏 -->
    <div class="workspace-header">
      <span class="workspace-title">{{ currentLabel }}</span>
      <div class="header-actions">
        <button v-if="!showOutput" class="btn btn-sm btn-ghost" @click="clear">
          <Trash2 :size="14" />
          <span>清空</span>
        </button>
      </div>
    </div>

    <div class="workspace-body">
      <!-- ── UUID 生成 / 随机字符串：参数面板 ── -->
      <div v-if="isUuidGen" class="param-panel">
        <button class="btn btn-primary" @click="generateUuid">
          <RefreshCw :size="14" />
          <span>生成 UUID</span>
        </button>
      </div>

      <div v-if="isRandomStr" class="param-panel">
        <div class="param-row">
          <span class="param-label">长度</span>
          <input type="number" v-model.number="randLen" min="4" max="256" class="param-num" />
        </div>
        <div class="param-row">
          <span class="param-label">字符类型</span>
          <div class="param-checks">
            <label class="param-check"><input type="checkbox" v-model="randUpper" /> 大写</label>
            <label class="param-check"><input type="checkbox" v-model="randLower" /> 小写</label>
            <label class="param-check"><input type="checkbox" v-model="randNumber" /> 数字</label>
            <label class="param-check"><input type="checkbox" v-model="randSpecial" /> 特殊字符</label>
          </div>
        </div>
      </div>

      <!-- ── 正则测试：模式 + 测试文本 ── -->
      <div v-if="isRegexTest" class="regex-input-area">
        <div class="regex-pattern-bar">
          <span class="param-label">正则</span>
          <input
            v-model="regexPattern"
            placeholder="/pattern/"
            class="regex-input"
            @keyup.enter="process"
          />
          <span class="param-label">标志</span>
          <input v-model="regexFlags" placeholder="g" class="flags-input" />
        </div>
        <div class="input-area" style="flex:1">
          <LineEditor v-model="inputTextB" placeholder="粘贴测试文本..." />
        </div>
      </div>

      <!-- ── 进制转换：参数栏 ── -->
      <div v-if="isNumberBase" class="param-panel">
        <div class="param-row">
          <span class="param-label">源进制</span>
          <select v-model.number="numFrom" class="param-select">
            <option :value="2">二进制 (2)</option>
            <option :value="8">八进制 (8)</option>
            <option :value="10">十进制 (10)</option>
            <option :value="16">十六进制 (16)</option>
          </select>
        </div>
      </div>

      <!-- ── 颜色转换：格式选择 ── -->
      <div v-if="isColorConvert" class="param-panel">
        <div class="param-row">
          <span class="param-label">目标格式</span>
          <select v-model="colorFormat" class="param-select">
            <option value="hex">HEX (#RRGGBB)</option>
            <option value="rgb">RGB</option>
            <option value="hsl">HSL</option>
          </select>
        </div>
      </div>

      <!-- ── 时间戳：模式切换 ── -->
      <div v-if="props.activeFeature === 'timestamp-converter'" class="param-panel">
        <div class="param-row">
          <span class="param-label">模式</span>
          <div class="param-checks">
            <label class="param-check">
              <input type="radio" v-model="tsMode" value="ts2date" /> 时间戳 → 日期
            </label>
            <label class="param-check">
              <input type="radio" v-model="tsMode" value="date2ts" /> 日期 → 时间戳
            </label>
          </div>
        </div>
      </div>

      <!-- ── Base64 / URL / HTML实体：模式切换 ── -->
      <div v-if="['base64', 'url-encode', 'html-entity'].includes(props.activeFeature)" class="param-panel">
        <div class="param-row">
          <span class="param-label">模式</span>
          <div class="param-checks">
            <label class="param-check">
              <input type="radio" v-model="encodeMode" value="encode" /> 编码
            </label>
            <label class="param-check">
              <input type="radio" v-model="encodeMode" value="decode" /> 解码
            </label>
          </div>
        </div>
      </div>

      <!-- ── 通用输入区（UUID/随机字符串/文本统计 除外） ── -->
      <div
        v-if="!showParams && !isRegexTest && !isTextStats && !isTextDiff && props.activeTool != ''"
        class="input-area"
      >
        <LineEditor
          v-model="inputText"
          :placeholder="
            props.activeFeature === 'timestamp-converter'
              ? (tsMode === 'ts2date' ? '输入时间戳，如 1700000000 或 1700000000000' : '输入日期，如 2023-11-15 或 2023-11-15T08:00:00')
              : props.activeFeature === 'base64'
                ? (encodeMode === 'encode' ? '输入要编码的文本...' : '输入 Base64 字符串...')
                : props.activeFeature === 'url-encode'
                  ? (encodeMode === 'encode' ? '输入要编码的 URL 或文本...' : '输入编码后的字符串...')
                  : props.activeFeature === 'unicode'
                    ? '输入中文 或 \\uXXXX 格式的 Unicode...'
                    : props.activeFeature === 'html-entity'
                      ? (encodeMode === 'encode' ? '输入包含 <>& 的文本...' : '输入包含 &amp; 等实体的文本...')
                      : props.activeFeature === 'color-convert'
                        ? '输入颜色值: #ff6600 / rgb(255,102,0) / hsl(24,100%,50%)'
                        : props.activeFeature === 'number-base'
                          ? `输入${({2:'二进制',8:'八进制',10:'十进制',16:'十六进制'})[numFrom.value]}数值...`
                          : props.activeFeature === 'jwt-parser'
                            ? '粘贴 JWT Token（header.payload.signature）...'
                            : props.activeFeature === 'qr-code'
                              ? '输入文本或 URL...'
                              : props.activeFeature === 'docker-compose'
                                ? '粘贴 docker run 命令，如 docker run -d -p 8080:80 nginx...'
                                : '输入文本...'
          "
        />
      </div>

      <!-- ── 二维码：美化参数 ── -->
      <div v-if="isQrCode" class="qr-params-bar">
        <div class="qr-params-row">
          <span class="qr-label">尺寸</span>
          <el-input-number v-model="qrSize" :min="100" :max="800" :step="10" size="small" :controls="false" class="qr-num" />
          <span class="qr-label">边距</span>
          <el-input-number v-model="qrMargin" :min="0" :max="20" size="small" :controls="false" class="qr-num" />
          <span class="qr-label">前景</span>
          <el-color-picker v-model="qrFgColor" size="small" class="qr-color" />
          <span class="qr-label">背景</span>
          <el-color-picker v-model="qrBgColor" size="small" class="qr-color" />
          <span class="qr-label">纠错</span>
          <el-radio-group v-model="qrErrorLevel" size="small">
            <el-radio-button value="L">L</el-radio-button>
            <el-radio-button value="M">M</el-radio-button>
            <el-radio-button value="Q">Q</el-radio-button>
            <el-radio-button value="H">H</el-radio-button>
          </el-radio-group>
        </div>
      </div>

      <!-- ── Crontab 表达式：参数面板 ── -->
      <div v-if="isCronGen" class="param-panel cron-panel">
        <div class="cron-row">
          <div class="cron-field">
            <span class="cron-label">分钟</span>
            <input v-model="cronMinute" class="cron-input" placeholder="*" />
          </div>
          <div class="cron-field">
            <span class="cron-label">小时</span>
            <input v-model="cronHour" class="cron-input" placeholder="*" />
          </div>
          <div class="cron-field">
            <span class="cron-label">日期</span>
            <input v-model="cronDay" class="cron-input" placeholder="*" />
          </div>
          <div class="cron-field">
            <span class="cron-label">月份</span>
            <input v-model="cronMonth" class="cron-input" placeholder="*" />
          </div>
          <div class="cron-field">
            <span class="cron-label">星期</span>
            <input v-model="cronWeekday" class="cron-input" placeholder="*" />
          </div>
        </div>
        <div class="cron-presets">
          <span class="cron-preset-label">快捷设置：</span>
          <button class="btn btn-xs btn-ghost" @click="cronMinute='*/5';cronHour='*';cronDay='*';cronMonth='*';cronWeekday='*'">每5分钟</button>
          <button class="btn btn-xs btn-ghost" @click="cronMinute='0';cronHour='*';cronDay='*';cronMonth='*';cronWeekday='*'">每小时</button>
          <button class="btn btn-xs btn-ghost" @click="cronMinute='0';cronHour='0';cronDay='*';cronMonth='*';cronWeekday='*'">每天零点</button>
          <button class="btn btn-xs btn-ghost" @click="cronMinute='0';cronHour='9';cronDay='*';cronMonth='*';cronWeekday='1-5'">工作日9点</button>
        </div>
      </div>

      <!-- ── 文本比较：双输入区 ── -->
      <div v-if="isTextDiff" class="diff-input-area">
        <div class="diff-editors">
          <div class="diff-editor-col">
            <div class="diff-editor-label">原始文本</div>
            <LineEditor v-model="diffInputA" placeholder="粘贴原始文本..." />
          </div>
          <div class="diff-editor-col">
            <div class="diff-editor-label">对比文本</div>
            <LineEditor v-model="diffInputB" placeholder="粘贴对比文本..." />
          </div>
        </div>
      </div>

      <!-- ── Git备忘录：仓库/分支输入 ── -->
      <div v-if="isGitCheatsheet" class="git-params">
        <div class="git-param-row">
          <el-input v-model="gitRepoUrl" placeholder="仓库地址，如 git@github.com:user/repo.git" clearable class="git-repo-input" />
          <el-input v-model="gitBranch" placeholder="分支，如 main" clearable class="git-branch-input" />
        </div>
      </div>

      <!-- ── Git备忘录：命令备忘 ── -->
      <div v-if="isGitCheatsheet" class="cheatsheet-area">
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">📦 仓库操作</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in gitRepoFilled" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">🌿 分支操作</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in gitBranchFilled" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">📝 提交与历史</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in gitCommitFilled" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">🔄 撤销与回退</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in gitUndoFilled" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>
            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">🏷️ 标签与储藏</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in gitTagStashFilled" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
      </div>

      <!-- ── 文本统计：输入区 ── -->
      <div v-if="isTextStats" class="input-area">
        <LineEditor v-model="inputText" placeholder="输入要统计的文本..." />
      </div>

      <!-- ── 操作栏 ── -->
      <div v-if="!isGitCheatsheet && props.activeTool != ''" class="action-bar">
        <button
          v-if="!isUuidGen"
          class="btn btn-primary"
          :disabled="!canProcess"
          @click="process"
        >
          <Play :size="14" />
          <span>应用</span>
        </button>
        <button v-if="!isUuidGen" class="btn btn-ghost" @click="clear">
          <Trash2 :size="14" />
          <span>清空</span>
        </button>
      </div>

      <!-- ── 输出区：通用 ── -->
      <div v-if="showOutput && !isRegexTest && !isTextStats && !isJwtParser && !isQrCode && !isTextDiff" class="output-section">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else class="output-badge output-badge-ok">
            <CheckCircle2 :size="14" />
            结果
          </span>
          <button v-if="!error" class="btn btn-sm btn-ghost copy-btn" @click="copyOutput">
            <Copy :size="12" />
            <span>{{ copied ? '已复制' : '复制' }}</span>
          </button>
          <button
            v-if="showOutput"
            class="btn btn-sm btn-ghost"
            @click="clear"
          >
            <RefreshCw :size="12" />
            <span>重置</span>
          </button>
        </div>
        <pre class="output-content" :class="{ 'output-error': error }">{{ error || output }}</pre>
      </div>

      <!-- ── 输出区：正则匹配 ── -->
      <div v-if="showOutput && isRegexTest" class="output-section">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else class="output-badge output-badge-ok">
            <CheckCircle2 :size="14" />
            匹配 {{ regexMatches.length }} 处
          </span>
          <button class="btn btn-sm btn-ghost" @click="clear">
            <RefreshCw :size="12" />
            <span>重置</span>
          </button>
        </div>
        <div v-if="error" class="output-content output-error">{{ error }}</div>
        <div v-else class="regex-results">
          <div v-for="(m, i) in regexMatches" :key="i" class="regex-match-item">
            <span class="match-index">{{ m.index }}</span>
            <code class="match-text">{{ m.text }}</code>
            <span v-if="m.groups.length" class="match-groups">
              [{{ m.groups.join(', ') }}]
            </span>
            <button class="btn btn-xs btn-ghost match-copy" @click="copyMatch(m.text)">
              <Copy :size="10" />
            </button>
          </div>
        </div>
      </div>

      <!-- ── 输出区：文本统计 ── -->
      <div v-if="showOutput && isTextStats" class="output-section">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else class="output-badge output-badge-ok">
            <CheckCircle2 :size="14" />
            统计结果
          </span>
          <button class="btn btn-sm btn-ghost" @click="clear">
            <RefreshCw :size="12" />
            <span>重置</span>
          </button>
        </div>
        <div v-if="error" class="output-content output-error">{{ error }}</div>
        <div v-else class="stats-grid">
          <div class="stat-item">
            <span class="stat-label">总字符数</span>
            <span class="stat-value">{{ textStats.chars }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">非空字符</span>
            <span class="stat-value">{{ textStats.charsNoSpace }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">行数</span>
            <span class="stat-value">{{ textStats.lines }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">单词数</span>
            <span class="stat-value">{{ textStats.words }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">字节数</span>
            <span class="stat-value">{{ textStats.bytes }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">大写字母</span>
            <span class="stat-value">{{ textStats.upper }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">小写字母</span>
            <span class="stat-value">{{ textStats.lower }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">数字</span>
            <span class="stat-value">{{ textStats.digits }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">中文字符</span>
            <span class="stat-value">{{ textStats.cn }}</span>
          </div>
        </div>
      </div>

      <!-- ── 输出区：JWT 解析 ── -->
      <div v-if="showOutput && isJwtParser" class="output-section jwt-output">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else class="output-badge output-badge-ok">
            <CheckCircle2 :size="14" />
            解析结果
          </span>
          <button class="btn btn-sm btn-ghost" @click="clear">
            <RefreshCw :size="12" />
            <span>重置</span>
          </button>
        </div>
        <div v-if="error" class="output-content output-error">{{ error }}</div>
        <div v-else class="jwt-body">
          <div class="jwt-block">
            <div class="jwt-block-title">HEADER</div>
            <pre class="jwt-json">{{ JSON.stringify(jwtHeader, null, 2) }}</pre>
          </div>
          <div class="jwt-block">
            <div class="jwt-block-title">PAYLOAD</div>
            <pre class="jwt-json">{{ JSON.stringify(jwtPayload, null, 2) }}</pre>
          </div>
        </div>
      </div>

      <!-- ── 输出区：二维码 ── -->
      <div v-if="showOutput && isQrCode" class="output-section qr-output">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else class="output-badge output-badge-ok">
            <CheckCircle2 :size="14" />
            二维码
          </span>
          <button v-if="!error" class="btn btn-sm btn-ghost" @click="downloadQrPng">
            <Download :size="12" />
            <span>下载 PNG</span>
          </button>
          <button v-if="!error" class="btn btn-sm btn-ghost" @click="downloadQrSvg">
            <Download :size="12" />
            <span>下载 SVG</span>
          </button>
          <button class="btn btn-sm btn-ghost" @click="clear">
            <RefreshCw :size="12" />
            <span>重置</span>
          </button>
        </div>
        <div v-if="error" class="output-content output-error">{{ error }}</div>
        <div v-else class="qr-container" v-html="qrSvgContent"></div>
      </div>

      <!-- ── 输出区：文本比较 ── -->
      <div v-if="showOutput && isTextDiff" class="output-section diff-output">
        <div class="output-header">
          <span v-if="error" class="output-badge output-badge-error">错误</span>
          <span v-else class="output-badge output-badge-ok">
            <CheckCircle2 :size="14" />
            比较结果
          </span>
          <button class="btn btn-sm btn-ghost" @click="clear">
            <RefreshCw :size="12" />
            <span>重置</span>
          </button>
        </div>
        <div v-if="error" class="output-content output-error">{{ error }}</div>
        <div v-else class="diff-body">
          <div v-for="(line, idx) in diffResult" :key="idx" class="diff-line" :class="'diff-' + line.type">
            <span class="diff-sign">{{ line.type === 'add' ? '+' : line.type === 'remove' ? '-' : ' ' }}</span>
            <span class="diff-text">{{ line.text }}</span>
          </div>
          <div v-if="diffResult.length === 0" class="diff-empty">文本完全相同</div>
        </div>
      </div>

      <!-- ── 空状态 ── -->
      <div v-if="!showOutput && !isGitCheatsheet" class="empty-state">
        <div class="empty-hint">
          <p v-if="isUuidGen">点击「生成 UUID」按钮获取随机 UUID</p>
          <p v-else-if="isRandomStr">设置参数后点击「应用」生成随机字符串</p>
          <p v-else-if="isRegexTest">输入正则表达式和测试文本，点击「应用」查看匹配结果</p>
          <p v-else-if="isTextStats">输入文本后点击「应用」查看统计信息</p>
          <p v-else-if="isCronGen">设置 cron 表达式参数后点击「应用」查看说明</p>
          <p v-else-if="isTextDiff">输入两侧文本后点击「应用」比较差异</p>
          <p v-else-if="isJwtParser">粘贴 JWT Token 后点击「应用」解析内容</p>
          <p v-else-if="isQrCode">输入文本或 URL 后点击「应用」生成二维码</p>
          <p v-else>输入内容后点击「应用」开始处理</p>
        </div>
      </div>
    </div>

    <!-- Toast -->
    <Teleport to="body">
      <div v-if="toast" class="toast">{{ toast }}</div>
    </Teleport>
  </main>
</template>

<style scoped>
.workspace {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: #f0f0f0;
  overflow: hidden;
}

.workspace-header {
  height: 52px;
  background: #fff;
  border-bottom: 1px solid #e0e0e0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  flex-shrink: 0;
}

.workspace-title {
  font-size: 15px;
  font-weight: 600;
  color: #1a1a1a;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.workspace-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* ── 参数面板 ── */
.param-panel {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
  padding: 10px 16px;
  background: #fff;
  border-bottom: 1px solid #eee;
  flex-shrink: 0;
}

.param-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.param-label {
  font-size: 12px;
  color: #888;
  white-space: nowrap;
}

.param-checks {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.param-check {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #333;
  cursor: pointer;
}

.param-check input[type="checkbox"],
.param-check input[type="radio"] {
  accent-color: #07c160;
}

.param-num {
  width: 64px;
  padding: 4px 8px;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  font-size: 13px;
  text-align: center;
  outline: none;
}
.param-num:focus {
  border-color: #07c160;
}

.param-select {
  padding: 4px 8px;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  font-size: 13px;
  outline: none;
  background: #fff;
}
.param-select:focus {
  border-color: #07c160;
}

/* ── 正则测试 ── */
.regex-input-area {
  display: flex;
  flex-direction: column;
  padding: 12px;
  flex-shrink: 0;
  height: 50%;
}

.regex-pattern-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  padding: 0 2px;
}

.regex-input {
  flex: 1;
  padding: 6px 10px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 13px;
  outline: none;
}
.regex-input:focus {
  border-color: #07c160;
}

.flags-input {
  width: 48px;
  padding: 6px 8px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 13px;
  outline: none;
}
.flags-input:focus {
  border-color: #07c160;
}

/* ── 输入区 ── */
.input-area {
  padding: 12px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
}

.input-area .line-editor {
  min-height: 180px;
}

/* ── 操作栏 ── */
.action-bar {
  display: flex;
  justify-content: center;
  gap: 10px;
  padding: 8px 12px;
  flex-shrink: 0;
}

/* ── 输出区 ── */
.output-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  margin: 0 12px 12px;
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 4px rgba(0,0,0,0.08);
}

.output-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid #f0f0f0;
}

.output-badge {
  font-size: 12px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 4px;
}

.output-badge-ok { color: #07c160; }
.output-badge-error { color: #e74c3c; }

.output-content {
  flex: 1;
  margin: 0;
  padding: 14px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 13px;
  line-height: 1.6;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
  color: #333;
  background: #fafafa;
}

.output-error {
  color: #e74c3c;
  background: #fef5f5;
}

.copy-btn {
  margin-left: auto;
}

/* ── 正则匹配结果 ── */
.regex-results {
  flex: 1;
  overflow: auto;
  padding: 8px;
}

.regex-match-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-bottom: 1px solid #f0f0f0;
  font-size: 13px;
}

.match-index {
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 11px;
  color: #999;
  min-width: 40px;
}

.match-text {
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 13px;
  color: #07c160;
  background: #f0fdf4;
  padding: 2px 6px;
  border-radius: 4px;
}

.match-groups {
  font-size: 11px;
  color: #888;
}

.match-copy {
  margin-left: auto;
  opacity: 0;
  transition: opacity 0.15s;
}

.regex-match-item:hover .match-copy {
  opacity: 1;
}

/* ── 文本统计 ── */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  padding: 16px;
  overflow: auto;
}

.stat-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px;
  background: #fafafa;
  border-radius: 8px;
  text-align: center;
}

.stat-label {
  font-size: 12px;
  color: #888;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #333;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
}

/* ── 空状态 ── */
.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #bbb;
  font-size: 13px;
}

.empty-hint {
  text-align: center;
}

/* ── 按钮 ── */
.btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border-radius: 6px;
  font-size: 13px;
  border: none;
  cursor: pointer;
  transition: opacity 0.15s;
}

.btn:hover { opacity: 0.85; }

.btn-primary {
  background: #07c160;
  color: #fff;
}

.btn-ghost {
  background: #f0f0f0;
  color: #555;
}

.btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.btn-sm {
  padding: 4px 10px;
  font-size: 12px;
}

.btn-xs {
  padding: 2px 8px;
  font-size: 11px;
}

/* ── 滚动条 ── */
.output-content::-webkit-scrollbar,
.regex-results::-webkit-scrollbar,
.stats-grid::-webkit-scrollbar {
  width: 4px;
  height: 4px;
}
.output-content::-webkit-scrollbar-thumb,
.regex-results::-webkit-scrollbar-thumb,
.stats-grid::-webkit-scrollbar-thumb {
  background: #d0d0d0;
  border-radius: 2px;
}

/* ── Crontab 面板 ── */
.cron-panel {
  padding: 12px 16px;
}

.cron-row {
  display: flex;
  gap: 12px;
  margin-bottom: 10px;
}

.cron-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
}

.cron-label {
  font-size: 11px;
  color: #888;
  text-align: center;
}

.cron-input {
  padding: 6px 8px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 13px;
  text-align: center;
  outline: none;
}
.cron-input:focus {
  border-color: #07c160;
}

.cron-presets {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.cron-preset-label {
  font-size: 11px;
  color: #999;
}

/* ── 文本比较：双编辑器 ── */
.diff-input-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 4px;
  min-height: 0;
}

.diff-editors {
  display: flex;
  flex: 1;
  gap: 4px;
  min-height: 0;
}

.diff-editor-col {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
}

.diff-editor-label {
  font-size: 11px;
  color: #888;
  padding: 4px 10px;
  flex-shrink: 0;
}

.diff-editor-col .line-editor {
  flex: 1;
  min-height: 200px;
  border-radius: 6px;
}

/* ── Git参数输入 ── */
.git-params {
  padding: 10px 12px;
  flex-shrink: 0;
  background: #fff;
  border-bottom: 1px solid #f0f0f0;
}

.git-param-row {
  display: flex;
  gap: 10px;
}

.git-repo-input {
  flex: 2.5;
}

.git-branch-input {
  flex: 1;
  min-width: 160px;
}

/* ── JWT 输出 ── */
.jwt-output .output-section {
  flex: 1;
}

.jwt-body {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.jwt-block {
  background: #fafafa;
  border-radius: 6px;
  overflow: hidden;
}

.jwt-block-title {
  font-size: 11px;
  font-weight: 600;
  color: #888;
  padding: 6px 12px;
  background: #f0f0f0;
  letter-spacing: 1px;
}

.jwt-json {
  margin: 0;
  padding: 12px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  color: #333;
}

/* ── 二维码输出 ── */
.qr-output {
  align-items: center;
}

.qr-container {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  flex: 1;
}

.qr-container :deep(svg) {
  max-width: 100%;
  height: auto;
}

/* ── 二维码参数栏 ── */
.qr-params-bar {
  margin: 0 12px;
  padding: 8px 12px;
  flex-shrink: 0;
  background: #fff;
  border-bottom: 1px solid #f0f0f0;
}

.qr-params-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.qr-label {
  font-size: 12px;
  color: #888;
  flex-shrink: 0;
}

.qr-num {
  width: 76px;
}

.qr-color {
  width: 28px;
}

/* ── 文本比较输出 ── */
.diff-output {
  flex: 1;
}

.diff-body {
  flex: 1;
  overflow-y: auto;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 12px;
  line-height: 1.7;
}

.diff-body::-webkit-scrollbar {
  width: 4px;
}
.diff-body::-webkit-scrollbar-thumb {
  background: #d0d0d0;
  border-radius: 2px;
}

.diff-line {
  display: flex;
  padding: 1px 12px;
}

.diff-sign {
  width: 16px;
  flex-shrink: 0;
  font-weight: 700;
  text-align: center;
}

.diff-text {
  white-space: pre-wrap;
  word-break: break-all;
  flex: 1;
}

.diff-add {
  background: #e6ffec;
}
.diff-add .diff-sign {
  color: #07c160;
}
.diff-add .diff-text {
  color: #1a7f3a;
}

.diff-remove {
  background: #ffebe9;
}
.diff-remove .diff-sign {
  color: #e74c3c;
}
.diff-remove .diff-text {
  color: #c0392b;
}

.diff-same {
  background: transparent;
}
.diff-same .diff-sign {
  color: #ccc;
}

.diff-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
  color: #999;
  font-size: 13px;
}

</style>
