<script setup>
import { ref, computed } from 'vue'
import BaseIcon from '../components/BaseIcon.vue'
import ItemCard from '../components/ItemCard.vue'

const props = defineProps({
  formulae: {
    type: Array,
    default: () => []
  },
  processingMap: {
    type: Map,
    default: () => new Map()
  }
})

const emit = defineEmits(['action', 'restart', 'uninstall'])

const localSearch = ref('')
const listFilter = ref('all')

const filteredFormulae = computed(() => {
  if (!localSearch.value) return props.formulae
  const query = localSearch.value.toLowerCase()
  return props.formulae.filter(formula =>
    formula.name.toLowerCase().includes(query)
  )
})

// 纯 UI 层筛选：全部 / 运行中 / 已停止 / 异常
const visibleFormulae = computed(() => {
  if (listFilter.value === 'started') return filteredFormulae.value.filter(f => f.status === 'started')
  if (listFilter.value === 'stopped') return filteredFormulae.value.filter(f => f.status !== 'started' && f.status !== 'none_tool')
  if (listFilter.value === 'abnormal') return filteredFormulae.value.filter(f => f.abnormal)
  return filteredFormulae.value
})

const filterOptions = [
  { id: 'all', label: '全部' },
  { id: 'started', label: '运行中' },
  { id: 'stopped', label: '已停止' },
  { id: 'abnormal', label: '异常' }
]

function handleAction(item) {
  emit('action', item)
}

function handleRestart(name) {
  emit('restart', name)
}

function handleUninstall(item) {
  emit('uninstall', item, false) // false = isCask (formula)
}
</script>

<template>
  <div class="tui-page">
    <div class="page-head">
      <div class="page-heading">
        <h2 class="pt">命令行工具</h2>
        <p class="pd">Homebrew Formulae 与后台服务管理</p>
      </div>
      <span class="count-pill">{{ visibleFormulae.length }} 个工具</span>
    </div>

    <!-- 工具栏 -->
    <div class="toolbar-row">
      <div class="search-field">
        <BaseIcon name="search" :size="15" />
        <input v-model="localSearch" type="text" placeholder="搜索已安装的工具..." />
      </div>
      <div class="seg">
        <button
          v-for="opt in filterOptions"
          :key="opt.id"
          :class="{ active: listFilter === opt.id }"
          @click="listFilter = opt.id"
        >{{ opt.label }}</button>
      </div>
    </div>

    <!-- 工具列表 -->
    <div class="tools-list scroll-slim">
      <ItemCard
        v-for="item in visibleFormulae"
        :key="item.name"
        type="formula"
        :item="item"
        :is-processing="processingMap.has(item.name)"
        @action="handleAction"
        @restart="handleRestart"
        @uninstall="handleUninstall"
      />

      <div v-if="visibleFormulae.length === 0" class="empty-block">
        <span class="eb-icon"><BaseIcon name="terminal" :size="26" /></span>
        <p v-if="formulae.length === 0">暂无安装的命令行工具</p>
        <p v-else>未找到匹配的工具</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tui-page {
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
.page-head .count-pill { margin-top: 6px; }

.toolbar-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 14px;
}
.toolbar-row .search-field { flex: 1; max-width: 380px; }

.seg {
  display: inline-flex;
  padding: 3px;
  gap: 2px;
  background: rgba(8, 16, 32, 0.5);
  border: 1px solid var(--border-1);
  border-radius: 10px;
}
.seg button {
  padding: 5px 14px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-3);
  background: transparent;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all var(--dur) var(--ease);
}
.seg button:hover { color: var(--text-1); }
.seg button.active {
  background: linear-gradient(135deg, rgba(10, 132, 255, 0.30), rgba(125, 92, 255, 0.28));
  color: #fff;
}

.tools-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-right: 4px;
  padding-bottom: 6px;
}
</style>
