import { computed } from 'vue';
import type { Timing } from '../types/api';

export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let val = bytes;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx++;
  }
  return (idx === 0 ? String(Math.round(val)) : val.toFixed(2)) + ' ' + units[idx];
}

export function formatDuration(seconds: number, showMs = false): string {
  if (!seconds || seconds < 0) return '0s';
  if (showMs && seconds < 10) {
    return seconds.toFixed(2) + 's';
  }
  const s = Math.floor(seconds);
  const days = Math.floor(s / 86400);
  const hours = Math.floor((s % 86400) / 3600);
  const mins = Math.floor((s % 3600) / 60);
  const secs = s % 60;
  const parts: string[] = [];
  if (days > 0) parts.push(days + 'd');
  if (hours > 0) parts.push(hours + 'h');
  if (mins > 0) parts.push(mins + 'm');
  if (secs > 0 || parts.length === 0) parts.push(secs + 's');
  return parts.join(' ');
}

export function formatDateTime(epochSec: number, locale = 'zh-CN'): string {
  if (!epochSec) return '--';
  const d = new Date(epochSec * 1000);
  return d.toLocaleString(locale === 'zh-CN' ? 'zh-CN' : 'en-US', {
    hour12: false,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });
}

function detectNumInterval(arr: number[], max: number): number | false {
  if (arr.length < 2) return false;
  const interval = arr[1] - arr[0];
  if (interval <= 0) return false;
  for (let idx = 1; idx < arr.length; idx++) {
    if (arr[idx] - arr[idx - 1] !== interval) return false;
  }
  if (max && (arr[arr.length - 1] + interval) % max !== arr[0]) return false;
  return interval;
}

function uniqueSortedNumbers(items: number[] | undefined): number[] {
  if (!items || !items.length) return [];
  return Array.from(new Set(items)).sort((a, b) => a - b);
}

function joinWithAnd(values: string[], andWord: string): string {
  if (!values.length) return '';
  if (values.length === 1) return values[0];
  return values.slice(0, values.length - 1).join(', ') + ' ' + andWord + ' ' + values[values.length - 1];
}

function buildIntTokens(
  sorted: number[],
  ranges: boolean,
  formatItem: (val: number) => string = (val) => String(val),
  rangeFormatter?: (start: number, end: number) => string
): string[] {
  if (!sorted.length) return [];
  if (!ranges) {
    return sorted.map((n) => formatItem(n));
  }
  const groups: number[][] = [];
  let current: number[] = [];
  for (let idx = 0; idx < sorted.length; idx++) {
    if (!current.length || sorted[idx] === current[current.length - 1] + 1) {
      current.push(sorted[idx]);
    } else {
      groups.push(current);
      current = [sorted[idx]];
    }
  }
  if (current.length) groups.push(current);

  const tokens: string[] = [];
  for (const g of groups) {
    if (g.length > 2) {
      tokens.push(
        rangeFormatter ? rangeFormatter(g[0], g[g.length - 1]) : formatItem(g[0]) + ' - ' + formatItem(g[g.length - 1])
      );
    } else {
      for (const item of g) {
        tokens.push(formatItem(item));
      }
    }
  }
  return tokens;
}

function formatIntegerList(items: number[], ranges: boolean, andWord: string): string {
  const sorted = uniqueSortedNumbers(items);
  return joinWithAnd(buildIntTokens(sorted, ranges), andWord);
}

function formatOrdinalEn(n: number): string {
  const mod100 = n % 100;
  if (mod100 >= 11 && mod100 <= 13) return n + 'th';
  const mod10 = n % 10;
  if (mod10 === 1) return n + 'st';
  if (mod10 === 2) return n + 'nd';
  if (mod10 === 3) return n + 'rd';
  return n + 'th';
}

function padTwo(n: number): string {
  return (n < 10 ? '0' : '') + n;
}

function formatHourLabel(hour: number, isZh: boolean): string {
  if (isZh) return hour + '时';
  const suffix = hour >= 12 ? 'PM' : 'AM';
  return (hour % 12 || 12) + suffix;
}

function formatClockTime(hour: number, minute: number, isZh: boolean): string {
  const minPad = padTwo(minute);
  if (isZh) {
    return hour + ':' + minPad;
  }
  const suffix = hour >= 12 ? 'PM' : 'AM';
  return (hour % 12 || 12) + ':' + minPad + suffix;
}

function getTimezoneAbbr(timezone: string): string {
  try {
    const parts = new Intl.DateTimeFormat('en-US', {
      timeZone: timezone,
      timeZoneName: 'short',
    }).formatToParts(new Date());
    for (const pt of parts) {
      if (pt.type === 'timeZoneName' && pt.value) {
        return pt.value;
      }
    }
  } catch {
    // 忽略非法时区
  }
  return timezone;
}

function formatMinuteInterval(interval: number, startMin: number, isZh: boolean, capitalize: boolean): string {
  if (interval === 1) {
    if (isZh) return '每分钟';
    return capitalize ? 'Every minute' : 'every minute';
  }
  let text = isZh ? '每 ' + interval + ' 分钟' : (capitalize ? 'Every ' : 'every ') + interval + ' minutes';
  if (startMin > 0) {
    text += isZh ? '，从 :' + padTwo(startMin) + ' 开始' : ' starting at :' + padTwo(startMin);
  }
  return text;
}

export function summarizeTiming(timing: Timing | null | undefined, locale: string, timezone?: string): string {
  const isZh = locale === 'zh-CN';
  if (!timing) {
    return isZh ? '按需执行' : 'On demand';
  }

  const months = isZh
    ? ['1月', '2月', '3月', '4月', '5月', '6月', '7月', '8月', '9月', '10月', '11月', '12月']
    : [
        'January',
        'February',
        'March',
        'April',
        'May',
        'June',
        'July',
        'August',
        'September',
        'October',
        'November',
        'December',
      ];
  const weekdays = isZh
    ? ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六']
    : ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
  const andWord = isZh ? '和' : 'and';

  const years = uniqueSortedNumbers(timing.years);
  const monthList = uniqueSortedNumbers(timing.months);
  const days = uniqueSortedNumbers(timing.days);
  const wdays = uniqueSortedNumbers(timing.weekdays);
  const hours = uniqueSortedNumbers(timing.hours);
  const minutes = uniqueSortedNumbers(timing.minutes);

  const groups: string[] = [];
  const yearText = years.length ? formatIntegerList(years, true, andWord) : '';
  const monthTokens = buildIntTokens(monthList, true, (m) => months[m - 1] || String(m));
  const monthText = joinWithAnd(monthTokens, andWord);
  const dayTokens = buildIntTokens(days, true, (d) => (isZh ? String(d) : formatOrdinalEn(d)));
  const dayText = joinWithAnd(dayTokens, andWord);

  let weekdayText = '';
  if (wdays.length) {
    if (wdays.length === 5 && wdays[0] === 1 && wdays[4] === 5) {
      weekdayText = isZh ? '工作日' : 'weekdays';
    } else {
      const wdayTokens = buildIntTokens(wdays, true, (d) =>
        isZh ? weekdays[d] || String(d) : (weekdays[d] || String(d)) + 's'
      );
      weekdayText = joinWithAnd(wdayTokens, andWord);
    }
  }

  const hourTokens = buildIntTokens(
    hours,
    true,
    (h) => formatHourLabel(h, isZh),
    isZh ? (s, e) => s + ' - ' + e + '时' : undefined
  );
  const hourText = joinWithAnd(hourTokens, andWord);

  const minuteTokens = buildIntTokens(minutes, false, (m) => ':' + padTwo(m));
  const minuteText = joinWithAnd(minuteTokens, andWord);

  let dayCompressed = false;
  if (yearText) {
    groups.push(isZh ? yearText + '年' : 'in ' + yearText);
    if (monthText) groups.push(monthText);
  } else if (monthText) {
    if (!isZh && monthList.length === 1 && days.length === 1 && wdays.length === 0) {
      groups.push('on ' + monthText + ' ' + dayText);
      dayCompressed = true;
    } else {
      groups.push(isZh ? monthText : 'in ' + monthText);
    }
  }

  if (dayText && !dayCompressed) {
    if (monthText || weekdayText) {
      groups.push(isZh ? dayText + ' 日' : 'on the ' + dayText);
    } else {
      groups.push(isZh ? '每月 ' + dayText + ' 日' : 'Monthly on the ' + dayText);
    }
  }
  if (weekdayText) {
    groups.push(isZh ? weekdayText : 'on ' + weekdayText);
  }

  if (hours.length > 0 && minutes.length > 0) {
    if (hours.length * minutes.length <= 6) {
      const times: string[] = [];
      for (const h of hours) {
        for (const m of minutes) {
          times.push(formatClockTime(h, m, isZh));
        }
      }
      const timeStr = joinWithAnd(times, andWord);
      if (groups.length) {
        groups.push(isZh ? timeStr : 'at ' + timeStr);
      } else {
        groups.push(isZh ? '每天 ' + timeStr : 'Daily at ' + timeStr);
      }
    } else {
      if (groups.length) {
        groups.push(isZh ? hourText : 'at ' + hourText);
      } else {
        groups.push(isZh ? '每天 ' + hourText : 'Daily at ' + hourText);
      }
      const interval = detectNumInterval(minutes, 60);
      if (interval) {
        groups.push(formatMinuteInterval(interval, minutes[0], isZh, false));
      } else {
        groups.push(isZh ? '在 ' + minuteText : 'on the ' + minuteText);
      }
    }
  } else if (hourText) {
    if (groups.length) {
      groups.push(isZh ? hourText : 'at ' + hourText);
    } else {
      groups.push(isZh ? '每天 ' + hourText : 'Daily at ' + hourText);
    }
    groups.push(isZh ? '每分钟' : 'every minute');
  } else if (minutes.length) {
    const interval = detectNumInterval(minutes, 60);
    if (interval) {
      groups.push(formatMinuteInterval(interval, minutes[0], isZh, groups.length === 0));
    } else {
      groups.push(isZh ? '每小时' : 'Hourly');
      groups.push(isZh ? '在 ' + minuteText : 'on the ' + minuteText);
    }
  } else {
    groups.push(isZh ? '每分钟' : 'Every minute');
  }

  let output = groups.join(isZh ? '，' : ', ');
  if (!isZh && output.length > 0) {
    output = output.charAt(0).toUpperCase() + output.slice(1);
  }
  const localTz = Intl.DateTimeFormat().resolvedOptions().timeZone || '';
  if (timezone && timezone !== localTz) {
    output += ' (' + getTimezoneAbbr(timezone) + ')';
  }
  return output;
}

export function computeNextRunEpoch(
  timing: Timing | null | undefined,
  timezone: string,
  nowEpochSec?: number
): number | null {
  if (!timing) return null;
  const nowMs = nowEpochSec !== undefined ? nowEpochSec * 1000 : Date.now();
  const baseMs = Math.floor(nowMs / 60000) * 60000 + 60000;
  const maxSteps = 60 * 24 * 31; // 向前最多推算 31 天

  let fmt: Intl.DateTimeFormat | null = null;
  if (timezone) {
    try {
      fmt = new Intl.DateTimeFormat('en-US', {
        timeZone: timezone,
        year: 'numeric',
        month: 'numeric',
        day: 'numeric',
        weekday: 'short',
        hour: 'numeric',
        minute: 'numeric',
        hour12: false,
      });
    } catch {
      fmt = null;
    }
  }
  const wkMap: Record<string, number> = {
    Sun: 0,
    Mon: 1,
    Tue: 2,
    Wed: 3,
    Thu: 4,
    Fri: 5,
    Sat: 6,
  };

  for (let i = 0; i < maxSteps; i++) {
    const candidate = new Date(baseMs + i * 60000);
    let y = candidate.getFullYear();
    let m = candidate.getMonth() + 1;
    let d = candidate.getDate();
    let wk = candidate.getDay();
    let hh = candidate.getHours();
    let mi = candidate.getMinutes();

    if (fmt) {
      const parts = fmt.formatToParts(candidate);
      for (let p = 0; p < parts.length; p++) {
        const pt = parts[p];
        if (pt.type === 'year') y = parseInt(pt.value, 10);
        else if (pt.type === 'month') m = parseInt(pt.value, 10);
        else if (pt.type === 'day') d = parseInt(pt.value, 10);
        else if (pt.type === 'weekday') wk = wkMap[pt.value] !== undefined ? wkMap[pt.value] : wk;
        else if (pt.type === 'hour') hh = parseInt(pt.value, 10) % 24;
        else if (pt.type === 'minute') mi = parseInt(pt.value, 10);
      }
    }

    if (timing.minutes && timing.minutes.length && timing.minutes.indexOf(mi) === -1) continue;
    if (timing.hours && timing.hours.length && timing.hours.indexOf(hh) === -1) continue;
    if (timing.weekdays && timing.weekdays.length && timing.weekdays.indexOf(wk) === -1) continue;
    if (timing.days && timing.days.length && timing.days.indexOf(d) === -1) continue;
    if (timing.months && timing.months.length && timing.months.indexOf(m) === -1) continue;
    if (timing.years && timing.years.length && timing.years.indexOf(y) === -1) continue;
    return Math.floor(candidate.getTime() / 1000);
  }
  return null;
}

/**
 * 依据 modern-web-guidance `sanitize-untrusted-html` 规范安全注入不可信 HTML 报告：
 * 优先使用原生 Element.prototype.setHTML()；若浏览器不支持（如 Safari）则使用白名单 DOM 节点过滤回退。
 */
export function safeInjectUntrustedHTML(container: HTMLElement, rawHtml: string): void {
  if (!container) return;
  const allowedElements = ['p', 'b', 'i', 'strong', 'em', 'pre', 'code', 'ul', 'ol', 'li', 'br', 'hr', 'h3', 'h4', 'table', 'thead', 'tbody', 'tr', 'th', 'td', 'span', 'div'];
  const allowedAttributes = ['class'];

  if ('setHTML' in Element.prototype) {
    const elWithSanitizer = container as HTMLElement & {
      setHTML: (html: string, opts?: { sanitizer: { elements: string[]; attributes: string[] } }) => void;
    };
    elWithSanitizer.setHTML(rawHtml, {
      sanitizer: {
        elements: allowedElements,
        attributes: allowedAttributes,
      },
    });
    return;
  }

  // 安全 DOM 白名单回退：通过 DOMParser 解析到独立文档，仅保留白名单标签与纯文本
  const parser = new DOMParser();
  const doc = parser.parseFromString(rawHtml, 'text/html');
  const allowedSet = new Set(allowedElements.map((t) => t.toUpperCase()));

  function sanitizeNode(node: Node): Node | null {
    if (node.nodeType === Node.TEXT_NODE) {
      return document.createTextNode(node.textContent || '');
    }
    if (node.nodeType !== Node.ELEMENT_NODE) {
      return null;
    }
    const el = node as Element;
    if (!allowedSet.has(el.tagName)) {
      return null;
    }
    const cleanEl = document.createElement(el.tagName.toLowerCase());
    const cls = el.getAttribute('class');
    if (cls) {
      cleanEl.setAttribute('class', cls);
    }
    const children = el.childNodes;
    for (let i = 0; i < children.length; i++) {
      const child = sanitizeNode(children[i]);
      if (child) {
        cleanEl.appendChild(child);
      }
    }
    return cleanEl;
  }

  const fragment = document.createDocumentFragment();
  const bodyChildren = doc.body.childNodes;
  for (let i = 0; i < bodyChildren.length; i++) {
    const clean = sanitizeNode(bodyChildren[i]);
    if (clean) {
      fragment.appendChild(clean);
    }
  }
  container.replaceChildren(fragment);
}

export const DEFAULT_CATEGORY_ID = 'general';
export const DEFAULT_CATEGORY_TITLE = 'General';
export const DEFAULT_CATEGORY_DESC = "For events that don't fit anywhere else.";

export function formatCategoryTitle(
  categoryId: string | undefined,
  rawTitle: string | undefined,
  t: (key: string) => string
): string {
  if (categoryId === DEFAULT_CATEGORY_ID && (!rawTitle || rawTitle === DEFAULT_CATEGORY_TITLE)) {
    return t('admin.defaultCategoryTitle');
  }
  return rawTitle || categoryId || '';
}

export function formatCategoryDescription(
  categoryId: string | undefined,
  rawDesc: string | undefined,
  t: (key: string) => string
): string {
  if (categoryId === DEFAULT_CATEGORY_ID && rawDesc === DEFAULT_CATEGORY_DESC) {
    return t('admin.defaultCategoryDesc');
  }
  return rawDesc || '';
}

const BUILTIN_PLUGIN_TITLES: Record<string, string> = {
  shellplug: 'Shell Script',
  urlplug: 'HTTP Request',
  testplug: 'Test Plugin',
};

const BUILTIN_PLUGIN_PARAM_TITLES: Record<string, Record<string, string>> = {
  shellplug: {
    interpreter: 'Interpreter',
    script: 'Script Source',
    annotate: 'Add Date/Time Stamps to Log',
    json: 'Interpret JSON in Output',
  },
  urlplug: {
    method: 'Method',
    url: 'URL',
    headers: 'Request Headers',
    data: 'Request Body',
    timeout: 'Timeout (Seconds)',
    connect_timeout: 'Connect Timeout (Seconds)',
    follow: 'Follow Redirects',
    ssl_cert_bypass: 'SSL Cert Bypass',
    success_match: 'Success Match',
    error_match: 'Error Match',
  },
  testplug: {
    duration: 'Test Duration (seconds)',
    progress: 'Report Progress',
    burn: 'Burn Memory/CPU',
    action: 'Simulate Action',
    secret: 'Secret',
  },
};

export function formatPluginTitle(
  pluginId: string | undefined,
  rawTitle: string | undefined,
  t: (key: string) => string
): string {
  const defaultTitle = pluginId ? BUILTIN_PLUGIN_TITLES[pluginId] : '';
  if (pluginId && defaultTitle && (!rawTitle || rawTitle === defaultTitle)) {
    return t('admin.builtinPlugins.' + pluginId + '.title');
  }
  return rawTitle || pluginId || '';
}

export function formatPluginParamTitle(
  pluginId: string | undefined,
  paramId: string | undefined,
  rawTitle: string | undefined,
  t: (key: string) => string
): string {
  const paramMap = pluginId ? BUILTIN_PLUGIN_PARAM_TITLES[pluginId] : undefined;
  const defaultTitle = paramMap && paramId ? paramMap[paramId] : '';
  if (pluginId && paramId && defaultTitle && (!rawTitle || rawTitle === defaultTitle)) {
    return t('admin.builtinPlugins.' + pluginId + '.params.' + paramId);
  }
  return rawTitle || paramId || '';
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

export async function copyTextToClipboard(text: string): Promise<boolean> {
  if (!text) return false;
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return legacyCopyText(text);
  }
}

// eslint-disable-next-line no-control-regex
const ANSI_ESCAPE_RE = /\u001b\[[0-?]*[ -/]*[@-~]|\u001b\][^\u0007\u001b]*(?:\u0007|\u001b\\)|\u001b[@-Z\\-_]|\u001b/g;

export function stripAnsi(text: string): string {
  if (!text || text.indexOf('\u001b') === -1) return text;
  return text.replace(ANSI_ESCAPE_RE, '');
}

export function usePlaceholderComputed<T>(fn: () => T) {
  return computed(fn);
}
