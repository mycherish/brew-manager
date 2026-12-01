<script setup>
/**
 * ItemCard — 软件条目卡片（GUI 应用 / 命令行工具共用）
 * @prop item       软件对象数据
 * @prop type       'formula' | 'cask'
 * @prop isProcessing   当前项是否处理中
 * @prop showUninstall  是否显示卸载按钮
 */
defineProps({
  item: { type: Object, required: true },
  type: { type: String, default: 'formula' },
  isProcessing: { type: Boolean, default: false },
  showUninstall: { type: Boolean, default: true },
})

defineEmits(['action', 'restart', 'uninstall'])
</script>

<template>
  <div class="item-card glass-card" :class="{ 'is-processing': isProcessing }">
    <div class="item-identity">
      <div class="icon-frame">
        <img v-if="item.iconBase64 && type === 'cask'" :src="'data:image/png;base64,' + item.iconBase64" class="app-icon" />
        <span v-else class="app-placeholder"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/><path d="M3.27 6.96 12 12.01l8.73-5.05"/><path d="M12 22.08V12"/></svg></span>
      </div>

      <div class="info-meta">
        <div class="name-row">
          <span class="name">{{ item.name }}</span>
          <span v-if="item.abnormal" class="abnormal-badge" title="文件可能缺失，建议强制卸载">
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="#FF9F0A" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/>
              <line x1="12" y1="9" x2="12" y2="13"/>
              <line x1="12" y1="17" x2="12.01" y2="17"/>
            </svg>
            <em>异常</em>
          </span>
        </div>
        <span class="version">{{ item.version }}</span>
      </div>
    </div>

    <div class="item-actions">
      <template v-if="type === 'formula' && item.status !== 'none_tool'">
        <button class="btn-icon" @click.stop="$emit('restart', item.name)" :disabled="isProcessing" title="重启服务">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/>
            <path d="M21 3v5h-5"/>
          </svg>
        </button>

        <button @click="$emit('action', item)" class="svc-btn" :class="item.status === 'started' ? 'stop' : 'start'" :disabled="isProcessing">
          <span v-if="isProcessing" class="spinner"></span>
          <span>{{ item.status === 'started' ? '停止' : '启动' }}</span>
        </button>
      </template>

      <button v-if="showUninstall" class="btn-icon danger uninstall" @click.stop="$emit('uninstall', item)" :disabled="isProcessing"
              :title="item.abnormal ? '强制卸载（文件已缺失）' : '卸载'">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="3 6 5 6 21 6"/>
          <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
          <line x1="10" y1="11" x2="10" y2="17"/>
          <line x1="14" y1="11" x2="14" y2="17"/>
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.item-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 14px;
  min-height: 62px;
}

.is-processing { opacity: 0.62; }

.item-identity {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.icon-frame {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  background: rgba(8, 16, 34, 0.55);
  border: 1px solid var(--border-1);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  flex-shrink: 0;
}
.app-placeholder { color: var(--text-3); }
.app-icon {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.info-meta {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}
.name-row {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}
.name {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-1);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.version {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text-3);
}

.abnormal-badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex-shrink: 0;
  cursor: help;
}
.abnormal-badge em {
  font-style: normal;
  font-size: 10px;
  font-weight: 700;
  color: var(--warning);
}

.item-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.svc-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border-radius: 7px;
  border: 1px solid transparent;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all var(--dur) var(--ease);
  min-width: 52px;
  justify-content: center;
}
.svc-btn.start {
  background: var(--success-soft);
  border-color: rgba(48, 209, 88, 0.28);
  color: var(--success);
}
.svc-btn.start:hover:not(:disabled) { background: rgba(48, 209, 88, 0.26); }
.svc-btn.stop {
  background: var(--danger-soft);
  border-color: rgba(255, 69, 58, 0.26);
  color: var(--danger);
}
.svc-btn.stop:hover:not(:disabled) { background: rgba(255, 69, 58, 0.26); }
.svc-btn:disabled { opacity: 0.5; cursor: not-allowed; }

.uninstall:hover:not(:disabled) { transform: translateY(-1px); }
</style>
