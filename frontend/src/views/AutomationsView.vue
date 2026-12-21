<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <Zap class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">{{ t('automations.noPermTitle') }}</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('automations.noPermDesc') }}</p>
      <router-link to="/dashboard" class="tb-btn-ghost">{{ t('automations.backDashboard') }}</router-link>
    </div>

    <template v-else>
      <!-- Header & Tabs -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div class="space-y-2">
          <div>
            <h2 class="text-base font-semibold tracking-tight">{{ t('automations.title') }}</h2>
            <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
              {{ t('automations.subtitle') }}
            </p>
          </div>
          <div class="inline-flex p-0.5 rounded-lg border text-xs" style="background: var(--tb-surface); border-color: var(--tb-border);">
            <button
              type="button"
              class="px-3 py-1.5 rounded-md whitespace-nowrap cursor-pointer transition-colors flex items-center gap-1.5"
              :style="activeTab === 'rules'
                ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
                : 'color: var(--tb-text-muted);'"
              @click="switchTab('rules')"
            >
              <Zap class="w-3.5 h-3.5" />
              <span>{{ t('automations.tabRules') }}</span>
              <span
                v-if="rules.length > 0"
                class="font-mono text-[10px] px-1.5 rounded-full"
                style="background: var(--tb-subtle); color: var(--tb-text-secondary);"
              >{{ rules.length }}</span>
            </button>
            <button
              type="button"
              class="px-3 py-1.5 rounded-md whitespace-nowrap cursor-pointer transition-colors flex items-center gap-1.5"
              :style="activeTab === 'runs'
                ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
                : 'color: var(--tb-text-muted);'"
              @click="switchTab('runs')"
            >
              <History class="w-3.5 h-3.5" />
              <span>{{ t('automations.tabRuns') }}</span>
            </button>
          </div>
        </div>

        <div class="flex items-center gap-2 shrink-0 self-start sm:self-center">
          <button
            v-if="activeTab === 'rules' && rules.length > 0"
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            @click="presetsOpen = !presetsOpen"
          >
            <Sparkles class="w-3.5 h-3.5" style="color: var(--tb-accent);" />
            <span>{{ t('automations.presetsBtn') }}</span>
            <ChevronUp v-if="presetsOpen" class="w-3.5 h-3.5" />
            <ChevronDown v-else class="w-3.5 h-3.5" />
          </button>
          <button type="button" class="tb-btn-primary shrink-0" @click="openCreate()">
            <Plus class="w-4 h-4" />{{ t('automations.createBtn') }}
          </button>
        </div>
      </div>

      <!-- Tab 1: Rules -->
      <template v-if="activeTab === 'rules'">
        <!-- Quick Preset Templates Strip -->
        <section
          v-if="presetsOpen || (!loadingRules && rules.length === 0)"
          class="tb-card p-4 space-y-3"
          style="background: var(--tb-subtle);"
        >
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <Sparkles class="w-4 h-4 shrink-0" style="color: var(--tb-accent);" />
              <span class="text-xs font-semibold">{{ t('automations.presetsHeading') }}</span>
            </div>
            <button
              v-if="rules.length > 0"
              type="button"
              class="text-[11px] cursor-pointer hover:underline"
              style="color: var(--tb-text-muted);"
              @click="presetsOpen = false"
            >{{ t('automations.collapse') }}</button>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-2.5">
            <button
              v-for="preset in PRESET_TEMPLATES"
              :key="preset.key"
              type="button"
              class="tb-card p-3.5 text-left cursor-pointer hover:border-[var(--tb-accent)] transition-colors space-y-1.5"
              @click="applyPreset(preset, true)"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-[13px] font-semibold leading-snug">{{ preset.name }}</span>
                <span
                  class="text-[10px] font-mono px-1.5 py-0.5 rounded shrink-0"
                  style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                >{{ t('automations.prefillBadge') }}</span>
              </div>
              <p class="text-[11px] leading-relaxed" style="color: var(--tb-text-muted);">{{ preset.hint }}</p>
              <div class="flex flex-wrap items-center gap-1 pt-0.5 text-[10px] font-mono">
                <span class="px-1.5 py-0.5 rounded" style="background: var(--tb-subtle); color: var(--tb-text-secondary);">
                  {{ triggerLabel(preset.rule.trigger_event) }}
                </span>
                <ArrowRight class="w-3 h-3" style="color: var(--tb-text-muted);" />
                <span class="px-1.5 py-0.5 rounded" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">
                  {{ actionLabel(preset.rule.actions[0].type) }}
                </span>
              </div>
            </button>
          </div>
        </section>

        <div v-if="loadingRules" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
          {{ t('automations.loading') }}
        </div>
        <div v-else-if="rules.length === 0" class="tb-card py-12 text-center space-y-2.5">
          <Zap class="w-8 h-8 mx-auto opacity-35" />
          <div class="text-sm font-medium">{{ t('automations.emptyTitle') }}</div>
          <p class="text-xs" style="color: var(--tb-text-muted);">
            {{ t('automations.emptyDesc') }}
          </p>
        </div>

        <div v-else class="grid grid-cols-1 gap-3.5">
          <article
            v-for="rule in rules"
            :key="rule.id"
            class="tb-card p-4 sm:p-5 space-y-3.5 transition-colors"
          >
            <!-- Top Row: Name + Toggle + Scope + Actions -->
            <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-3">
              <div class="min-w-0 space-y-1.5">
                <div class="flex flex-wrap items-center gap-2">
                  <!-- Active Switch -->
                  <button
                    type="button"
                    role="switch"
                    :aria-checked="Boolean(rule.is_active)"
                    :aria-label="rule.is_active ? t('automations.disableAria') : t('automations.enableAria')"
                    class="relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors cursor-pointer"
                    :style="rule.is_active ? 'background: var(--tb-accent);' : 'background: var(--tb-border-strong);'"
                    @click="toggleActive(rule)"
                  >
                    <span
                      class="inline-block h-3.5 w-3.5 rounded-full bg-white shadow transition-transform"
                      :class="rule.is_active ? 'translate-x-4.5' : 'translate-x-0.5'"
                    />
                  </button>

                  <h3 class="text-[15px] font-semibold truncate">{{ rule.name }}</h3>

                  <span
                    class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                    :style="rule.is_active
                      ? 'background: var(--tb-success-soft); color: var(--tb-success);'
                      : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
                  >{{ rule.is_active ? t('automations.activeBadge') : t('automations.inactiveBadge') }}</span>

                  <span
                    class="inline-flex items-center gap-1.5 text-[11px] px-2 py-0.5 rounded-full font-medium"
                    style="background: var(--tb-subtle); color: var(--tb-text-secondary);"
                  >
                    <span
                      class="w-1.5 h-1.5 rounded-full shrink-0"
                      :style="rule.project_id > 0
                        ? `background: ${projectColorHex(projectColor(rule.project_id))};`
                        : 'background: var(--tb-text-muted);'"
                    />
                    {{ projectName(rule.project_id) }}
                  </span>
                </div>

                <p v-if="rule.description" class="text-xs" style="color: var(--tb-text-muted);">
                  {{ rule.description }}
                </p>
              </div>

              <div class="flex flex-wrap items-center gap-2 shrink-0">
                <button
                  type="button"
                  class="tb-btn-ghost !py-1.5 !px-3 text-xs"
                  :disabled="testingId === rule.id"
                  @click="testRule(rule)"
                >
                  <Play class="w-3.5 h-3.5" />
                  {{ testingId === rule.id ? t('automations.testing') : t('automations.testRun') }}
                </button>
                <button
                  type="button"
                  class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                  @click="openEdit(rule)"
                >
                  <Pencil class="w-3.5 h-3.5" />{{ t('automations.edit') }}
                </button>
                <button
                  type="button"
                  class="tb-btn-danger !py-1.5 !px-2.5 text-xs"
                  @click="removeRule(rule)"
                >
                  <Trash2 class="w-3.5 h-3.5" />{{ t('automations.delete') }}
                </button>
              </div>
            </div>

            <!-- Visual Flow Summary -->
            <div
              class="flex flex-wrap items-center gap-1.5 px-3 py-2.5 rounded-xl border text-xs"
              style="background: var(--tb-subtle); border-color: var(--tb-border);"
            >
              <span class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.flowWhen') }}</span>
              <span
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md font-medium"
                style="background: var(--tb-info-soft); color: var(--tb-info);"
              >
                <Zap class="w-3 h-3" />
                {{ triggerLabel(rule.trigger_event) }}
                <span class="font-mono text-[10px] opacity-80">{{ rule.trigger_event }}</span>
              </span>

              <ArrowRight class="w-3.5 h-3.5 shrink-0" style="color: var(--tb-text-muted);" />
              <span class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.flowIf') }}</span>
              <span
                class="inline-flex items-center px-2 py-0.5 rounded-md border font-medium"
                style="background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);"
              >
                {{ rule.conditions?.length ? t('automations.condCount', { count: rule.conditions.length }) : t('automations.noCond') }}
              </span>
              <span
                v-for="(cond, idx) in (rule.conditions || []).slice(0, 2)"
                :key="idx"
                class="font-mono text-[11px] px-1.5 py-0.5 rounded"
                style="background: var(--tb-surface); color: var(--tb-text-muted);"
              >{{ cond.field }} {{ opShort(cond.op) }} {{ cond.value || '""' }}</span>
              <span
                v-if="(rule.conditions || []).length > 2"
                class="text-[11px]"
                style="color: var(--tb-text-muted);"
              >+{{ rule.conditions.length - 2 }}</span>

              <ArrowRight class="w-3.5 h-3.5 shrink-0" style="color: var(--tb-text-muted);" />
              <span class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.flowThen') }}</span>
              <span
                v-for="(act, idx) in (rule.actions || [])"
                :key="idx"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md font-medium"
                style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
              >
                {{ actionLabel(act.type) }}
                <span v-if="actionBrief(act)" class="text-[11px] opacity-80 font-normal">· {{ actionBrief(act) }}</span>
              </span>
            </div>

            <!-- Footer Metadata -->
            <div
              class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t text-xs"
              style="border-color: var(--tb-border); color: var(--tb-text-muted);"
            >
              <div class="flex flex-wrap items-center gap-2.5">
                <span>{{ t('automations.triggeredCountBefore') }} <strong class="font-mono tabular-nums" style="color: var(--tb-text-secondary);">{{ rule.run_count ?? 0 }}</strong> {{ t('automations.triggeredCountAfter') }}</span>
                <span>·</span>
                <span class="flex items-center gap-1.5">
                  <span>{{ t('automations.lastRunLabel') }}</span>
                  <span
                    v-if="rule.last_status"
                    class="px-1.5 py-0.5 rounded text-[11px] font-medium"
                    :style="runStatusStyle(rule.last_status)"
                  >{{ runStatusLabel(rule.last_status) }}</span>
                  <span v-else>{{ t('automations.neverTriggered') }}</span>
                </span>
                <span v-if="rule.last_run_at" class="font-mono text-[11px] tabular-nums">
                  {{ fmtTime(rule.last_run_at) }}
                </span>
              </div>

              <button
                type="button"
                class="text-xs cursor-pointer hover:underline"
                style="color: var(--tb-accent-text);"
                @click="viewRuleRuns(rule.id)"
              >{{ t('automations.viewLogs') }}</button>
            </div>
          </article>
        </div>
      </template>

      <!-- Tab 2: Execution Runs -->
      <template v-else>
        <div class="tb-card p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <label class="text-xs font-medium shrink-0" style="color: var(--tb-text-secondary);">{{ t('automations.runs.filterLabel') }}</label>
            <select
              v-model.number="runFilterRuleId"
              class="tb-input !w-auto min-w-[200px] !py-1.5 text-xs"
              @change="loadRuns()"
            >
              <option :value="0">{{ t('automations.runs.allRules') }}</option>
              <option v-for="r in rules" :key="r.id" :value="r.id">{{ r.name }}</option>
            </select>
          </div>
          <button
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs self-start sm:self-auto"
            :disabled="loadingRuns"
            @click="loadRuns()"
          >
            <RefreshCw class="w-3.5 h-3.5" :class="loadingRuns ? 'animate-spin' : ''" />
            {{ t('automations.runs.refresh') }}
          </button>
        </div>

        <div v-if="loadingRuns" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
          {{ t('automations.runs.loading') }}
        </div>
        <div v-else-if="runs.length === 0" class="tb-card py-12 text-center space-y-2">
          <History class="w-8 h-8 mx-auto opacity-35" />
          <div class="text-sm font-medium">{{ t('automations.runs.emptyTitle') }}</div>
          <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('automations.runs.emptyDesc') }}</p>
        </div>
        <template v-else>
          <!-- Mobile stacked cards -->
          <div class="md:hidden space-y-2.5">
            <article v-for="run in runs" :key="run.id" class="tb-card p-4 space-y-2 text-xs">
              <div class="flex items-center justify-between gap-2">
                <span class="font-semibold truncate">{{ run.rule_name || t('automations.runs.ruleFallback', { id: run.rule_id }) }}</span>
                <span class="px-2 py-0.5 rounded-full font-medium shrink-0" :style="runStatusStyle(run.status)">
                  {{ runStatusLabel(run.status) }}
                </span>
              </div>
              <div class="flex flex-wrap items-center gap-1.5 text-[11px]">
                <span class="font-mono px-1.5 py-0.5 rounded" style="background: var(--tb-subtle); color: var(--tb-text-secondary);">
                  {{ run.event_type }}
                </span>
                <span v-if="run.target_id" class="font-mono" style="color: var(--tb-text-muted);">#{{ run.target_id }}</span>
                <span class="ml-auto font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ fmtTime(run.created_at) }}</span>
              </div>
              <div style="color: var(--tb-text-secondary);">{{ run.summary || '-' }}</div>
            </article>
          </div>

          <!-- Desktop table -->
          <div class="hidden md:block tb-card overflow-hidden">
            <div class="overflow-x-auto">
              <table class="w-full text-[13px] text-left">
                <thead class="border-b" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
                  <tr>
                    <th class="px-5 py-3 font-medium">{{ t('automations.runs.colRule') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('automations.runs.colEvent') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('automations.runs.colResult') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('automations.runs.colSummary') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('automations.runs.colTime') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y" style="border-color: var(--tb-border);">
                  <tr v-for="run in runs" :key="run.id" class="hover:bg-[var(--tb-subtle)] transition-colors">
                    <td class="px-5 py-3.5 font-medium whitespace-nowrap">{{ run.rule_name || t('automations.runs.ruleFallback', { id: run.rule_id }) }}</td>
                    <td class="px-5 py-3.5 whitespace-nowrap">
                      <span class="font-mono text-xs px-2 py-0.5 rounded-md" style="background: var(--tb-subtle); color: var(--tb-text-secondary);">
                        {{ run.event_type }}
                      </span>
                      <span v-if="run.target_id" class="ml-1.5 font-mono text-xs" style="color: var(--tb-text-muted);">#{{ run.target_id }}</span>
                    </td>
                    <td class="px-5 py-3.5 whitespace-nowrap">
                      <span class="text-xs px-2.5 py-0.5 rounded-full font-medium" :style="runStatusStyle(run.status)">
                        {{ runStatusLabel(run.status) }}
                      </span>
                    </td>
                    <td class="px-5 py-3.5 max-w-md" style="color: var(--tb-text-secondary);">{{ run.summary || '-' }}</td>
                    <td class="px-5 py-3.5 font-mono text-xs tabular-nums whitespace-nowrap" style="color: var(--tb-text-muted);">
                      {{ fmtTime(run.created_at) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </template>
      </template>

      <!-- Visual Rule Editor Drawer -->
      <SlideDrawer
        :open="drawerOpen"
        :subtitle="t('automations.drawer.subtitle')"
        :title="editingId ? t('automations.drawer.editTitle') : t('automations.drawer.createTitle')"
        @close="drawerOpen = false"
      >
        <form class="space-y-5" @submit.prevent="saveRule">
          <!-- Quick preset selector when creating -->
          <div v-if="!editingId" class="space-y-1.5">
            <div class="text-[11px] font-medium" style="color: var(--tb-text-muted);">{{ t('automations.drawer.quickPresetTitle') }}</div>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="preset in PRESET_TEMPLATES"
                :key="preset.key"
                type="button"
                class="px-2.5 py-1 rounded-lg border text-[11px] cursor-pointer transition-colors hover:border-[var(--tb-accent)]"
                style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
                @click="applyPreset(preset, false)"
              >
                + {{ preset.name }}
              </button>
            </div>
          </div>

          <!-- Basic Info -->
          <div class="space-y-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('automations.drawer.nameLabel') }}</label>
              <input v-model="form.name" type="text" class="tb-input" :placeholder="t('automations.drawer.namePlaceholder')" maxlength="80" required />
            </div>

            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('automations.drawer.descLabel') }}</label>
              <input v-model="form.description" type="text" class="tb-input" :placeholder="t('automations.drawer.descPlaceholder')" maxlength="200" />
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('automations.drawer.spaceLabel') }}</label>
                <select v-model.number="form.project_id" class="tb-input text-xs">
                  <option :value="0">{{ t('automations.allSpaces') }}</option>
                  <option v-for="p in selectableProjects" :key="p.id" :value="p.id">
                    {{ p.name }} ({{ p.key_code }})
                  </option>
                </select>
              </div>
              <label
                class="flex items-center justify-between px-3 py-2 rounded-xl border cursor-pointer self-end"
                style="border-color: var(--tb-border); background: var(--tb-subtle);"
              >
                <span class="text-xs font-medium">{{ t('automations.drawer.enableNow') }}</span>
                <input v-model="form.is_active" type="checkbox" class="w-4 h-4 accent-indigo-600" />
              </label>
            </div>
          </div>

          <!-- 1. Trigger -->
          <div class="p-3.5 rounded-xl border space-y-2" style="background: var(--tb-subtle); border-color: var(--tb-border);">
            <div class="flex items-center gap-2">
              <span
                class="w-5 h-5 rounded-md text-[11px] font-mono font-semibold flex items-center justify-center"
                style="background: var(--tb-info-soft); color: var(--tb-info);"
              >1</span>
              <span class="text-xs font-semibold">{{ t('automations.drawer.step1Title') }}</span>
            </div>
            <select v-model="form.trigger_event" class="tb-input text-xs">
              <option v-for="ev in TRIGGER_OPTIONS" :key="ev.value" :value="ev.value">
                {{ ev.label }}（{{ ev.value }}）
              </option>
            </select>
          </div>

          <!-- 2. Conditions -->
          <div class="p-3.5 rounded-xl border space-y-2.5" style="background: var(--tb-subtle); border-color: var(--tb-border);">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <span
                  class="w-5 h-5 rounded-md text-[11px] font-mono font-semibold flex items-center justify-center"
                  style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                >2</span>
                <span class="text-xs font-semibold">{{ t('automations.drawer.step2Title') }}</span>
              </div>
              <button
                type="button"
                class="text-[11px] font-medium px-2 py-1 rounded-md cursor-pointer transition-colors"
                style="background: var(--tb-surface); border: 1px solid var(--tb-border-strong); color: var(--tb-text-secondary);"
                @click="addCondition"
              >{{ t('automations.drawer.addCondition') }}</button>
            </div>

            <div v-if="form.conditions.length === 0" class="text-[11px] py-1" style="color: var(--tb-text-muted);">
              {{ t('automations.drawer.noCondHint') }}
            </div>

            <div v-else class="space-y-2">
              <div
                v-for="(cond, idx) in form.conditions"
                :key="idx"
                class="grid grid-cols-1 sm:grid-cols-12 gap-1.5 items-center p-2 rounded-lg border"
                style="background: var(--tb-surface); border-color: var(--tb-border);"
              >
                <select v-model="cond.field" class="tb-input !py-1.5 !px-2 text-xs sm:col-span-4">
                  <option v-for="f in CONDITION_FIELDS" :key="f.value" :value="f.value">{{ f.label }} ({{ f.value }})</option>
                </select>
                <select v-model="cond.op" class="tb-input !py-1.5 !px-2 text-xs sm:col-span-3">
                  <option v-for="op in CONDITION_OPS" :key="op.value" :value="op.value">{{ op.label }}</option>
                </select>
                <input
                  v-model="cond.value"
                  type="text"
                  class="tb-input !py-1.5 !px-2 text-xs sm:col-span-4"
                  :placeholder="conditionPlaceholder(cond.field)"
                />
                <button
                  type="button"
                  class="p-1.5 rounded-md cursor-pointer hover:bg-[var(--tb-danger-soft)] justify-self-end sm:col-span-1"
                  style="color: var(--tb-danger);"
                  :title="t('automations.drawer.removeCondition')"
                  @click="removeCondition(idx)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <div class="text-[11px] leading-relaxed" style="color: var(--tb-text-muted);">
              {{ t('automations.drawer.condHintPrefix') }} <code class="font-mono">high / medium / low</code>{{ t('automations.drawer.condHintMid') }} <code class="font-mono">todo / doing / done</code>
            </div>
          </div>

          <!-- 3. Actions -->
          <div class="p-3.5 rounded-xl border space-y-2.5" style="background: var(--tb-subtle); border-color: var(--tb-border);">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <span
                  class="w-5 h-5 rounded-md text-[11px] font-mono font-semibold flex items-center justify-center"
                  style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                >3</span>
                <span class="text-xs font-semibold">{{ t('automations.drawer.step3Title') }}</span>
              </div>
              <button
                type="button"
                class="text-[11px] font-medium px-2 py-1 rounded-md cursor-pointer transition-colors"
                style="background: var(--tb-surface); border: 1px solid var(--tb-border-strong); color: var(--tb-accent-text);"
                @click="addAction"
              >{{ t('automations.drawer.addAction') }}</button>
            </div>

            <div class="space-y-2.5">
              <div
                v-for="(act, idx) in form.actions"
                :key="idx"
                class="p-3 rounded-xl border space-y-2.5"
                style="background: var(--tb-surface); border-color: var(--tb-border);"
              >
                <div class="flex items-center justify-between gap-2">
                  <span class="text-[11px] font-mono font-semibold" style="color: var(--tb-text-muted);">
                    {{ t('automations.drawer.actionIndex', { index: idx + 1 }) }}
                  </span>
                  <div class="flex items-center gap-1.5 flex-1 max-w-[260px]">
                    <select
                      :value="act.type"
                      class="tb-input !py-1.5 !px-2.5 text-xs"
                      @change="changeActionType(act, $event.target.value)"
                    >
                      <option v-for="actType in ACTION_TYPES" :key="actType.value" :value="actType.value">{{ actType.label }}</option>
                    </select>
                    <button
                      v-if="form.actions.length > 1"
                      type="button"
                      class="p-1.5 rounded-md cursor-pointer hover:bg-[var(--tb-danger-soft)] shrink-0"
                      style="color: var(--tb-danger);"
                      :title="t('automations.drawer.removeAction')"
                      @click="removeAction(idx)"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>

                <!-- notify_user -->
                <template v-if="act.type === 'notify_user'">
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                    <div class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.notifyTarget') }}</label>
                      <select v-model="act.params.target" class="tb-input !py-1.5 text-xs">
                        <option value="assignee">{{ t('automations.drawer.targetAssignee') }}</option>
                        <option value="applicant">{{ t('automations.drawer.targetApplicant') }}</option>
                        <option value="creator">{{ t('automations.drawer.targetCreator') }}</option>
                        <option value="user_id">{{ t('automations.drawer.targetUser') }}</option>
                      </select>
                    </div>
                    <div v-if="act.params.target === 'user_id'" class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.selectMemberLabel') }}</label>
                      <select v-model="act.params.user_id" class="tb-input !py-1.5 text-xs">
                        <option value="">{{ t('automations.drawer.selectMemberPlaceholder') }}</option>
                        <option v-for="m in members" :key="m.id" :value="String(m.id)">{{ m.name }}（{{ m.role }}）</option>
                      </select>
                    </div>
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.notifyTitleLabel') }}</label>
                    <input v-model="act.params.title" type="text" class="tb-input !py-1.5 text-xs" :placeholder="t('automations.drawer.notifyTitlePlaceholder', { titleVar: '{{title}}' })" />
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.notifyBodyLabel') }}</label>
                    <textarea v-model="act.params.body" rows="2" class="tb-input !py-1.5 text-xs resize-none" :placeholder="t('automations.drawer.notifyBodyPlaceholder', { actorVar: '{{actor}}' })" />
                  </div>
                  <div class="text-[10px]" style="color: var(--tb-text-muted);">
                    {{ t('automations.drawer.varsHint') }}<code class="font-mono">&#123;&#123;title&#125;&#125;</code>、<code class="font-mono">&#123;&#123;actor&#125;&#125;</code>、<code class="font-mono">&#123;&#123;event&#125;&#125;</code>
                  </div>
                </template>

                <!-- add_tag -->
                <template v-else-if="act.type === 'add_tag'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.tagLabel') }}</label>
                    <input v-model="act.params.tag" type="text" class="tb-input !py-1.5 text-xs" :placeholder="t('automations.drawer.tagPlaceholder')" maxlength="32" />
                  </div>
                </template>

                <!-- assign_user -->
                <template v-else-if="act.type === 'assign_user'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.assignToLabel') }}</label>
                    <select v-model="act.params.user_id" class="tb-input !py-1.5 text-xs">
                      <option value="">{{ t('automations.drawer.selectMemberPlaceholder') }}</option>
                      <option v-for="m in members" :key="m.id" :value="String(m.id)">{{ m.name }}（{{ m.role }}）</option>
                    </select>
                  </div>
                </template>

                <!-- create_task -->
                <template v-else-if="act.type === 'create_task'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.taskTitleLabel') }}</label>
                    <input v-model="act.params.title" type="text" class="tb-input !py-1.5 text-xs" :placeholder="t('automations.drawer.taskTitlePlaceholder', { titleVar: '{{title}}' })" />
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.taskDescLabel') }}</label>
                    <textarea v-model="act.params.description" rows="2" class="tb-input !py-1.5 text-xs resize-none" :placeholder="t('automations.drawer.taskDescPlaceholder', { titleVar: '{{title}}', actorVar: '{{actor}}', eventVar: '{{event}}' })" />
                  </div>
                  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
                    <div class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.priorityLabel') }}</label>
                      <select v-model="act.params.priority" class="tb-input !py-1.5 text-xs">
                        <option value="high">{{ t('automations.drawer.priorityHigh') }}</option>
                        <option value="medium">{{ t('automations.drawer.priorityMedium') }}</option>
                        <option value="low">{{ t('automations.drawer.priorityLow') }}</option>
                      </select>
                    </div>
                    <div class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.targetSpaceLabel') }}</label>
                      <select v-model="act.params.project_id" class="tb-input !py-1.5 text-xs">
                        <option value="">{{ t('automations.drawer.followTriggerSpace') }}</option>
                        <option v-for="p in selectableProjects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
                      </select>
                    </div>
                    <div class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.assigneeLabel') }}</label>
                      <select v-model="act.params.assignee_id" class="tb-input !py-1.5 text-xs">
                        <option value="">{{ t('automations.drawer.noAutoAssign') }}</option>
                        <option value="applicant">{{ t('automations.drawer.assigneeApplicant') }}</option>
                        <option value="assignee">{{ t('automations.drawer.assigneeOriginal') }}</option>
                        <option value="actor">{{ t('automations.drawer.assigneeActor') }}</option>
                        <option v-for="m in members" :key="m.id" :value="String(m.id)">{{ m.name }}</option>
                      </select>
                    </div>
                  </div>
                </template>

                <!-- send_webhook -->
                <template v-else-if="act.type === 'send_webhook'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('automations.drawer.webhookLabel') }}</label>
                    <select v-model="act.params.webhook_id" class="tb-input !py-1.5 text-xs">
                      <option value="">{{ t('automations.drawer.webhookPlaceholder') }}</option>
                      <option v-for="wh in webhooks" :key="wh.id" :value="String(wh.id)">
                        {{ wh.name }}{{ wh.is_active ? '' : t('automations.drawer.webhookDisabledSuffix') }}
                      </option>
                    </select>
                    <p v-if="webhooks.length === 0" class="text-[11px]" style="color: var(--tb-warning);">
                      {{ t('automations.drawer.noWebhooksHint') }}
                    </p>
                  </div>
                </template>
              </div>
            </div>
          </div>

          <p v-if="formErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
            {{ formErr }}
          </p>
        </form>

        <template #footer>
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">{{ t('automations.drawer.cancel') }}</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveRule">
            {{ saving ? t('automations.drawer.saving') : (editingId ? t('automations.drawer.saveEdit') : t('automations.drawer.saveCreate')) }}
          </button>
        </template>
      </SlideDrawer>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Zap, Plus, Play, Pencil, Trash2, RefreshCw, ArrowRight,
  Sparkles, ChevronDown, ChevronUp, History,
} from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'

const { t } = useI18n()
const { hasPermission, showToast } = useAuth()
const { projects, visibleProjects, fetchProjects, projectColorHex } = useProjects()

const TRIGGER_OPTIONS = computed(() => [
  { value: 'task.created', label: t('automations.triggers.task_created') },
  { value: 'task.updated', label: t('automations.triggers.task_updated') },
  { value: 'task.commented', label: t('automations.triggers.task_commented') },
  { value: 'flow.created', label: t('automations.triggers.flow_created') },
  { value: 'flow.step_approved', label: t('automations.triggers.flow_step_approved') },
  { value: 'flow.approved', label: t('automations.triggers.flow_approved') },
  { value: 'flow.rejected', label: t('automations.triggers.flow_rejected') },
  { value: 'project.created', label: t('automations.triggers.project_created') },
])

const CONDITION_FIELDS = computed(() => [
  { value: 'status', label: t('automations.fields.status') },
  { value: 'priority', label: t('automations.fields.priority') },
  { value: 'template_name', label: t('automations.fields.template_name') },
  { value: 'title', label: t('automations.fields.title') },
  { value: 'tags', label: t('automations.fields.tags') },
])

const CONDITION_OPS = computed(() => [
  { value: 'eq', label: t('automations.ops.eq') },
  { value: 'neq', label: t('automations.ops.neq') },
  { value: 'contains', label: t('automations.ops.contains') },
])

const ACTION_TYPES = computed(() => [
  { value: 'notify_user', label: t('automations.actions.notify_user') },
  { value: 'add_tag', label: t('automations.actions.add_tag') },
  { value: 'assign_user', label: t('automations.actions.assign_user') },
  { value: 'create_task', label: t('automations.actions.create_task') },
  { value: 'send_webhook', label: t('automations.actions.send_webhook') },
])

const PRESET_TEMPLATES = computed(() => [
  {
    key: 'urgent-tag',
    name: t('automations.presets.urgentTagName'),
    hint: t('automations.presets.urgentTagHint'),
    rule: {
      name: t('automations.presets.urgentTagName'),
      description: t('automations.presets.urgentTagDesc'),
      project_id: 0,
      trigger_event: 'task.created',
      conditions: [{ field: 'priority', op: 'eq', value: 'high' }],
      actions: [{ type: 'add_tag', params: { tag: t('automations.presets.urgentTagValue') } }],
      is_active: true,
    },
  },
  {
    key: 'flow-create-task',
    name: t('automations.presets.flowTaskName'),
    hint: t('automations.presets.flowTaskHint'),
    rule: {
      name: t('automations.presets.flowTaskName'),
      description: t('automations.presets.flowTaskDesc'),
      project_id: 0,
      trigger_event: 'flow.approved',
      conditions: [{ field: 'template_name', op: 'eq', value: t('automations.presets.flowTaskTplValue') }],
      actions: [{
        type: 'create_task',
        params: {
          title: t('automations.presets.flowTaskTitle', { titleVar: '{{title}}' }),
          description: '',
          priority: 'medium',
          project_id: '',
          assignee_id: 'applicant',
        },
      }],
      is_active: true,
    },
  },
  {
    key: 'task-done-notify',
    name: t('automations.presets.doneNotifyName'),
    hint: t('automations.presets.doneNotifyHint'),
    rule: {
      name: t('automations.presets.doneNotifyName'),
      description: t('automations.presets.doneNotifyDesc'),
      project_id: 0,
      trigger_event: 'task.updated',
      conditions: [{ field: 'status', op: 'eq', value: 'done' }],
      actions: [{
        type: 'notify_user',
        params: {
          target: 'creator',
          user_id: '',
          title: t('automations.presets.doneNotifyTitle', { titleVar: '{{title}}' }),
          body: t('automations.presets.doneNotifyBody', { actorVar: '{{actor}}' }),
        },
      }],
      is_active: true,
    },
  },
])

const activeTab = ref('rules')
const presetsOpen = ref(false)
const rules = ref([])
const runs = ref([])
const members = ref([])
const webhooks = ref([])
const loadingRules = ref(false)
const loadingRuns = ref(false)
const testingId = ref(null)
const runFilterRuleId = ref(0)

// Drawer editor state
const drawerOpen = ref(false)
const editingId = ref(null)
const saving = ref(false)
const formErr = ref('')
const form = reactive({
  name: '',
  description: '',
  project_id: 0,
  trigger_event: 'task.created',
  conditions: [],
  actions: [],
  is_active: true,
})

const selectableProjects = computed(() => {
  const list = [...visibleProjects.value]
  if (form.project_id > 0 && !list.some((p) => p.id === form.project_id)) {
    const found = projects.value.find((p) => p.id === form.project_id)
    if (found) list.push(found)
  }
  return list
})

function defaultParamsForType(type) {
  switch (type) {
    case 'notify_user':
      return { target: 'assignee', user_id: '', title: '', body: '' }
    case 'add_tag':
      return { tag: '' }
    case 'assign_user':
      return { user_id: '' }
    case 'create_task':
      return { title: '', description: '', priority: 'medium', project_id: '', assignee_id: '' }
    case 'send_webhook':
      return { webhook_id: '' }
    default:
      return {}
  }
}

function normalizeActionParams(type, rawParams = {}) {
  const base = defaultParamsForType(type)
  for (const k of Object.keys(base)) {
    if (rawParams[k] !== undefined && rawParams[k] !== null) {
      base[k] = String(rawParams[k])
    }
  }
  return base
}

function triggerLabel(ev) {
  return TRIGGER_OPTIONS.value.find((item) => item.value === ev)?.label || ev
}

function actionLabel(type) {
  return ACTION_TYPES.value.find((a) => a.value === type)?.label || type
}

function opShort(op) {
  return { eq: '=', neq: '≠', contains: t('automations.opShortContains') }[op] || op
}

function actionBrief(act) {
  const p = act.params || {}
  if (act.type === 'add_tag' && p.tag) return p.tag
  if (act.type === 'notify_user') {
    const targetMap = {
      assignee: t('automations.briefTargets.assignee'),
      applicant: t('automations.briefTargets.applicant'),
      creator: t('automations.briefTargets.creator'),
    }
    if (p.target === 'user_id' && p.user_id) {
      const m = members.value.find((u) => String(u.id) === String(p.user_id))
      return m ? m.name : t('automations.briefTargets.userFallback', { id: p.user_id })
    }
    return targetMap[p.target] || p.target || ''
  }
  if (act.type === 'assign_user' && p.user_id) {
    const m = members.value.find((u) => String(u.id) === String(p.user_id))
    return m ? m.name : t('automations.briefTargets.userFallback', { id: p.user_id })
  }
  if (act.type === 'create_task' && p.title) return p.title
  if (act.type === 'send_webhook' && p.webhook_id) {
    const wh = webhooks.value.find((w) => String(w.id) === String(p.webhook_id))
    return wh ? wh.name : `Webhook#${p.webhook_id}`
  }
  return ''
}

function projectName(projectId) {
  if (!projectId || projectId <= 0) return t('automations.allSpaces')
  return projects.value.find((p) => p.id === projectId)?.name || t('automations.spaceFallback', { id: projectId })
}

function projectColor(projectId) {
  return projects.value.find((p) => p.id === projectId)?.color || 'indigo'
}

function runStatusLabel(s) {
  if (s === 'success') return t('automations.runs.statusSuccess')
  if (s === 'error') return t('automations.runs.statusError')
  return s || '-'
}

function runStatusStyle(s) {
  if (s === 'success') return 'background: var(--tb-success-soft); color: var(--tb-success);'
  return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
}

function conditionPlaceholder(field) {
  return {
    priority: t('automations.condPlaceholders.priority'),
    status: t('automations.condPlaceholders.status'),
    template_name: t('automations.condPlaceholders.template_name'),
    title: t('automations.condPlaceholders.title'),
    tags: t('automations.condPlaceholders.tags'),
  }[field] || t('automations.condPlaceholders.fallback')
}

function fmtTime(iso) {
  if (!iso) return '-'
  return iso.replace('T', ' ').replace('Z', '')
}

async function loadRules() {
  if (!hasPermission('team:manage')) return
  loadingRules.value = true
  try {
    const res = await apiFetch('/automations')
    rules.value = res.items || []
  } catch (err) {
    showToast(err.message || t('automations.errors.loadRules'), 'error')
  } finally {
    loadingRules.value = false
  }
}

async function loadRuns() {
  if (!hasPermission('team:manage')) return
  loadingRuns.value = true
  try {
    const q = new URLSearchParams({ rule_id: String(runFilterRuleId.value || 0), limit: '50' })
    const res = await apiFetch(`/automations/runs?${q.toString()}`)
    runs.value = res.items || []
  } catch (err) {
    showToast(err.message || t('automations.errors.loadRuns'), 'error')
  } finally {
    loadingRuns.value = false
  }
}

async function switchTab(tab) {
  activeTab.value = tab
  if (tab === 'runs') {
    await loadRuns()
  }
}

async function viewRuleRuns(ruleId) {
  runFilterRuleId.value = ruleId
  activeTab.value = 'runs'
  await loadRuns()
}

function resetForm(seed = null) {
  formErr.value = ''
  const src = seed || {
    name: '',
    description: '',
    project_id: 0,
    trigger_event: 'task.created',
    conditions: [],
    actions: [{ type: 'notify_user', params: defaultParamsForType('notify_user') }],
    is_active: true,
  }
  form.name = src.name || ''
  form.description = src.description || ''
  form.project_id = Number(src.project_id) || 0
  form.trigger_event = src.trigger_event || 'task.created'
  form.conditions = Array.isArray(src.conditions)
    ? src.conditions.map((c) => ({ field: c.field || 'priority', op: c.op || 'eq', value: c.value || '' }))
    : []
  form.actions = Array.isArray(src.actions) && src.actions.length > 0
    ? src.actions.map((a) => ({
        type: a.type || 'notify_user',
        params: normalizeActionParams(a.type || 'notify_user', a.params || {}),
      }))
    : [{ type: 'notify_user', params: defaultParamsForType('notify_user') }]
  form.is_active = src.is_active !== undefined ? Boolean(src.is_active) : true
}

function openCreate() {
  editingId.value = null
  resetForm()
  drawerOpen.value = true
}

function applyPreset(preset, openDrawer = true) {
  editingId.value = null
  resetForm(preset.rule)
  if (openDrawer) {
    drawerOpen.value = true
  }
}

function openEdit(rule) {
  editingId.value = rule.id
  resetForm(rule)
  drawerOpen.value = true
}

function addCondition() {
  form.conditions.push({ field: 'priority', op: 'eq', value: '' })
}

function removeCondition(idx) {
  form.conditions.splice(idx, 1)
}

function addAction() {
  form.actions.push({ type: 'notify_user', params: defaultParamsForType('notify_user') })
}

function removeAction(idx) {
  if (form.actions.length <= 1) return
  form.actions.splice(idx, 1)
}

function changeActionType(act, nextType) {
  act.type = nextType
  act.params = defaultParamsForType(nextType)
}

function validateAndSerializeForm() {
  if (!form.name.trim()) {
    return { error: t('automations.errors.nameRequired') }
  }
  if (!form.trigger_event) {
    return { error: t('automations.errors.triggerRequired') }
  }
  if (form.actions.length === 0) {
    return { error: t('automations.errors.actionRequired') }
  }
  const actions = []
  for (let i = 0; i < form.actions.length; i++) {
    const act = form.actions[i]
    const params = {}
    for (const [k, v] of Object.entries(act.params || {})) {
      params[k] = v === undefined || v === null ? '' : String(v).trim()
    }
    if (act.type === 'notify_user' && params.target === 'user_id' && !params.user_id) {
      return { error: t('automations.errors.actionNeedUser', { index: i + 1 }) }
    }
    if (act.type === 'add_tag' && !params.tag) {
      return { error: t('automations.errors.actionNeedTag', { index: i + 1 }) }
    }
    if (act.type === 'assign_user' && !params.user_id) {
      return { error: t('automations.errors.actionNeedAssign', { index: i + 1 }) }
    }
    if (act.type === 'create_task' && !params.title) {
      return { error: t('automations.errors.actionNeedTaskTitle', { index: i + 1 }) }
    }
    if (act.type === 'send_webhook' && !params.webhook_id) {
      return { error: t('automations.errors.actionNeedWebhook', { index: i + 1 }) }
    }
    actions.push({ type: act.type, params })
  }

  return {
    payload: {
      name: form.name.trim(),
      description: form.description.trim(),
      project_id: Number(form.project_id) || 0,
      trigger_event: form.trigger_event,
      conditions: form.conditions.map((c) => ({
        field: c.field,
        op: c.op,
        value: String(c.value ?? '').trim(),
      })),
      actions,
      is_active: Boolean(form.is_active),
    },
  }
}

async function saveRule() {
  formErr.value = ''
  const { error, payload } = validateAndSerializeForm()
  if (error) {
    formErr.value = error
    return
  }
  saving.value = true
  try {
    if (!editingId.value) {
      const created = await apiFetch('/automations', { method: 'POST', body: payload })
      rules.value.unshift(created)
      showToast(t('automations.toasts.created'), 'success')
    } else {
      const updated = await apiFetch(`/automations/${editingId.value}`, { method: 'PUT', body: payload })
      rules.value = rules.value.map((r) => (r.id === updated.id ? updated : r))
      showToast(t('automations.toasts.updated'), 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || t('automations.errors.saveFailed')
  } finally {
    saving.value = false
  }
}

async function toggleActive(rule) {
  try {
    const updated = await apiFetch(`/automations/${rule.id}`, {
      method: 'PUT',
      body: { is_active: !rule.is_active },
    })
    rules.value = rules.value.map((r) => (r.id === updated.id ? updated : r))
    showToast(updated.is_active ? t('automations.toasts.enabled') : t('automations.toasts.disabled'), 'success')
  } catch (err) {
    showToast(err.message || t('automations.errors.opFailed'), 'error')
  }
}

async function testRule(rule) {
  testingId.value = rule.id
  try {
    const res = await apiFetch(`/automations/${rule.id}/test`, { method: 'POST', body: {} })
    const run = res?.run
    await loadRules()
    if (activeTab.value === 'runs') {
      await loadRuns()
    }
    if (run?.status === 'error') {
      showToast(t('automations.toasts.testError', { summary: run.summary || t('automations.toasts.unknownError') }), 'error')
    } else {
      showToast(t('automations.toasts.testSuccess', { summary: run?.summary || t('automations.toasts.logRecorded') }), 'success')
    }
  } catch (err) {
    showToast(err.message || t('automations.errors.testFailed'), 'error')
  } finally {
    testingId.value = null
  }
}

async function removeRule(rule) {
  if (!confirm(t('automations.deleteConfirm', { name: rule.name }))) return
  try {
    await apiFetch(`/automations/${rule.id}`, { method: 'DELETE' })
    rules.value = rules.value.filter((r) => r.id !== rule.id)
    showToast(t('automations.toasts.deleted'), 'success')
  } catch (err) {
    showToast(err.message || t('automations.errors.deleteFailed'), 'error')
  }
}

onMounted(async () => {
  if (!hasPermission('team:manage')) return
  await Promise.all([
    loadRules(),
    fetchProjects(),
    apiFetch('/users?purpose=assignee').then((res) => { members.value = res.members || [] }).catch(() => {}),
    apiFetch('/webhooks').then((res) => { webhooks.value = res.items || [] }).catch(() => {}),
  ])
})
</script>
