<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { GetDockerContainers, StartDockerContainer, StopDockerContainer, StartDocker } from '../../wailsjs/go/main/App'

const emit = defineEmits(['update-count', 'show-toast'])

const containers = ref([])
const loading = ref(true)
const error = ref('')
const errorType = ref('') // 'not_running' | 'not_installed' | ''
const processingMap = ref(new Map())
const localSearch = ref('')
const startingDocker = ref(false)
const dockerPollTimer = ref(null)

const filteredContainers = computed(() => {
  if (!localSearch.value) return containers.value
  const query = localSearch.value.toLowerCase()
  return containers.value.filter(c => 
    c.name.toLowerCase().includes(query) || 
    c.image.toLowerCase().includes(query)
  )
})

const runningCount = computed(() => {
  return containers.value.filter(c => c.state === 'running').length
})

async function loadContainers() {
  loading.value = true
  error.value = ''
  errorType.value = ''
  try {
    const result = await GetDockerContainers()
    if (!result.success) {
      error.value = result.message
      // 区分 Docker 未启动和未安装
      if (result.data === 'not_running') {
        errorType.value = 'not_running'
      } else if (result.message === 'Docker 未安装') {
        errorType.value = 'not_installed'
      }
      containers.value = []
    } else {
      containers.value = result.data || []
    }
    // 通知父组件更新数量
    emit('update-count')
  } catch (e) {
    error.value = '无法连接 Docker，请确认 Docker Desktop 已启动'
    errorType.value = 'not_running'
  } finally {
    loading.value = false
  }
}

async function startContainer(container) {
  const key = container.id
  processingMap.value.set(key, true)
  try {
    const result = await StartDockerContainer(container.id)
    if (result.success) {
      await loadContainers()
    } else {
      emit('show-toast', { msg: result.message, type: 'error' })
    }
  } finally {
    processingMap.value.delete(key)
  }
}

async function stopContainer(container) {
  const key = container.id
  processingMap.value.set(key, true)
  try {
    const result = await StopDockerContainer(container.id)
    if (result.success) {
      await loadContainers()
    } else {
      emit('show-toast', { msg: result.message, type: 'error' })
    }
  } finally {
    processingMap.value.delete(key)
  }
}

function isProcessing(id) {
  return processingMap.value.has(id)
}

async function handleStartDocker() {
  startingDocker.value = true
  try {
    const result = await StartDocker()
    if (result.success) {
      emit('show-toast', { msg: result.message, type: 'success' })
      // 轮询等待 Docker 就绪，每 3 秒检测一次，最多 60 秒
      let attempts = 0
      dockerPollTimer.value = setInterval(async () => {
        attempts++
        try {
          const res = await GetDockerContainers()
          if (res.success) {
            clearInterval(dockerPollTimer.value)
            dockerPollTimer.value = null
            startingDocker.value = false
            await loadContainers()
          } else if (attempts >= 20) {
            clearInterval(dockerPollTimer.value)
            dockerPollTimer.value = null
            startingDocker.value = false
            emit('show-toast', { msg: 'Docker 启动超时，请手动检查', type: 'error' })
          }
        } catch {
          // 继续等待
        }
      }, 3000)
    } else {
      emit('show-toast', { msg: result.message, type: 'error' })
      startingDocker.value = false
    }
  } catch (err) {
    emit('show-toast', { msg: '启动 Docker 失败: ' + err, type: 'error' })
    startingDocker.value = false
  }
}

onMounted(() => {
  loadContainers()
})

onUnmounted(() => {
  if (dockerPollTimer.value) {
    clearInterval(dockerPollTimer.value)
  }
})
</script>

<template>
  <div class="docker-page">
    <div class="page-head">
      <div class="page-heading">
        <h2 class="pt">Docker 容器</h2>
        <p class="pd">容器运行状态与启停管理</p>
      </div>
      <div class="head-stats">
        <span class="count-pill dk-running">{{ runningCount }} 运行中</span>
        <span class="count-pill">{{ containers.length }} 总计</span>
      </div>
    </div>

    <!-- 本地搜索 -->
    <div class="toolbar-row">
      <div class="search-field">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z"/><path d="M21 21l-4.35-4.35"/></svg>
        <input v-model="localSearch" type="text" placeholder="搜索容器名称或镜像..." />
      </div>
      <button class="btn btn-ghost" @click="loadContainers" :disabled="loading" title="重新加载">
        <span v-if="loading" class="spinner"></span>
        <svg v-else width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/></svg>
      </button>
    </div>

    <!-- 加载中 -->
    <div v-if="loading && containers.length === 0" class="dk-loading">
      <span class="spinner lg"></span>
      <p>加载容器列表...</p>
    </div>

    <!-- 错误提示 -->
    <div v-else-if="error" class="empty-block dk-error">
      <span class="eb-icon warn-ico">
        <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
      </span>
      <p>{{ error }}</p>
      <div class="dk-error-actions">
        <button
          v-if="errorType === 'not_running'"
          class="btn btn-primary"
          :disabled="startingDocker"
          @click="handleStartDocker"
        >
          <span v-if="startingDocker" class="spinner"></span>
          <svg v-else width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><polygon points="5 3 19 12 5 21 5 3"/></svg>
          {{ startingDocker ? '正在启动 Docker...' : '一键启动 Docker' }}
        </button>
        <button class="btn btn-ghost" @click="loadContainers">重试</button>
      </div>
    </div>

    <!-- 容器列表 -->
    <div v-else class="dk-list scroll-slim">
      <div
        v-for="container in filteredContainers"
        :key="container.id"
        class="dk-card glass-card"
        :class="container.state"
      >
        <span class="dk-dot" :class="container.state"></span>

        <div class="dk-info">
          <div class="dk-name-row">
            <span class="dk-name">{{ container.name }}</span>
            <span class="pill" :class="container.state === 'running' ? 'running' : (container.state === 'paused' ? 'paused' : 'stopped')">
              {{ container.state === 'running' ? '运行中' : (container.state === 'paused' ? '已暂停' : '已退出') }}
            </span>
          </div>
          <div class="dk-meta">
            <span class="dk-meta-item" :title="container.image">
              <em>镜像</em>{{ container.image }}
            </span>
            <span v-if="container.ports" class="dk-meta-item">
              <em>端口</em>{{ container.ports }}
            </span>
          </div>
          <div class="dk-status">{{ container.status }}</div>
        </div>

        <div class="dk-actions">
          <button
            v-if="container.state === 'running'"
            class="btn btn-danger"
            :disabled="isProcessing(container.id)"
            @click="stopContainer(container)"
          >
            <span v-if="isProcessing(container.id)" class="spinner"></span>
            <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
            停止
          </button>
          <button
            v-else
            class="btn btn-success"
            :disabled="isProcessing(container.id)"
            @click="startContainer(container)"
          >
            <span v-if="isProcessing(container.id)" class="spinner"></span>
            <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><polygon points="5 3 19 12 5 21 5 3"/></svg>
            启动
          </button>
        </div>
      </div>

      <div v-if="filteredContainers.length === 0 && !loading" class="empty-block">
        <span class="eb-icon">
          <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M20.5 7.3 12 3 3.5 7.3v9.4L12 21l8.5-4.3z"/><path d="M3.5 7.3 12 11.6l8.5-4.3"/><path d="M12 11.6V21"/></svg>
        </span>
        <p v-if="containers.length === 0">暂无 Docker 容器</p>
        <p v-else>未找到匹配的容器</p>
      </div>
    </div>
  </div>
</template>


<style scoped>
.docker-page {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 16px;
}
.head-stats { display: flex; gap: 8px; margin-top: 6px; }
.dk-running {
  background: var(--success-soft);
  border-color: rgba(48, 209, 88, 0.3);
  color: var(--success);
}

.toolbar-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 14px;
}
.toolbar-row .search-field { flex: 1; max-width: 380px; }

.dk-loading {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--text-3);
  font-size: 13px;
}
.spinner.lg { width: 28px; height: 28px; border-width: 2.5px; color: var(--primary); }

.dk-error { padding-top: 70px; }
.dk-error p { color: var(--text-2); max-width: 400px; }
.warn-ico { color: var(--warning); }
.dk-error-actions {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  margin-top: 6px;
}

/* 容器卡片 */
.dk-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-right: 4px;
  padding-bottom: 6px;
}

.dk-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 13px 16px 13px 18px;
  overflow: hidden;
  flex-shrink: 0;
}
.dk-card::before {
  content: "";
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
}
.dk-card.running::before { background: var(--success); box-shadow: 0 0 12px rgba(48, 209, 88, 0.5); }
.dk-card.exited::before { background: rgba(142, 150, 170, 0.45); }
.dk-card.paused::before { background: var(--warning); box-shadow: 0 0 12px rgba(255, 159, 10, 0.4); }

.dk-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  flex-shrink: 0;
}
.dk-dot.running {
  background: var(--success);
  box-shadow: 0 0 9px rgba(48, 209, 88, 0.65);
  animation: dk-pulse 2.2s ease-in-out infinite;
}
.dk-dot.exited { background: #868FA6; }
.dk-dot.paused { background: var(--warning); box-shadow: 0 0 8px rgba(255, 159, 10, 0.5); }

@keyframes dk-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.45; }
}

.dk-info { flex: 1; min-width: 0; }
.dk-name-row {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-bottom: 4px;
}
.dk-name {
  font-family: var(--font-mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--text-1);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.dk-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  font-size: 11.5px;
  color: var(--text-2);
  margin-bottom: 3px;
}
.dk-meta-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.dk-meta-item em {
  font-style: normal;
  font-size: 10px;
  font-weight: 700;
  color: var(--text-3);
  background: rgba(148, 180, 255, 0.08);
  padding: 1px 6px;
  border-radius: 5px;
}
.dk-status {
  font-size: 11px;
  color: var(--text-3);
}

.dk-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}
.dk-actions .btn { height: 29px; padding: 0 13px; font-size: 12px; }

</style>
