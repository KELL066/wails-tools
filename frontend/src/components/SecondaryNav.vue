<script setup>
import { computed } from 'vue'
import {
  Image, FileImage, Globe, Star, Film,
  Code2, RotateCw, Scale,
  Ruler, Maximize2, Layers, Crop, Grid3x3,
  Droplets, Palette, Eraser, PaintBucket,
  AlignLeft, Zap, CheckCircle2, Diff,
  FileJson, FileCode2, Braces,
  Lock, LockOpen, Hash, Key, Fingerprint, ArrowLeftRight, Shuffle, ArrowDown, ArrowUp,
  Clock, Link, Languages, Brackets, Search, BarChart3,
  Calendar, ShieldCheck, QrCode, Terminal, Server, GitBranch, BookOpen, Box,
} from 'lucide-vue-next'

const props = defineProps({
  activeCategory: String,
  activeFeature: String,
  activeTool: String
})
const emit = defineEmits(['select'])

const featureMap = {
  json: {
    title: 'JSON处理',
    groups: [
      {
        name: '数据处理',
        items: [
          { id: 'json-formatter', label: 'JSON格式化', icon: 'align-left' },
          { id: 'json-minifier', label: 'JSON压缩', icon: 'zap' },
          { id: 'json-validator', label: 'JSON校验', icon: 'check-circle' },
          { id: 'json-diff', label: 'JSON对比', icon: 'diff' },
          { id: 'json-to-xml', label: 'JSON转XML', icon: 'file-json' },
          { id: 'xml-to-json', label: 'XML转JSON', icon: 'file-code' },
          { id: 'json-to-go', label: 'JSON转Go结构体', icon: 'braces' },
          { id: 'json-to-yaml', label: 'JSON转YAML', icon: 'arrow-left-right' },
          { id: 'json-to-toml', label: 'JSON转TOML', icon: 'shuffle' },
          { id: 'yaml-to-toml', label: 'YAML转TOML', icon: 'arrow-down' },
          { id: 'toml-to-yaml', label: 'TOML转YAML', icon: 'arrow-up' },
        ]
      }
    ]
  },
  encryption: {
    title: '加密解密',
    groups: [
      {
        name: '加密工具',
        items: [
          { id: 'hash', label: '哈希文本', icon: 'hash' },
          { id: 'aes', label: 'AES加解密', icon: 'lock' },
          { id: 'rsa', label: 'RSA密钥对生成', icon: 'key' },


        ]
      }
    ]
  },
  devtools: {
    title: '开发工具',
    groups: [
      {
        name: '实用工具',
        items: [
          { id: 'regex-test', label: '正则测试', icon: 'search' },
          { id: 'text-stats', label: '文本统计', icon: 'bar-chart-3' },
          { id: 'jwt-parser', label: 'JWT解析', icon: 'key' },
          { id: 'text-diff', label: '文本比较', icon: 'diff' },
          { id: 'git-cheatsheet', label: 'Git备忘录', icon: 'git-branch' },
        ]
      },
      {
        name: '编码转换',
        items: [
          { id: 'timestamp-converter', label: '时间戳转换', icon: 'clock' },
          { id: 'base64', label: 'Base64 编解码', icon: 'code2' },
          { id: 'url-encode', label: 'URL 编解码', icon: 'link' },
          { id: 'unicode', label: 'Unicode 转中文', icon: 'languages' },
          { id: 'html-entity', label: 'HTML 实体编解码', icon: 'brackets' },
          { id: 'number-base', label: '进制转换', icon: 'hash' },

        ]
      },
      {
        name: '生成工具',
        items: [
          { id: 'uuid-gen', label: 'UUID 生成', icon: 'fingerprint' },
          { id: 'random-string', label: '随机字符串', icon: 'shuffle' },
          { id: 'color-convert', label: '颜色转换', icon: 'palette' },
          { id: 'qr-code', label: '二维码生成', icon: 'qr-code' },
          { id: 'cron-gen', label: 'Crontab 表达式', icon: 'clock' },
        ]
      },
      
    ]
  },
  'cloud-native': {
    title: '云原生技术',
    groups: [
      {
        name: 'Docker 工具',
        items: [
          { id: 'docker-compose', label: 'Docker转Compose', icon: 'server' },
          { id: 'docker-cheatsheet', label: 'Docker 命令备忘', icon: 'terminal' },
        ]
      },
      {
        name: 'Kubernetes工具',
        items: [
          { id: 'k8s-cheatsheet', label: 'K8s 命令备忘', icon: 'book-open' },
          { id: 'k8s-yaml-gen', label: 'K8s YAML 生成', icon: 'file-json' },
        ]
      },
    ]
  },
  picture: {
    title: '图片处理',
    groups: [
      {
        name: '格式转换',
        items: [
          { id: 'to-jpg', label: '图片转JPG', icon: 'file-image' },
          { id: 'to-png', label: '图片转PNG', icon: 'file-image' },
          { id: 'to-svg', label: '图片转SVG', icon: 'palette' },
          { id: 'to-gif', label: '图片转GIF', icon: 'film' },
          { id: 'to-webp', label: '图片转WebP', icon: 'globe' },
          // { id: 'to-bmp', label: '图片转BMP', icon: 'file-image' },
          { id: 'to-ico', label: '图片转ICO', icon: 'star' },
          { id: 'svg-to-png', label: 'SVG转PNG', icon: 'file-image' }, // svg转png图片
        ]
      },
      {
        name: '压缩转换',
        items: [
          { id: 'to-base64', label: '图片转Base64', icon: 'code' },
          { id: 'from-base64', label: 'Base64转图片', icon: 'file-image' },
          { id: 'compress-to-size', label: '压缩图片到指定大小', icon: 'scale' },
          { id: 'crop', label: '裁剪图片', icon: 'crop' },// 裁剪图片
        ]
      },
      
    ]
  },
}

const iconMap = {
  'file-image': FileImage,
  globe: Globe,
  star: Star,
  film: Film,
  code: Code2,
  'rotate-cw': RotateCw,
  scale: Scale,
  ruler: Ruler,
  maximize: Maximize2,
  layers: Layers,
  crop: Crop,
  'grid-3x3': Grid3x3,
  droplet: Droplets,
  palette: Palette,
  eraser: Eraser,
  'paint-bucket': PaintBucket,
  'align-left': AlignLeft,
  zap: Zap,
  'check-circle': CheckCircle2,
  diff: Diff,
  'file-json': FileJson,
  'file-code': FileCode2,
  braces: Braces,
  lock: Lock,
  'lock-open': LockOpen,
  hash: Hash,
  key: Key,
  fingerprint: Fingerprint,
  'arrow-left-right': ArrowLeftRight,
  shuffle: Shuffle,
  'arrow-down': ArrowDown,
  'arrow-up': ArrowUp,
  clock: Clock,
  code2: Code2,
  link: Link,
  languages: Languages,
  brackets: Brackets,
  search: Search,
  'bar-chart-3': BarChart3,
  calendar: Calendar,
  'shield-check': ShieldCheck,
  'qr-code': QrCode,
  terminal: Terminal,
  server: Server,
  'git-branch': GitBranch,
  'book-open': BookOpen,
  box: Box,
}

const current = computed(() => featureMap[props.activeCategory] || null)
</script>

<template>
  <aside class="secondary-nav" v-if="current">
    <div class="secondary-header">
      <span class="secondary-title">{{ current.title }}</span>
    </div>
    <div class="secondary-body">
      <div v-for="group in current.groups" :key="group.name" class="feature-group">
        <div class="group-label">{{ group.name }}</div>
        <div
          v-for="item in group.items"
          :key="item.id"
          class="feature-item"
          :class="{ active: activeFeature === item.id }"
          @click="emit('select', item.id, item.label)"
        >
          <component :is="iconMap[item.icon]" class="feature-icon" :size="16" />
          <span class="feature-name">{{ item.label }}</span>
        </div>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.secondary-nav {
  width: 200px;
  height: 100vh;
  background: #f7f7f7;
  border-right: 1px solid #e0e0e0;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  user-select: none;
}

.secondary-header {
  height: 52px;
  display: flex;
  align-items: center;
  padding: 0 16px;
  border-bottom: 1px solid #e8e8e8;
  background: #f7f7f7;
}

.secondary-title {
  font-size: 15px;
  font-weight: 600;
  color: #1a1a1a;
}

.secondary-body {
  flex: 1;
  overflow-y: auto;
  padding: 8px 0;
}

.secondary-body::-webkit-scrollbar {
  width: 4px;
}
.secondary-body::-webkit-scrollbar-thumb {
  background: #d0d0d0;
  border-radius: 2px;
}

.feature-group {
  margin-bottom: 4px;
}

.group-label {
  font-size: 11px;
  color: #999;
  padding: 8px 16px 4px;
  letter-spacing: 0.5px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 16px;
  cursor: pointer;
  border-radius: 0;
  transition: background 0.12s;
  position: relative;
  color: #666;
}

.feature-item:hover {
  background: #ebebeb;
}

.feature-item.active {
  background: #e8f5ee;
  color: #07c160;
}

.feature-item.active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 18px;
  background: #07c160;
  border-radius: 0 2px 2px 0;
}

.feature-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.feature-name {
  font-size: 13px;
  color: #333;
}

.feature-item.active .feature-name {
  color: #07c160;
  font-weight: 500;
}
</style>
