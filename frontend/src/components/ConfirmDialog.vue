<template>
  <transition name="dialog-fade">
    <div v-if="show" class="confirm-overlay" @click.self="$emit('cancel')">
      <div class="confirm-dialog glass-panel">
        <span class="confirm-icon" :class="type">
          <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
            <template v-if="type === 'danger'">
              <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/>
              <line x1="12" y1="9" x2="12" y2="13"/>
              <line x1="12" y1="17" x2="12.01" y2="17"/>
            </template>
            <template v-else>
              <circle cx="12" cy="12" r="10"/>
              <path d="M12 16v-4"/>
              <path d="M12 8h.01"/>
            </template>
          </svg>
        </span>
        <h3 class="confirm-title">{{ title }}</h3>
        <p class="confirm-message">{{ message }}</p>
        <p v-if="extra" class="confirm-extra">{{ extra }}</p>
        <label v-if="showCheckbox" class="confirm-checkbox">
          <input type="checkbox" v-model="checkboxValue" />
          <span>{{ checkboxLabel }}</span>
        </label>
        <div class="confirm-actions">
          <button class="btn btn-ghost" @click="$emit('cancel')">{{ cancelText }}</button>
          <button class="btn" :class="type === 'danger' ? 'btn-danger' : 'btn-primary'"
            @click="$emit('confirm', checkboxValue)" :disabled="confirmDisabled">
            {{ confirmText }}
          </button>
        </div>
      </div>
    </div>
  </transition>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  show: { type: Boolean, default: false },
  title: { type: String, default: '' },
  message: { type: String, default: '' },
  extra: { type: String, default: '' },
  type: { type: String, default: 'danger' },
  showCheckbox: { type: Boolean, default: false },
  checkboxLabel: { type: String, default: '' },
  confirmText: { type: String, default: '确认' },
  cancelText: { type: String, default: '取消' },
  confirmDisabled: { type: Boolean, default: false },
})

defineEmits(['confirm', 'cancel'])

const checkboxValue = ref(false)

// 弹窗开合时重置复选框
watch(() => props.show, () => {
  checkboxValue.value = false
})
</script>

<style scoped>
.confirm-overlay {
  position: fixed;
  inset: 0;
  background: rgba(2, 5, 14, 0.55);
  backdrop-filter: blur(6px);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
}

.confirm-dialog {
  width: 88%;
  max-width: 440px;
  padding: 26px 26px 22px;
  background: var(--surface-strong);
  box-shadow: var(--shadow-pop);
}

.confirm-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 52px;
  height: 52px;
  margin: 0 auto 14px;
  border-radius: 16px;
}
.confirm-icon.danger {
  background: var(--danger-soft);
  color: var(--danger);
  box-shadow: inset 0 0 0 1px rgba(255, 69, 58, 0.3);
}
.confirm-icon.info {
  background: var(--info-soft);
  color: var(--info);
  box-shadow: inset 0 0 0 1px rgba(50, 173, 230, 0.3);
}

.confirm-title {
  font-size: 16px;
  font-weight: 700;
  text-align: center;
  color: var(--text-1);
  margin: 0 0 10px;
}

.confirm-message {
  font-size: 12.5px;
  color: var(--text-2);
  text-align: center;
  white-space: pre-line;
  line-height: 1.6;
  margin: 0 0 14px;
}

.confirm-extra {
  font-size: 12px;
  color: var(--warning);
  background: var(--warning-soft);
  border: 1px solid rgba(255, 159, 10, 0.2);
  padding: 10px 12px;
  border-radius: 10px;
  margin-bottom: 14px;
  white-space: pre-line;
  line-height: 1.5;
}

.confirm-checkbox {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 18px;
  font-size: 12px;
  color: var(--text-2);
  cursor: pointer;
  user-select: none;
}
.confirm-checkbox input[type="checkbox"] {
  accent-color: var(--primary);
  width: 15px;
  height: 15px;
  cursor: pointer;
}

.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

/* 过渡 */
.dialog-fade-enter-active,
.dialog-fade-leave-active { transition: opacity 0.24s var(--ease); }
.dialog-fade-enter-active .confirm-dialog,
.dialog-fade-leave-active .confirm-dialog {
  transition: transform 0.24s var(--ease), opacity 0.24s var(--ease);
}
.dialog-fade-enter-from,
.dialog-fade-leave-to { opacity: 0; }
.dialog-fade-enter-from .confirm-dialog,
.dialog-fade-leave-to .confirm-dialog {
  opacity: 0;
  transform: scale(0.95) translateY(6px);
}
</style>
