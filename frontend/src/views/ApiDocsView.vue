<template>
  <div class="cr-docs-page">
    <!-- 顶部说明与调试配置栏 -->
    <section class="cr-card">
      <div class="cr-section-header">
        <div>
          <h2 class="cr-section-title">
            {{ isZh ? 'API 密钥接口文档' : 'API Key Reference' }}
          </h2>
          <p class="cr-muted cr-docs-subtitle">
            {{
              isZh
                ? '列出所有支持通过 API 密钥调用的后端接口、所需权限及实时调用示例。'
                : 'Complete reference of endpoints accessible with an API key, required privileges, and live curl examples.'
            }}
          </p>
        </div>
        <div class="cr-gap-8">
          <router-link to="/admin?tab=apiKeys" class="el-button">
            {{ isZh ? '返回 API 密钥管理' : 'Manage API Keys' }}
          </router-link>
        </div>
      </div>

      <div class="cr-docs-intro-grid">
        <div class="cr-docs-guide-box">
          <h3 class="cr-docs-box-title">{{ isZh ? '鉴权方式' : 'Authentication' }}</h3>
          <ul class="cr-docs-bullets">
            <li>
              <strong>{{ isZh ? '方式一（推荐）Header：' : 'Method 1 (Recommended) Header:' }}</strong>
              <code>X-API-Key: &lt;api_key&gt;</code>
            </li>
            <li>
              <strong>{{ isZh ? '方式二 Query 参数：' : 'Method 2 Query Parameter:' }}</strong>
              <code>?api_key=&lt;api_key&gt;</code>
            </li>
            <li>
              {{
                isZh
                  ? 'API 密钥必须处于“已启用”状态；写操作与调度控制会进一步校验密钥是否勾选对应权限及分类访问限制。'
                  : 'The API key must be active. Mutating and control endpoints enforce the key privilege checkboxes and category limits.'
              }}
            </li>
            <li>
              {{
                isZh
                  ? '注意：修改个人账号或注销账号接口（PUT/DELETE /api/v1/account）仅支持网页登录会话，不可用 API 密钥调用。'
                  : 'Note: PUT/DELETE /api/v1/account requires an interactive user session and rejects API keys.'
              }}
            </li>
          </ul>
        </div>

        <div class="cr-docs-guide-box">
          <h3 class="cr-docs-box-title">{{ isZh ? '响应约定与常见状态码' : 'Response Format & Status Codes' }}</h3>
          <ul class="cr-docs-bullets">
            <li>
              <code>code: 0</code> —
              {{ isZh ? '请求成功（HTTP 200），业务数据随同级字段返回' : 'Success (HTTP 200) with payload fields alongside code' }}
            </li>
            <li>
              <code>400</code> —
              {{ isZh ? '参数格式或 JSON 载荷校验失败' : 'Bad Request / invalid JSON or parameters' }}
            </li>
            <li>
              <code>401</code> —
              {{ isZh ? '未提供有效凭证，或 API 密钥无效 / 已被禁用' : 'Unauthorized / invalid or disabled API key' }}
            </li>
            <li>
              <code>403</code> —
              {{ isZh ? 'API 密钥缺少对应权限（如 run_events / admin）或分类受限' : 'Forbidden / missing required privilege or category access' }}
            </li>
            <li>
              <code>404 / 409</code> —
              {{ isZh ? '目标资源不存在或存在运行中任务冲突' : 'Resource not found or active job conflict' }}
            </li>
          </ul>
        </div>
      </div>

      <!-- 实时示例生成器配置 -->
      <div class="cr-docs-config-bar">
        <div class="cr-docs-config-field">
          <label class="cr-docs-config-label" for="docs-base-url">
            {{ isZh ? '服务地址 (Base URL)' : 'Base URL' }}
          </label>
          <el-input id="docs-base-url" v-model="baseUrl" placeholder="http://localhost:3012" />
        </div>
        <div class="cr-docs-config-field">
          <label class="cr-docs-config-label" for="docs-api-key">
            {{ isZh ? '示例密钥（仅用于拼接下方命令）' : 'Sample API Key (for curl examples)' }}
          </label>
          <el-input
            id="docs-api-key"
            v-model="sampleKey"
            placeholder="<YOUR_API_KEY>"
            clearable
          />
        </div>
        <div class="cr-docs-config-field cr-docs-config-field-sm">
          <span class="cr-docs-config-label">{{ isZh ? '传参方式' : 'Auth Placement' }}</span>
          <el-select v-model="authMode">
            <el-option :label="isZh ? 'Header (X-API-Key)' : 'Header (X-API-Key)'" value="header" />
            <el-option :label="isZh ? 'Query (?api_key=...)' : 'Query (?api_key=...)'" value="query" />
          </el-select>
        </div>
      </div>
    </section>

    <!-- 主体两栏布局：左侧目录 + 右侧接口明细 -->
    <div class="cr-docs-layout">
      <aside class="cr-card cr-docs-sidebar" aria-label="API Navigation">
        <div class="cr-docs-filter-stack">
          <el-input
            v-model="searchKeyword"
            :placeholder="isZh ? '搜索路径、名称或说明...' : 'Search endpoint or path...'"
            clearable
          />
          <el-select v-model="privilegeFilter" clearable :placeholder="isZh ? '按权限筛选' : 'Filter by privilege'">
            <el-option :label="isZh ? '无需额外权限' : 'Authenticated (no extra privilege)'" value="none" />
            <el-option :label="isZh ? '公开接口 (免认证)' : 'Public (no auth)'" value="public" />
            <el-option
              v-for="item in privilegeOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </div>

        <nav class="cr-docs-toc">
          <div v-for="grp in groupedEndpoints" :key="grp.id" class="cr-docs-toc-group">
            <div class="cr-docs-toc-title">
              {{ isZh ? grp.labelZh : grp.labelEn }} ({{ grp.items.length }})
            </div>
            <button
              v-for="ep in grp.items"
              :key="ep.id"
              type="button"
              class="cr-docs-toc-item"
              :class="{ 'is-active': activeEndpointId === ep.id }"
              @click="scrollToEndpoint(ep.id)"
            >
              <span class="cr-http-badge" :class="'is-' + ep.method.toLowerCase()">
                {{ ep.method }}
              </span>
              <span class="cr-docs-toc-label">{{ isZh ? ep.titleZh : ep.titleEn }}</span>
            </button>
          </div>
        </nav>
      </aside>

      <div class="cr-docs-content">
        <div v-if="filteredEndpoints.length === 0" class="cr-card cr-empty-text">
          {{ isZh ? '没有匹配的接口，请调整搜索或权限过滤条件。' : 'No matching endpoints found.' }}
        </div>

        <section v-for="grp in groupedEndpoints" :key="grp.id" class="cr-docs-group-section">
          <h3 class="cr-docs-group-heading">
            {{ isZh ? grp.labelZh : grp.labelEn }}
          </h3>

          <article
            v-for="ep in grp.items"
            :id="'ep-' + ep.id"
            :key="ep.id"
            class="cr-card cr-docs-endpoint-card"
          >
            <header class="cr-docs-endpoint-header">
              <div class="cr-docs-endpoint-title-row">
                <span class="cr-http-badge" :class="'is-' + ep.method.toLowerCase()">
                  {{ ep.method }}
                </span>
                <code class="cr-docs-endpoint-path">{{ ep.path }}</code>
                <h4 class="cr-docs-endpoint-name">
                  {{ isZh ? ep.titleZh : ep.titleEn }}
                </h4>
              </div>
              <el-tag :type="privilegeTagType(ep.privilege)" size="small">
                {{ formatPrivilegeLabel(ep.privilege) }}
              </el-tag>
            </header>

            <p class="cr-docs-endpoint-summary">
              {{ isZh ? ep.summaryZh : ep.summaryEn }}
            </p>
            <p v-if="ep.notesZh || ep.notesEn" class="cr-docs-endpoint-note">
              {{ isZh ? ep.notesZh : ep.notesEn }}
            </p>

            <!-- 请求参数表格 -->
            <div v-if="ep.params && ep.params.length > 0" class="cr-docs-block">
              <div class="cr-docs-block-title">{{ isZh ? '请求参数' : 'Parameters' }}</div>
              <div
                class="cr-table-wrapper"
                tabindex="0"
                role="region"
                :aria-label="(isZh ? ep.titleZh : ep.titleEn) + ' parameters'"
              >
                <table class="cr-docs-table">
                  <thead>
                    <tr>
                      <th scope="col">{{ isZh ? '参数名' : 'Name' }}</th>
                      <th scope="col">{{ isZh ? '位置' : 'In' }}</th>
                      <th scope="col">{{ isZh ? '类型' : 'Type' }}</th>
                      <th scope="col">{{ isZh ? '必填' : 'Required' }}</th>
                      <th scope="col">{{ isZh ? '说明' : 'Description' }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="param in ep.params" :key="param.name">
                      <td><code>{{ param.name }}</code></td>
                      <td><span class="cr-docs-in-tag">{{ param.in }}</span></td>
                      <td><code>{{ param.type }}</code></td>
                      <td>{{ param.required ? (isZh ? '是' : 'Yes') : (isZh ? '否' : 'No') }}</td>
                      <td>{{ isZh ? param.descZh : param.descEn }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- cURL 调用示例 -->
            <div class="cr-docs-block">
              <div class="cr-docs-block-head">
                <span class="cr-docs-block-title">{{ isZh ? '调用示例 (cURL)' : 'Example (cURL)' }}</span>
                <span class="cr-copy-wrap">
                  <button
                    type="button"
                    class="cr-copy-btn"
                    :aria-label="(isZh ? '复制 curl 命令: ' : 'Copy curl command: ') + ep.path"
                    :data-copied="copyStates['curl-' + ep.id] === 'ok' ? '' : undefined"
                    :data-failed="copyStates['curl-' + ep.id] === 'fail' ? '' : undefined"
                    @click="copySnippet('curl-' + ep.id, buildCurlCommand(ep))"
                  >
                    {{ copyStates['curl-' + ep.id] === 'ok' ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制命令' : 'Copy') }}
                  </button>
                  <span
                    class="cr-copy-status"
                    :class="{ 'is-visible': Boolean(copyStates['curl-' + ep.id]) }"
                    role="status"
                  >
                    {{ copyStatusText('curl-' + ep.id) }}
                  </span>
                </span>
              </div>
              <pre tabindex="0" class="cr-docs-code"><code>{{ buildCurlCommand(ep) }}</code></pre>
            </div>

            <!-- 请求体与响应体示例 -->
            <div class="cr-docs-examples-grid" :class="{ 'is-single': !ep.requestBodyExample }">
              <div v-if="ep.requestBodyExample" class="cr-docs-block">
                <div class="cr-docs-block-head">
                  <span class="cr-docs-block-title">{{ isZh ? '请求体示例 (JSON)' : 'Request Body (JSON)' }}</span>
                  <span class="cr-copy-wrap">
                    <button
                      type="button"
                      class="cr-copy-btn"
                      :aria-label="(isZh ? '复制请求体: ' : 'Copy request body: ') + ep.path"
                      :data-copied="copyStates['req-' + ep.id] === 'ok' ? '' : undefined"
                      :data-failed="copyStates['req-' + ep.id] === 'fail' ? '' : undefined"
                      @click="copySnippet('req-' + ep.id, ep.requestBodyExample)"
                    >
                      {{ copyStates['req-' + ep.id] === 'ok' ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制 JSON' : 'Copy') }}
                    </button>
                    <span
                      class="cr-copy-status"
                      :class="{ 'is-visible': Boolean(copyStates['req-' + ep.id]) }"
                      role="status"
                    >
                      {{ copyStatusText('req-' + ep.id) }}
                    </span>
                  </span>
                </div>
                <pre tabindex="0" class="cr-docs-code"><code>{{ ep.requestBodyExample }}</code></pre>
              </div>

              <div class="cr-docs-block">
                <div class="cr-docs-block-head">
                  <span class="cr-docs-block-title">{{ isZh ? '响应示例' : 'Response Example' }}</span>
                  <span class="cr-copy-wrap">
                    <button
                      type="button"
                      class="cr-copy-btn"
                      :aria-label="(isZh ? '复制响应示例: ' : 'Copy response example: ') + ep.path"
                      :data-copied="copyStates['res-' + ep.id] === 'ok' ? '' : undefined"
                      :data-failed="copyStates['res-' + ep.id] === 'fail' ? '' : undefined"
                      @click="copySnippet('res-' + ep.id, ep.responseExample)"
                    >
                      {{ copyStates['res-' + ep.id] === 'ok' ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制' : 'Copy') }}
                    </button>
                    <span
                      class="cr-copy-status"
                      :class="{ 'is-visible': Boolean(copyStates['res-' + ep.id]) }"
                      role="status"
                    >
                      {{ copyStatusText('res-' + ep.id) }}
                    </span>
                  </span>
                </div>
                <pre tabindex="0" class="cr-docs-code"><code>{{ ep.responseExample }}</code></pre>
              </div>
            </div>
          </article>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '../stores/app';
import { API_ENDPOINTS, API_GROUPS, type ApiEndpointDoc } from '../data/apiDocs';

const store = useAppStore();
const { t, te } = useI18n();

const isZh = computed(() => store.locale === 'zh-CN');
const baseUrl = ref(typeof window !== 'undefined' ? window.location.origin : 'http://localhost:3012');
const sampleKey = ref('');
const authMode = ref<'header' | 'query'>('header');
const searchKeyword = ref('');
const privilegeFilter = ref('');
const activeEndpointId = ref('');
const copyStates = reactive<Record<string, 'ok' | 'fail' | ''>>({});
const copyTimers = new Map<string, number>();

const privilegeOptions = computed(() => {
  const keys = ['create_events', 'edit_events', 'delete_events', 'run_events', 'abort_events', 'state_update', 'admin'];
  return keys.map((k) => {
    const i18nKey = 'admin.privilegeItems.' + k;
    return {
      value: k,
      label: te(i18nKey) ? t(i18nKey) + ' (' + k + ')' : k,
    };
  });
});

const filteredEndpoints = computed(() => {
  const kw = searchKeyword.value.trim().toLowerCase();
  return API_ENDPOINTS.filter((ep) => {
    if (privilegeFilter.value && ep.privilege !== privilegeFilter.value) {
      return false;
    }
    if (!kw) return true;
    return (
      ep.path.toLowerCase().includes(kw) ||
      ep.titleZh.toLowerCase().includes(kw) ||
      ep.titleEn.toLowerCase().includes(kw) ||
      ep.summaryZh.toLowerCase().includes(kw) ||
      ep.summaryEn.toLowerCase().includes(kw) ||
      ep.privilege.toLowerCase().includes(kw)
    );
  });
});

const groupedEndpoints = computed(() => {
  return API_GROUPS.map((grp) => ({
    ...grp,
    items: filteredEndpoints.value.filter((ep) => ep.group === grp.id),
  })).filter((grp) => grp.items.length > 0);
});

function formatPrivilegeLabel(priv: string): string {
  if (priv === 'public') {
    return isZh.value ? '公开免认证' : 'Public';
  }
  if (priv === 'none') {
    return isZh.value ? '仅需有效密钥' : 'Any Active Key';
  }
  const i18nKey = 'admin.privilegeItems.' + priv;
  const label = te(i18nKey) ? t(i18nKey) : priv;
  return (isZh.value ? '需权限: ' : 'Requires: ') + label + ' (' + priv + ')';
}

function privilegeTagType(priv: string): 'info' | 'success' | 'warning' | 'danger' {
  if (priv === 'public') return 'success';
  if (priv === 'none') return 'info';
  if (priv === 'admin' || priv === 'delete_events') return 'danger';
  return 'warning';
}

function buildCurlCommand(ep: ApiEndpointDoc): string {
  const origin = (baseUrl.value || 'http://localhost:3012').trim().replace(/\/+$/, '');
  const keyVal = sampleKey.value.trim() || '<YOUR_API_KEY>';
  let url = origin + ep.path;
  if (ep.privilege !== 'public' && authMode.value === 'query') {
    const sep = url.includes('?') ? '&' : '?';
    url += sep + 'api_key=' + keyVal;
  }

  const lines: string[] = [];
  if (ep.method === 'GET') {
    lines.push('curl "' + url + '" \\');
  } else {
    lines.push('curl -X ' + ep.method + ' "' + url + '" \\');
  }
  if (ep.privilege !== 'public' && authMode.value === 'header') {
    lines.push('  -H "X-API-Key: ' + keyVal + '" \\');
  }
  if (ep.requestBodyExample) {
    lines.push('  -H "Content-Type: application/json" \\');
    lines.push("  -d '" + ep.requestBodyExample + "'");
  } else {
    const lastIdx = lines.length - 1;
    lines[lastIdx] = lines[lastIdx].replace(/ \\$/, '');
  }
  return lines.join('\n');
}

function scrollToEndpoint(id: string) {
  activeEndpointId.value = id;
  const el = document.getElementById('ep-' + id);
  if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }
}

function legacyCopyText(text: string): boolean {
  const prev = document.activeElement as HTMLElement | null;
  const ta = document.createElement('textarea');
  ta.value = text;
  ta.setAttribute('readonly', '');
  ta.className = 'cr-visually-hidden';
  document.body.append(ta);
  ta.select();
  let ok = false;
  try {
    ok = document.execCommand('copy');
  } finally {
    ta.remove();
    if (prev && typeof prev.focus === 'function') {
      prev.focus({ preventScroll: true });
    }
  }
  return ok;
}

async function copySnippet(key: string, text: string) {
  if (!text) return;
  let ok = false;
  try {
    await navigator.clipboard.writeText(text);
    ok = true;
  } catch {
    ok = legacyCopyText(text);
  }
  const existing = copyTimers.get(key);
  if (existing !== undefined) {
    window.clearTimeout(existing);
  }
  copyStates[key] = ok ? 'ok' : 'fail';
  const timer = window.setTimeout(() => {
    copyStates[key] = '';
    copyTimers.delete(key);
  }, 1800);
  copyTimers.set(key, timer);
}

function copyStatusText(key: string): string {
  if (copyStates[key] === 'ok') {
    return isZh.value ? '已复制' : 'Copied';
  }
  if (copyStates[key] === 'fail') {
    return isZh.value ? '复制失败' : 'Copy failed';
  }
  return '';
}
</script>
