const fs = require('fs');
const p = 'product/.tmp/qa-t2/product/work/backlog.json';
const b = JSON.parse(fs.readFileSync(p, 'utf8'));
const mode = process.argv[2];
for (const r of b) {
  if (r.status === 'in_progress') r.status = 'pending';
}
for (const r of b) {
  if (mode === 'cert' && r.id === 139) r.status = 'in_progress';
  if (mode === 'noslice' && r.id === 139) { r.status = 'in_progress'; r.slice = 'S99'; }
  if (mode === 'nofile' && r.id === 139) { r.status = 'in_progress'; r.path = 'product/work/initiatives/nope/features/x/feature.json'; }
}
fs.writeFileSync(p, JSON.stringify(b));
