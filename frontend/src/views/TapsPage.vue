<script setup>
import { ref, computed } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime'
import { SearchPackages } from '../../wailsjs/go/main/App'

const props = defineProps({
  taps: {
    type: Array,
    default: () => []
  },
  isProcessing: {
    type: Boolean,
    default: false
  },
  processingMap: {
    type: Map,
    default: () => new Map()
  }
})

const emit = defineEmits(['add', 'remove', 'update', 'update-all'])

const localSearch = ref('')
const newTapName = ref('')
const showAddForm = ref(false)
const searchResults = ref([])
const searching = ref(false)

const filteredTaps = computed(() => {
  if (!localSearch.value) return props.taps
  const query = localSearch.value.toLowerCase()
  return props.taps.filter(tap =>
    tap.name.toLowerCase().includes(query)
  )
})

// 检查 tap 是否已安装
function isTapInstalled(tapName) {
  if (!tapName || !props.taps || !props.taps.length) return false
  
  return props.taps.some(tap => {
    // 精确匹配
    if (tap.name === tapName) return true
    
    // 处理可能的格式差异
    const installedName = tap.name.toLowerCase().trim()
    const searchName = tapName.toLowerCase().trim()
    
    if (installedName === searchName) return true
    
    // 处理不同格式：
    // 已安装: "kong/deck", 搜索结果: "deck"
    // 已安装: "homebrew/core", 搜索结果: "core"
    const installedParts = installedName.split('/')
    const searchParts = searchName.split('/')
    
    // 如果搜索结果只有一部分（没有 /），比较最后一部分
    if (searchParts.length === 1 && installedParts.length === 2) {
      return installedParts[1] === searchParts[0]
    }
    
    return false
  })
}

async function searchTaps() {
  if (!newTapName.value.trim()) {
    searchResults.value = []
    return
  }
  
  searching.value = true
  try {
    const results = await SearchPackages(newTapName.value.trim())
    searchResults.value = results.taps || []
    
  } catch (err) {
    console.error('搜索失败:', err)
    searchResults.value = []
  } finally {
    searching.value = false
  }
}

function handleAddTap() {
  if (!newTapName.value.trim()) return
  emit('add', newTapName.value.trim())
  newTapName.value = ''
  searchResults.value = []
  showAddForm.value = false
}

function handleAddTapFromSearch(tapName) {
  emit('add', tapName)
  newTapName.value = ''
  searchResults.value = []
  showAddForm.value = false
}

const showConfirmDialog = ref(false)
const confirmTapName = ref('')

function handleRemoveTap(tapName) {
  confirmTapName.value = tapName
  showConfirmDialog.value = true
}

function confirmRemove() {
  emit('remove', confirmTapName.value)
  showConfirmDialog.value = false
  confirmTapName.value = ''
}

function cancelRemove() {
  showConfirmDialog.value = false
  confirmTapName.value = ''
}

function handleUpdateTap(tapName) {
  emit('update', tapName)
}

function handleUpdateAll() {
  emit('update-all')
}

function formatDescription(desc) {
  if (!desc) return '暂无描述'
  return desc.length > 80 ? desc.substring(0, 80) + '...' : desc
}

// 生成 GitHub 地址
function getGitHubUrl(tap) {
  if (tap.url && tap.url.includes('github.com')) {
    // 如果后端提供了 url，直接使用
    return tap.url
  }
  // 否则根据 tap 名称生成
  // homebrew/core -> https://github.com/homebrew/homebrew-core
  // user/repo -> https://github.com/user/homebrew-repo 或 https://github.com/user/repo
  const parts = tap.name.split('/')
  if (parts.length === 2) {
    return `https://github.com/${parts[0]}/homebrew-${parts[1]}`
  }
  return `https://github.com/${tap.name}`
}

// 提取简洁的 GitHub 路径显示
function getGitHubDisplay(tap) {
  const url = getGitHubUrl(tap)
  return url.replace('https://github.com/', '')
}

// 打开 GitHub 链接
function openGitHubUrl(tap) {
  const url = getGitHubUrl(tap)
  BrowserOpenURL(url)
}
</script>

<template>
  <div class="taps-page">
    <div class="page-head">
      <div class="page-heading">
        <h2 class="pt">Taps 管理</h2>
        <p class="pd">第三方软件源与官方源的查看与维护</p>
      </div>
      <div class="head-actions">
        <button type="button" @click="showAddForm = !showAddForm" class="btn btn-ghost" :disabled="isProcessing">
          <svg v-if="!showAddForm" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M12 5v14"/><path d="M5 12h14"/></svg>
          {{ showAddForm ? '取消' : '添加 Tap' }}
        </button>
        <button type="button" @click="handleUpdateAll" class="btn btn-primary" :disabled="isProcessing">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/></svg>
          更新所有
        </button>
      </div>
    </div>

    <!-- 本地搜索 -->
    <div class="search-field tp-search">
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z"/><path d="M21 21l-4.35-4.35"/></svg>
      <input v-model="localSearch" type="text" placeholder="搜索已添加的 taps..." />
    </div>

    <!-- 添加 Tap 表单 -->
    <div v-if="showAddForm" class="add-form glass-card">
      <input
        v-model="newTapName"
        type="text"
        placeholder="搜索或输入 tap 名称，回车搜索..."
        class="text-field"
        @keyup.enter="searchTaps"
      />
      <button type="button" @click="searchTaps" class="btn btn-primary" :disabled="!newTapName.trim() || searching">
        <span v-if="searching" class="spinner"></span>
        <span v-else>搜索</span>
      </button>
    </div>

    <!-- 搜索结果 -->
    <div v-if="showAddForm && searchResults.length > 0" class="search-results glass-panel scroll-slim">
      <h4 class="sr-title">搜索结果 ({{ searchResults.length }})</h4>
      <div class="sr-list">
        <div v-for="tap in searchResults" :key="tap.name" class="sr-item glass-card">
          <div class="sr-info">
            <div class="sr-name">
              {{ tap.name }}
              <span v-if="isTapInstalled(tap.name)" class="pill running sr-installed">已安装</span>
            </div>
            <div class="sr-desc">{{ tap.description || '暂无描述' }}</div>
            <div class="sr-meta">
              <span class="sr-stars">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01z"/></svg>
                {{ tap.stars || 0 }}
              </span>
              <button class="sr-url" @click="BrowserOpenURL(tap.url)">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></svg>
                {{ tap.url.replace('https://github.com/', '') }}
              </button>
            </div>
          </div>
          <button
            v-if="!isTapInstalled(tap.name)"
            type="button"
            @click="handleAddTapFromSearch(tap.name)"
            class="btn btn-primary btn-sm"
            :disabled="processingMap.get('tap-add-' + tap.name)"
          >
            <span v-if="processingMap.get('tap-add-' + tap.name)" class="spinner"></span>
            <span v-else>添加</span>
          </button>
          <span v-else class="sr-added">
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>
            已添加
          </span>
        </div>
      </div>
    </div>

    <!-- 已安装 Tap 列表 -->
    <div v-if="filteredTaps.length > 0" class="tp-section">
      <div class="section-label">
        <span class="sl-accent"></span>
        已安装的 Taps ({{ filteredTaps.length }})
      </div>
      <div class="tp-list">
        <div v-for="tap in filteredTaps" :key="tap.name" class="tap-card glass-card">
          <div class="tap-info">
            <div class="tap-name">
              {{ tap.name }}
              <span v-if="tap.name === 'homebrew/core'" class="pill neutral tap-official">官方源</span>
            </div>
            <div class="tap-desc">{{ formatDescription(tap.description) }}</div>
            <button class="tap-url" @click.stop="openGitHubUrl(tap)">
              <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></svg>
              {{ getGitHubDisplay(tap) }}
            </button>
          </div>
          <div class="tap-actions">
            <button
              type="button"
              @click="handleUpdateTap(tap.name)"
              class="btn-icon info"
              :disabled="processingMap.get('tap-update-' + tap.name)"
              title="更新"
            >
              <span v-if="processingMap.get('tap-update-' + tap.name)" class="spinner"></span>
              <svg v-else width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/></svg>
            </button>
            <button
              type="button"
              @click="handleRemoveTap(tap.name)"
              class="btn-icon danger"
              :disabled="processingMap.get('tap-remove-' + tap.name)"
              title="移除"
            >
              <span v-if="processingMap.get('tap-remove-' + tap.name)" class="spinner"></span>
              <svg v-else width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 删除确认 -->
    <div v-if="showConfirmDialog" class="confirm-overlay" @click="cancelRemove">
      <div class="confirm-dialog glass-panel" @click.stop>
        <span class="cd-icon">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
        </span>
        <h3>确认移除</h3>
        <p>确定要移除 tap "{{ confirmTapName }}" 吗？</p>
        <div class="cd-actions">
          <button type="button" @click="cancelRemove" class="btn btn-ghost">取消</button>
          <button type="button" @click="confirmRemove" class="btn btn-danger">确认移除</button>
        </div>
      </div>
    </div>

    <!-- 空状态 -->
    <div v-if="props.taps.length === 0" class="empty-block">
      <span class="eb-icon">
        <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
      </span>
      <p>暂无添加的 Taps</p>
      <p class="eb-hint">点击"添加 Tap"按钮开始添加第三方软件源</p>
    </div>
    <div v-else-if="filteredTaps.length === 0" class="empty-block">
      <span class="eb-icon">
        <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z"/><path d="M21 21l-4.35-4.35"/></svg>
      </span>
      <p>未找到匹配的 Taps</p>
    </div>
  </div>
</template>


<style scoped>
.taps-page {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  padding-bottom: 10px;
}

.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 16px;
}
.head-actions { display: flex; gap: 10px; }

.tp-search { max-width: 420px; margin-bottom: 16px; }

.add-form {
  display: flex;
  gap: 10px;
  padding: 14px;
  margin-bottom: 16px;
  border-radius: var(--radius-m);
}
.add-form .text-field { flex: 1; height: 36px; }

/* 搜索结果 */
.search-results {
  padding: 14px 16px;
  margin-bottom: 18px;
  max-height: 300px;
  overflow-y: auto;
}
.sr-title {
  margin: 0 0 10px;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--text-2);
}
.sr-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sr-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 11px 13px;
}
.sr-info { flex: 1; min-width: 0; }
.sr-name {
  font-family: var(--font-mono);
  font-weight: 600;
  font-size: 12.5px;
  margin-bottom: 3px;
  display: flex;
  align-items: center;
  gap: 8px;
}
.sr-installed { font-size: 10px; }
.sr-desc {
  font-size: 11.5px;
  color: var(--text-3);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-bottom: 3px;
}
.sr-meta { display: flex; align-items: center; gap: 12px; }
.sr-stars {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: var(--warning);
  font-variant-numeric: tabular-nums;
}
.sr-url {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: #7CB8FF;
  background: transparent;
  border: none;
  padding: 0;
  cursor: pointer;
}
.sr-url:hover { text-decoration: underline; }
.sr-added {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--success);
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}
.btn-sm { height: 28px; padding: 0 13px; font-size: 12px; flex-shrink: 0; }

/* 已安装列表 */
.tp-section { margin-bottom: 18px; }
.tp-section .section-label { margin-bottom: 12px; }
.tp-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.tap-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 13px 16px;
  position: relative;
  overflow: hidden;
}
.tap-card::before {
  content: "";
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--info);
  opacity: 0.75;
}
.tap-info { flex: 1; min-width: 0; }
.tap-name {
  font-family: var(--font-mono);
  font-weight: 600;
  font-size: 13px;
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 3px;
}
.tap-official { font-size: 10px; }
.tap-desc {
  font-size: 11.5px;
  color: var(--text-3);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-bottom: 5px;
}
.tap-url {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: #7CB8FF;
  background: transparent;
  border: none;
  padding: 0;
  cursor: pointer;
}
.tap-url:hover { text-decoration: underline; }
.tap-actions { display: flex; gap: 6px; flex-shrink: 0; }

/* 确认弹窗 */
.confirm-overlay {
  position: fixed;
  inset: 0;
  background: rgba(2, 5, 14, 0.55);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.confirm-dialog {
  width: 88%;
  max-width: 380px;
  padding: 24px;
  text-align: center;
  background: var(--surface-strong);
}
.cd-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 50px;
  height: 50px;
  margin: 0 auto 12px;
  border-radius: 16px;
  background: var(--danger-soft);
  color: var(--danger);
  box-shadow: inset 0 0 0 1px rgba(255, 69, 58, 0.3);
}
.confirm-dialog h3 {
  margin: 0 0 10px;
  font-size: 15px;
  color: var(--text-1);
}
.confirm-dialog p {
  margin: 0 0 20px;
  font-size: 12.5px;
  color: var(--text-2);
  font-family: var(--font-mono);
}
.cd-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
}

</style>
