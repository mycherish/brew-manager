<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useBrew } from './composables/useBrew'
import Sidebar from './components/Sidebar.vue'
import Toast from './components/Toast.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import Overview from './views/Overview.vue'
import GuiApps from './views/GuiApps.vue'
import TuiTools from './views/TuiTools.vue'
import TapsPage from './views/TapsPage.vue'
import DockerContainers from './views/DockerContainers.vue'

const {
  data, currentTab, setCurrentTab, stats,
  processingMap, toast, showToast,
  refreshProgress, // 自动刷新进度
  updateList, refreshCurrentTab,
  handleService, handleRestart,
  handleAddTap, handleRemoveTap, handleUpdateTap, handleUpdateAllTaps,
  startAutoRefresh, stopAutoRefresh,
  updateDockerCount,
  confirmDialog,
  detectAbnormalPackages,
  handleUninstall,
  confirmResult,
} = useBrew()

// 切换 tab
function handleChangeTab(tabId) {
  setCurrentTab(tabId)
  refreshCurrentTab()
}

// 手动刷新
function handleRefresh() {
  refreshCurrentTab()
}

// 启动时更新数据 + 启动定时刷新 + 异常检测
onMounted(async () => {
  await updateList()
  // 启动定时刷新
  startAutoRefresh()
  // 异步执行异常检测
  detectAbnormalPackages()
})

// 组件卸载时停止定时器
onUnmounted(() => {
  stopAutoRefresh()
})
</script>

<template>
  <div class="app-container">
    <!-- 极光背景层 -->
    <div class="aurora-bg">
      <div class="base"></div>
      <i class="blob b1"></i>
      <i class="blob b2"></i>
      <i class="blob b3"></i>
    </div>

    <!-- 左侧导航 -->
    <Sidebar
      :current-tab="currentTab"
      :stats="stats"
      :is-loading="data.loading"
      :refresh-progress="refreshProgress"
      @change-tab="handleChangeTab"
      @refresh="handleRefresh"
    />

    <!-- 主内容区域 -->
    <main class="main-column">
      <!-- 顶部窗口拖拽区 -->
      <div class="top-drag-strip"></div>

      <!-- 加载状态 -->
      <div v-if="data.loading && !data.formulae.length" class="loading-overlay">
        <div class="loader-content glass-panel">
          <div class="spinner loader-spinner"></div>
          <p>正在同步 Homebrew 数据...</p>
        </div>
      </div>

      <!-- 页面内容 -->
      <div v-else class="page-viewport scroll-slim">
        <!-- 概览页 -->
        <Overview
          v-if="currentTab === 'overview'"
          :data="data"
          :docker-count="stats.docker"
          :is-processing="data.loading"
          @show-toast="({ msg, type }) => showToast(msg, type)"
        />

        <!-- GUI 应用页 -->
        <GuiApps
          v-else-if="currentTab === 'gui'"
          :casks="data.casks"
          :processing-map="processingMap"
          @action="handleService"
          @restart="handleRestart"
          @uninstall="handleUninstall"
        />

        <!-- TUI 工具页 -->
        <TuiTools
          v-else-if="currentTab === 'tui'"
          :formulae="data.formulae"
          :processing-map="processingMap"
          @action="handleService"
          @restart="handleRestart"
          @uninstall="handleUninstall"
        />

        <!-- Taps 管理页 -->
        <TapsPage
          v-else-if="currentTab === 'taps'"
          :taps="data.taps"
          :is-processing="data.loading"
          :processing-map="processingMap"
          @add="handleAddTap"
          @remove="handleRemoveTap"
          @update="handleUpdateTap"
          @update-all="handleUpdateAllTaps"
        />

        <!-- Docker 容器页 -->
        <DockerContainers
          v-else-if="currentTab === 'docker'"
          @update-count="updateDockerCount"
          @show-toast="({ msg, type }) => showToast(msg, type)"
        />
      </div>
    </main>

    <!-- Toast 提示 -->
    <Toast v-if="toast.show" :msg="toast.msg" :type="toast.type" />
    <!-- 确认对话框 -->
    <ConfirmDialog
      :show="confirmDialog.show"
      :title="confirmDialog.title"
      :message="confirmDialog.message"
      :extra="confirmDialog.extra"
      :type="confirmDialog.type"
      :show-checkbox="confirmDialog.showCheckbox"
      :checkbox-label="confirmDialog.checkboxLabel"
      :confirm-text="confirmDialog.confirmText"
      :cancel-text="confirmDialog.cancelText"
      :confirm-disabled="confirmDialog.confirmDisabled"
      @confirm="(checkboxValue) => confirmResult(true, checkboxValue)"
      @cancel="() => confirmResult(false, false)"
    />
  </div>
</template>

<style>
@import "./assets/main.css";

.app-container {
  height: 100vh;
  display: flex;
  color: var(--text-1);
  background: var(--bg-deep);
  overflow: hidden;
  position: relative;
}

.main-column {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  position: relative;
  z-index: 1;
}

/* 主区域顶部窗口拖拽条 */
.top-drag-strip {
  --wails-draggable: drag;
  height: 40px;
  flex-shrink: 0;
}

.page-viewport {
  flex: 1;
  overflow-y: auto;
  padding: 2px 24px 26px;
  min-height: 0;
}

/* 首次同步数据的全屏加载态 */
.loading-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 50;
}
.loader-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  padding: 34px 52px;
  color: var(--text-2);
  font-size: 13px;
}
.loader-spinner {
  width: 30px;
  height: 30px;
  border-width: 2.5px;
  color: var(--primary);
}
</style>
