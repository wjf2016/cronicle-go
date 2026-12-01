import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';

function runGit(args) {
  try {
    return execFileSync('git', args, {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim();
  } catch {
    return '';
  }
}

function tagExists(tag) {
  if (!tag) return false;
  return runGit(['rev-parse', '--verify', '--quiet', `refs/tags/${tag}`]) !== '';
}

function getPreviousTag(targetRef, currentTag) {
  const prev = runGit(['describe', '--tags', '--match', 'v*', '--abbrev=0', `${targetRef}^`]);
  if (!prev || prev === currentTag) return '';
  return prev;
}

function normalizeText(s) {
  return String(s || '')
    .replace(/\r\n/g, '\n')
    .trim();
}

function getTagAnnotation(tag) {
  if (!tagExists(tag)) return '';
  const msg = normalizeText(runGit(['for-each-ref', `refs/tags/${tag}`, '--format=%(contents)']));
  if (!msg) return '';
  const headSubject = normalizeText(runGit(['log', '-1', '--pretty=format:%s', tag]));
  const headBody = normalizeText(runGit(['log', '-1', '--pretty=format:%B', tag]));
  if (msg === headSubject || msg === headBody) return '';
  return msg;
}

function parseCommits(rangeSpec) {
  const args = ['log', '--no-merges', '--pretty=format:%h%x09%s'];
  if (rangeSpec) args.push(rangeSpec);
  const raw = runGit(args);
  if (!raw) return [];

  return raw
    .split(/\r?\n/)
    .map((line) => {
      const idx = line.indexOf('\t');
      if (idx === -1) return null;
      const hash = line.slice(0, idx).trim();
      const subject = line.slice(idx + 1).trim();
      const m = subject.match(/^([a-zA-Z]+)(?:\(([^)]+)\))?:\s*(.+)$/);
      return {
        hash,
        subject,
        type: m ? m[1].toLowerCase() : 'other',
        scope: m && m[2] ? m[2] : '',
        desc: m ? m[3] : subject,
      };
    })
    .filter(Boolean);
}

function groupCommits(commits) {
  const groups = {
    feat: [],
    fix: [],
    perf: [],
    docs: [],
    other: [],
  };
  for (const c of commits) {
    if (c.type === 'feat') groups.feat.push(c);
    else if (c.type === 'fix') groups.fix.push(c);
    else if (c.type === 'refactor' || c.type === 'perf') groups.perf.push(c);
    else if (c.type === 'docs') groups.docs.push(c);
    else groups.other.push(c);
  }
  return groups;
}

function formatCommitLines(list, repo) {
  return list
    .map((c) => {
      const scopeTag = c.scope ? `**${c.scope}**: ` : '';
      const link = repo
        ? `([\`${c.hash}\`](https://github.com/${repo}/commit/${c.hash}))`
        : `(\`${c.hash}\`)`;
      return `- ${scopeTag}${c.desc} ${link}`;
    })
    .join('\n');
}

function collectArtifacts(distDir) {
  if (!distDir || !fs.existsSync(distDir)) return [];
  const metaMap = {
    'cronicle-windows-amd64.exe': {
      zh: 'Windows (x86_64 / amd64)',
      en: 'Windows (x86_64 / amd64)',
    },
    'cronicle-linux-amd64': {
      zh: 'Linux (x86_64 / amd64)',
      en: 'Linux (x86_64 / amd64)',
    },
    'cronicle-linux-arm64': {
      zh: 'Linux (ARM64 / aarch64)',
      en: 'Linux (ARM64 / aarch64)',
    },
    'SHA256SUMS.txt': {
      zh: 'SHA256 校验文件',
      en: 'SHA256 Checksums',
    },
  };

  return fs
    .readdirSync(distDir)
    .sort()
    .map((name) => {
      const stat = fs.statSync(path.join(distDir, name));
      if (!stat.isFile()) return null;
      const sizeStr =
        stat.size >= 1024 * 1024
          ? `${(stat.size / (1024 * 1024)).toFixed(2)} MB`
          : `${Math.max(1, Math.round(stat.size / 1024))} KB`;
      const meta = metaMap[name] || { zh: '二进制附件', en: 'Binary Asset' };
      return { name, sizeStr, zh: meta.zh, en: meta.en };
    })
    .filter(Boolean);
}

function buildSection(lang, ctx) {
  const isZh = lang === 'zh';
  const sections = [];

  if (isZh) {
    sections.push(`## 中文说明`);
    if (ctx.annotation) {
      sections.push(`> ${ctx.annotation.replace(/\r?\n/g, '\n> ')}`);
    }
    if (!ctx.prevTag) {
      sections.push(
        `Cronicle Go **${ctx.tag}** 正式发布！单文件可执行程序，内嵌 Vue 3 控制台与纯 Go WASM SQLite，零外部运行时依赖，原生支持 Windows 与 Linux。`
      );
    } else {
      sections.push(`本次发布包含自 **${ctx.prevTag}** 以来的变更与构建产物。`);
    }

    sections.push(`### 变更日志`);
    const defs = [
      ['feat', '✨ 新特性'],
      ['fix', '🐛 问题修复'],
      ['perf', '♻️ 重构与优化'],
      ['docs', '📝 文档与官网'],
      ['other', '🔧 工程与构建'],
    ];
    let hasAny = false;
    for (const [key, title] of defs) {
      if (ctx.groups[key].length > 0) {
        hasAny = true;
        sections.push(`#### ${title}\n${formatCommitLines(ctx.groups[key], ctx.repo)}`);
      }
    }
    if (!hasAny) {
      sections.push(`- 常规维护与构建发布。`);
    }

    if (ctx.prevTag && ctx.repo) {
      sections.push(
        `**完整对比**：[\`${ctx.prevTag}...${ctx.tag}\`](https://github.com/${ctx.repo}/compare/${ctx.prevTag}...${ctx.tag})`
      );
    }

    sections.push(`### 附件下载与校验`);
    if (ctx.artifacts.length > 0) {
      const rows = ctx.artifacts
        .map((a) => `| \`${a.name}\` | ${a.zh} | ${a.sizeStr} |`)
        .join('\n');
      sections.push(
        `| 文件名 | 适用平台 | 大小 |\n| :--- | :--- | :--- |\n${rows}`
      );
    }
    sections.push(
      `\`\`\`bash\n# Linux 赋予可执行权限并启动\nchmod +x cronicle-linux-amd64\n./cronicle-linux-amd64\n\n# 校验文件完整性\nsha256sum -c SHA256SUMS.txt\n\`\`\``
    );
  } else {
    sections.push(`## English Release Notes`);
    if (ctx.annotation) {
      sections.push(`> ${ctx.annotation.replace(/\r?\n/g, '\n> ')}`);
    }
    if (!ctx.prevTag) {
      sections.push(
        `Cronicle Go **${ctx.tag}** is now available! A standalone, single-binary task scheduler and job runner in Go + Vue 3 with embedded pure-Go SQLite and zero external runtime dependencies for Windows and Linux.`
      );
    } else {
      sections.push(`This release includes changes since **${ctx.prevTag}**.`);
    }

    sections.push(`### What's Changed`);
    const hasNonAsciiCommit = Object.values(ctx.groups).some((arr) =>
      arr.some((c) => /[^\x00-\x7F]/.test(c.desc))
    );
    if (hasNonAsciiCommit) {
      sections.push(`> Note: Commit descriptions below preserve the original repository commit messages.`);
    }
    const defs = [
      ['feat', '✨ Features'],
      ['fix', '🐛 Bug Fixes'],
      ['perf', '♻️ Refactor & Improvements'],
      ['docs', '📝 Documentation & Website'],
      ['other', '🔧 Chores & Build'],
    ];
    let hasAny = false;
    for (const [key, title] of defs) {
      if (ctx.groups[key].length > 0) {
        hasAny = true;
        sections.push(`#### ${title}\n${formatCommitLines(ctx.groups[key], ctx.repo)}`);
      }
    }
    if (!hasAny) {
      sections.push(`- Maintenance and binary release build.`);
    }

    if (ctx.prevTag && ctx.repo) {
      sections.push(
        `**Full Changelog**: [\`${ctx.prevTag}...${ctx.tag}\`](https://github.com/${ctx.repo}/compare/${ctx.prevTag}...${ctx.tag})`
      );
    }

    sections.push(`### Downloads & Verification`);
    if (ctx.artifacts.length > 0) {
      const rows = ctx.artifacts
        .map((a) => `| \`${a.name}\` | ${a.en} | ${a.sizeStr} |`)
        .join('\n');
      sections.push(
        `| Asset | Target Platform | Size |\n| :--- | :--- | :--- |\n${rows}`
      );
    }
    sections.push(
      `\`\`\`bash\n# Linux: make executable and run\nchmod +x cronicle-linux-amd64\n./cronicle-linux-amd64\n\n# Verify checksums\nsha256sum -c SHA256SUMS.txt\n\`\`\``
    );
  }

  return sections.join('\n\n');
}

function main() {
  const tag =
    process.env.RELEASE_TAG ||
    runGit(['describe', '--tags', '--exact-match']) ||
    'v0.0.0-dev';
  const repo = process.env.GITHUB_REPOSITORY || 'wjf2016/cronicle-go';
  const distDir = process.env.DIST_DIR || 'dist';
  const outFile = process.env.RELEASE_NOTES_FILE || 'release-notes.md';

  const targetRef = tagExists(tag) ? tag : 'HEAD';
  const prevTag = getPreviousTag(targetRef, tag);
  const rangeSpec = prevTag ? `${prevTag}..${targetRef}` : targetRef;
  const commits = parseCommits(rangeSpec);
  const groups = groupCommits(commits);
  const annotation = getTagAnnotation(tag);
  const artifacts = collectArtifacts(distDir);

  const ctx = { tag, prevTag, repo, groups, annotation, artifacts };

  const content = [
    `[中文说明](#中文说明) · [English Release Notes](#english-release-notes)`,
    buildSection('zh', ctx),
    '---',
    buildSection('en', ctx),
  ].join('\n\n');

  fs.writeFileSync(outFile, content + '\n', 'utf8');
  console.log(`Generated ${outFile} for ${tag} (prev: ${prevTag || 'none'}, commits: ${commits.length}, assets: ${artifacts.length})`);
}

main();
