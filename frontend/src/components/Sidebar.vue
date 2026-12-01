<script setup>
/**
 * Sidebar — Aurora Glass 侧边导航
 * 顶部拖拽区 / 品牌区 / SVG 线性图标导航 / 底部刷新与版本
 */
import BaseIcon from './BaseIcon.vue'

const props = defineProps({
  currentTab: { type: String, required: true },
  stats: { type: Object, default: () => ({ gui: 0, tui: 0, taps: 0, docker: 0 }) },
  isLoading: { type: Boolean, default: false },
  refreshProgress: { type: Object, default: () => ({ isRefreshing: false, progress: 0, lastRefreshTime: null }) }
})

const emit = defineEmits(['change-tab', 'refresh'])

const appVersion = __APP_VERSION__

const tabs = [
  { id: 'overview', label: '概览', icon: 'overview' },
  { id: 'gui', label: 'GUI 应用', icon: 'apps' },
  { id: 'tui', label: '命令行工具', icon: 'terminal' },
  { id: 'taps', label: 'Taps', icon: 'tap' },
  { id: 'docker', label: 'Docker', icon: 'docker' }
]

const badges = { gui: 'gui', tui: 'tui', taps: 'taps', docker: 'docker' }

function handleTabClick(tabId) {
  emit('change-tab', tabId)
}

function handleRefresh() {
  emit('refresh')
}

/** 格式化下次自动刷新倒计时 */
function formatTimeLeft(progress) {
  if (!props.refreshProgress.lastRefreshTime || progress >= 100) {
    return '即将刷新...'
  }
  const totalSeconds = 120
  const elapsed = Math.floor((progress / 100) * totalSeconds)
  const remaining = totalSeconds - elapsed
  const minutes = Math.floor(remaining / 60)
  let seconds = String(remaining % 60)
  if (seconds.length < 2) seconds = '0' + seconds
  return minutes + ':' + seconds + ' 后刷新'
}
</script>

<template>
  <aside class="sidebar">
    <!-- 顶部拖拽区（避开左上角红绿灯） -->
    <div class="sidebar-drag-region"></div>

    <!-- 品牌区 -->
    <header class="brand">
      <img class="brand-logo" src="../assets/images/logo.png" width="34" height="34" alt="Brew Manager" />
      <div class="brand-text">
        <h1 class="brand-name">Brew Manager</h1>
        <span class="brand-sub">Homebrew 控制台</span>
      </div>
    </header>

    <!-- 导航 -->
    <nav class="nav scroll-slim">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        class="nav-item"
        :class="{ active: currentTab === tab.id }"
        @click="handleTabClick(tab.id)"
      >
        <span class="nav-icon-wrap"><BaseIcon :name="tab.icon" :size="17" /></span>
        <span class="nav-label">{{ tab.label }}</span>
        <span v-if="stats[badges[tab.id]] !== undefined" class="count-pill nav-badge">{{ stats[badges[tab.id]] }}</span>
      </button>
    </nav>

    <!-- 底部：刷新 / 进度 / 版本 -->
    <footer class="sidebar-footer">
      <button
        class="refresh-btn"
        @click="handleRefresh"
        :disabled="isLoading || refreshProgress.isRefreshing"
      >
        <span v-if="refreshProgress.isRefreshing" class="spinner"></span>
        <BaseIcon v-else name="refresh" :size="15" />
        <span class="refresh-label">{{ refreshProgress.isRefreshing ? '正在刷新...' : '立即刷新' }}</span>
      </button>

      <div class="progress-track" role="presentation">
        <div class="progress-fill" :style="{ width: refreshProgress.progress + '%' }"></div>
      </div>
      <div class="progress-caption">{{ formatTimeLeft(refreshProgress.progress) }}</div>

      <div class="version-row">
        <span class="v-dot"></span>
        <span>v{{ appVersion }}</span>
      </div>
    </footer>
  </aside>
</template>

<style scoped>
.sidebar {
  width: 226px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: linear-gradient(180deg, rgba(12, 23, 46, 0.78) 0%, rgba(7, 14, 30, 0.66) 100%);
  border-right: 1px solid var(--border-1);
  backdrop-filter: blur(24px) saturate(160%);
  position: relative;
  z-index: 2;
}

.sidebar-drag-region {
  --wails-draggable: drag;
  height: 42px;
  flex-shrink: 0;
}

/* 品牌区 */
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 2px 18px 18px;
}
.brand-logo {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  box-shadow: 0 4px 14px rgba(10, 132, 255, 0.35);
}
.brand-name {
  margin: 0;
  font-size: 14.5px;
  font-weight: 700;
  letter-spacing: -0.2px;
  color: var(--text-1);
}
.brand-sub {
  display: block;
  font-size: 10.5px;
  color: var(--text-3);
  margin-top: 1px;
}

/* 导航 */
.nav {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 4px 12px;
  overflow-y: auto;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 9px 11px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 10px;
  color: var(--text-2);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all var(--dur) var(--ease);
  text-align: left;
  -webkit-app-region: no-drag;
}
.nav-item:hover {
  background: var(--surface-hover);
  color: var(--text-1);
}
.nav-item.active {
  background: linear-gradient(135deg, rgba(10, 132, 255, 0.22), rgba(125, 92, 255, 0.20));
  border-color: rgba(10, 132, 255, 0.28);
  color: #fff;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.08), 0 4px 16px rgba(10, 132, 255, 0.16);
}
.nav-item.active .nav-icon-wrap { color: #7CB8FF; }
.nav-icon-wrap {
  display: flex;
  align-items: center;
  width: 20px;
  color: var(--text-3);
  transition: color var(--dur) var(--ease);
}
.nav-item:hover .nav-icon-wrap { color: var(--text-2); }
.nav-label { flex: 1; }
.nav-badge { font-variant-numeric: tabular-nums; }
.nav-item.active .nav-badge {
  background: rgba(10, 132, 255, 0.30);
  border-color: rgba(10, 132, 255, 0.4);
  color: #CFE5FF;
}

/* 底部 */
.sidebar-footer {
  padding: 14px 14px 14px;
  border-top: 1px solid var(--border-1);
  margin-top: 10px;
}
.refresh-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  height: 34px;
  background: var(--primary-soft);
  border: 1px solid rgba(10, 132, 255, 0.30);
  border-radius: 9px;
  color: #7CB8FF;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  transition: all var(--dur) var(--ease);
}
.refresh-btn:hover:not(:disabled) {
  background: rgba(10, 132, 255, 0.26);
  color: #A9D1FF;
}
.refresh-btn:disabled { opacity: 0.55; cursor: not-allowed; }
.refresh-label { flex: none; }

.progress-track {
  height: 3.5px;
  margin-top: 11px;
  background: rgba(148, 180, 255, 0.10);
  border-radius: 99px;
  overflow: hidden;
}
.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--primary), var(--secondary));
  border-radius: 99px;
  transition: width 1s linear;
}
.progress-caption {
  font-size: 10.5px;
  color: var(--text-3);
  text-align: center;
  margin-top: 7px;
  font-variant-numeric: tabular-nums;
}

.version-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 11px;
  color: var(--text-3);
  padding-top: 10px;
  letter-spacing: 0.3px;
}
.v-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--success);
  box-shadow: 0 0 6px rgba(48, 209, 88, 0.7);
}
</style>
