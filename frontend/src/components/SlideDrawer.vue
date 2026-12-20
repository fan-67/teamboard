<template>
  <Teleport to="body">
    <Transition name="tb-fade">
      <div
        v-if="open"
        class="fixed inset-0 z-40 bg-black/30 backdrop-blur-[2px]"
        @click="$emit('close')"
      />
    </Transition>
    <Transition name="tb-sheet">
      <aside
        v-if="open"
        class="fixed z-50 flex flex-col shadow-2xl
               inset-x-0 bottom-0 max-h-[88vh] rounded-t-2xl border-t
               sm:inset-y-2 sm:left-auto sm:right-2 sm:bottom-2 sm:max-h-none sm:w-[460px] sm:rounded-2xl sm:border"
        style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong); color: var(--tb-text);"
        role="dialog"
        aria-modal="true"
      >
        <!-- Mobile drag pill -->
        <div class="sm:hidden flex justify-center pt-2.5 pb-1 shrink-0">
          <div class="w-10 h-1 rounded-full" style="background: var(--tb-border-strong);" />
        </div>

        <div
          class="flex items-center justify-between gap-3 px-5 sm:px-6 py-4 border-b shrink-0"
          style="border-color: var(--tb-border);"
        >
          <div class="min-w-0">
            <div v-if="subtitle" class="text-[11px] font-mono tracking-wide" style="color: var(--tb-text-muted);">{{ subtitle }}</div>
            <h2 class="text-base font-semibold truncate mt-0.5">{{ title }}</h2>
          </div>
          <div class="flex items-center gap-1.5 shrink-0">
            <slot name="header-actions" />
            <button
              type="button"
              class="p-2 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
              style="color: var(--tb-text-muted);"
              aria-label="关闭抽屉"
              @click="$emit('close')"
            >
              <X class="w-4 h-4" />
            </button>
          </div>
        </div>

        <div class="flex-1 overflow-y-auto px-5 sm:px-6 py-5">
          <slot />
        </div>

        <div
          v-if="$slots.footer"
          class="px-5 sm:px-6 py-4 border-t shrink-0 flex items-center justify-end gap-2.5 safe-bottom"
          style="border-color: var(--tb-border); background: var(--tb-bg);"
        >
          <slot name="footer" />
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'
import { X } from 'lucide-vue-next'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' },
})
const emit = defineEmits(['close'])

function onKey(e) {
  if (e.key === 'Escape' && props.open) emit('close')
}
onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<style scoped>
.tb-fade-enter-active, .tb-fade-leave-active { transition: opacity 180ms ease; }
.tb-fade-enter-from, .tb-fade-leave-to { opacity: 0; }
.tb-sheet-enter-active, .tb-sheet-leave-active { transition: transform 220ms cubic-bezier(0.22, 1, 0.36, 1), opacity 180ms ease; }
.tb-sheet-enter-from, .tb-sheet-leave-to { transform: translateY(16px); opacity: 0; }
@media (min-width: 640px) {
  .tb-sheet-enter-from, .tb-sheet-leave-to { transform: translateX(28px); opacity: 0; }
}
</style>
