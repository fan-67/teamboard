<template>
  <Teleport to="body">
    <Transition name="tb-fade">
      <div
        v-if="open"
        class="fixed inset-0 z-40 bg-black/35 backdrop-blur-[1px]"
        @click="$emit('close')"
      />
    </Transition>
    <Transition name="tb-slide">
      <aside
        v-if="open"
        class="fixed inset-y-0 right-0 z-50 w-full max-w-[460px] flex flex-col border-l shadow-2xl"
        style="background: var(--tb-surface-elevated); border-color: var(--tb-border); color: var(--tb-text);"
        role="dialog"
        aria-modal="true"
      >
        <div
          class="flex items-center justify-between gap-3 px-5 py-3.5 border-b shrink-0"
          style="border-color: var(--tb-border);"
        >
          <div class="min-w-0">
            <div v-if="subtitle" class="text-xs font-mono" style="color: var(--tb-text-muted);">{{ subtitle }}</div>
            <h2 class="text-sm font-semibold truncate">{{ title }}</h2>
          </div>
          <div class="flex items-center gap-1.5 shrink-0">
            <slot name="header-actions" />
            <button
              type="button"
              class="p-1.5 rounded-md cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
              style="color: var(--tb-text-muted);"
              aria-label="关闭抽屉"
              @click="$emit('close')"
            >
              <X class="w-4 h-4" />
            </button>
          </div>
        </div>
        <div class="flex-1 overflow-y-auto p-5">
          <slot />
        </div>
        <div
          v-if="$slots.footer"
          class="px-5 py-3 border-t shrink-0 flex items-center justify-end gap-2"
          style="border-color: var(--tb-border); background: var(--tb-surface);"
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
.tb-fade-enter-active, .tb-fade-leave-active { transition: opacity 160ms ease; }
.tb-fade-enter-from, .tb-fade-leave-to { opacity: 0; }
.tb-slide-enter-active, .tb-slide-leave-active { transition: transform 200ms cubic-bezier(0.22, 1, 0.36, 1); }
.tb-slide-enter-from, .tb-slide-leave-to { transform: translateX(100%); }
</style>
