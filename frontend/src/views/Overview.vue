<script setup>
/**
 * Overview — 概览页：统计 + 服务组 + 最近安装
 */
import { computed } from 'vue'
import BaseIcon from '../components/BaseIcon.vue'
import LaunchPad from './LaunchPad.vue'

const props = defineProps({
  data: { type: Object, required: true },
  dockerCount: { type: Number, default: 0 },
  isProcessing: { type: Boolean, default: false }
})

const emit = defineEmits(['show-toast'])

// 统计数据（全部来自真实数据）
const stats = computed(() => ({
  formulae: props.data.formulae?.length || 0,
  casks: props.data.casks?.length || 0,
  taps: props.data.taps?.length || 0,
  docker: props.dockerCount || 0,
  total: (props.data.formulae?.length || 0) + (props.data.casks?.length || 0)
}))

const statCards = computed(() => [
  { key: 'total', label: '已安装软件', value: stats.value.total, icon: 'package', accent: 'amber' },
  { key: 'formulae', label: '命令行工具', value: stats.value.formulae, icon: 'terminal', accent: 'blue' },
  { key: 'casks', label: 'GUI 应用', value: stats.value.casks, icon: 'apps', accent: 'purple' },
  { key: 'taps', label: 'Taps 源', value: stats.value.taps, icon: 'tap', accent: 'cyan' },
  { key: 'docker', label: 'Docker 容器', value: stats.value.docker, icon: 'docker', accent: 'electric' }
])

// 最近安装的软件（列表前 5 个）
const recentItems = computed(() => {
  const all = [
    ...(props.data.formulae || []).map(f => ({ ...f, type: 'formula' })),
    ...(props.data.casks || []).map(c => ({ ...c, type: 'cask' }))
  ]
  return all.slice(0, 5)
})
</script>

<template>
  <div class="overview-page">
    <!-- 欢迎横幅 -->
    <section class="hero glass-panel">
      <div class="hero-aurora" aria-hidden="true"></div>
      <div class="hero-body">
        <h2 class="hero-title">Brew Manager</h2>
        <p class="hero-desc">一站式管理 Homebrew 软件包、后台服务与 Docker 容器</p>
      </div>
      <img class="hero-logo" src="../assets/images/logo.png" width="46" height="46" alt="" />
    </section>

    <!-- 统计卡片 -->
    <section class="stats-grid">
      <div v-for="card in statCards" :key="card.key" class="stat-card glass-card" :class="'accent-' + card.accent">
        <span class="stat-icon"><BaseIcon :name="card.icon" :size="19" /></span>
        <div class="stat-info">
          <div class="stat-value">{{ card.value }}</div>
          <div class="stat-label">{{ card.label }}</div>
        </div>
      </div>
    </section>

    <!-- 服务组面板 -->
    <LaunchPad @show-toast="(payload) => emit('show-toast', payload)" />

    <!-- 最近安装 -->
    <section v-if="recentItems.length > 0" class="recent-section">
      <div class="section-label"><span class="sl-accent"></span>已安装软件</div>
      <div class="recent-list">
        <div v-for="item in recentItems" :key="item.type + '-' + item.name" class="recent-item glass-card">
          <span class="recent-type" :class="item.type">
            <BaseIcon :name="item.type === 'formula' ? 'terminal' : 'apps'" :size="13" />
          </span>
          <span class="recent-name">{{ item.name }}</span>
          <span class="recent-version">{{ item.version }}</span>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.overview-page {
  display: flex;
  flex-direction: column;
  gap: 24px;
  padding-bottom: 10px;
}

/* 欢迎横幅 */
.hero {
  position: relative;
  overflow: hidden;
  padding: 26px 28px;
  border-radius: var(--radius-xl);
}
.hero-aurora {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(420px 180px at 12% 0%, rgba(125, 92, 255, 0.30), transparent 65%),
    radial-gradient(520px 220px at 88% 100%, rgba(10, 132, 255, 0.26), transparent 62%);
  pointer-events: none;
}
.hero-body { position: relative; }
.hero-title {
  margin: 0;
  font-size: 23px;
  font-weight: 800;
  letter-spacing: -0.4px;
  background: linear-gradient(120deg, #FFFFFF 30%, #9DC1FF 70%, #B9A8FF 100%);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}
.hero-desc {
  margin-top: 7px;
  font-size: 13px;
  color: var(--text-2);
}
.hero-logo {
  position: absolute;
  right: 26px;
  top: 50%;
  transform: translateY(-50%) rotate(0deg);
  border-radius: 12px;
  box-shadow: 0 10px 30px rgba(10, 132, 255, 0.4);
  opacity: 0.95;
}

/* 统计卡片 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 14px;
}
.stat-card {
  display: flex;
  align-items: center;
  gap: 13px;
  padding: 16px 17px;
  position: relative;
  overflow: hidden;
}
.stat-card::after {
  content: "";
  position: absolute;
  right: -22px;
  top: -22px;
  width: 76px;
  height: 76px;
  border-radius: 50%;
  opacity: 0.16;
  background: currentColor;
  color: var(--text-3);
}
.stat-card.accent-amber::after { color: var(--warning); }
.stat-card.accent-blue::after { color: var(--primary); }
.stat-card.accent-purple::after { color: var(--secondary); }
.stat-card.accent-cyan::after { color: var(--info); }
.stat-card.accent-electric::after { color: #00C7FF; }

.stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  flex-shrink: 0;
}
.accent-amber .stat-icon { background: var(--warning-soft); color: var(--warning); }
.accent-blue .stat-icon { background: var(--primary-soft); color: #7CB8FF; }
.accent-purple .stat-icon { background: var(--secondary-soft); color: #B9A8FF; }
.accent-cyan .stat-icon { background: var(--info-soft); color: var(--info); }
.accent-electric .stat-icon { background: rgba(0, 199, 255, 0.14); color: #00C7FF; }

.stat-value {
  font-size: 22px;
  font-weight: 800;
  line-height: 1.1;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.4px;
}
.stat-label {
  font-size: 11.5px;
  color: var(--text-3);
  margin-top: 2px;
}

/* 最近安装 */
.recent-list {
  margin-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.recent-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 15px;
}
.recent-type {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 8px;
  flex-shrink: 0;
}
.recent-type.formula { background: var(--primary-soft); color: #7CB8FF; }
.recent-type.cask { background: var(--secondary-soft); color: #B9A8FF; }
.recent-name {
  flex: 1;
  font-family: var(--font-mono);
  font-size: 12.5px;
  color: var(--text-1);
}
.recent-version {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: var(--text-3);
}

@media (max-width: 1180px) {
  .stats-grid { grid-template-columns: repeat(6, 1fr); }
  .stat-card { grid-column: span 2; }
  .stat-card:nth-child(4) { grid-column: 2 / span 2; }
  .stat-card:nth-child(5) { grid-column: 4 / span 2; }
}
</style>
