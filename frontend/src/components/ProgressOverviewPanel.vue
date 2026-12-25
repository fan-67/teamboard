<template>
  <div class="space-y-6">
    <!-- Loading -->
    <div v-if="loading && !loadedOnce" class="tb-card py-14 text-center text-[13px]" style="color: var(--tb-text-muted);">
      {{ t('progress.loading') }}
    </div>

    <template v-else>
      <!-- 1. Summary Metric Strip -->
      <section class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
        <div class="tb-card p-4 space-y-1.5">
          <div class="flex items-center justify-between text-xs" style="color: var(--tb-text-secondary);">
            <span>{{ t('progress.metricTotalTasks') }}</span>
            <ListChecks class="w-4 h-4" style="color: var(--tb-text-muted);" />
          </div>
          <div class="text-2xl font-semibold font-mono tabular-nums">{{ summary.total_tasks }}</div>
        </div>

        <div class="tb-card p-4 space-y-1.5">
          <div class="flex items-center justify-between text-xs" style="color: var(--tb-text-secondary);">
            <span>{{ t('progress.metricCompletionRate') }}</span>
            <CheckCircle2 class="w-4 h-4" style="color: var(--tb-success);" />
          </div>
          <div class="text-2xl font-semibold font-mono tabular-nums" style="color: var(--tb-success);">
            {{ summary.completion_rate }}%
          </div>
        </div>

        <div
          class="tb-card p-4 space-y-1.5"
          :style="summary.review_tasks > 0 ? 'background: var(--tb-warning-soft); border-color: transparent;' : ''"
        >
          <div
            class="flex items-center justify-between text-xs"
            :style="summary.review_tasks > 0 ? 'color: var(--tb-warning);' : 'color: var(--tb-text-secondary);'"
          >
            <span>{{ t('progress.metricPendingReviews') }}</span>
            <ClipboardCheck class="w-4 h-4" />
          </div>
          <div
            class="text-2xl font-semibold font-mono tabular-nums"
            :style="summary.review_tasks > 0 ? 'color: var(--tb-warning);' : ''"
          >
            {{ summary.review_tasks }}
          </div>
        </div>

        <div
          class="tb-card p-4 space-y-1.5"
          :style="summary.overdue_tasks > 0 ? 'background: var(--tb-danger-soft); border-color: transparent;' : ''"
        >
          <div
            class="flex items-center justify-between text-xs"
            :style="summary.overdue_tasks > 0 ? 'color: var(--tb-danger);' : 'color: var(--tb-text-secondary);'"
          >
            <span>{{ t('progress.metricOverdue') }}</span>
            <AlertTriangle class="w-4 h-4" />
          </div>
          <div
            class="text-2xl font-semibold font-mono tabular-nums"
            :style="summary.overdue_tasks > 0 ? 'color: var(--tb-danger);' : ''"
          >
            {{ summary.overdue_tasks }}
          </div>
        </div>

        <div class="tb-card p-4 space-y-1.5 col-span-2 sm:col-span-1">
          <div class="flex items-center justify-between text-xs" style="color: var(--tb-text-secondary);">
            <span>{{ t('progress.metricDueSoon') }}</span>
            <Clock class="w-4 h-4" style="color: var(--tb-warning);" />
          </div>
          <div class="text-2xl font-semibold font-mono tabular-nums">{{ summary.due_soon_tasks }}</div>
        </div>
      </section>

      <!-- 2. Pending Review Queue -->
      <section
        v-if="pendingReviewTasks.length > 0"
        class="tb-card p-5 space-y-3.5"
        style="border-color: color-mix(in srgb, var(--tb-warning) 35%, var(--tb-border));"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <ClipboardCheck class="w-4 h-4" style="color: var(--tb-warning);" />
            <h3 class="text-[15px] font-semibold">{{ t('progress.reviewQueueTitle') }}</h3>
            <span
              class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ pendingReviewTasks.length }}</span>
          </div>
          <span class="text-xs" style="color: var(--tb-text-muted);">{{ t('progress.reviewQueueHint') }}</span>
        </div>

        <div class="divide-y" style="border-color: var(--tb-border);">
          <div
            v-for="task in pendingReviewTasks"
            :key="task.id"
            class="py-3 first:pt-1 last:pb-1 space-y-2.5"
          >
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-[11px] font-mono" style="color: var(--tb-text-muted);">TB-{{ task.id }}</span>
                  <component
                    :is="adminMode ? 'span' : 'router-link'"
                    v-bind="adminMode ? {} : { to: `/tasks?task=${task.id}` }"
                    class="text-[13.5px] font-medium truncate"
                    :class="adminMode ? '' : 'hover:underline'"
                  >{{ task.title }}</component>
                  <span
                    v-if="task.milestone_title"
                    class="inline-flex items-center gap-1 text-[10px] px-1.5 py-0.5 rounded-md border"
                    style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
                  >
                    <Flag class="w-2.5 h-2.5" />{{ task.milestone_title }}
                  </span>
                </div>
                <div class="text-xs flex flex-wrap items-center gap-2" style="color: var(--tb-text-muted);">
                  <span>{{ task.assignee || t('progress.unassigned') }}</span>
                  <span v-if="task.due_date" class="font-mono">· {{ task.due_date }}</span>
                  <span v-if="task.review_note" style="color: var(--tb-text-secondary);">
                    · {{ t('progress.submitNotePrefix') }}{{ task.review_note }}
                  </span>
                </div>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs font-medium cursor-pointer transition-opacity hover:opacity-85 disabled:opacity-50"
                  style="background: var(--tb-danger-soft); color: var(--tb-danger);"
                  :disabled="reviewingTaskId === task.id"
                  @click="openRejectInput(task)"
                >
                  <RotateCcw class="w-3.5 h-3.5" />
                  <span>{{ t('progress.rejectBtn') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs font-medium cursor-pointer transition-opacity hover:opacity-85 disabled:opacity-50"
                  style="background: var(--tb-success-soft); color: var(--tb-success);"
                  :disabled="reviewingTaskId === task.id"
                  @click="submitReviewDecision(task, 'approve')"
                >
                  <Check class="w-3.5 h-3.5" />
                  <span>{{ t('progress.approveBtn') }}</span>
                </button>
              </div>
            </div>

            <!-- Inline Reject Reason Input -->
            <div v-if="rejectingTaskId === task.id" class="flex flex-wrap items-center gap-2 pl-2">
              <input
                v-model="rejectReasonDraft"
                type="text"
                class="tb-input !py-1.5 text-xs flex-1 min-w-[200px]"
                :placeholder="t('progress.rejectReasonPlaceholder')"
                maxlength="300"
                @keydown.enter.prevent="submitReviewDecision(task, 'reject')"
              />
              <button
                type="button"
                class="tb-btn-danger !py-1.5 !px-3 text-xs"
                :disabled="reviewingTaskId === task.id"
                @click="submitReviewDecision(task, 'reject')"
              >
                {{ t('progress.confirmRejectBtn') }}
              </button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="cancelRejectInput"
              >
                {{ t('progress.cancelBtn') }}
              </button>
            </div>
          </div>
        </div>
      </section>

      <!-- 3. Project Progress + 4. Milestones -->
      <section class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-5">
        <!-- Project Overall Progress -->
        <div class="tb-card p-5 space-y-4 lg:col-span-6">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="text-[15px] font-semibold">{{ t('progress.projectsTitle') }}</h3>
            <div class="flex flex-wrap items-center gap-2.5 text-[11px]" style="color: var(--tb-text-muted);">
              <span class="inline-flex items-center gap-1"><span class="w-2 h-2 rounded-full" style="background: var(--tb-success);" />{{ t('progress.legendDone') }}</span>
              <span class="inline-flex items-center gap-1"><span class="w-2 h-2 rounded-full" style="background: #6366f1;" />{{ t('progress.legendReview') }}</span>
              <span class="inline-flex items-center gap-1"><span class="w-2 h-2 rounded-full" style="background: var(--tb-warning);" />{{ t('progress.legendDoing') }}</span>
              <span class="inline-flex items-center gap-1"><span class="w-2 h-2 rounded-full" style="background: #94a3b8;" />{{ t('progress.legendTodo') }}</span>
            </div>
          </div>

          <div v-if="projectRows.length === 0" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">
            {{ t('progress.projectsEmpty') }}
          </div>
          <div v-else class="space-y-4">
            <div v-for="proj in projectRows" :key="proj.id" class="space-y-1.5">
              <div class="flex items-center justify-between gap-2 text-xs">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="`background: ${projectColorHex(proj.color)};`" />
                  <span class="font-mono text-[11px] px-1.5 py-0.5 rounded shrink-0" style="background: var(--tb-subtle); color: var(--tb-text-muted);">{{ proj.key_code }}</span>
                  <span class="font-medium truncate">{{ proj.name }}</span>
                  <span
                    v-if="proj.overdue > 0"
                    class="text-[10px] px-1.5 py-0.5 rounded font-medium shrink-0"
                    style="background: var(--tb-danger-soft); color: var(--tb-danger);"
                  >{{ t('progress.overdueCountBadge', { count: proj.overdue }) }}</span>
                </div>
                <div class="font-mono tabular-nums shrink-0 flex items-center gap-2">
                  <span style="color: var(--tb-text-muted);">{{ proj.done }}/{{ proj.total }}</span>
                  <span class="font-semibold">{{ proj.completion_rate }}%</span>
                </div>
              </div>
              <div class="h-2 rounded-full overflow-hidden flex gap-px" style="background: var(--tb-subtle);">
                <div
                  v-if="proj.done > 0"
                  class="h-full transition-all duration-300"
                  :style="`width: ${segPct(proj.done, proj.total)}%; background: var(--tb-success);`"
                />
                <div
                  v-if="proj.review > 0"
                  class="h-full transition-all duration-300"
                  :style="`width: ${segPct(proj.review, proj.total)}%; background: #6366f1;`"
                />
                <div
                  v-if="proj.doing > 0"
                  class="h-full transition-all duration-300"
                  :style="`width: ${segPct(proj.doing, proj.total)}%; background: var(--tb-warning);`"
                />
                <div
                  v-if="proj.todo > 0"
                  class="h-full transition-all duration-300"
                  :style="`width: ${segPct(proj.todo, proj.total)}%; background: #94a3b8;`"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- Milestones Attainment & Management -->
        <div class="tb-card p-5 space-y-4 lg:col-span-6">
          <div class="flex items-center justify-between gap-2">
            <h3 class="text-[15px] font-semibold">{{ t('progress.milestonesTitle') }}</h3>
            <button type="button" class="tb-btn-ghost !py-1.5 !px-3 text-xs" @click="openCreateMilestone">
              <Plus class="w-3.5 h-3.5" />{{ t('progress.newMilestoneBtn') }}
            </button>
          </div>

          <div v-if="milestones.length === 0" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">
            {{ t('progress.milestonesEmpty') }}
          </div>
          <div v-else class="space-y-3">
            <div
              v-for="m in milestones"
              :key="m.id"
              class="p-3.5 rounded-xl border space-y-2.5"
              style="background: var(--tb-bg); border-color: var(--tb-border);"
            >
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0 space-y-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <Flag class="w-3.5 h-3.5 shrink-0" style="color: var(--tb-accent-text);" />
                    <span class="text-[13.5px] font-semibold truncate">{{ m.title }}</span>
                    <span
                      class="text-[10px] px-1.5 py-0.5 rounded-full font-medium"
                      :style="m.status === 'closed'
                        ? 'background: var(--tb-subtle); color: var(--tb-text-muted);'
                        : 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'"
                    >{{ m.status === 'closed' ? t('progress.milestoneClosed') : t('progress.milestoneOpen') }}</span>
                  </div>
                  <p v-if="m.description" class="text-xs line-clamp-1" style="color: var(--tb-text-muted);">{{ m.description }}</p>
                </div>

                <div class="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    class="p-1.5 rounded-lg cursor-pointer hover:bg-[var(--tb-subtle)]"
                    style="color: var(--tb-text-muted);"
                    :title="t('progress.milestoneEditTitle')"
                    @click="openEditMilestone(m)"
                  >
                    <Pencil class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg cursor-pointer hover:bg-[var(--tb-subtle)]"
                    style="color: var(--tb-text-muted);"
                    :title="m.status === 'closed' ? t('progress.milestoneReopenTitle') : t('progress.milestoneCloseTitle')"
                    @click="toggleMilestoneStatus(m)"
                  >
                    <CheckCircle2 v-if="m.status !== 'closed'" class="w-3.5 h-3.5" />
                    <RotateCcw v-else class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg cursor-pointer hover:bg-[var(--tb-danger-soft)]"
                    style="color: var(--tb-text-muted);"
                    :title="t('progress.milestoneDeleteTitle')"
                    @click="removeMilestone(m)"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>

              <div class="space-y-1">
                <div class="h-1.5 rounded-full overflow-hidden" style="background: var(--tb-subtle);">
                  <div
                    class="h-full transition-all duration-300"
                    :style="`width: ${m.completion_rate}%; background: ${m.completion_rate === 100 ? 'var(--tb-success)' : 'var(--tb-accent)'};`"
                  />
                </div>
                <div class="flex flex-wrap items-center justify-between gap-2 text-[11px]" style="color: var(--tb-text-muted);">
                  <div class="flex items-center gap-2 font-mono tabular-nums">
                    <span>{{ m.done_tasks }} / {{ m.total_tasks }} · {{ m.completion_rate }}%</span>
                    <span
                      v-if="m.review_tasks > 0"
                      class="px-1.5 py-0.2 rounded"
                      style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                    >{{ m.review_tasks }} {{ t('progress.legendReview') }}</span>
                    <span
                      v-if="m.overdue_tasks > 0"
                      class="px-1.5 py-0.2 rounded"
                      style="background: var(--tb-danger-soft); color: var(--tb-danger);"
                    >{{ m.overdue_tasks }} {{ t('progress.metricOverdue') }}</span>
                  </div>
                  <span
                    class="font-mono"
                    :style="m.status !== 'closed' && m.is_overdue ? 'color: var(--tb-danger); font-weight: 500;' : ''"
                  >
                    {{ milestoneCountdown(m) }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 5. Member Completion Breakdown -->
      <section class="tb-card p-5 space-y-4">
        <div class="flex items-center justify-between gap-2">
          <h3 class="text-[15px] font-semibold">{{ t('progress.membersTitle') }}</h3>
          <span class="text-xs font-mono" style="color: var(--tb-text-muted);">{{ members.length }}</span>
        </div>

        <div v-if="members.length === 0" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">
          {{ t('progress.membersEmpty') }}
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full text-xs text-left">
            <thead class="border-b" style="border-color: var(--tb-border); color: var(--tb-text-muted);">
              <tr>
                <th class="py-2 pr-4 font-medium">{{ t('progress.memberColName') }}</th>
                <th class="py-2 px-4 font-medium w-48 sm:w-64">{{ t('progress.memberColProgress') }}</th>
                <th class="py-2 px-4 font-medium text-right whitespace-nowrap">{{ t('progress.memberColCounts') }}</th>
                <th class="py-2 pl-4 font-medium text-right">%</th>
              </tr>
            </thead>
            <tbody class="divide-y" style="border-color: var(--tb-border);">
              <tr v-for="mem in members" :key="mem.id">
                <td class="py-2.5 pr-4 whitespace-nowrap">
                  <div class="flex items-center gap-2.5">
                    <div
                      class="w-7 h-7 rounded-full flex items-center justify-center text-[10px] font-semibold text-white shrink-0"
                      style="background: var(--tb-accent);"
                    >{{ (mem.initials || mem.name || '?').slice(0, 2) }}</div>
                    <div>
                      <div class="font-medium">{{ mem.name }}</div>
                      <div class="text-[11px]" style="color: var(--tb-text-muted);">{{ mem.role }}</div>
                    </div>
                  </div>
                </td>
                <td class="py-2.5 px-4">
                  <div class="h-2 rounded-full overflow-hidden" style="background: var(--tb-subtle);">
                    <div
                      class="h-full rounded-full transition-all duration-300"
                      :style="`width: ${mem.completion_rate}%; background: ${mem.completion_rate === 100 ? 'var(--tb-success)' : 'var(--tb-accent)'};`"
                    />
                  </div>
                </td>
                <td class="py-2.5 px-4 text-right font-mono tabular-nums whitespace-nowrap">
                  <span style="color: var(--tb-success);">{{ mem.done }}</span>
                  <span style="color: var(--tb-text-muted);"> / </span>
                  <span style="color: #6366f1;">{{ mem.review }}</span>
                  <span style="color: var(--tb-text-muted);"> / </span>
                  <span style="color: var(--tb-warning);">{{ mem.doing }}</span>
                  <span style="color: var(--tb-text-muted);"> / </span>
                  <span :style="mem.overdue > 0 ? 'color: var(--tb-danger); font-weight: 600;' : 'color: var(--tb-text-muted);'">{{ mem.overdue }}</span>
                </td>
                <td class="py-2.5 pl-4 text-right font-mono font-semibold tabular-nums whitespace-nowrap">
                  {{ mem.completion_rate }}%
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- 6. Overdue & Due-Soon Alerts -->
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-5">
        <!-- Overdue Alerts -->
        <div class="tb-card p-5 space-y-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <AlertTriangle class="w-4 h-4" style="color: var(--tb-danger);" />
              <h3 class="text-[14.5px] font-semibold">{{ t('progress.overdueAlertsTitle') }}</h3>
            </div>
            <span
              v-if="overdueTasks.length > 0"
              class="text-[11px] font-mono px-2 py-0.5 rounded-full font-medium"
              style="background: var(--tb-danger-soft); color: var(--tb-danger);"
            >{{ overdueTasks.length }}</span>
          </div>

          <div v-if="overdueTasks.length === 0" class="py-6 text-center text-xs" style="color: var(--tb-text-muted);">
            {{ t('progress.overdueAlertsEmpty') }}
          </div>
          <div v-else class="divide-y" style="border-color: var(--tb-border);">
            <component
              :is="adminMode ? 'div' : 'router-link'"
              v-for="item in overdueTasks"
              :key="item.id"
              v-bind="adminMode ? {} : { to: `/tasks?task=${item.id}` }"
              class="flex items-center justify-between gap-3 py-2.5 rounded-lg"
              :class="adminMode ? '' : 'hover:bg-[var(--tb-subtle)] -mx-2 px-2 transition-colors'"
            >
              <div class="min-w-0">
                <div class="text-xs font-medium truncate">{{ item.title }}</div>
                <div class="text-[11px] mt-0.5 flex flex-wrap items-center gap-1.5" style="color: var(--tb-text-muted);">
                  <span class="font-mono">TB-{{ item.id }}</span>
                  <span>· {{ item.assignee || t('progress.unassigned') }}</span>
                  <span v-if="item.milestone_title">· {{ item.milestone_title }}</span>
                </div>
              </div>
              <span
                class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full shrink-0"
                style="background: var(--tb-danger-soft); color: var(--tb-danger);"
              >{{ t('progress.overdueDaysBadge', { days: item.days_overdue }) }}</span>
            </component>
          </div>
        </div>

        <!-- Due Soon Alerts (48h) -->
        <div class="tb-card p-5 space-y-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Clock class="w-4 h-4" style="color: var(--tb-warning);" />
              <h3 class="text-[14.5px] font-semibold">{{ t('progress.dueSoonAlertsTitle') }}</h3>
            </div>
            <span
              v-if="dueSoonTasks.length > 0"
              class="text-[11px] font-mono px-2 py-0.5 rounded-full font-medium"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ dueSoonTasks.length }}</span>
          </div>

          <div v-if="dueSoonTasks.length === 0" class="py-6 text-center text-xs" style="color: var(--tb-text-muted);">
            {{ t('progress.dueSoonAlertsEmpty') }}
          </div>
          <div v-else class="divide-y" style="border-color: var(--tb-border);">
            <component
              :is="adminMode ? 'div' : 'router-link'"
              v-for="item in dueSoonTasks"
              :key="item.id"
              v-bind="adminMode ? {} : { to: `/tasks?task=${item.id}` }"
              class="flex items-center justify-between gap-3 py-2.5 rounded-lg"
              :class="adminMode ? '' : 'hover:bg-[var(--tb-subtle)] -mx-2 px-2 transition-colors'"
            >
              <div class="min-w-0">
                <div class="text-xs font-medium truncate">{{ item.title }}</div>
                <div class="text-[11px] mt-0.5 flex flex-wrap items-center gap-1.5" style="color: var(--tb-text-muted);">
                  <span class="font-mono">TB-{{ item.id }}</span>
                  <span>· {{ item.assignee || t('progress.unassigned') }}</span>
                  <span v-if="item.milestone_title">· {{ item.milestone_title }}</span>
                </div>
              </div>
              <span
                class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full shrink-0"
                style="background: var(--tb-warning-soft); color: var(--tb-warning);"
              >{{ item.days_left <= 0 ? t('progress.dueTodayBadge') : t('progress.dueDaysLeftBadge', { days: item.days_left }) }}</span>
            </component>
          </div>
        </div>
      </section>
    </template>

    <!-- Milestone Create / Edit Drawer -->
    <SlideDrawer
      :open="milestoneDrawerOpen"
      :subtitle="t('progress.milestoneDrawerSub')"
      :title="editingMilestoneId ? t('progress.milestoneDrawerEdit') : t('progress.milestoneDrawerCreate')"
      @close="milestoneDrawerOpen = false"
    >
      <div class="space-y-4">
        <div v-if="visibleProjects.length > 0" class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('progress.milestoneProjectLabel') }}</label>
          <select v-model.number="msForm.project_id" class="tb-input">
            <option v-for="p in visibleProjects" :key="p.id" :value="p.id">{{ p.name }} ({{ p.key_code }})</option>
          </select>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('progress.milestoneTitleLabel') }}</label>
          <input
            v-model="msForm.title"
            type="text"
            class="tb-input"
            :placeholder="t('progress.milestoneTitlePlaceholder')"
            maxlength="80"
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('progress.milestoneDueLabel') }}</label>
            <input v-model="msForm.due_date" type="date" class="tb-input" />
          </div>
          <div v-if="editingMilestoneId" class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('progress.milestoneStatusLabel') }}</label>
            <select v-model="msForm.status" class="tb-input">
              <option value="open">{{ t('progress.milestoneOpen') }}</option>
              <option value="closed">{{ t('progress.milestoneClosed') }}</option>
            </select>
          </div>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('progress.milestoneDescLabel') }}</label>
          <textarea
            v-model="msForm.description"
            rows="3"
            class="tb-input resize-none"
            :placeholder="t('progress.milestoneDescPlaceholder')"
            maxlength="300"
          />
        </div>

        <p v-if="msErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
          {{ msErr }}
        </p>
      </div>

      <template #footer>
        <button type="button" class="tb-btn-ghost" @click="milestoneDrawerOpen = false">{{ t('progress.cancelBtn') }}</button>
        <button type="button" class="tb-btn-primary" :disabled="msSaving" @click="saveMilestone">
          {{ msSaving ? t('progress.milestoneSavingBtn') : t('progress.milestoneSaveBtn') }}
        </button>
      </template>
    </SlideDrawer>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ListChecks,
  CheckCircle2,
  ClipboardCheck,
  AlertTriangle,
  Clock,
  Flag,
  Plus,
  Pencil,
  Trash2,
  Check,
  RotateCcw,
} from 'lucide-vue-next'
import SlideDrawer from './SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'
import { useRealtime } from '../stores/realtime'

const props = defineProps({
  projectId: { type: Number, default: 0 },
  adminMode: { type: Boolean, default: false },
})

const { t } = useI18n()
const { showToast, refreshReviewCount } = useAuth()
const { projects, visibleProjects, fetchProjects, projectColorHex } = useProjects()
const { onEvent } = useRealtime()
let stopListen = null

const loading = ref(true)
const loadedOnce = ref(false)
const summary = ref({
  total_tasks: 0,
  todo_tasks: 0,
  doing_tasks: 0,
  review_tasks: 0,
  done_tasks: 0,
  overdue_tasks: 0,
  due_soon_tasks: 0,
  completion_rate: 0,
  task_review_required: true,
})
const projectRows = ref([])
const milestones = ref([])
const members = ref([])
const overdueTasks = ref([])
const dueSoonTasks = ref([])
const pendingReviewTasks = ref([])

// Review queue state
const reviewingTaskId = ref(null)
const rejectingTaskId = ref(null)
const rejectReasonDraft = ref('')

// Milestone drawer state
const milestoneDrawerOpen = ref(false)
const editingMilestoneId = ref(null)
const msSaving = ref(false)
const msErr = ref('')
const msForm = reactive({
  project_id: 1,
  title: '',
  description: '',
  due_date: '',
  status: 'open',
})

function segPct(count, total) {
  if (!total || count <= 0) return 0
  return Math.max(2, Math.round((count / total) * 100))
}

function milestoneCountdown(m) {
  if (m.status === 'closed') return m.due_date || t('progress.milestoneClosed')
  if (!m.due_date) return t('progress.milestoneNoDueDate')
  if (m.is_overdue) return t('progress.milestoneOverdueDays', { days: Math.abs(m.days_left) })
  if (m.days_left === 0) return t('progress.milestoneDueToday')
  return t('progress.milestoneDaysLeft', { days: m.days_left })
}

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const pid = Number(props.projectId) || 0
    const path = pid > 0 ? `/stats/progress?project_id=${pid}` : '/stats/progress'
    const data = await apiFetch(path)
    if (data?.summary) summary.value = data.summary
    projectRows.value = data?.projects || []
    milestones.value = data?.milestones || []
    members.value = data?.members || []
    overdueTasks.value = data?.overdue_tasks || []
    dueSoonTasks.value = data?.due_soon_tasks || []
    pendingReviewTasks.value = data?.pending_review_tasks || []
    loadedOnce.value = true
  } catch (err) {
    if (!silent) showToast(err?.message || t('progress.loadError'), 'error')
  } finally {
    loading.value = false
  }
}

function openRejectInput(task) {
  rejectingTaskId.value = task.id
  rejectReasonDraft.value = ''
}

function cancelRejectInput() {
  rejectingTaskId.value = null
  rejectReasonDraft.value = ''
}

async function submitReviewDecision(task, decision) {
  if (!task?.id || reviewingTaskId.value === task.id) return
  reviewingTaskId.value = task.id
  const note = decision === 'reject' ? rejectReasonDraft.value.trim() : ''
  try {
    await apiFetch(`/tasks/${task.id}/review`, {
      method: 'POST',
      body: { decision, note },
    })
    cancelRejectInput()
    showToast(
      decision === 'approve' ? t('progress.reviewApprovedToast') : t('progress.reviewRejectedToast'),
      'success',
    )
    await Promise.all([load(true), refreshReviewCount?.()])
  } catch (err) {
    showToast(err?.message || t('progress.reviewError'), 'error')
  } finally {
    reviewingTaskId.value = null
  }
}

function defaultMilestoneProjectId() {
  if (props.projectId > 0) return props.projectId
  return visibleProjects.value[0]?.id || projects.value[0]?.id || 1
}

function openCreateMilestone() {
  editingMilestoneId.value = null
  msErr.value = ''
  Object.assign(msForm, {
    project_id: defaultMilestoneProjectId(),
    title: '',
    description: '',
    due_date: '',
    status: 'open',
  })
  milestoneDrawerOpen.value = true
}

function openEditMilestone(m) {
  editingMilestoneId.value = m.id
  msErr.value = ''
  Object.assign(msForm, {
    project_id: m.project_id || defaultMilestoneProjectId(),
    title: m.title || '',
    description: m.description || '',
    due_date: m.due_date || '',
    status: m.status || 'open',
  })
  milestoneDrawerOpen.value = true
}

async function saveMilestone() {
  msErr.value = ''
  if (!msForm.title.trim()) {
    msErr.value = t('progress.milestoneTitleRequired')
    return
  }
  msSaving.value = true
  try {
    if (editingMilestoneId.value) {
      await apiFetch(`/milestones/${editingMilestoneId.value}`, {
        method: 'PUT',
        body: {
          project_id: Number(msForm.project_id) || defaultMilestoneProjectId(),
          title: msForm.title.trim(),
          description: msForm.description.trim(),
          due_date: msForm.due_date || '',
          status: msForm.status,
        },
      })
      showToast(t('progress.milestoneUpdatedToast'), 'success')
    } else {
      await apiFetch('/milestones', {
        method: 'POST',
        body: {
          project_id: Number(msForm.project_id) || defaultMilestoneProjectId(),
          title: msForm.title.trim(),
          description: msForm.description.trim(),
          due_date: msForm.due_date || '',
        },
      })
      showToast(t('progress.milestoneCreatedToast'), 'success')
    }
    milestoneDrawerOpen.value = false
    await load(true)
  } catch (err) {
    msErr.value = err?.message || t('progress.milestoneSaveError')
  } finally {
    msSaving.value = false
  }
}

async function toggleMilestoneStatus(m) {
  const nextStatus = m.status === 'closed' ? 'open' : 'closed'
  try {
    await apiFetch(`/milestones/${m.id}`, {
      method: 'PUT',
      body: {
        project_id: m.project_id,
        title: m.title,
        description: m.description || '',
        due_date: m.due_date || '',
        status: nextStatus,
      },
    })
    showToast(t('progress.milestoneUpdatedToast'), 'success')
    await load(true)
  } catch (err) {
    showToast(err?.message || t('progress.milestoneSaveError'), 'error')
  }
}

async function removeMilestone(m) {
  if (!confirm(t('progress.milestoneDeleteConfirm', { title: m.title }))) return
  try {
    await apiFetch(`/milestones/${m.id}`, { method: 'DELETE' })
    showToast(t('progress.milestoneDeletedToast'), 'success')
    await load(true)
  } catch (err) {
    showToast(err?.message || t('progress.milestoneDeleteError'), 'error')
  }
}

watch(() => props.projectId, () => {
  load()
})

onMounted(() => {
  if (projects.value.length === 0) fetchProjects()
  load()
  stopListen = onEvent((ev) => {
    const evType = ev?.type || ''
    if (evType.startsWith('task.') || evType.startsWith('project.') || evType === 'settings.updated') {
      load(true)
    }
  })
})

onUnmounted(() => {
  if (stopListen) stopListen()
})
</script>
