<script setup>
import { ref, computed } from 'vue'
import BaseIcon from '../components/BaseIcon.vue'
import ItemCard from '../components/ItemCard.vue'

const props = defineProps({
  casks: {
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

const filteredCasks = computed(() => {
  if (!localSearch.value) return props.casks
  const query = localSearch.value.toLowerCase()
  return props.casks.filter(cask =>
    cask.name.toLowerCase().includes(query)
  )
})

// 纯 UI 层筛选：全部 / 异常（不改变业务数据）
const visibleCasks = computed(() => {
  if (listFilter.value === 'abnormal') {
    return filteredCasks.value.filter(c => c.abnormal)
  }
  return filteredCasks.value
})

const filterOptions = [
  { id: 'all', label: '全部' },
  { id: 'abnormal', label: '异常' }
]

function handleAction(item) {
  emit('action', item)
}

function handleRestart(name) {
  emit('restart', name)
}

function handleUninstall(item) {
  emit('uninstall', item, true) // true = isCask
}
</script>

<template>
  <div class="gui-apps-page">
    <div class="page-head">
      <div class="page-heading">
        <h2 class="pt">GUI 应用</h2>
        <p class="pd">通过 Homebrew Cask 安装的图形应用</p>
      </div>
      <span class="count-pill">{{ visibleCasks.length }} 个应用</span>
    </div>

    <!-- 工具栏：搜索 + 筛选 -->
    <div class="toolbar-row">
      <div class="search-field">
        <BaseIcon name="search" :size="15" />
        <input v-model="localSearch" type="text" placeholder="搜索已安装的应用..." />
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

    <!-- 应用列表 -->
    <div class="apps-list scroll-slim">
      <ItemCard
        v-for="item in visibleCasks"
        :key="item.name"
        type="cask"
        :item="item"
        :is-processing="processingMap.has(item.name)"
        @action="handleAction"
        @restart="handleRestart"
        @uninstall="handleUninstall"
      />

      <div v-if="visibleCasks.length === 0" class="empty-block">
        <span class="eb-icon"><BaseIcon name="apps" :size="26" /></span>
        <p v-if="casks.length === 0">暂无安装的 GUI 应用</p>
        <p v-else>未找到匹配的应用</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.gui-apps-page {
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

.apps-list {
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
