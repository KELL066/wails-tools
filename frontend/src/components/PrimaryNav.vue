<script setup>
import { Image, Braces, Settings, Shield, Code2, Cloud } from 'lucide-vue-next'
import logoUrl from '../assets/images/logo1.png'

const props = defineProps({
  activeCategory: String
})
const emit = defineEmits(['select'])

const categories = [
  { id: 'devtools', label: '开发工具', icon: 'code2' },
  { id: 'cloud-native', label: '云原生技术', icon: 'cloud' },
  { id: 'json', label: 'JSON处理', icon: 'braces' },
  { id: 'encryption', label: '加密解密', icon: 'shield' },
  { id: 'picture', label: '图片处理', icon: 'image' },

]

const iconMap = {
  code2: Code2,
  cloud: Cloud,
  image: Image,
  braces: Braces,
  shield: Shield,
}
</script>

<template>
  <nav class="primary-nav">
    <div class="nav-top">
      <div class="app-avatar">
        <img :src="logoUrl" alt="logo" class="app-logo" />
      </div>
    </div>
    <ul class="nav-list">
      <li
        v-for="cat in categories"
        :key="cat.id"
        class="nav-item"
        :class="{ active: activeCategory === cat.id }"
        @click="emit('select', cat.id)"
        :title="cat.label"
      >
        <component :is="iconMap[cat.icon]" class="nav-icon" :size="20" />
        <span class="nav-label">{{ cat.label }}</span>
      </li>
    </ul>
    <div class="nav-bottom">
      <div class="nav-item" title="设置">
        <Settings class="nav-icon" :size="20" />
        <span class="nav-label">设置</span>
      </div>
    </div>
  </nav>
</template>

<style scoped>
.primary-nav {
  width: 68px;
  height: 100vh;
  background: #DFE0E1;
  display: flex;
  flex-direction: column;
  align-items: center;
  flex-shrink: 0;
  user-select: none;
}

.nav-top {
  padding: 10px 0 10px;
}

.app-avatar {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.app-logo {
  width: 100%;
  height: 100%;
  object-fit: contain;
  border-radius: 8px;
}

.nav-list {
  list-style: none;
  flex: 1;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 8px 0;
}

.nav-item {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 10px 4px;
  cursor: pointer;
  border-radius: 0;
  transition: background 0.15s;
  position: relative;
  color: #555;
}

.nav-item:hover {
  background: #f7f7f7;
}

.nav-item.active {
  background: #f7f7f7;
  color: #07c160;
}

.nav-item.active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 24px;
  background: #07c160;
  border-radius: 0 2px 2px 0;
}

.nav-icon {
  flex-shrink: 0;
}

.nav-label {
  font-size: 10px;
  color: #1a1a1a;
  margin-top: 4px;
  white-space: nowrap;
}

.nav-item.active .nav-label,
.nav-item:hover .nav-label {
  color: #1a1a1a;
}

.nav-item.active .nav-label {
  color: #07c160;
}

.nav-bottom {
  width: 100%;
  padding-bottom: 12px;
}
</style>
