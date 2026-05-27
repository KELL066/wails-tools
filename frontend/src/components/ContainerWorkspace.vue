<script setup>
import { ref, computed, watch } from 'vue'
import { Copy, Trash2, Play, CheckCircle2, RefreshCw } from 'lucide-vue-next'
import LineEditor from './LineEditor.vue'
import * as Devtools from '../../wailsjs/go/handler/Devtools'

const props = defineProps({
  activeCategory: String,
  activeFeature: String,
  activeTool: String
})

// ── 通用状态 ──
const inputText = ref('')
const output = ref('')
const error = ref('')
const copied = ref(false)
const toast = ref('')

// ── K8s YAML 生成参数 ──
const k8sType = ref('deployment')
const k8sName = ref('my-app')
const k8sImage = ref('nginx:latest')
const k8sReplicas = ref(2)
const k8sPort = ref(80)

// ── Docker 备忘数据 ──
const dockerBasic = [
  { cmd: 'docker --version', desc: '查看 Docker 版本' },
  { cmd: 'docker info', desc: '查看 Docker 系统信息' },
  { cmd: 'docker ps', desc: '查看运行中的容器' },
  { cmd: 'docker ps -a', desc: '查看所有容器（含已停止）' },
  { cmd: 'docker images', desc: '查看本地镜像列表' },
  { cmd: 'docker pull <image>', desc: '拉取镜像' },
  { cmd: 'docker rmi <image>', desc: '删除镜像' },
  { cmd: 'docker system prune -a', desc: '清理未使用的镜像/容器/网络' },
]
const dockerContainer = [
  { cmd: 'docker run -d --name <name> -p 8080:80 <image>', desc: '后台运行并映射端口' },
  { cmd: 'docker run -it <image> /bin/bash', desc: '交互式运行并进入容器' },
  { cmd: 'docker start/stop/restart <name>', desc: '启动/停止/重启容器' },
  { cmd: 'docker rm <name>', desc: '删除容器' },
  { cmd: 'docker rm -f <name>', desc: '强制删除运行中的容器' },
  { cmd: 'docker exec -it <name> /bin/bash', desc: '进入运行中的容器' },
  { cmd: 'docker logs -f <name>', desc: '查看容器日志（实时）' },
  { cmd: 'docker logs --tail 100 <name>', desc: '查看最后 100 行日志' },
  { cmd: 'docker cp <file> <name>:/path/', desc: '复制文件到容器' },
  { cmd: 'docker cp <name>:/path/file ./', desc: '从容器复制文件' },
]
const dockerImage = [
  { cmd: 'docker build -t <name>:<tag> .', desc: '构建镜像' },
  { cmd: 'docker build --no-cache -t <name> .', desc: '无缓存构建' },
  { cmd: 'docker tag <image> <repo>/<name>:<tag>', desc: '为镜像打标签' },
  { cmd: 'docker push <repo>/<name>:<tag>', desc: '推送镜像到仓库' },
  { cmd: 'docker history <image>', desc: '查看镜像构建历史' },
  { cmd: 'docker save -o file.tar <image>', desc: '导出镜像为 tar' },
  { cmd: 'docker load -i file.tar', desc: '导入 tar 镜像' },
]
const dockerComposeCmd = [
  { cmd: 'docker compose up -d', desc: '启动所有服务（后台）' },
  { cmd: 'docker compose down', desc: '停止并删除所有服务' },
  { cmd: 'docker compose ps', desc: '查看服务状态' },
  { cmd: 'docker compose logs -f', desc: '查看服务日志' },
  { cmd: 'docker compose build', desc: '重新构建镜像' },
  { cmd: 'docker compose restart <svc>', desc: '重启指定服务' },
  { cmd: 'docker compose exec <svc> /bin/bash', desc: '进入服务容器' },
]

// ── K8s 备忘数据 ──
const k8sBasic = [
  { cmd: 'kubectl version', desc: '查看 K8s 版本' },
  { cmd: 'kubectl cluster-info', desc: '查看集群信息' },
  { cmd: 'kubectl get nodes', desc: '查看所有节点' },
  { cmd: 'kubectl describe node <name>', desc: '查看节点详情' },
  { cmd: 'kubectl get namespaces', desc: '查看命名空间' },
  { cmd: 'kubectl config get-contexts', desc: '查看当前上下文' },
  { cmd: 'kubectl config use-context <name>', desc: '切换上下文' },
]
const k8sPod = [
  { cmd: 'kubectl get pods', desc: '查看 Pod 列表（当前 namespace）' },
  { cmd: 'kubectl get pods -A', desc: '查看所有 namespace 的 Pod' },
  { cmd: 'kubectl get pods -o wide', desc: '查看 Pod 详情（含 IP/节点）' },
  { cmd: 'kubectl describe pod <name>', desc: '查看 Pod 详情' },
  { cmd: 'kubectl logs <pod>', desc: '查看 Pod 日志' },
  { cmd: 'kubectl logs -f <pod>', desc: '实时查看 Pod 日志' },
  { cmd: 'kubectl exec -it <pod> -- /bin/bash', desc: '进入 Pod 容器' },
  { cmd: 'kubectl delete pod <name>', desc: '删除 Pod' },
]
const k8sResource = [
  { cmd: 'kubectl apply -f <file>.yaml', desc: '应用 YAML 配置' },
  { cmd: 'kubectl delete -f <file>.yaml', desc: '删除 YAML 定义的资源' },
  { cmd: 'kubectl get deployments', desc: '查看 Deployment' },
  { cmd: 'kubectl get services', desc: '查看 Service' },
  { cmd: 'kubectl get configmaps', desc: '查看 ConfigMap' },
  { cmd: 'kubectl get secrets', desc: '查看 Secret' },
  { cmd: 'kubectl get ingress', desc: '查看 Ingress' },
  { cmd: 'kubectl scale deploy/<name> --replicas=3', desc: '扩缩容' },
  { cmd: 'kubectl rollout restart deploy/<name>', desc: '滚动重启' },
  { cmd: 'kubectl rollout status deploy/<name>', desc: '查看滚动更新状态' },
  { cmd: 'kubectl rollout undo deploy/<name>', desc: '回滚到上一版本' },
]

// ── 计算属性 ──
const currentLabel = computed(() => props.activeTool || '请选择功能')
const isDockerCompose = computed(() => props.activeFeature === 'docker-compose')
const isDockerCheatsheet = computed(() => props.activeFeature === 'docker-cheatsheet')
const isK8sCheatsheet = computed(() => props.activeFeature === 'k8s-cheatsheet')
const isK8sYamlGen = computed(() => props.activeFeature === 'k8s-yaml-gen')

const showOutput = computed(() => output.value || error.value)
const showParams = computed(() => ['k8s-yaml-gen', 'docker-cheatsheet', 'k8s-cheatsheet'].includes(props.activeFeature))
const canProcess = computed(() => {
  if (isK8sYamlGen.value) return true
  return inputText.value.trim()
})

// ── 切换功能时重置 ──
watch(() => props.activeFeature, () => {
  inputText.value = ''
  output.value = ''
  error.value = ''
  copied.value = false
  k8sType.value = 'deployment'
  k8sName.value = 'my-app'
  k8sImage.value = 'nginx:latest'
  k8sReplicas.value = 2
  k8sPort.value = 80
})

// ── 核心处理 ──
async function process() {
  error.value = ''
  output.value = ''
  copied.value = false

  try {
    switch (props.activeFeature) {
      case 'docker-compose':
        output.value = await Devtools.DockerRunToCompose(inputText.value.trim())
        break
      case 'k8s-yaml-gen':
        output.value = await Devtools.GenerateK8sYAML(k8sType.value, k8sName.value, k8sImage.value, k8sReplicas.value, k8sPort.value)
        break
      default:
        error.value = '未知功能'
    }
  } catch (e) {
    error.value = e.message || String(e)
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

function clearOutput() {
  inputText.value = ''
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
</script>

<template>
  <main class="workspace">
    <!-- 标题栏 -->
    <div class="workspace-header">
      <span class="workspace-title">{{ currentLabel }}</span>
      <div class="header-actions">
        <button v-if="!showOutput" class="btn btn-sm btn-ghost" @click="clearOutput">
          <Trash2 :size="14" />
          <span>清空</span>
        </button>
      </div>
    </div>

    <div class="workspace-body">
      <!-- ── Docker Run转Compose：输入区 ── -->
      <div v-if="isDockerCompose" class="input-area">
        <LineEditor v-model="inputText" placeholder="粘贴 docker run 命令，如 docker run -d -p 8080:80 --name web nginx:latest..." />
      </div>


      <!-- ── K8s YAML 生成：参数面板 ── -->
      <div v-if="isK8sYamlGen" class="param-panel k8s-panel">
        <div class="param-row">
          <span class="param-label">资源类型</span>
          <select v-model="k8sType" class="param-select">
            <option value="deployment">Deployment</option>
            <option value="service">Service</option>
            <option value="configmap">ConfigMap</option>
            <option value="secret">Secret</option>
            <option value="ingress">Ingress</option>
          </select>
        </div>
        <div class="param-row">
          <span class="param-label">名称</span>
          <input v-model="k8sName" class="param-input" />
        </div>
        <div v-if="k8sType === 'deployment'" class="k8s-deploy-params">
          <div class="param-row">
            <span class="param-label">镜像</span>
            <input v-model="k8sImage" class="param-input" />
          </div>
          <div class="param-row">
            <span class="param-label">副本数</span>
            <input v-model.number="k8sReplicas" type="number" min="1" max="100" class="param-input" />
          </div>
          <div class="param-row">
            <span class="param-label">端口</span>
            <input v-model.number="k8sPort" type="number" class="param-input" />
          </div>
        </div>
      </div>

      <!-- ── Docker 备忘 ── -->
      <div v-if="isDockerCheatsheet" class="cheatsheet-area">
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">📦 基础命令</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in dockerBasic" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">🐳 容器管理</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in dockerContainer" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">🖼️ 镜像管理</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in dockerImage" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">📋 Docker Compose</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in dockerComposeCmd" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>
            </div>
          </div>
        </div>
      </div>

      <!-- ── K8s 备忘 ── -->
      <div v-if="isK8sCheatsheet" class="cheatsheet-area">
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">🔧 集群管理</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in k8sBasic" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">📦 Pod 管理</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in k8sPod" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>
            </div>
          </div>
        </div>
        <div class="cheatsheet-section">
          <h3 class="cheatsheet-title">📄 资源管理</h3>
          <div class="cheatsheet-grid">
            <div class="cheatsheet-item" v-for="item in k8sResource" :key="item.cmd">
              <span class="cheatsheet-desc">{{ item.desc }}</span>
              <code class="cheatsheet-cmd" @click="copyToClipboard(item.cmd)" :title="'点击复制: ' + item.cmd">
                <Copy :size="11" class="cmd-copy-icon" />
                {{ item.cmd }}
              </code>

            </div>
          </div>
        </div>
      </div>

      <!-- ── 操作栏 ── -->
      <div v-if="!isDockerCheatsheet && !isK8sCheatsheet && props.activeTool != ''" class="action-bar">
        <button class="btn btn-primary" :disabled="!canProcess" @click="process">
          <Play :size="14" />
          <span>应用</span>
        </button>
        <button class="btn btn-ghost" @click="clearOutput">
          <Trash2 :size="14" />
          <span>清空</span>
        </button>
      </div>

      <!-- ── 输出区 ── -->
      <div v-if="showOutput && !isDockerCheatsheet && !isK8sCheatsheet" class="output-section">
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
          <button class="btn btn-sm btn-ghost" @click="clearOutput">
            <RefreshCw :size="12" />
            <span>重置</span>
          </button>
        </div>
        <pre class="output-content" :class="{ 'output-error': error }">{{ error || output }}</pre>
      </div>

      <!-- ── 空状态 ── -->
      <div v-if="!showOutput && !isDockerCheatsheet && !isK8sCheatsheet" class="empty-state">
        <div class="empty-hint">
          <p v-if="isDockerCompose">粘贴 docker run 命令后点击「应用」转换为 docker-compose.yml</p>
          <p v-else-if="isK8sYamlGen">选择类型和填写参数后点击「应用」生成 K8s YAML</p>
          <p v-else>请选择左侧功能开始使用</p>
        </div>
      </div>
    </div>

    <Teleport to="body">
      <div v-if="toast" class="toast">{{ toast }}</div>
    </Teleport>
  </main>
</template>

<style scoped>
.input-area .line-editor {
  min-height: 200px;
}

.k8s-deploy-params {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cheatsheet-area > * + * {
  margin-top: 14px;
}

.cheatsheet-cmd {
  font-size: 12px;
  min-width: 220px;
}

</style>
