<template>
  <div v-if="renderedHtml" class="tb-markdown" v-html="renderedHtml" />
  <p v-else class="text-xs italic" style="color: var(--tb-text-muted);">{{ emptyText || t('attachments.emptyContent') }}</p>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Marked } from 'marked'
import DOMPurify from 'dompurify'

const props = defineProps({
  content: { type: String, default: '' },
  emptyText: { type: String, default: '' },
})

const { t } = useI18n()

const md = new Marked({
  gfm: true,
  breaks: true,
  async: false,
})

if (typeof window !== 'undefined' && !window.__tbDomPurifyLinkHooked) {
  DOMPurify.addHook('afterSanitizeAttributes', (node) => {
    if (node.tagName === 'A') {
      const href = node.getAttribute('href') || ''
      if (href && !href.startsWith('#')) {
        node.setAttribute('target', '_blank')
        node.setAttribute('rel', 'noopener noreferrer')
      }
    }
  })
  window.__tbDomPurifyLinkHooked = true
}

const renderedHtml = computed(() => {
  const src = typeof props.content === 'string' ? props.content.trim() : ''
  if (!src) return ''
  const raw = md.parse(src)
  return DOMPurify.sanitize(typeof raw === 'string' ? raw : '', {
    ADD_ATTR: ['target', 'rel'],
  })
})
</script>

<style scoped>
.tb-markdown {
  color: var(--tb-text);
  font-size: 0.84rem;
  line-height: 1.65;
  word-break: break-word;
}

.tb-markdown :deep(> *:first-child) {
  margin-top: 0;
}

.tb-markdown :deep(> *:last-child) {
  margin-bottom: 0;
}

.tb-markdown :deep(h1),
.tb-markdown :deep(h2),
.tb-markdown :deep(h3),
.tb-markdown :deep(h4) {
  color: var(--tb-text);
  font-weight: 600;
  line-height: 1.35;
  margin-top: 1em;
  margin-bottom: 0.45em;
}

.tb-markdown :deep(h1) {
  font-size: 1.25em;
  padding-bottom: 0.3em;
  border-bottom: 1px solid var(--tb-border);
}

.tb-markdown :deep(h2) {
  font-size: 1.12em;
  padding-bottom: 0.25em;
  border-bottom: 1px solid var(--tb-border);
}

.tb-markdown :deep(h3) {
  font-size: 1.02em;
}

.tb-markdown :deep(h4) {
  font-size: 0.94em;
  color: var(--tb-text-secondary);
}

.tb-markdown :deep(p) {
  margin: 0.55em 0;
}

.tb-markdown :deep(ul),
.tb-markdown :deep(ol) {
  margin: 0.5em 0;
  padding-left: 1.4em;
}

.tb-markdown :deep(ul) {
  list-style-type: disc;
}

.tb-markdown :deep(ol) {
  list-style-type: decimal;
}

.tb-markdown :deep(li) {
  margin: 0.22em 0;
}

.tb-markdown :deep(li > input[type="checkbox"]) {
  margin-right: 0.4em;
  accent-color: var(--tb-accent);
  vertical-align: middle;
}

.tb-markdown :deep(a) {
  color: var(--tb-accent-text);
  text-decoration: underline;
  text-underline-offset: 2px;
}

.tb-markdown :deep(a:hover) {
  opacity: 0.85;
}

.tb-markdown :deep(blockquote) {
  margin: 0.65em 0;
  padding: 0.35em 0.85em;
  border-left: 3px solid var(--tb-accent);
  background: var(--tb-subtle);
  color: var(--tb-text-secondary);
  border-radius: 0 0.45rem 0.45rem 0;
}

.tb-markdown :deep(code) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
  font-size: 0.85em;
  padding: 0.12em 0.36em;
  border-radius: 0.3rem;
  background: var(--tb-subtle);
  border: 1px solid var(--tb-border);
  color: var(--tb-text);
}

.tb-markdown :deep(pre) {
  margin: 0.65em 0;
  padding: 0.75rem 0.9rem;
  border-radius: 0.625rem;
  background: var(--tb-subtle);
  border: 1px solid var(--tb-border);
  overflow-x: auto;
}

.tb-markdown :deep(pre code) {
  padding: 0;
  border: none;
  background: transparent;
  font-size: 0.8rem;
  line-height: 1.55;
}

.tb-markdown :deep(table) {
  width: 100%;
  border-collapse: collapse;
  margin: 0.7em 0;
  font-size: 0.8rem;
  display: block;
  overflow-x: auto;
}

.tb-markdown :deep(th),
.tb-markdown :deep(td) {
  border: 1px solid var(--tb-border-strong);
  padding: 0.42rem 0.65rem;
  text-align: left;
}

.tb-markdown :deep(th) {
  background: var(--tb-subtle);
  font-weight: 600;
  color: var(--tb-text-secondary);
}

.tb-markdown :deep(tr:nth-child(even) td) {
  background: color-mix(in srgb, var(--tb-subtle) 45%, transparent);
}

.tb-markdown :deep(hr) {
  margin: 0.9em 0;
  border: none;
  border-top: 1px solid var(--tb-border);
}

.tb-markdown :deep(img) {
  max-width: 100%;
  border-radius: 0.5rem;
  border: 1px solid var(--tb-border);
  margin: 0.5em 0;
}
</style>
