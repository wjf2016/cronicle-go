# Cronicle Go Official Website

Standalone static website for **Cronicle Go**, placed in `website/` for centralized maintenance alongside the main repository and ready for direct deployment to **GitHub Pages**, **Cloudflare Pages**, or **Cloudflare Workers (Static Assets)**.

## Structure & Hosting Files
- `index.html` / `docs.html` / `404.html`: Self-contained bilingual (`zh-CN` / `en`) pages using relative `./` paths so they work seamlessly on both root domains and `/<repo>/` subpaths.
- `styles.css` / `app.js` / `i18n.js` / `favicon.svg` / `cronicle.example.yaml`
- `.nojekyll`: Disables Jekyll processing on GitHub Pages so all static assets are served verbatim.
- `_headers`: Security headers (`nosniff`, `DENY`, `Referrer-Policy`) and cache rules for Cloudflare Pages / Workers Assets.
- `wrangler.jsonc` & `.assetsignore`: Ready for Cloudflare Workers Static Assets (`npx wrangler deploy`).
- `robots.txt`: Standard crawler allow rule.

> After publishing the repository on GitHub, optionally set `SITE_CONFIG.githubUrl` in `website/i18n.js` to point the navbar button directly to your GitHub URL.

## Local Preview

```bash
python -m http.server 8080 --directory website
# Open http://localhost:8080/
```

## Deploy to GitHub Pages

A ready-to-use GitHub Actions workflow is included at `.github/workflows/pages.yml`:

1. Push the repository to GitHub (`main` or `master` branch).
2. Open **Repository Settings → Pages → Build and deployment → Source** and select **GitHub Actions**.
3. Any push touching `website/**` (or manual run via **Actions → Deploy Website to GitHub Pages**) automatically publishes `website/` to GitHub Pages (works for both `https://<user>.github.io/<repo>/` subpaths and custom domains).

## Deploy to Cloudflare

### Option 1: Cloudflare Pages (Git Integration)
1. Connect your repository in **Cloudflare Dashboard → Workers & Pages → Create → Pages**.
2. Set **Framework preset** to `None`, **Build command** to empty, and **Build output directory** to `website`.
3. Deploy — Cloudflare Pages automatically picks up `website/_headers` and `website/404.html`.

Or deploy directly via Wrangler CLI:

```bash
npx wrangler pages deploy website --project-name cronicle-go-website
```

### Option 2: Cloudflare Workers (Static Assets)

```bash
cd website
npx wrangler deploy
```
