<template>
  <transition name="dialog-fade">
    <div v-if="show" class="confirm-overlay" @click.self="$emit('cancel')">
      <div class="confirm-dialog">
        <div class="confirm-icon">{{ type === 'danger' ? '⚠️' : 'ℹ️' }}</div>
        <h3 class="confirm-title">{{ title }}</h3>
        <p class="confirm-message">{{ message }}</p>
        <p v-if="extra" class="confirm-extra">{{ extra }}</p>
        <label v-if="showCheckbox" class="confirm-checkbox">
          <input type="checkbox" v-model="checkboxValue" />
          <span>{{ checkboxLabel }}</span>
        </label>
        <div class="confirm-actions">
          <button class="mac-btn btn-cancel" @click="$emit('cancel')">{{ cancelText }}</button>
          <button class="mac-btn"
            :class="type === 'danger' ? 'btn-danger' : 'btn-confirm'"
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

// 重置 checkbox 当弹窗打开/关闭时
watch(() => props.show, (val) => {
  checkboxValue.value = false
})
</script>

<style scoped>
.confirm-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  backdrop-filter: blur(4px);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
}

.confirm-dialog {
  background: rgba(40, 40, 40, 0.95);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 16px;
  padding: 28px;
  max-width: 460px;
  width: 90%;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
}

.confirm-icon {
  font-size: 2rem;
  text-align: center;
  margin-bottom: 12px;
}

.confirm-title {
  font-size: 1.125rem;
  font-weight: 600;
  margin: 0 0 12px;
  text-align: center;
  color: #fff;
}

.confirm-message {
  font-size: 0.875rem;
  color: rgba(255, 255, 255, 0.7);
  margin: 0 0 16px;
  white-space: pre-line;
  line-height: 1.5;
}

.confirm-extra {
  font-size: 0.8rem;
  color: #FF9F0A;
  background: rgba(255, 159, 10, 0.1);
  padding: 10px;
  border-radius: 8px;
  margin-bottom: 16px;
  white-space: pre-line;
  line-height: 1.4;
}

.confirm-checkbox {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 20px;
  font-size: 0.8rem;
  color: rgba(255, 255, 255, 0.6);
  cursor: pointer;
  user-select: none;
}

.confirm-checkbox input[type="checkbox"] {
  accent-color: #0A84FF;
}

.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.btn-cancel {
  color: rgba(255, 255, 255, 0.6);
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

/* confirm 按钮禁用态 */
.mac-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.btn-cancel:hover {
  background: rgba(255, 255, 255, 0.14);
  color: #fff;
}

.btn-danger {
  color: #FF453A;
  background: rgba(255, 69, 58, 0.15);
  border: 1px solid rgba(255, 69, 58, 0.2);
}

.btn-danger:hover {
  background: #A62A24;
  color: #fff;
}

.btn-confirm {
  color: #30D158;
  background: rgba(48, 209, 88, 0.15);
  border: 1px solid rgba(48, 209, 88, 0.2);
}

.btn-confirm:hover {
  background: #238A4A;
  color: #fff;
}

/* Transition */
.dialog-fade-enter-active,
.dialog-fade-leave-active {
  transition: opacity 0.25s ease;
}

.dialog-fade-enter-active .confirm-dialog,
.dialog-fade-leave-active .confirm-dialog {
  transition: transform 0.25s cubic-bezier(0.23, 1, 0.32, 1), opacity 0.25s ease;
}

.dialog-fade-enter-from,
.dialog-fade-leave-to {
  opacity: 0;
}

.dialog-fade-enter-from .confirm-dialog {
  opacity: 0;
  transform: scale(0.95);
}

.dialog-fade-leave-to .confirm-dialog {
  opacity: 0;
  transform: scale(0.95);
}
</style>
