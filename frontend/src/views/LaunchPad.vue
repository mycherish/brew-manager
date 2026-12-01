<script setup>
/**
 * LaunchPad - 服务组面板
 * 支持配置服务组（Brew 服务 + Docker 容器），批量启动/停止/重启
 */
import { ref, computed, onMounted } from 'vue'
import { 
  GetLaunchGroups, SaveLaunchGroup, DeleteLaunchGroup, 
  LaunchGroup, StopGroup, RestartGroup, GetAvailableServices 
} from '../../wailsjs/go/main/App'

const emit = defineEmits(['show-toast'])

// 状态
const groups = ref([])
const availableServices = ref({ brew_services: [], docker_containers: [] })
const loading = ref(true)
const launching = ref('') // 正在启动的组名
const stopping = ref('')  // 正在停止的组名
const restarting = ref('') // 正在重启的组名
const launchResults = ref(null) // 操作结果列表

// Modal 状态
const showModal = ref(false)
const editingGroup = ref(null) // null = 新建，有值 = 编辑
const formName = ref('')
const selectedBrew = ref([])
const selectedDocker = ref([])
const saving = ref(false)
const confirmingDelete = ref('') // 正在确认删除的组名

// 筛选
const modalSearch = ref('')
const modalFilter = ref('all') // 'all' | 'brew' | 'docker'

// 过滤后的 Brew 服务
function filteredBrewServices() {
  if (modalFilter.value === 'docker') return []
  if (!modalSearch.value) return availableServices.value.brew_services || []
  const q = modalSearch.value.toLowerCase()
  return (availableServices.value.brew_services || []).filter(s =>
    s.name.toLowerCase().includes(q)
  )
}

// 过滤后的 Docker 容器
function filteredDockerContainers() {
  if (modalFilter.value === 'brew') return []
  if (!modalSearch.value) return availableServices.value.docker_containers || []
  const q = modalSearch.value.toLowerCase()
  return (availableServices.value.docker_containers || []).filter(c =>
    c.name.toLowerCase().includes(q) || c.image.toLowerCase().includes(q)
  )
}

// 服务状态标签
function brewStatusLabel(status) {
  const map = { started: '运行中', stopped: '已停止', none: '已停止' }
  return map[status] || status
}

function containerStateLabel(state) {
  const map = { running: '运行中', exited: '已停止', paused: '已暂停' }
  return map[state] || state
}

// 加载数据
async function loadData() {
  loading.value = true
  try {
    const [g, s] = await Promise.all([
      GetLaunchGroups(),
      GetAvailableServices()
    ])
    groups.value = g || []
    availableServices.value = s || { brew_services: [], docker_containers: [] }
  } catch (err) {
    console.error('加载服务组失败:', err)
  } finally {
    loading.value = false
  }
}

// 打开新建 Modal
function openCreateModal() {
  editingGroup.value = null
  formName.value = ''
  selectedBrew.value = []
  selectedDocker.value = []
  modalSearch.value = ''
  modalFilter.value = 'all'
  showModal.value = true
}

// 打开编辑 Modal
function openEditModal(group) {
  editingGroup.value = group
  formName.value = group.name
  selectedBrew.value = [...(group.brew_services || [])]
  selectedDocker.value = [...(group.docker_containers || [])]
  modalSearch.value = ''
  modalFilter.value = 'all'
  showModal.value = true
}

// 关闭 Modal
function closeModal() {
  showModal.value = false
  editingGroup.value = null
}

// 切换选择
function toggleBrew(name) {
  const idx = selectedBrew.value.indexOf(name)
  if (idx > -1) {
    selectedBrew.value.splice(idx, 1)
  } else {
    selectedBrew.value.push(name)
  }
}

function toggleDocker(name) {
  const idx = selectedDocker.value.indexOf(name)
  if (idx > -1) {
    selectedDocker.value.splice(idx, 1)
  } else {
    selectedDocker.value.push(name)
  }
}

function isBrewSelected(name) {
  return selectedBrew.value.includes(name)
}

function isDockerSelected(name) {
  return selectedDocker.value.includes(name)
}

// 保存服务组
async function handleSave() {
  if (!formName.value.trim()) {
    emit('show-toast', { msg: '请输入服务组名称', type: 'error' })
    return
  }
  if (selectedBrew.value.length === 0 && selectedDocker.value.length === 0) {
    emit('show-toast', { msg: '请至少选择一个服务或容器', type: 'error' })
    return
  }

  saving.value = true
  try {
    const result = await SaveLaunchGroup(formName.value.trim(), selectedBrew.value, selectedDocker.value)
    emit('show-toast', { msg: result.message, type: result.success ? 'success' : 'error' })
    if (result.success) {
      closeModal()
      await loadData()
    }
  } catch (err) {
    emit('show-toast', { msg: '保存失败: ' + err, type: 'error' })
  } finally {
    saving.value = false
  }
}

// 删除服务组 - 点击后显示确认，再次点击确认删除
async function handleDelete(group) {
  if (confirmingDelete.value !== group.name) {
    confirmingDelete.value = group.name
    return
  }
  try {
    const result = await DeleteLaunchGroup(group.name)
    emit('show-toast', { msg: result.message, type: result.success ? 'success' : 'error' })
    if (result.success) {
      confirmingDelete.value = ''
      await loadData()
    }
  } catch (err) {
    emit('show-toast', { msg: '删除失败: ' + err, type: 'error' })
  } finally {
    confirmingDelete.value = ''
  }
}

// 点击外部取消确认
function handleCardClick(group) {
  if (confirmingDelete.value && confirmingDelete.value !== group.name) {
    confirmingDelete.value = ''
  }
}

// 全部启动
async function handleLaunch(group) {
  launching.value = group.name
  launchResults.value = null
  try {
    const result = await LaunchGroup(group.name)
    if (result.success) {
      emit('show-toast', { msg: result.message, type: 'success' })
      launchResults.value = result.data || []
      // 刷新服务状态
      await loadData()
    } else {
      emit('show-toast', { msg: result.message, type: 'error' })
    }
  } catch (err) {
    emit('show-toast', { msg: '启动失败: ' + err, type: 'error' })
  } finally {
    launching.value = ''
  }
}

// 统计项数
function itemCount(group) {
  return (group.brew_services?.length || 0) + (group.docker_containers?.length || 0)
}

// 计算服务组的运行状态
// 'running' = 全部运行, 'partial' = 部分运行, 'stopped' = 全部停止, 'unknown' = 无法判断
function groupStatus(group) {
  const brewSvcs = availableServices.value.brew_services || []
  const dockerCntrs = availableServices.value.docker_containers || []

  // 构建 brew 服务名->状态 映射
  const brewMap = {}
  for (const s of brewSvcs) {
    brewMap[s.name] = s.status
  }
  // 构建 docker 容器名->状态 映射
  const dockerMap = {}
  for (const c of dockerCntrs) {
    dockerMap[c.name] = c.state
  }

  let runningCount = 0
  let totalCount = 0

  // 检查 brew 服务
  for (const name of (group.brew_services || [])) {
    totalCount++
    if (brewMap[name] === 'started') runningCount++
  }
  // 检查 docker 容器
  for (const name of (group.docker_containers || [])) {
    totalCount++
    if (dockerMap[name] === 'running') runningCount++
  }

  if (totalCount === 0) return 'unknown'
  if (runningCount === totalCount) return 'running'
  if (runningCount === 0) return 'stopped'
  return 'partial'
}

// 状态标签文案和样式
function statusLabel(status) {
  const map = { running: '运行中', partial: '部分运行', stopped: '已停止', unknown: '未知' }
  return map[status] || status
}

// 全部停止
async function handleStop(group) {
  stopping.value = group.name
  launchResults.value = null
  try {
    const result = await StopGroup(group.name)
    if (result.success) {
      emit('show-toast', { msg: result.message, type: 'success' })
      launchResults.value = result.data || []
      // 刷新服务状态
      await loadData()
    } else {
      emit('show-toast', { msg: result.message, type: 'error' })
    }
  } catch (err) {
    emit('show-toast', { msg: '停止失败: ' + err, type: 'error' })
  } finally {
    stopping.value = ''
  }
}

// 重启
async function handleRestart(group) {
  restarting.value = group.name
  launchResults.value = null
  try {
    const result = await RestartGroup(group.name)
    if (result.success) {
      emit('show-toast', { msg: result.message, type: 'success' })
      launchResults.value = result.data || []
      // 刷新服务状态
      await loadData()
    } else {
      emit('show-toast', { msg: result.message, type: 'error' })
    }
  } catch (err) {
    emit('show-toast', { msg: '重启失败: ' + err, type: 'error' })
  } finally {
    restarting.value = ''
  }
}

onMounted(() => {
  loadData()
})
</script>

<template>
  <div class="launchpad">
    <div class="lp-head">
      <div class="section-label"><span class="sl-accent"></span>服务组</div>
      <button class="btn btn-primary" @click="openCreateModal">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M12 5v14"/><path d="M5 12h14"/></svg>
        新建服务组
      </button>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="lp-loading">
      <span class="spinner"></span>正在加载服务组...
    </div>

    <!-- 空状态 -->
    <div v-else-if="groups.length === 0" class="empty-block lp-empty">
      <span class="eb-icon">
        <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 4h16a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z"/><path d="M4 13h16a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-5a1 1 0 0 1 1-1z"/><path d="M6.5 7.5h.01"/><path d="M6.5 16.5h.01"/></svg>
      </span>
      <p>还没有服务组，点击"新建服务组"来配置你的开发环境</p>
    </div>

    <!-- 服务组列表 -->
    <div v-else class="lp-groups">
      <div
        v-for="group in groups"
        :key="group.name"
        class="lp-group glass-card"
        :class="groupStatus(group)"
        @click="handleCardClick(group)"
      >
        <div class="lp-group-info">
          <div class="lp-name-row">
            <span class="lp-group-name">{{ group.name }}</span>
            <span class="pill" :class="groupStatus(group) === 'running' ? 'running' : (groupStatus(group) === 'partial' ? 'warning' : 'stopped')">
              {{ statusLabel(groupStatus(group)) }}
            </span>
          </div>
          <div class="lp-meta">
            <span v-if="group.brew_services?.length" class="lp-tag brew">
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/></svg>
              {{ group.brew_services.length }} 个 Brew 服务
            </span>
            <span v-if="group.docker_containers?.length" class="lp-tag docker">
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 4h16a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z"/><path d="M3 9h18"/></svg>
              {{ group.docker_containers.length }} 个容器
            </span>
          </div>
        </div>

        <div class="lp-actions">
          <template v-if="groupStatus(group) === 'running'">
            <button class="btn lp-restart" :disabled="!!restarting || !!stopping || !!launching" @click="handleRestart(group)">
              <span v-if="restarting === group.name" class="spinner"></span>
              <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M23 4v6h-6"/><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/></svg>
              {{ restarting === group.name ? '重启中...' : '重启' }}
            </button>
            <button class="btn btn-danger" :disabled="!!stopping || !!launching || !!restarting" @click="handleStop(group)">
              <span v-if="stopping === group.name" class="spinner"></span>
              <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
              {{ stopping === group.name ? '停止中...' : '全部停止' }}
            </button>
          </template>
          <template v-if="groupStatus(group) === 'partial'">
            <button class="btn btn-success" :disabled="!!launching || !!stopping || !!restarting" @click="handleLaunch(group)">
              <span v-if="launching === group.name" class="spinner"></span>
              <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><polygon points="5 3 19 12 5 21 5 3"/></svg>
              {{ launching === group.name ? '启动中...' : '全部启动' }}
            </button>
            <button class="btn lp-restart" :disabled="!!stopping || !!launching || !!restarting" @click="handleStop(group)">
              <span v-if="stopping === group.name" class="spinner"></span>
              <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
              {{ stopping === group.name ? '停止中...' : '停止' }}
            </button>
          </template>
          <template v-if="groupStatus(group) === 'stopped' || groupStatus(group) === 'unknown'">
            <button class="btn btn-success" :disabled="!!launching || !!stopping || !!restarting" @click="handleLaunch(group)">
              <span v-if="launching === group.name" class="spinner"></span>
              <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><polygon points="5 3 19 12 5 21 5 3"/></svg>
              {{ launching === group.name ? '启动中...' : '全部启动' }}
            </button>
          </template>

          <button class="btn-icon info" @click="openEditModal(group)" title="编辑">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
          </button>
          <button
            class="btn-icon danger lp-delete"
            :class="{ confirming: confirmingDelete === group.name }"
            @click.stop="handleDelete(group)"
            :title="confirmingDelete === group.name ? '再次点击确认删除' : '删除'"
          >
            <svg v-if="confirmingDelete !== group.name" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
            <svg v-else width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
            <span v-if="confirmingDelete === group.name" class="lp-confirm-text">确认删除</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 操作结果 -->
    <div v-if="launchResults" class="lp-results glass-panel">
      <div class="lp-results-head">
        <span class="section-label"><span class="sl-accent"></span>操作结果</span>
        <button class="btn-icon" @click="launchResults = null" title="关闭">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M18 6 6 18"/><path d="M6 6l12 12"/></svg>
        </button>
      </div>
      <div v-for="r in launchResults" :key="r.name + r.type" class="lp-result" :class="r.success ? 'ok' : 'fail'">
        <span class="r-ico">
          <svg v-if="r.success" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>
          <svg v-else width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round"><path d="M18 6 6 18"/><path d="M6 6l12 12"/></svg>
        </span>
        <span class="r-name">{{ r.name }}</span>
        <span class="r-msg">{{ r.message }}</span>
      </div>
    </div>

    <!-- 配置 Modal -->
    <div v-if="showModal" class="lp-modal-overlay" @click.self="closeModal">
      <div class="lp-modal glass-panel">
        <header class="lp-modal-head">
          <h4>{{ editingGroup ? '编辑服务组' : '新建服务组' }}</h4>
          <button class="btn-icon" @click="closeModal" title="关闭">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M18 6 6 18"/><path d="M6 6l12 12"/></svg>
          </button>
        </header>

        <div class="lp-modal-body scroll-slim">
          <label class="lp-field">
            <span class="lp-label">服务组名称</span>
            <input v-model="formName" type="text" class="text-field" placeholder="例如：PHP 开发环境" :disabled="!!editingGroup" />
          </label>

          <div class="lp-modal-search">
            <div class="search-field">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z"/><path d="M21 21l-4.35-4.35"/></svg>
              <input v-model="modalSearch" type="text" placeholder="搜索服务或容器..." />
            </div>
            <div class="seg">
              <button :class="{ active: modalFilter === 'all' }" @click="modalFilter = 'all'">全部</button>
              <button :class="{ active: modalFilter === 'brew' }" @click="modalFilter = 'brew'">Brew 服务</button>
              <button :class="{ active: modalFilter === 'docker' }" @click="modalFilter = 'docker'">Docker 容器</button>
            </div>
          </div>

          <!-- Brew 服务 -->
          <div v-if="modalFilter !== 'docker'" class="lp-check-section">
            <div class="lp-section-head">
              <span>Brew 服务</span>
              <span class="lp-count">{{ selectedBrew.length }} 已选</span>
            </div>
            <div v-if="filteredBrewServices().length === 0" class="lp-no-result">无匹配服务</div>
            <label
              v-for="s in filteredBrewServices()"
              :key="'brew-' + s.name"
              class="lp-check"
              :class="{ checked: isBrewSelected(s.name) }"
            >
              <input type="checkbox" :checked="isBrewSelected(s.name)" @change="toggleBrew(s.name)" />
              <span class="lp-check-name">{{ s.name }}</span>
              <span class="pill" :class="s.status === 'started' ? 'running' : 'stopped'">{{ brewStatusLabel(s.status) }}</span>
            </label>
          </div>

          <!-- Docker 容器 -->
          <div v-if="modalFilter !== 'brew'" class="lp-check-section">
            <div class="lp-section-head">
              <span>Docker 容器</span>
              <span class="lp-count">{{ selectedDocker.length }} 已选</span>
            </div>
            <div v-if="filteredDockerContainers().length === 0" class="lp-no-result">
              {{ availableServices.docker_containers?.length === 0 ? '无容器，请确保 Docker 已启动' : '无匹配容器' }}
            </div>
            <label
              v-for="c in filteredDockerContainers()"
              :key="'docker-' + c.id"
              class="lp-check"
              :class="{ checked: isDockerSelected(c.name) }"
            >
              <input type="checkbox" :checked="isDockerSelected(c.name)" @change="toggleDocker(c.name)" />
              <span class="lp-check-name">{{ c.name }}</span>
              <span class="lp-check-meta">{{ c.image }}</span>
              <span class="pill" :class="c.state === 'running' ? 'running' : (c.state === 'paused' ? 'paused' : 'stopped')">{{ containerStateLabel(c.state) }}</span>
            </label>
          </div>
        </div>

        <footer class="lp-modal-foot">
          <button class="btn btn-ghost" @click="closeModal">取消</button>
          <button class="btn btn-primary" :disabled="saving" @click="handleSave">
            <span v-if="saving" class="spinner"></span>
            {{ saving ? '保存中...' : '保存' }}
          </button>
        </footer>
      </div>
    </div>
  </div>
</template>


<style scoped>
.launchpad {
  margin-top: 6px;
}

.lp-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
}

.lp-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 26px;
  color: var(--text-3);
  font-size: 13px;
  background: var(--surface);
  border: 1px solid var(--border-1);
  border-radius: var(--radius-m);
}

.lp-empty { padding: 34px 20px; }

.lp-groups {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

/* 服务组卡片：状态色左缘 */
.lp-group {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 15px 18px 15px 20px;
  overflow: hidden;
}
.lp-group::before {
  content: "";
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
}
.lp-group.running::before { background: var(--success); box-shadow: 0 0 12px rgba(48, 209, 88, 0.55); }
.lp-group.partial::before { background: var(--warning); box-shadow: 0 0 12px rgba(255, 159, 10, 0.5); }
.lp-group.stopped::before,
.lp-group.unknown::before { background: rgba(142, 150, 170, 0.4); }

.lp-group-info { flex: 1; min-width: 0; }
.lp-name-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 7px;
}
.lp-group-name {
  font-size: 14.5px;
  font-weight: 700;
  letter-spacing: -0.2px;
}
.lp-meta {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.lp-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  font-weight: 600;
  padding: 2.5px 9px;
  border-radius: 999px;
}
.lp-tag.brew { background: var(--warning-soft); color: var(--warning); }
.lp-tag.docker { background: var(--info-soft); color: var(--info); }

.lp-actions {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-shrink: 0;
}
.lp-actions .btn { height: 30px; padding: 0 13px; font-size: 12px; }

.lp-restart {
  background: var(--warning-soft);
  border-color: rgba(255, 159, 10, 0.26);
  color: var(--warning);
}
.lp-restart:hover:not(:disabled) { background: rgba(255, 159, 10, 0.26); }

.lp-delete.confirming {
  width: auto;
  padding: 0 9px;
  gap: 4px;
  background: var(--danger-soft);
  color: var(--danger);
}
.lp-confirm-text { font-size: 11px; font-weight: 700; }

/* 结果面板 */
.lp-results {
  margin-top: 14px;
  overflow: hidden;
}
.lp-results-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px;
  border-bottom: 1px solid var(--border-1);
}
.lp-result {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 16px;
  font-size: 12.5px;
}
.lp-result + .lp-result { border-top: 1px solid rgba(148, 180, 255, 0.05); }
.r-ico {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  flex-shrink: 0;
}
.lp-result.ok .r-ico { background: var(--success-soft); color: var(--success); }
.lp-result.fail .r-ico { background: var(--danger-soft); color: var(--danger); }
.lp-result.fail .r-name, .lp-result.fail .r-msg { color: var(--danger); }
.r-name {
  font-family: var(--font-mono);
  font-size: 12px;
  min-width: 110px;
  color: var(--text-1);
}
.r-msg { color: var(--text-3); font-size: 12px; }

/* Modal */
.lp-modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(2, 5, 14, 0.55);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.lp-modal {
  width: 600px;
  max-width: 92%;
  max-height: 82vh;
  display: flex;
  flex-direction: column;
  background: var(--surface-strong);
  box-shadow: var(--shadow-pop);
}
.lp-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-1);
}
.lp-modal-head h4 {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
}
.lp-modal-body {
  flex: 1;
  overflow-y: auto;
  padding: 16px 20px;
  min-height: 0;
}
.lp-modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 14px 20px;
  border-top: 1px solid var(--border-1);
}

.lp-field { display: block; margin-bottom: 14px; }
.lp-label {
  display: block;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-2);
  margin-bottom: 6px;
}

.lp-modal-search {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-bottom: 16px;
}
.lp-modal-search .search-field { flex: 1; }

.seg {
  display: inline-flex;
  padding: 3px;
  gap: 2px;
  background: rgba(8, 16, 32, 0.55);
  border: 1px solid var(--border-1);
  border-radius: 9px;
  flex-shrink: 0;
}
.seg button {
  padding: 5px 12px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--text-3);
  background: transparent;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all var(--dur) var(--ease);
  white-space: nowrap;
}
.seg button:hover { color: var(--text-1); }
.seg button.active {
  background: linear-gradient(135deg, rgba(10, 132, 255, 0.30), rgba(125, 92, 255, 0.28));
  color: #fff;
}

.lp-check-section { margin-bottom: 16px; }
.lp-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--text-2);
  margin-bottom: 8px;
}
.lp-count {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-3);
  background: rgba(148, 180, 255, 0.08);
  padding: 2px 9px;
  border-radius: 999px;
}
.lp-no-result {
  padding: 16px;
  text-align: center;
  color: var(--text-3);
  font-size: 12px;
}
.lp-check {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 11px;
  border-radius: 9px;
  cursor: pointer;
  border: 1px solid transparent;
  transition: background 0.15s var(--ease), border-color 0.15s var(--ease);
}
.lp-check:hover { background: var(--surface-hover); }
.lp-check.checked {
  background: rgba(10, 132, 255, 0.10);
  border-color: rgba(10, 132, 255, 0.28);
}
.lp-check input[type="checkbox"] {
  accent-color: var(--primary);
  width: 15px;
  height: 15px;
  cursor: pointer;
  flex-shrink: 0;
}
.lp-check-name {
  flex: 1;
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-1);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.lp-check-meta {
  font-size: 11px;
  color: var(--text-3);
  max-width: 170px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 1180px) {
  .lp-modal-search { flex-direction: column; align-items: stretch; }
  .lp-group { flex-wrap: wrap; }
  .lp-actions { justify-content: flex-end; flex-wrap: wrap; }
}

</style>
