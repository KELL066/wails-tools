<script setup>
import { ref, computed, watch, nextTick } from 'vue'

const props = defineProps({
  modelValue: String,
  placeholder: { type: String, default: '' }
})
const emit = defineEmits(['update:modelValue'])

const textEl = ref(null)
const linesEl = ref(null)

const lineCount = computed(() => {
  if (!props.modelValue) return 1
  return (props.modelValue.match(/\n/g) || []).length + 1
})

function syncScroll() {
  if (linesEl.value && textEl.value) {
    linesEl.value.scrollTop = textEl.value.scrollTop
  }
}

function onInput(e) {
  emit('update:modelValue', e.target.value)
  nextTick(syncScroll)
}

watch(() => props.modelValue, () => {
  nextTick(syncScroll)
})
</script>

<template>
  <div class="line-editor">
    <div class="line-numbers" ref="linesEl">
      <div v-for="n in lineCount" :key="n" class="line-num">{{ n }}</div>
    </div>
    <textarea
      ref="textEl"
      class="editor-textarea"
      :value="modelValue"
      :placeholder="placeholder"
      :spellcheck="false"
      @input="onInput"
      @scroll="syncScroll"
      @mousewheel="nextTick(syncScroll)"
      @keyup="syncScroll"
      @paste="nextTick(syncScroll)"
    />
  </div>
</template>

<style scoped>
.line-editor {
  display: flex;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  overflow: hidden;
  background: #fff;
  transition: border-color 0.15s;
  flex: 1;
  min-height: 160px;
}

.line-editor:focus-within {
  border-color: #07c160;
}

.line-numbers {
  width: 44px;
  flex-shrink: 0;
  overflow: hidden;
  background: #f5f5f5;
  border-right: 1px solid #eee;
  padding: 12px 0;
  user-select: none;
}

.line-num {
  height: 20.8px;           /* 13px * 1.6 line-height */
  line-height: 20.8px;
  text-align: right;
  padding-right: 10px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 13px;
  color: #bbb;
}

.editor-textarea {
  flex: 1;
  border: none;
  outline: none;
  resize: vertical;
  padding: 12px;
  font-family: 'SF Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 13px;
  line-height: 1.6;
  color: #333;
  background: transparent;
  min-height: 160px;
  tab-size: 2;
  overflow: auto;
}

.editor-textarea::placeholder {
  color: #bbb;
}

.editor-textarea::-webkit-scrollbar {
  width: 4px;
  height: 4px;
}
.editor-textarea::-webkit-scrollbar-thumb {
  background: #d0d0d0;
  border-radius: 2px;
}
</style>
