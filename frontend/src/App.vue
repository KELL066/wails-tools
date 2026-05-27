<script setup>
import { ref } from 'vue'
import PrimaryNav from './components/PrimaryNav.vue'
import SecondaryNav from './components/SecondaryNav.vue'
import PictureWorkspace from './components/PictureWorkspace.vue'
import JsonWorkspace from './components/JsonWorkspace.vue'
import EncryptionWorkspace from './components/EncryptionWorkspace.vue'
import DevtoolsWorkspace from './components/DevtoolsWorkspace.vue'
import ContainerWorkspace from './components/ContainerWorkspace.vue'

const activeCategory = ref('devtools')
const activeFeature = ref('timestamp-converter')
const activeTool = ref('时间戳转换')

function selectCategory(id) {
  activeCategory.value = id
  activeFeature.value = null
  activeTool.value = ''
}

function selectFeature(id, label) {
  activeFeature.value = id
  activeTool.value = label || ''
}
</script>

<template>
  <div class="layout">
    <PrimaryNav :activeCategory="activeCategory" @select="selectCategory" />
    <SecondaryNav
      :activeCategory="activeCategory"
      :activeFeature="activeFeature"
      @select="selectFeature"
    />
    <DevtoolsWorkspace
      v-show="activeCategory === 'devtools'"
      :activeCategory="activeCategory"
      :activeFeature="activeFeature"
      :activeTool="activeTool"
    />
    <PictureWorkspace
      v-show="activeCategory === 'picture'"
      :activeCategory="activeCategory"
      :activeFeature="activeFeature"
      :activeTool="activeTool"
    />
    <JsonWorkspace
      v-show="activeCategory === 'json'"
      :activeCategory="activeCategory"
      :activeFeature="activeFeature"
      :activeTool="activeTool"
    />
    <EncryptionWorkspace
      v-show="activeCategory === 'encryption'"
      :activeCategory="activeCategory"
      :activeFeature="activeFeature"
      :activeTool="activeTool"
    />
    <ContainerWorkspace
      v-show="activeCategory === 'cloud-native'"
      :activeCategory="activeCategory"
      :activeFeature="activeFeature"
      :activeTool="activeTool"
    />
  </div>
</template>

<style>
.layout {
  display: flex;
  width: 100%;
  height: 100vh;
  overflow: hidden;
}
</style>
