<template>
  <transition name="toast-slide">
    <div class="toast-notification" :class="type" role="status">
      <span class="toast-icon">
        <svg v-if="type === 'success'" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>
        <svg v-else width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="M6 6l12 12"/></svg>
      </span>
      <span class="toast-msg">{{ msg }}</span>
    </div>
  </transition>
</template>

<script setup>
/**
 * Toast — 全局操作反馈
 * @param msg  提示文字
 * @param type 'success' | 'error'
 */
defineProps({
  msg: { type: String, default: '' },
  type: { type: String, default: 'success' }
})
</script>

<style scoped>
.toast-notification {
  position: fixed;
  top: 48px;
  right: 22px;
  display: flex;
  align-items: center;
  min-width: 220px;
  max-width: 380px;
  padding: 11px 16px;
  background: rgba(18, 32, 60, 0.86);
  backdrop-filter: blur(22px) saturate(170%);
  border: 1px solid var(--border-2);
  border-radius: 12px;
  box-shadow: var(--shadow-pop), var(--inner-glow);
  z-index: 9999;
  --wails-draggable: no-drag !important;
  pointer-events: none;
}
.toast-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  flex-shrink: 0;
}
.toast-notification.success .toast-icon {
  background: var(--success-soft);
  color: var(--success);
  box-shadow: inset 0 0 0 1px rgba(48, 209, 88, 0.35);
}
.toast-notification.error .toast-icon {
  background: var(--danger-soft);
  color: var(--danger);
  box-shadow: inset 0 0 0 1px rgba(255, 69, 58, 0.35);
}
.toast-msg {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--text-1);
  letter-spacing: 0.2px;
  line-height: 1.5;
}

.toast-slide-enter-from,
.toast-slide-leave-to {
  opacity: 0;
  transform: translateX(28px) scale(0.96);
}
.toast-slide-enter-active,
.toast-slide-leave-active {
  transition: all 0.38s var(--ease);
}
.toast-slide-enter-to,
.toast-slide-leave-from {
  opacity: 1;
  transform: translateX(0) scale(1);
}
</style>
