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

function formatIntegerList(items: number[], ranges: boolean, andWord: string): string {
  if (!items || !items.length) return '';
  const sorted = [...items].sort((a, b) => a - b);
  let values: string[] = sorted.map((n) => String(n));
  if (ranges) {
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
    values = groups.map((g) => (g.length > 2 ? g[0] + ' - ' + g[g.length - 1] : g.join(', ')));
  }
  if (values.length === 1) return values[0];
  return values.slice(0, values.length - 1).join(', ') + ' ' + andWord + ' ' + values[values.length - 1];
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

export function summarizeTiming(timing: Timing | undefined, locale: string, timezone?: string): string {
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

  const years = timing.years && timing.years.length ? [...timing.years].sort((a, b) => a - b) : [];
  const monthList = timing.months && timing.months.length ? [...timing.months].sort((a, b) => a - b) : [];
  const days = timing.days && timing.days.length ? [...timing.days].sort((a, b) => a - b) : [];
  const wdays = timing.weekdays && timing.weekdays.length ? [...timing.weekdays].sort((a, b) => a - b) : [];
  const hours = timing.hours && timing.hours.length ? [...timing.hours].sort((a, b) => a - b) : [];
  const minutes = timing.minutes && timing.minutes.length ? [...timing.minutes].sort((a, b) => a - b) : [];

  const groups: string[] = [];
  const yearText = years.length ? formatIntegerList(years, true, andWord) : '';
  const monthText = monthList.length ? monthList.map((m) => months[m - 1] || String(m)).join(', ') : '';
  const dayText = days.length ? formatIntegerList(days, true, andWord) : '';
  let weekdayText = wdays.length ? wdays.map((d) => weekdays[d] || String(d)).join(', ') : '';
  const hourText = hours.length
    ? hours
        .map((hour) => {
          if (isZh) return hour + ':00';
          const suffix = hour >= 12 ? 'PM' : 'AM';
          return (hour % 12 || 12) + suffix;
        })
        .join(', ')
    : '';
  const minuteText = minutes.length
    ? minutes.map((minute) => ':' + (minute < 10 ? '0' : '') + minute).join(', ')
    : '';

  if (yearText) {
    groups.push(isZh ? yearText + '年' : 'in ' + yearText);
  }
  if (monthText) {
    groups.push(isZh ? monthText : 'in ' + monthText);
  }
  if (dayText) {
    groups.push(isZh ? '每月 ' + dayText + ' 日' : 'Monthly on the ' + dayText);
  }
  if (weekdayText) {
    if (!isZh && weekdayText === 'Monday, Tuesday, Wednesday, Thursday, Friday') {
      weekdayText = 'weekdays';
    }
    groups.push(isZh ? weekdayText : 'on ' + weekdayText);
  }

  if (hours.length === 1 && minutes.length === 1) {
    const timeStr = isZh
      ? hours[0] + ':' + (minutes[0] < 10 ? '0' : '') + minutes[0]
      : hourText.replace(/(AM|PM)$/, minuteText + '$1');
    if (groups.length) {
      groups.push(isZh ? timeStr : 'at ' + timeStr);
    } else {
      groups.push(isZh ? '每天 ' + timeStr : 'Daily at ' + timeStr);
    }
  } else if (hourText) {
    if (groups.length) {
      groups.push(isZh ? hourText : 'at ' + hourText);
    } else {
      groups.push(isZh ? '每天 ' + hourText : 'Daily at ' + hourText);
    }
  } else if (minutes.length) {
    const interval = detectNumInterval(minutes, 60);
    if (interval) {
      let text = isZh ? '每 ' + interval + ' 分钟' : 'Every ' + interval + ' minutes';
      if (minutes[0] > 0) {
        const minPad = (minutes[0] < 10 ? '0' : '') + minutes[0];
        text += isZh ? '，从 :' + minPad + ' 开始' : ' starting at :' + minPad;
      }
      groups.push(text);
    } else {
      groups.push(isZh ? '每小时' : 'Hourly');
    }
  } else {
    groups.push(isZh ? '每分钟' : 'Every minute');
  }

  let output = groups.join(isZh ? '，' : ', ');
  const localTz = Intl.DateTimeFormat().resolvedOptions().timeZone || '';
  if (timezone && timezone !== localTz) {
    output += ' (' + getTimezoneAbbr(timezone) + ')';
  }
  return output;
}

export function computeNextRunEpoch(timing: Timing | undefined, timezone: string): number | null {
  if (!timing) return null;
  const now = new Date();
  const baseMs = Math.floor(now.getTime() / 60000) * 60000 + 60000;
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

export function usePlaceholderComputed<T>(fn: () => T) {
  return computed(fn);
}
