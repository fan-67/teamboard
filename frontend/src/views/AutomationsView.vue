<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <Zap class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">需要管理员权限</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">自动化规则编排仅对拥有 team:manage 权限的管理员开放。</p>
      <router-link to="/dashboard" class="tb-btn-ghost">返回总览看板</router-link>
    </div>

    <template v-else>
      <!-- Header & Tabs -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div class="space-y-2">
          <div>
            <h2 class="text-base font-semibold tracking-tight">自动化规则</h2>
            <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
              无代码编排「触发器 → 条件 → 动作」流转，自动完成打标、指派、建单与通知推送。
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
              <span>规则列表</span>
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
              <span>执行日志</span>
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
            <span>预设模板</span>
            <ChevronUp v-if="presetsOpen" class="w-3.5 h-3.5" />
            <ChevronDown v-else class="w-3.5 h-3.5" />
          </button>
          <button type="button" class="tb-btn-primary shrink-0" @click="openCreate()">
            <Plus class="w-4 h-4" />新建规则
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
              <span class="text-xs font-semibold">快速预设模板（点击一键预填创建）</span>
            </div>
            <button
              v-if="rules.length > 0"
              type="button"
              class="text-[11px] cursor-pointer hover:underline"
              style="color: var(--tb-text-muted);"
              @click="presetsOpen = false"
            >收起</button>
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
                >预填</span>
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
          加载中…
        </div>
        <div v-else-if="rules.length === 0" class="tb-card py-12 text-center space-y-2.5">
          <Zap class="w-8 h-8 mx-auto opacity-35" />
          <div class="text-sm font-medium">尚未配置自动化规则</div>
          <p class="text-xs" style="color: var(--tb-text-muted);">
            可点击上方预设模板快速预填，或点击右上角「+ 新建规则」自由编排。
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
                    :aria-label="rule.is_active ? '停用规则' : '启用规则'"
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
                  >{{ rule.is_active ? '已启用' : '已停用' }}</span>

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
                  {{ testingId === rule.id ? '执行中…' : '测试运行' }}
                </button>
                <button
                  type="button"
                  class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                  @click="openEdit(rule)"
                >
                  <Pencil class="w-3.5 h-3.5" />编辑
                </button>
                <button
                  type="button"
                  class="tb-btn-danger !py-1.5 !px-2.5 text-xs"
                  @click="removeRule(rule)"
                >
                  <Trash2 class="w-3.5 h-3.5" />删除
                </button>
              </div>
            </div>

            <!-- Visual Flow Summary -->
            <div
              class="flex flex-wrap items-center gap-1.5 px-3 py-2.5 rounded-xl border text-xs"
              style="background: var(--tb-subtle); border-color: var(--tb-border);"
            >
              <span class="text-[11px]" style="color: var(--tb-text-muted);">当</span>
              <span
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md font-medium"
                style="background: var(--tb-info-soft); color: var(--tb-info);"
              >
                <Zap class="w-3 h-3" />
                {{ triggerLabel(rule.trigger_event) }}
                <span class="font-mono text-[10px] opacity-80">{{ rule.trigger_event }}</span>
              </span>

              <ArrowRight class="w-3.5 h-3.5 shrink-0" style="color: var(--tb-text-muted);" />
              <span class="text-[11px]" style="color: var(--tb-text-muted);">若</span>
              <span
                class="inline-flex items-center px-2 py-0.5 rounded-md border font-medium"
                style="background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);"
              >
                {{ rule.conditions?.length ? `${rule.conditions.length} 条条件` : '无附加条件' }}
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
              <span class="text-[11px]" style="color: var(--tb-text-muted);">执行</span>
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
                <span>累计触发 <strong class="font-mono tabular-nums" style="color: var(--tb-text-secondary);">{{ rule.run_count ?? 0 }}</strong> 次</span>
                <span>·</span>
                <span class="flex items-center gap-1.5">
                  <span>最近执行：</span>
                  <span
                    v-if="rule.last_status"
                    class="px-1.5 py-0.5 rounded text-[11px] font-medium"
                    :style="runStatusStyle(rule.last_status)"
                  >{{ runStatusLabel(rule.last_status) }}</span>
                  <span v-else>尚未触发</span>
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
              >查看执行日志 →</button>
            </div>
          </article>
        </div>
      </template>

      <!-- Tab 2: Execution Runs -->
      <template v-else>
        <div class="tb-card p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <label class="text-xs font-medium shrink-0" style="color: var(--tb-text-secondary);">按规则筛选：</label>
            <select
              v-model.number="runFilterRuleId"
              class="tb-input !w-auto min-w-[200px] !py-1.5 text-xs"
              @change="loadRuns()"
            >
              <option :value="0">全部规则</option>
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
            刷新日志
          </button>
        </div>

        <div v-if="loadingRuns" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
          加载执行日志中…
        </div>
        <div v-else-if="runs.length === 0" class="tb-card py-12 text-center space-y-2">
          <History class="w-8 h-8 mx-auto opacity-35" />
          <div class="text-sm font-medium">暂无自动化执行记录</div>
          <p class="text-xs" style="color: var(--tb-text-muted);">可在规则列表点击「测试运行」或等待业务事件触发。</p>
        </div>
        <template v-else>
          <!-- Mobile stacked cards -->
          <div class="md:hidden space-y-2.5">
            <article v-for="run in runs" :key="run.id" class="tb-card p-4 space-y-2 text-xs">
              <div class="flex items-center justify-between gap-2">
                <span class="font-semibold truncate">{{ run.rule_name || `规则 #${run.rule_id}` }}</span>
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
                    <th class="px-5 py-3 font-medium">规则名称</th>
                    <th class="px-5 py-3 font-medium">触发事件</th>
                    <th class="px-5 py-3 font-medium">结果</th>
                    <th class="px-5 py-3 font-medium">执行摘要</th>
                    <th class="px-5 py-3 font-medium">时间 (UTC)</th>
                  </tr>
                </thead>
                <tbody class="divide-y" style="border-color: var(--tb-border);">
                  <tr v-for="run in runs" :key="run.id" class="hover:bg-[var(--tb-subtle)] transition-colors">
                    <td class="px-5 py-3.5 font-medium whitespace-nowrap">{{ run.rule_name || `规则 #${run.rule_id}` }}</td>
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
        subtitle="自动化编排"
        :title="editingId ? '编辑自动化规则' : '新建自动化规则'"
        @close="drawerOpen = false"
      >
        <form class="space-y-5" @submit.prevent="saveRule">
          <!-- Quick preset selector when creating -->
          <div v-if="!editingId" class="space-y-1.5">
            <div class="text-[11px] font-medium" style="color: var(--tb-text-muted);">快速套用预设模板</div>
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
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">规则名称 *</label>
              <input v-model="form.name" type="text" class="tb-input" placeholder="如：高优任务自动打紧急标签" maxlength="80" required />
            </div>

            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">规则说明</label>
              <input v-model="form.description" type="text" class="tb-input" placeholder="可选，简要描述该规则的业务用途" maxlength="200" />
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">适用空间</label>
                <select v-model.number="form.project_id" class="tb-input text-xs">
                  <option :value="0">全部空间</option>
                  <option v-for="p in selectableProjects" :key="p.id" :value="p.id">
                    {{ p.name }} ({{ p.key_code }})
                  </option>
                </select>
              </div>
              <label
                class="flex items-center justify-between px-3 py-2 rounded-xl border cursor-pointer self-end"
                style="border-color: var(--tb-border); background: var(--tb-subtle);"
              >
                <span class="text-xs font-medium">立即启用</span>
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
              <span class="text-xs font-semibold">触发器（当以下事件发生时）</span>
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
                <span class="text-xs font-semibold">条件过滤（AND 逻辑，可选）</span>
              </div>
              <button
                type="button"
                class="text-[11px] font-medium px-2 py-1 rounded-md cursor-pointer transition-colors"
                style="background: var(--tb-surface); border: 1px solid var(--tb-border-strong); color: var(--tb-text-secondary);"
                @click="addCondition"
              >+ 添加条件</button>
            </div>

            <div v-if="form.conditions.length === 0" class="text-[11px] py-1" style="color: var(--tb-text-muted);">
              未添加条件：只要触发事件发生即会执行下列动作。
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
                  title="删除条件"
                  @click="removeCondition(idx)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <div class="text-[11px] leading-relaxed" style="color: var(--tb-text-muted);">
              常用值提示：priority 可填 <code class="font-mono">high / medium / low</code>，status 可填 <code class="font-mono">todo / doing / done</code>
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
                <span class="text-xs font-semibold">执行动作（按顺序执行 *）</span>
              </div>
              <button
                type="button"
                class="text-[11px] font-medium px-2 py-1 rounded-md cursor-pointer transition-colors"
                style="background: var(--tb-surface); border: 1px solid var(--tb-border-strong); color: var(--tb-accent-text);"
                @click="addAction"
              >+ 添加动作</button>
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
                    动作 #{{ idx + 1 }}
                  </span>
                  <div class="flex items-center gap-1.5 flex-1 max-w-[260px]">
                    <select
                      :value="act.type"
                      class="tb-input !py-1.5 !px-2.5 text-xs"
                      @change="changeActionType(act, $event.target.value)"
                    >
                      <option v-for="t in ACTION_TYPES" :key="t.value" :value="t.value">{{ t.label }}</option>
                    </select>
                    <button
                      v-if="form.actions.length > 1"
                      type="button"
                      class="p-1.5 rounded-md cursor-pointer hover:bg-[var(--tb-danger-soft)] shrink-0"
                      style="color: var(--tb-danger);"
                      title="移除动作"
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
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">通知对象</label>
                      <select v-model="act.params.target" class="tb-input !py-1.5 text-xs">
                        <option value="assignee">负责人 (assignee)</option>
                        <option value="applicant">申请人 (applicant)</option>
                        <option value="creator">创建人 (creator)</option>
                        <option value="user_id">指定成员</option>
                      </select>
                    </div>
                    <div v-if="act.params.target === 'user_id'" class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">选择成员 *</label>
                      <select v-model="act.params.user_id" class="tb-input !py-1.5 text-xs">
                        <option value="">请选择成员</option>
                        <option v-for="m in members" :key="m.id" :value="String(m.id)">{{ m.name }}（{{ m.role }}）</option>
                      </select>
                    </div>
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">通知标题</label>
                    <input v-model="act.params.title" type="text" class="tb-input !py-1.5 text-xs" placeholder="如：任务已完成：{{title}}" />
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">通知内容</label>
                    <textarea v-model="act.params.body" rows="2" class="tb-input !py-1.5 text-xs resize-none" placeholder="如：{{actor}} 完成了任务" />
                  </div>
                  <div class="text-[10px]" style="color: var(--tb-text-muted);">
                    支持变量：<code class="font-mono">&#123;&#123;title&#125;&#125;</code>、<code class="font-mono">&#123;&#123;actor&#125;&#125;</code>、<code class="font-mono">&#123;&#123;event&#125;&#125;</code>
                  </div>
                </template>

                <!-- add_tag -->
                <template v-else-if="act.type === 'add_tag'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">标签名称 *</label>
                    <input v-model="act.params.tag" type="text" class="tb-input !py-1.5 text-xs" placeholder="如：紧急" maxlength="32" />
                  </div>
                </template>

                <!-- assign_user -->
                <template v-else-if="act.type === 'assign_user'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">自动指派给 *</label>
                    <select v-model="act.params.user_id" class="tb-input !py-1.5 text-xs">
                      <option value="">请选择成员</option>
                      <option v-for="m in members" :key="m.id" :value="String(m.id)">{{ m.name }}（{{ m.role }}）</option>
                    </select>
                  </div>
                </template>

                <!-- create_task -->
                <template v-else-if="act.type === 'create_task'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">任务标题 *</label>
                    <input v-model="act.params.title" type="text" class="tb-input !py-1.5 text-xs" placeholder="如：执行：{{title}}" />
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">任务描述</label>
                    <textarea v-model="act.params.description" rows="2" class="tb-input !py-1.5 text-xs resize-none" placeholder="可选，支持 {{title}} / {{actor}} / {{event}}" />
                  </div>
                  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
                    <div class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">优先级</label>
                      <select v-model="act.params.priority" class="tb-input !py-1.5 text-xs">
                        <option value="high">高 (high)</option>
                        <option value="medium">中 (medium)</option>
                        <option value="low">低 (low)</option>
                      </select>
                    </div>
                    <div class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">目标空间</label>
                      <select v-model="act.params.project_id" class="tb-input !py-1.5 text-xs">
                        <option value="">跟随触发空间</option>
                        <option v-for="p in selectableProjects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
                      </select>
                    </div>
                    <div class="space-y-1">
                      <label class="text-[11px]" style="color: var(--tb-text-muted);">指派负责人</label>
                      <select v-model="act.params.assignee_id" class="tb-input !py-1.5 text-xs">
                        <option value="">不自动指派</option>
                        <option value="applicant">申请人 (applicant)</option>
                        <option value="assignee">原负责人 (assignee)</option>
                        <option value="actor">触发操作人 (actor)</option>
                        <option v-for="m in members" :key="m.id" :value="String(m.id)">{{ m.name }}</option>
                      </select>
                    </div>
                  </div>
                </template>

                <!-- send_webhook -->
                <template v-else-if="act.type === 'send_webhook'">
                  <div class="space-y-1">
                    <label class="text-[11px]" style="color: var(--tb-text-muted);">选择 Webhook 端点 *</label>
                    <select v-model="act.params.webhook_id" class="tb-input !py-1.5 text-xs">
                      <option value="">请选择 Webhook</option>
                      <option v-for="wh in webhooks" :key="wh.id" :value="String(wh.id)">
                        {{ wh.name }}{{ wh.is_active ? '' : '（已停用）' }}
                      </option>
                    </select>
                    <p v-if="webhooks.length === 0" class="text-[11px]" style="color: var(--tb-warning);">
                      尚未配置 Webhook，请先前往「Webhook 集成」页面添加。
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
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">取消</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveRule">
            {{ saving ? '保存中…' : (editingId ? '保存修改' : '创建规则') }}
          </button>
        </template>
      </SlideDrawer>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import {
  Zap, Plus, Play, Pencil, Trash2, RefreshCw, ArrowRight,
  Sparkles, ChevronDown, ChevronUp, History,
} from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'

const { hasPermission, showToast } = useAuth()
const { projects, visibleProjects, fetchProjects, projectColorHex } = useProjects()

const TRIGGER_OPTIONS = [
  { value: 'task.created', label: '任务创建' },
  { value: 'task.updated', label: '任务更新' },
  { value: 'task.commented', label: '任务评论' },
  { value: 'flow.created', label: '发起审批' },
  { value: 'flow.step_approved', label: '节点审批通过' },
  { value: 'flow.approved', label: '审批全部通过' },
  { value: 'flow.rejected', label: '审批驳回' },
  { value: 'project.created', label: '新建空间' },
]

const CONDITION_FIELDS = [
  { value: 'status', label: '状态' },
  { value: 'priority', label: '优先级' },
  { value: 'template_name', label: '审批模板' },
  { value: 'title', label: '标题' },
  { value: 'tags', label: '标签' },
]

const CONDITION_OPS = [
  { value: 'eq', label: '等于' },
  { value: 'neq', label: '不等于' },
  { value: 'contains', label: '包含' },
]

const ACTION_TYPES = [
  { value: 'notify_user', label: '发送站内通知' },
  { value: 'add_tag', label: '任务打标签' },
  { value: 'assign_user', label: '自动指派成员' },
  { value: 'create_task', label: '自动创建任务' },
  { value: 'send_webhook', label: '触发 Webhook' },
]

const PRESET_TEMPLATES = [
  {
    key: 'urgent-tag',
    name: '高优任务自动打「紧急」标签',
    hint: '当新建 high 优先级任务时，自动追加「紧急」标签。',
    rule: {
      name: '高优任务自动打「紧急」标签',
      description: '当新建高优先级任务时，自动为其添加「紧急」标签',
      project_id: 0,
      trigger_event: 'task.created',
      conditions: [{ field: 'priority', op: 'eq', value: 'high' }],
      actions: [{ type: 'add_tag', params: { tag: '紧急' } }],
      is_active: true,
    },
  },
  {
    key: 'flow-create-task',
    name: '审批通过后自动创建执行任务',
    hint: '「活动审批」全部通过后，自动为申请人生成执行任务。',
    rule: {
      name: '审批通过后自动创建执行任务',
      description: '「活动审批」全部通过后，自动为申请人创建后续执行任务',
      project_id: 0,
      trigger_event: 'flow.approved',
      conditions: [{ field: 'template_name', op: 'eq', value: '活动审批' }],
      actions: [{
        type: 'create_task',
        params: {
          title: '执行：{{title}}',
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
    name: '任务完成自动触发通知',
    hint: '任务状态变更为 done 时，向创建人推送站内完成通知。',
    rule: {
      name: '任务完成自动触发通知',
      description: '任务状态更新为已完成时，自动通知任务创建人',
      project_id: 0,
      trigger_event: 'task.updated',
      conditions: [{ field: 'status', op: 'eq', value: 'done' }],
      actions: [{
        type: 'notify_user',
        params: {
          target: 'creator',
          user_id: '',
          title: '任务已完成：{{title}}',
          body: '{{actor}} 完成了任务',
        },
      }],
      is_active: true,
    },
  },
]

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
  return TRIGGER_OPTIONS.find((t) => t.value === ev)?.label || ev
}

function actionLabel(type) {
  return ACTION_TYPES.find((a) => a.value === type)?.label || type
}

function opShort(op) {
  return { eq: '=', neq: '≠', contains: '包含' }[op] || op
}

function actionBrief(act) {
  const p = act.params || {}
  if (act.type === 'add_tag' && p.tag) return p.tag
  if (act.type === 'notify_user') {
    const targetMap = { assignee: '负责人', applicant: '申请人', creator: '创建人' }
    if (p.target === 'user_id' && p.user_id) {
      const m = members.value.find((u) => String(u.id) === String(p.user_id))
      return m ? m.name : `用户#${p.user_id}`
    }
    return targetMap[p.target] || p.target || ''
  }
  if (act.type === 'assign_user' && p.user_id) {
    const m = members.value.find((u) => String(u.id) === String(p.user_id))
    return m ? m.name : `用户#${p.user_id}`
  }
  if (act.type === 'create_task' && p.title) return p.title
  if (act.type === 'send_webhook' && p.webhook_id) {
    const wh = webhooks.value.find((w) => String(w.id) === String(p.webhook_id))
    return wh ? wh.name : `Webhook#${p.webhook_id}`
  }
  return ''
}

function projectName(projectId) {
  if (!projectId || projectId <= 0) return '全部空间'
  return projects.value.find((p) => p.id === projectId)?.name || `空间 #${projectId}`
}

function projectColor(projectId) {
  return projects.value.find((p) => p.id === projectId)?.color || 'indigo'
}

function runStatusLabel(s) {
  if (s === 'success') return '成功'
  if (s === 'error') return '失败'
  return s || '-'
}

function runStatusStyle(s) {
  if (s === 'success') return 'background: var(--tb-success-soft); color: var(--tb-success);'
  return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
}

function conditionPlaceholder(field) {
  return {
    priority: 'high / medium / low',
    status: 'todo / doing / done',
    template_name: '如：活动审批',
    title: '输入标题关键词',
    tags: '如：紧急',
  }[field] || '输入匹配值'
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
    showToast(err.message || '加载自动化规则失败', 'error')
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
    showToast(err.message || '加载执行日志失败', 'error')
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
    return { error: '请填写规则名称' }
  }
  if (!form.trigger_event) {
    return { error: '请选择触发器事件' }
  }
  if (form.actions.length === 0) {
    return { error: '请至少配置一个执行动作' }
  }
  const actions = []
  for (let i = 0; i < form.actions.length; i++) {
    const act = form.actions[i]
    const params = {}
    for (const [k, v] of Object.entries(act.params || {})) {
      params[k] = v === undefined || v === null ? '' : String(v).trim()
    }
    if (act.type === 'notify_user' && params.target === 'user_id' && !params.user_id) {
      return { error: `动作 #${i + 1}：请选择要通知的指定成员` }
    }
    if (act.type === 'add_tag' && !params.tag) {
      return { error: `动作 #${i + 1}：请填写要添加的标签名称` }
    }
    if (act.type === 'assign_user' && !params.user_id) {
      return { error: `动作 #${i + 1}：请选择自动指派的成员` }
    }
    if (act.type === 'create_task' && !params.title) {
      return { error: `动作 #${i + 1}：请填写自动创建任务的标题` }
    }
    if (act.type === 'send_webhook' && !params.webhook_id) {
      return { error: `动作 #${i + 1}：请选择要触发的 Webhook` }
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
      showToast('自动化规则已创建', 'success')
    } else {
      const updated = await apiFetch(`/automations/${editingId.value}`, { method: 'PUT', body: payload })
      rules.value = rules.value.map((r) => (r.id === updated.id ? updated : r))
      showToast('自动化规则已更新', 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || '保存失败'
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
    showToast(updated.is_active ? '规则已启用' : '规则已停用', 'success')
  } catch (err) {
    showToast(err.message || '操作失败', 'error')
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
      showToast(`测试运行异常：${run.summary || '未知错误'}`, 'error')
    } else {
      showToast(`测试运行完成：${run?.summary || '已记录执行日志'}`, 'success')
    }
  } catch (err) {
    showToast(err.message || '测试运行失败', 'error')
  } finally {
    testingId.value = null
  }
}

async function removeRule(rule) {
  if (!confirm(`确定删除自动化规则「${rule.name}」吗？`)) return
  try {
    await apiFetch(`/automations/${rule.id}`, { method: 'DELETE' })
    rules.value = rules.value.filter((r) => r.id !== rule.id)
    showToast('规则已删除', 'success')
  } catch (err) {
    showToast(err.message || '删除失败', 'error')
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
