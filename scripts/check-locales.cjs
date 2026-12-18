const fs = require('node:fs');
const path = require('node:path');
const root = path.join(process.cwd(), 'web/locales');
const source = JSON.parse(fs.readFileSync(path.join(root, 'en-US.json'), 'utf8'));
const target = JSON.parse(fs.readFileSync(path.join(root, 'zh-CN.json'), 'utf8'));
const keys = (obj) => Object.keys(obj).sort();
const placeholders = (value) => [...value.matchAll(/\{\s*([A-Za-z_][\w.-]*)\s*(?:,[^{}]*)?\}/g)].map((m) => m[1]).sort();
const sourceKeys = keys(source);
const targetKeys = keys(target);
const missing = sourceKeys.filter((key) => !(key in target));
const extra = targetKeys.filter((key) => !(key in source));
const invalid = sourceKeys.filter((key) => JSON.stringify(placeholders(source[key])) !== JSON.stringify(placeholders(target[key])));
if (missing.length || extra.length || invalid.length) {
  console.error(JSON.stringify({ missing, extra, placeholderMismatches: invalid }, null, 2));
  process.exit(1);
}
for (const [key, value] of Object.entries(source)) {
  if (typeof value !== 'string' || typeof target[key] !== 'string') throw new Error(`Translation ${key} must be a string`);
}
console.log(`Locale resources valid: ${sourceKeys.length} keys, en-US and zh-CN.`);
