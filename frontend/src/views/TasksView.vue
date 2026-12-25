<template>
  <div class="space-y-4">
    <!-- Toolbar -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5 flex-1">
        <div class="relative flex-1 sm:flex-none">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--tb-text-muted);" />
          <input v-model="keyword" type="text" :placeholder="t('tasks.searchPlaceholder')" class="tb-input !pl-9 !py-2 sm:!w-64" />
        </div>
        <select v-model="priorityFilter" class="tb-input !py-2 !w-auto text-[13px]">
          <option value="all">{{ t('tasks.priorityAll') }}</option>
          <option value="high">{{ t('tasks.priorityHighFilter') }}</option>
          <option value="medium">{{ t('tasks.priorityMediumFilter') }}</option>
          <option value="low">{{ t('tasks.priorityLowFilter') }}</option>
        </select>
      </div>
      <div class="flex flex-wrap items-center justify-between sm:justify-end gap-2.5">
        <div class="inline-flex p-1 rounded-xl border text-[13px]" style="background: var(--tb-surface); border-color: var(--tb-border);">
          <button
            type="button"
            class="px-3 py-1 rounded-lg cursor-pointer transition-colors"
            :style="scopeFilter === 'all' ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;' : 'color: var(--tb-text-muted);'"
            @click="scopeFilter = 'all'"
          >{{ t('tasks.scopeAll') }}</button>
          <button
            type="button"
            class="px-3 py-1 rounded-lg cursor-pointer transition-colors"
            :style="scopeFilter === 'mine' ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;' : 'color: var(--tb-text-muted);'"
            @click="scopeFilter = 'mine'"
          >{{ t('tasks.scopeMine') }}</button>
        </div>
        <div class="inline-flex p-1 rounded-xl border text-[13px]" style="background: var(--tb-surface); border-color: var(--tb-border);">
          <button
            type="button"
            class="px-3 py-1 rounded-lg cursor-pointer transition-colors"
            :style="viewMode === 'list' ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;' : 'color: var(--tb-text-muted);'"
            @click="viewMode = 'list'"
          >{{ t('tasks.viewList') }}</button>
          <button
            type="button"
            class="px-3 py-1 rounded-lg cursor-pointer transition-colors"
            :style="viewMode === 'kanban' ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;' : 'color: var(--tb-text-muted);'"
            @click="viewMode = 'kanban'"
          >{{ t('tasks.viewKanban') }}</button>
        </div>
        <button type="button" class="tb-btn-ghost" @click="exportOpen = true">
          <Download class="w-4 h-4" />{{ t('tasks.exportReport') }}
        </button>
        <button type="button" class="tb-btn-primary" @click="openCreate('todo')">
          <Plus class="w-4 h-4" />{{ t('tasks.newTask') }}
        </button>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="py-14 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('tasks.loading') }}</div>

    <!-- Drag-and-Drop Kanban View (horizontal snap-swipe on mobile!) -->
    <div v-else-if="viewMode === 'kanban'" class="flex md:grid md:grid-cols-3 gap-4 overflow-x-auto md:overflow-visible snap-x snap-mandatory -mx-4 px-4 md:mx-0 md:px-0 pb-2 items-start">
      <section
        v-for="col in columns"
        :key="col.key"
        class="min-w-[84vw] sm:min-w-[300px] md:min-w-0 snap-center rounded-2xl p-4 space-y-3 min-h-[300px] transition-colors border"
        :style="dragOverCol === col.key
          ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent);'
          : 'background: var(--tb-subtle); border-color: var(--tb-border);'"
        @dragover.prevent="onDragOver(col.key)"
        @dragleave="onDragLeave(col.key)"
        @drop.prevent="onDrop(col.key)"
      >
        <div class="flex items-center justify-between px-1">
          <div class="flex items-center gap-2 text-xs font-medium">
            <span class="w-2 h-2 rounded-full" :style="`background: ${col.dot};`" />
            <span>{{ col.label }}</span>
            <span class="font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ tasksByCol(col.key).length }}</span>
          </div>
          <button
            type="button"
            class="p-1 rounded hover:bg-[var(--tb-hover)] cursor-pointer"
            style="color: var(--tb-text-muted);"
            :title="t('tasks.createInColumn', { column: col.label })"
            @click="openCreate(col.key)"
          >
            <Plus class="w-3.5 h-3.5" />
          </button>
        </div>

        <!-- Inline Quick Create -->
        <form class="flex gap-1.5" @submit.prevent="quickAdd(col.key)">
          <input
            v-model="quickDrafts[col.key]"
            type="text"
            :placeholder="t('tasks.quickAddPlaceholder')"
            class="tb-input !py-1.5 !text-xs"
          />
        </form>

        <!-- Cards -->
        <div class="space-y-2">
          <article
            v-for="task in tasksByCol(col.key)"
            :key="task.id"
            :draggable="canEdit(task)"
            class="tb-card !rounded-xl p-4 space-y-2.5 cursor-pointer transition-all hover:-translate-y-[1px]"
            :class="draggingId === task.id ? 'opacity-45' : ''"
            @dragstart="onDragStart(task, $event)"
            @dragend="onDragEnd"
            @click="openDetail(task)"
          >
            <div class="flex items-center justify-between gap-2 text-[11px]">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="font-mono" style="color: var(--tb-text-muted);">TB-{{ task.id }}</span>
                <span
                  v-if="activeProjectId === 0 && projects.length > 1 && projectKey(task.project_id)"
                  class="font-mono text-[10px] px-1.5 py-0.2 rounded"
                  style="background: var(--tb-subtle); color: var(--tb-text-muted);"
                >{{ projectKey(task.project_id) }}</span>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <span v-if="task.is_overdue" class="px-1.5 py-0.5 rounded font-medium" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ t('tasks.overdue') }}</span>
                <span class="px-1.5 py-0.5 rounded font-medium" :style="prioStyle(task.priority)">{{ prioLabel(task.priority) }}</span>
              </div>
            </div>

            <div class="text-[13px] font-medium leading-snug">{{ task.title }}</div>

            <!-- Tag Pills (max 3 + N) -->
            <div v-if="task.tags && task.tags.length > 0" class="flex flex-wrap items-center gap-1">
              <span
                v-for="tag in task.tags.slice(0, 3)"
                :key="tag"
                class="text-[10px] px-1.5 py-0.5 rounded-md border truncate max-w-[110px]"
                style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
              >{{ tag }}</span>
              <span
                v-if="task.tags.length > 3"
                class="text-[10px] font-mono px-1.5 py-0.5 rounded-md"
                style="background: var(--tb-subtle); color: var(--tb-text-muted);"
              >+{{ task.tags.length - 3 }}</span>
            </div>

            <div class="flex items-center justify-between gap-2 text-[11px]" style="color: var(--tb-text-muted);">
              <div class="flex items-center gap-2 min-w-0">
                <span v-if="task.source === 'flow'" class="px-1.5 py-0.5 rounded font-medium" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">{{ t('tasks.flowLinkedBadge') }}</span>
                <span v-else class="font-mono tabular-nums">{{ task.progress }}%</span>
                <span
                  v-if="task.subtask_total > 0"
                  class="inline-flex items-center gap-0.5 font-mono tabular-nums px-1.5 py-0.2 rounded"
                  :style="task.subtask_done === task.subtask_total
                    ? 'background: var(--tb-success-soft); color: var(--tb-success);'
                    : ''"
                >
                  <CheckSquare class="w-3 h-3" />{{ task.subtask_done }}/{{ task.subtask_total }}
                </span>
                <span v-if="task.comment_count > 0" class="inline-flex items-center gap-0.5 font-mono tabular-nums">
                  <MessageSquare class="w-3 h-3" />{{ task.comment_count }}
                </span>
              </div>
              <span class="shrink-0 truncate max-w-[125px]">{{ task.assignee || t('tasks.unassigned') }}<template v-if="task.due_date"> · {{ task.due_date.slice(5) }}</template></span>
            </div>
          </article>
          <div v-if="tasksByCol(col.key).length === 0" class="py-6 text-center text-xs" style="color: var(--tb-text-muted);">
            {{ t('tasks.dragHint') }}
          </div>
        </div>
      </section>
    </div>

    <!-- List View -->
    <div v-else class="tb-card overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-xs text-left">
          <thead class="border-b" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
            <tr>
              <th class="pl-4 pr-1 py-2.5 w-8" />
              <th class="px-3 py-2.5 font-medium">{{ t('tasks.tableId') }}</th>
              <th class="px-4 py-2.5 font-medium">{{ t('tasks.tableTitleTags') }}</th>
              <th class="px-4 py-2.5 font-medium">{{ t('tasks.tableStatus') }}</th>
              <th class="px-4 py-2.5 font-medium">{{ t('tasks.tablePriority') }}</th>
              <th class="px-4 py-2.5 font-medium">{{ t('tasks.tableAssignee') }}</th>
              <th class="px-4 py-2.5 font-medium">{{ t('tasks.tableDueDate') }}</th>
              <th class="px-4 py-2.5 font-medium">{{ t('tasks.tableProgress') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y" style="border-color: var(--tb-border);">
            <tr v-if="filtered.length === 0">
              <td colspan="8" class="px-4 py-10 text-center" style="color: var(--tb-text-muted);">{{ t('tasks.emptyList') }}</td>
            </tr>
            <tr
              v-for="task in filtered"
              :key="task.id"
              class="cursor-pointer hover:bg-[var(--tb-subtle)] transition-colors"
              @click="openDetail(task)"
            >
              <td class="pl-4 pr-1 py-2.5 whitespace-nowrap">
                <button
                  type="button"
                  class="rounded-full p-0.5 transition-colors inline-flex items-center justify-center"
                  :class="canEdit(task) ? 'cursor-pointer hover:text-[var(--tb-accent)]' : 'cursor-not-allowed opacity-40'"
                  :style="task.status === 'done' ? 'color: var(--tb-success);' : 'color: var(--tb-text-muted);'"
                  :title="!canEdit(task) ? t('tasks.flowTaskLockedTitle') : (task.status === 'done' ? t('tasks.reopenTitle') : t('tasks.markDoneTitle'))"
                  :disabled="!canEdit(task) || togglingId === task.id"
                  @click.stop="toggleTaskDone(task)"
                >
                  <CheckCircle2 v-if="task.status === 'done'" class="w-4 h-4" />
                  <Circle v-else class="w-4 h-4" />
                </button>
              </td>
              <td class="px-3 py-2.5 font-mono whitespace-nowrap" style="color: var(--tb-text-muted);">TB-{{ task.id }}</td>
              <td class="px-4 py-2.5">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="font-medium" :class="task.status === 'done' ? 'line-through opacity-60' : ''">{{ task.title }}</span>
                  <span v-if="task.source === 'flow'" class="text-[10px] px-1.5 py-0.5 rounded" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">{{ t('tasks.flowBadgeShort') }}</span>
                  <span v-if="task.is_overdue" class="text-[10px] px-1.5 py-0.5 rounded" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ t('tasks.overdue') }}</span>
                  <span
                    v-for="tag in (task.tags || []).slice(0, 3)"
                    :key="tag"
                    class="text-[10px] px-1.5 py-0.2 rounded border"
                    style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
                  >{{ tag }}</span>
                  <span v-if="(task.tags || []).length > 3" class="text-[10px] font-mono" style="color: var(--tb-text-muted);">+{{ task.tags.length - 3 }}</span>
                </div>
              </td>
              <td class="px-4 py-2.5 whitespace-nowrap">{{ statusLabel(task.status) }}</td>
              <td class="px-4 py-2.5 whitespace-nowrap"><span class="px-1.5 py-0.5 rounded font-medium" :style="prioStyle(task.priority)">{{ prioLabel(task.priority) }}</span></td>
              <td class="px-4 py-2.5 whitespace-nowrap">{{ task.assignee || t('tasks.unassigned') }}</td>
              <td class="px-4 py-2.5 font-mono tabular-nums whitespace-nowrap" style="color: var(--tb-text-muted);">{{ task.due_date || '-' }}</td>
              <td class="px-4 py-2.5 whitespace-nowrap">
                <div class="flex items-center gap-2 font-mono tabular-nums" style="color: var(--tb-text-muted);">
                  <span class="text-[var(--tb-text)]">{{ task.progress }}%</span>
                  <span v-if="task.subtask_total > 0" class="inline-flex items-center gap-0.5">
                    <CheckSquare class="w-3 h-3" />{{ task.subtask_done }}/{{ task.subtask_total }}
                  </span>
                  <span v-if="task.comment_count > 0" class="inline-flex items-center gap-0.5">
                    <MessageSquare class="w-3 h-3" />{{ task.comment_count }}
                  </span>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Slide-over Detail / Create / Edit Drawer -->
    <SlideDrawer
      :open="drawerOpen"
      :subtitle="editingId ? `TB-${editingId}` : t('tasks.drawerNewSubtitle')"
      :title="editingId ? (form.source === 'flow' ? t('tasks.drawerFlowTitle') : t('tasks.drawerDetailTitle')) : t('tasks.drawerCreateTitle')"
      @close="drawerOpen = false"
    >
      <div class="space-y-4">
        <div
          v-if="editingId && form.source === 'flow'"
          class="p-3 rounded-lg text-xs flex items-center justify-between gap-2"
          style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
        >
          <span>{{ t('tasks.flowLinkedNotice') }}</span>
          <router-link :to="`/flows?instance=${form.flow_instance_id}`" class="font-semibold underline shrink-0">{{ t('tasks.goHandle') }}</router-link>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldTitle') }}</label>
          <input v-model="form.title" type="text" class="tb-input" :disabled="!isFormEditable" :placeholder="t('tasks.fieldTitlePlaceholder')" maxlength="80" />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldStatus') }}</label>
            <select v-model="form.status" class="tb-input" :disabled="!isFormEditable">
              <option value="todo">{{ t('tasks.colTodo') }}</option>
              <option value="doing">{{ t('tasks.colDoing') }}</option>
              <option value="done">{{ t('tasks.colDone') }}</option>
            </select>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldPriority') }}</label>
            <select v-model="form.priority" class="tb-input" :disabled="!isFormEditable">
              <option value="high">{{ t('tasks.priorityHigh') }}</option>
              <option value="medium">{{ t('tasks.priorityMedium') }}</option>
              <option value="low">{{ t('tasks.priorityLow') }}</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldAssignee') }}</label>
            <select v-model="form.assignee_id" class="tb-input" :disabled="!isFormEditable">
              <option :value="null">{{ t('tasks.unassigned') }}</option>
              <option v-for="m in members" :key="m.id" :value="m.id">{{ m.name }}（{{ m.role }}）</option>
            </select>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldDueDate') }}</label>
            <input v-model="form.due_date" type="date" class="tb-input" :disabled="!isFormEditable" />
          </div>
        </div>

        <!-- Project Space & Tags -->
        <div v-if="projects.length > 0" class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldProject') }}</label>
          <select v-model.number="form.project_id" class="tb-input" :disabled="!isFormEditable">
            <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }} ({{ p.key_code }})</option>
          </select>
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldTags') }}</label>
          <div class="flex flex-wrap items-center gap-1.5">
            <span
              v-for="tag in form.tags"
              :key="tag"
              class="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-md border"
              style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
            >
              <span>{{ tag }}</span>
              <button
                v-if="isFormEditable"
                type="button"
                class="cursor-pointer hover:opacity-75"
                @click="removeTag(tag)"
              >
                <X class="w-3 h-3" />
              </button>
            </span>
          </div>
          <div v-if="isFormEditable" class="flex gap-1.5">
            <input
              v-model="tagDraft"
              type="text"
              class="tb-input !py-1.5 text-xs"
              :placeholder="t('tasks.tagPlaceholder')"
              maxlength="24"
              @keydown.enter.prevent="addTag"
            />
            <button type="button" class="tb-btn-ghost !py-1.5 !px-3 text-xs shrink-0" @click="addTag">{{ t('tasks.addTagBtn') }}</button>
          </div>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between text-xs">
            <label class="font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldProgress') }}</label>
            <span class="font-mono tabular-nums">{{ form.progress }}%</span>
          </div>
          <input v-model.number="form.progress" type="range" min="0" max="100" step="5" class="w-full accent-indigo-500" :disabled="!isFormEditable" />
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('tasks.fieldDescription') }}</label>
            <div
              v-if="isFormEditable"
              class="inline-flex p-0.5 rounded-lg border text-[11px]"
              style="background: var(--tb-surface); border-color: var(--tb-border);"
            >
              <button
                type="button"
                class="px-2 py-0.5 rounded-md cursor-pointer transition-colors"
                :style="!descPreview
                  ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
                  : 'color: var(--tb-text-muted);'"
                @click="descPreview = false"
              >
                {{ t('tasks.modeEdit') }}
              </button>
              <button
                type="button"
                class="px-2 py-0.5 rounded-md cursor-pointer transition-colors"
                :style="descPreview
                  ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
                  : 'color: var(--tb-text-muted);'"
                @click="descPreview = true"
              >
                {{ t('tasks.modePreview') }}
              </button>
            </div>
          </div>
          <div
            v-if="!isFormEditable || descPreview"
            class="rounded-xl border px-3 py-2.5 min-h-[76px]"
            style="background: var(--tb-subtle); border-color: var(--tb-border);"
          >
            <MarkdownBlock :content="form.description" :empty-text="t('tasks.emptyDescription')" />
          </div>
          <textarea
            v-else
            v-model="form.description"
            rows="4"
            class="tb-input resize-y text-xs leading-relaxed"
            :placeholder="t('tasks.descriptionPlaceholder')"
            maxlength="5000"
          />
        </div>

        <p v-if="formErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ formErr }}</p>

        <!-- Subtask Checklist (existing task only) -->
        <div v-if="editingId" class="pt-4 border-t space-y-2.5" style="border-color: var(--tb-border);">
          <div class="flex items-center justify-between text-xs">
            <div class="flex items-center gap-1.5 font-semibold" style="color: var(--tb-text-secondary);">
              <CheckSquare class="w-3.5 h-3.5" />
              <span>{{ t('tasks.subtasksTitle') }}</span>
            </div>
            <span class="font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ subtaskDoneCount }}/{{ subtasks.length }}</span>
          </div>

          <div v-if="subtasks.length > 0" class="h-1.5 rounded-full overflow-hidden" style="background: var(--tb-subtle);">
            <div
              class="h-full transition-all duration-300"
              :style="`width: ${subtaskPct}%; background: ${subtaskPct === 100 ? 'var(--tb-success)' : 'var(--tb-accent)'};`"
            />
          </div>

          <div v-if="detailLoading && subtasks.length === 0" class="text-xs py-2" style="color: var(--tb-text-muted);">{{ t('tasks.loadingSubtasks') }}</div>

          <div v-else class="space-y-1.5">
            <div
              v-for="sub in subtasks"
              :key="sub.id"
              class="flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg border text-xs"
              style="background: var(--tb-surface); border-color: var(--tb-border);"
            >
              <button
                type="button"
                class="flex items-center gap-2 min-w-0 flex-1 text-left"
                :class="isFormEditable ? 'cursor-pointer' : 'cursor-default'"
                :disabled="!isFormEditable"
                @click="toggleSubtask(sub)"
              >
                <CheckSquare v-if="sub.is_done" class="w-4 h-4 shrink-0" style="color: var(--tb-success);" />
                <Square v-else class="w-4 h-4 shrink-0" style="color: var(--tb-text-muted);" />
                <span class="truncate" :class="sub.is_done ? 'line-through opacity-60' : ''">{{ sub.title }}</span>
              </button>
              <button
                v-if="isFormEditable"
                type="button"
                class="p-1 rounded cursor-pointer hover:bg-[var(--tb-danger-soft)] shrink-0"
                style="color: var(--tb-text-muted);"
                :title="t('tasks.deleteSubtaskTitle')"
                @click="removeSubtask(sub)"
              >
                <X class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <form v-if="isFormEditable" class="flex gap-1.5" @submit.prevent="addSubtask">
            <input
              v-model="subtaskDraft"
              type="text"
              class="tb-input !py-1.5 text-xs"
              :placeholder="t('tasks.subtaskPlaceholder')"
              maxlength="120"
            />
            <button type="submit" class="tb-btn-ghost !py-1.5 !px-3 text-xs shrink-0" :disabled="subtaskSaving">{{ t('tasks.addSubtaskBtn') }}</button>
          </form>
        </div>

        <!-- Attachments (existing task only) -->
        <AttachmentSection v-if="editingId" target-type="task" :target-id="editingId" />

        <!-- Comments Section (existing task only) -->
        <div v-if="editingId" class="pt-4 border-t space-y-3" style="border-color: var(--tb-border);">
          <div class="flex items-center justify-between text-xs">
            <div class="flex items-center gap-1.5 font-semibold" style="color: var(--tb-text-secondary);">
              <MessageSquare class="w-3.5 h-3.5" />
              <span>{{ t('tasks.commentsTitle') }}</span>
            </div>
            <span class="font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ comments.length }}</span>
          </div>

          <div v-if="detailLoading && comments.length === 0" class="text-xs py-2" style="color: var(--tb-text-muted);">{{ t('tasks.loadingComments') }}</div>
          <div v-else-if="comments.length === 0" class="text-xs py-2" style="color: var(--tb-text-muted);">{{ t('tasks.emptyComments') }}</div>
          <div v-else class="space-y-2.5">
            <div
              v-for="c in comments"
              :key="c.id"
              class="p-3 rounded-xl border space-y-1.5 text-xs"
              style="background: var(--tb-subtle); border-color: var(--tb-border);"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <div
                    class="w-6 h-6 rounded-full flex items-center justify-center text-[10px] font-semibold text-white shrink-0"
                    style="background: var(--tb-accent);"
                  >{{ (c.initials || c.author_name || 'U').slice(0, 2) }}</div>
                  <span class="font-medium truncate">{{ c.author_name || t('tasks.memberFallback') }}</span>
                  <span class="font-mono text-[10px] shrink-0" style="color: var(--tb-text-muted);">{{ fmtTime(c.created_at) }}</span>
                </div>
                <button
                  v-if="canDeleteComment(c)"
                  type="button"
                  class="p-1 rounded cursor-pointer hover:bg-[var(--tb-danger-soft)] shrink-0"
                  style="color: var(--tb-text-muted);"
                  :title="t('tasks.deleteCommentTitle')"
                  @click="removeComment(c)"
                >
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>
              <MarkdownBlock :content="c.content" />
            </div>
          </div>

          <form class="space-y-2" @submit.prevent="submitComment">
            <textarea
              v-model="commentDraft"
              rows="2"
              class="tb-input resize-none text-xs"
              :placeholder="t('tasks.commentPlaceholder')"
              maxlength="1000"
            />
            <div class="flex justify-end">
              <button type="submit" class="tb-btn-ghost !py-1.5 !px-3 text-xs" :disabled="commentSaving || !commentDraft.trim()">
                {{ commentSaving ? t('tasks.sendingComment') : t('tasks.sendComment') }}
              </button>
            </div>
          </form>
        </div>
      </div>

      <template #footer>
        <button
          v-if="editingId && canDeleteActive"
          type="button"
          class="tb-btn-danger mr-auto"
          @click="removeTask"
        >
          <Trash2 class="w-3.5 h-3.5" />{{ t('tasks.deleteBtn') }}
        </button>
        <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">{{ t('tasks.cancelBtn') }}</button>
        <button v-if="isFormEditable" type="button" class="tb-btn-primary" :disabled="saving" @click="saveTask">
          {{ saving ? t('tasks.savingBtn') : (editingId ? t('tasks.saveChangesBtn') : t('tasks.createTaskBtn')) }}
        </button>
      </template>
    </SlideDrawer>

    <ExportReportModal :open="exportOpen" @close="exportOpen = false" />
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Plus, Search, Trash2, CheckSquare, Square, MessageSquare, X, Download, Circle, CheckCircle2 } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import ExportReportModal from '../components/ExportReportModal.vue'
import MarkdownBlock from '../components/MarkdownBlock.vue'
import AttachmentSection from '../components/AttachmentSection.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'
import { useRealtime } from '../stores/realtime'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { user, showToast } = useAuth()
const { projects, activeProjectId, setActiveProject } = useProjects()
const { onEvent } = useRealtime()

const columns = computed(() => [
  { key: 'todo', label: t('tasks.colTodo'), dot: '#94a3b8' },
  { key: 'doing', label: t('tasks.colDoing'), dot: '#f59e0b' },
  { key: 'done', label: t('tasks.colDone'), dot: '#10b981' },
])

const VIEW_STORAGE_KEY = 'teamboard_tasks_view'

function getInitialViewMode() {
  try {
    const saved = localStorage.getItem(VIEW_STORAGE_KEY)
    if (saved === 'kanban' || saved === 'list') return saved
  } catch {
    // ignore storage errors
  }
  return 'list'
}

const tasks = ref([])
const members = ref([])
const loading = ref(true)
const exportOpen = ref(false)
const viewMode = ref(getInitialViewMode())
const scopeFilter = ref('all')
const keyword = ref('')
const priorityFilter = ref('all')
const togglingId = ref(null)
const quickDrafts = reactive({ todo: '', doing: '', done: '' })

// Drag state
const draggingId = ref(null)
const dragOverCol = ref(null)

// Drawer state
const drawerOpen = ref(false)
const editingId = ref(null)
const activeTask = ref(null)
const saving = ref(false)
const formErr = ref('')
const form = reactive({
  project_id: 1,
  title: '',
  assignee_id: null,
  due_date: '',
  status: 'todo',
  description: '',
  progress: 0,
  priority: 'medium',
  tags: [],
  source: 'manual',
  flow_instance_id: null,
})

// Tags, Subtasks, Comments
const descPreview = ref(false)
const tagDraft = ref('')
const detailLoading = ref(false)
const subtasks = ref([])
const subtaskDraft = ref('')
const subtaskSaving = ref(false)
const comments = ref([])
const commentDraft = ref('')
const commentSaving = ref(false)

let stopListen = null

const filtered = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  const uid = user.value?.id
  return tasks.value.filter(t => {
    if (scopeFilter.value === 'mine' && t.assignee_id !== uid) return false
    if (priorityFilter.value !== 'all' && t.priority !== priorityFilter.value) return false
    if (!q) return true
    const tagHit = Array.isArray(t.tags) && t.tags.some(tag => tag.toLowerCase().includes(q))
    return (
      t.title.toLowerCase().includes(q) ||
      (t.assignee || '').toLowerCase().includes(q) ||
      `tb-${t.id}`.includes(q) ||
      tagHit
    )
  })
})

function tasksByCol(key) {
  return filtered.value.filter(t => t.status === key)
}

function projectKey(pid) {
  const found = projects.value.find(p => p.id === pid)
  return found ? found.key_code : ''
}

function defaultProjectId() {
  if (activeProjectId.value > 0) return activeProjectId.value
  return projects.value[0]?.id || 1
}

function canEdit(task) {
  if (!task || task.source === 'flow') return false
  const u = user.value
  if (!u) return false
  return Boolean(u.is_admin || task.creator_id === u.id || task.assignee_id === u.id)
}

const isFormEditable = computed(() => (!editingId.value ? true : canEdit(activeTask.value)))
const canDeleteActive = computed(() => {
  const t = activeTask.value
  const u = user.value
  if (!t || !u || t.source === 'flow') return false
  return Boolean(u.is_admin || t.creator_id === u.id)
})

function canDeleteComment(c) {
  const u = user.value
  if (!u) return false
  return Boolean(u.is_admin || c.author_id === u.id)
}

const subtaskDoneCount = computed(() => subtasks.value.filter(s => s.is_done).length)
const subtaskPct = computed(() => {
  if (subtasks.value.length === 0) return 0
  return Math.round((subtaskDoneCount.value / subtasks.value.length) * 100)
})

function prioLabel(p) { return { high: t('tasks.priorityHigh'), medium: t('tasks.priorityMedium'), low: t('tasks.priorityLow') }[p] || p }
function statusLabel(s) { return { todo: t('tasks.colTodo'), doing: t('tasks.colDoing'), done: t('tasks.colDone') }[s] || s }
function prioStyle(p) {
  if (p === 'high') return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
  if (p === 'medium') return 'background: var(--tb-warning-soft); color: var(--tb-warning);'
  return 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
}
function fmtTime(iso) { return iso ? iso.replace('T', ' ').replace('Z', '') : '' }

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const taskPath = activeProjectId.value > 0 ? `/tasks?project_id=${activeProjectId.value}` : '/tasks'
    const [tRes, mRes] = await Promise.all([
      apiFetch(taskPath),
      members.value.length > 0 && silent ? Promise.resolve({ members: members.value }) : apiFetch('/users?purpose=assignee'),
    ])
    tasks.value = tRes.items || []
    if (mRes?.members) members.value = mRes.members
  } catch (err) {
    if (!silent) showToast(err.message || t('tasks.loadError'), 'error')
  } finally {
    loading.value = false
  }
}

async function loadTaskExtras(id) {
  detailLoading.value = true
  try {
    const detail = await apiFetch(`/tasks/${id}`)
    if (editingId.value === id) {
      subtasks.value = detail.subtasks || []
      comments.value = detail.comments || []
    }
  } catch {
    // ignore transient error
  } finally {
    detailLoading.value = false
  }
}

function openCreate(status = 'todo') {
  editingId.value = null
  activeTask.value = null
  descPreview.value = false
  formErr.value = ''
  tagDraft.value = ''
  subtasks.value = []
  comments.value = []
  Object.assign(form, {
    project_id: defaultProjectId(),
    title: '',
    assignee_id: null,
    due_date: '',
    status,
    description: '',
    progress: status === 'done' ? 100 : 0,
    priority: 'medium',
    tags: [],
    source: 'manual',
    flow_instance_id: null,
  })
  drawerOpen.value = true
}

function openDetail(task) {
  editingId.value = task.id
  activeTask.value = task
  descPreview.value = Boolean((task.description || '').trim())
  formErr.value = ''
  tagDraft.value = ''
  subtaskDraft.value = ''
  commentDraft.value = ''
  subtasks.value = []
  comments.value = []
  Object.assign(form, {
    project_id: task.project_id || defaultProjectId(),
    title: task.title,
    assignee_id: task.assignee_id ?? null,
    due_date: task.due_date || '',
    status: task.status,
    description: task.description || '',
    progress: task.progress ?? 0,
    priority: task.priority || 'medium',
    tags: Array.isArray(task.tags) ? [...task.tags] : [],
    source: task.source || 'manual',
    flow_instance_id: task.flow_instance_id ?? null,
  })
  drawerOpen.value = true
  loadTaskExtras(task.id)
}

function addTag() {
  const raw = tagDraft.value.trim().slice(0, 24)
  if (!raw) return
  if (!form.tags.includes(raw) && form.tags.length < 10) {
    form.tags = [...form.tags, raw]
  }
  tagDraft.value = ''
}

function removeTag(tag) {
  form.tags = form.tags.filter(t => t !== tag)
}

function syncTaskCounts(taskId, patch) {
  tasks.value = tasks.value.map(t => (t.id === taskId ? { ...t, ...patch } : t))
}

async function toggleSubtask(sub) {
  if (!editingId.value || !isFormEditable.value) return
  const taskId = editingId.value
  const prevDone = sub.is_done
  const nextDone = !prevDone
  sub.is_done = nextDone

  const doneCount = subtasks.value.filter(s => s.is_done).length
  syncTaskCounts(taskId, { subtask_done: doneCount, subtask_total: subtasks.value.length })

  try {
    const updated = await apiFetch(`/tasks/${taskId}/subtasks/${sub.id}`, {
      method: 'PUT',
      body: { is_done: nextDone },
    })
    sub.is_done = updated.is_done
  } catch (err) {
    sub.is_done = prevDone
    const rollbackDone = subtasks.value.filter(s => s.is_done).length
    syncTaskCounts(taskId, { subtask_done: rollbackDone, subtask_total: subtasks.value.length })
    showToast(err.message || t('tasks.updateSubtaskError'), 'error')
  }
}

async function addSubtask() {
  if (!editingId.value || !isFormEditable.value) return
  const title = subtaskDraft.value.trim()
  if (!title) return
  subtaskSaving.value = true
  try {
    const created = await apiFetch(`/tasks/${editingId.value}/subtasks`, {
      method: 'POST',
      body: { title },
    })
    subtasks.value = [...subtasks.value, created]
    subtaskDraft.value = ''
    syncTaskCounts(editingId.value, {
      subtask_total: subtasks.value.length,
      subtask_done: subtasks.value.filter(s => s.is_done).length,
    })
  } catch (err) {
    showToast(err.message || t('tasks.addSubtaskError'), 'error')
  } finally {
    subtaskSaving.value = false
  }
}

async function removeSubtask(sub) {
  if (!editingId.value || !isFormEditable.value) return
  try {
    await apiFetch(`/tasks/${editingId.value}/subtasks/${sub.id}`, { method: 'DELETE' })
    subtasks.value = subtasks.value.filter(s => s.id !== sub.id)
    syncTaskCounts(editingId.value, {
      subtask_total: subtasks.value.length,
      subtask_done: subtasks.value.filter(s => s.is_done).length,
    })
  } catch (err) {
    showToast(err.message || t('tasks.deleteSubtaskError'), 'error')
  }
}

async function submitComment() {
  if (!editingId.value) return
  const content = commentDraft.value.trim()
  if (!content) return
  commentSaving.value = true
  try {
    const created = await apiFetch(`/tasks/${editingId.value}/comments`, {
      method: 'POST',
      body: { content },
    })
    comments.value = [...comments.value, created]
    commentDraft.value = ''
    syncTaskCounts(editingId.value, { comment_count: comments.value.length })
  } catch (err) {
    showToast(err.message || t('tasks.sendCommentError'), 'error')
  } finally {
    commentSaving.value = false
  }
}

async function removeComment(c) {
  if (!editingId.value) return
  try {
    await apiFetch(`/tasks/${editingId.value}/comments/${c.id}`, { method: 'DELETE' })
    comments.value = comments.value.filter(item => item.id !== c.id)
    syncTaskCounts(editingId.value, { comment_count: comments.value.length })
  } catch (err) {
    showToast(err.message || t('tasks.deleteCommentError'), 'error')
  }
}

async function saveTask() {
  formErr.value = ''
  if (!form.title.trim()) {
    formErr.value = t('tasks.titleRequired')
    return
  }
  saving.value = true
  const payload = {
    project_id: Number(form.project_id) || defaultProjectId(),
    title: form.title.trim(),
    assignee_id: form.assignee_id ? Number(form.assignee_id) : null,
    due_date: form.due_date || '',
    status: form.status,
    description: form.description || '',
    progress: form.status === 'done' ? 100 : Number(form.progress || 0),
    priority: form.priority,
    tags: [...form.tags],
  }
  try {
    if (editingId.value) {
      const updated = await apiFetch(`/tasks/${editingId.value}`, { method: 'PUT', body: payload })
      if (activeProjectId.value > 0 && updated.project_id !== activeProjectId.value) {
        tasks.value = tasks.value.filter(t => t.id !== updated.id)
      } else {
        tasks.value = tasks.value.map(t => (t.id === updated.id ? updated : t))
      }
      showToast(t('tasks.taskUpdated'), 'success')
    } else {
      const created = await apiFetch('/tasks', { method: 'POST', body: payload })
      if (activeProjectId.value === 0 || created.project_id === activeProjectId.value) {
        tasks.value.unshift(created)
      }
      showToast(t('tasks.taskCreated'), 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || t('tasks.saveError')
  } finally {
    saving.value = false
  }
}

async function quickAdd(colKey) {
  const title = (quickDrafts[colKey] || '').trim()
  if (!title) return
  try {
    const created = await apiFetch('/tasks', {
      method: 'POST',
      body: {
        project_id: defaultProjectId(),
        title,
        status: colKey,
        priority: 'medium',
        progress: colKey === 'done' ? 100 : 0,
        tags: [],
      },
    })
    tasks.value.unshift(created)
    quickDrafts[colKey] = ''
    showToast(t('tasks.quickAdded'), 'success')
  } catch (err) {
    showToast(err.message || t('tasks.quickAddError'), 'error')
  }
}

async function removeTask() {
  if (!editingId.value) return
  if (!confirm(t('tasks.deleteConfirm', { id: editingId.value }))) return
  try {
    await apiFetch(`/tasks/${editingId.value}`, { method: 'DELETE' })
    tasks.value = tasks.value.filter(t => t.id !== editingId.value)
    drawerOpen.value = false
    showToast(t('tasks.taskDeleted'), 'success')
  } catch (err) {
    formErr.value = err.message || t('tasks.deleteError')
  }
}

// HTML5 Drag & Drop across Kanban columns (optimistic update + rollback)
function onDragStart(task, evt) {
  if (!canEdit(task)) {
    evt.preventDefault()
    return
  }
  draggingId.value = task.id
  evt.dataTransfer.effectAllowed = 'move'
  evt.dataTransfer.setData('text/plain', String(task.id))
}
function onDragOver(colKey) { dragOverCol.value = colKey }
function onDragLeave(colKey) { if (dragOverCol.value === colKey) dragOverCol.value = null }
function onDragEnd() { draggingId.value = null; dragOverCol.value = null }

async function toggleTaskDone(task) {
  if (!task || !canEdit(task) || togglingId.value === task.id) return
  togglingId.value = task.id
  const prevStatus = task.status
  const prevProgress = task.progress
  const nextStatus = prevStatus === 'done' ? 'todo' : 'done'
  const nextProgress = nextStatus === 'done' ? 100 : (prevProgress === 100 ? 0 : prevProgress)

  task.status = nextStatus
  task.progress = nextProgress

  try {
    const updated = await apiFetch(`/tasks/${task.id}`, {
      method: 'PUT',
      body: {
        project_id: task.project_id || defaultProjectId(),
        title: task.title,
        assignee_id: task.assignee_id,
        due_date: task.due_date || '',
        status: nextStatus,
        description: task.description || '',
        progress: nextProgress,
        priority: task.priority,
        tags: Array.isArray(task.tags) ? task.tags : [],
      },
    })
    tasks.value = tasks.value.map(t => (t.id === updated.id ? updated : t))
    showToast(nextStatus === 'done' ? t('tasks.markedDone') : t('tasks.reopenedTask'), 'success')
  } catch (err) {
    task.status = prevStatus
    task.progress = prevProgress
    showToast(err.message || t('tasks.toggleStatusError'), 'error')
  } finally {
    togglingId.value = null
  }
}

async function onDrop(targetCol) {
  const id = draggingId.value
  dragOverCol.value = null
  draggingId.value = null
  if (!id) return
  const task = tasks.value.find(t => t.id === id)
  if (!task || task.status === targetCol || !canEdit(task)) return

  const prevStatus = task.status
  const prevProgress = task.progress
  task.status = targetCol
  if (targetCol === 'done') task.progress = 100
  else if (targetCol === 'todo' && task.progress === 100) task.progress = 0

  try {
    const updated = await apiFetch(`/tasks/${task.id}`, {
      method: 'PUT',
      body: {
        project_id: task.project_id || defaultProjectId(),
        title: task.title,
        assignee_id: task.assignee_id,
        due_date: task.due_date || '',
        status: targetCol,
        description: task.description || '',
        progress: task.progress,
        priority: task.priority,
        tags: Array.isArray(task.tags) ? task.tags : [],
      },
    })
    tasks.value = tasks.value.map(t => (t.id === updated.id ? updated : t))
  } catch (err) {
    task.status = prevStatus
    task.progress = prevProgress
    showToast(err.message || t('tasks.moveError'), 'error')
  }
}

async function handleQueryTriggers() {
  if (route.query.project_id) {
    const pid = Number(route.query.project_id)
    if (!Number.isNaN(pid) && pid >= 0) {
      setActiveProject(pid)
    }
    router.replace({ path: '/tasks', query: {} })
  } else if (route.query.create === '1') {
    openCreate('todo')
    router.replace({ path: '/tasks', query: {} })
  } else if (route.query.task || route.query.id) {
    const tid = Number(route.query.task || route.query.id)
    router.replace({ path: '/tasks', query: {} })
    if (tid > 0) {
      const existing = tasks.value.find(t => t.id === tid)
      if (existing) {
        openDetail(existing)
      } else {
        try {
          const fetched = await apiFetch(`/tasks/${tid}`)
          openDetail(fetched)
        } catch (err) {
          showToast(err.message || t('tasks.notFoundError'), 'error')
        }
      }
    }
  }
}

watch(() => route.query, handleQueryTriggers)
watch(activeProjectId, () => { load() })
watch(viewMode, (val) => {
  try {
    localStorage.setItem(VIEW_STORAGE_KEY, val)
  } catch {
    // ignore storage errors
  }
})

onMounted(async () => {
  await load()
  await handleQueryTriggers()
  stopListen = onEvent((ev) => {
    const t = ev?.type || ''
    if (t.startsWith('task.')) {
      load(true)
      if (drawerOpen.value && editingId.value && ev.target_id === editingId.value) {
        loadTaskExtras(editingId.value)
      }
    }
  })
})

onUnmounted(() => {
  if (stopListen) stopListen()
})
</script>
