const { test } = require('node:test');
const assert = require('node:assert/strict');
const { copyFileSync, existsSync, mkdtempSync, mkdirSync, writeFileSync, rmSync, symlinkSync } = require('node:fs');
const { createHash } = require('node:crypto');
const { tmpdir } = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const root = path.resolve(__dirname, '../..');

test('SearXNG inventory uses read-only commands and does not read settings', () => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-searx-inventory-'));
  try {
    mkdirSync(path.join(dir, 'bin'));
    mkdirSync(path.join(dir, 'searx-venv', 'bin'), {recursive:true});
    writeFileSync(path.join(dir, 'searx-settings.yml'), 'DO_NOT_DISCLOSE_SECRET');
    for (const [name,body] of Object.entries({
      id: '[ "$1" = "-u" ] && echo 1000\n[ "$1" = "-un" ] && echo searxng\nexit 0',
      systemctl: 'case "$*" in *--value*) echo searxng;; *show*) echo User=searxng;; *) exit 42;; esac',
      git: 'case "$*" in *" log "*) case "$*" in *--no-pager*log.showSignature=false*) echo "abcdef 2026-02-14";; *) exit 44;; esac;; *" status "*) exit 0;; *) exit 43;; esac',
    })) writeFileSync(path.join(dir,'bin',name), `#!/bin/sh\n${body}\n`, {mode:0o755});
    writeFileSync(path.join(dir,'searx-venv','bin','python'), '#!/bin/sh\necho synthetic-python\n', {mode:0o755});
    const r=spawnSync('bash',['scripts/searxng-inspect.sh','--home',dir], {cwd:root,env:{...process.env,PATH:`${dir}/bin:${process.env.PATH}`},encoding:'utf8'});
    assert.equal(r.status,0,r.stderr);
    assert.match(r.stdout,/abcdef 2026-02-14/);
    assert.doesNotMatch(r.stdout,/DO_NOT_DISCLOSE_SECRET/);
    assert.match(r.stdout,/no service, source, packages or settings changed/);
  } finally { rmSync(dir,{recursive:true,force:true}); }
});

test('tool helper preserves operator PATH over fallback installations', () => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-tools-'));
  try {
    mkdirSync(path.join(dir, 'bin'));
    writeFileSync(path.join(dir, 'bin/go'), '#!/bin/sh\necho selected-compiler\n', { mode: 0o755 });
    const r = spawnSync('bash', ['-c', 'source scripts/tool-env.sh\ngo version'], {
      cwd: root, env: { ...process.env, PATH: `${dir}/bin:${process.env.PATH}`, HOME: dir }, encoding: 'utf8',
    });
    assert.equal(r.status, 0, r.stderr);
    assert.equal(r.stdout.trim(), 'selected-compiler');
  } finally { rmSync(dir, { recursive: true, force: true }); }
});

test('tool helper prefers newest installed stable shared SDK over older PATH compiler', t => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-shared-sdk-'));
  t.after(() => rmSync(dir,{recursive:true,force:true}));
  for (const version of ['go1.26.9', 'go1.26.10', 'go1.27.1', 'go1.99rc1']) {
    const bin = path.join(dir, 'sdk', version, 'bin'); mkdirSync(bin, {recursive:true});
    writeFileSync(path.join(bin, 'go'), `#!/bin/sh\necho ${version}\n`, {mode:0o755});
  }
  const bin = path.join(dir, 'bin'); mkdirSync(bin);
  writeFileSync(path.join(bin, 'go'), '#!/bin/sh\necho old-path-compiler\n', {mode:0o755});
  const r = spawnSync('bash', ['-c', 'source scripts/tool-env.sh\ngo version\nprintf "%s" "$GOTOOLCHAIN"'], {cwd:root, encoding:'utf8', env:{...process.env, HOME:dir, PATH:`${bin}:${process.env.PATH}`}});
  assert.equal(r.status,0,r.stderr);
  assert.equal(r.stdout.trim(),'go1.27.1\nlocal');
  rmSync(path.join(dir,'sdk/go1.27.1'),{recursive:true,force:true});
  const patch = spawnSync('bash', ['-c', 'source scripts/tool-env.sh\ngo version'], {cwd:root, encoding:'utf8', env:{...process.env, HOME:dir, PATH:`${bin}:${process.env.PATH}`}});
  assert.equal(patch.status,0,patch.stderr);
  assert.equal(patch.stdout.trim(),'go1.26.10');
});

test('tool helper selects stable Node and npm together, ignoring prereleases and partial SDKs', t => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-node-sdk-'));
  t.after(() => rmSync(dir, {recursive:true, force:true}));
  const fallback = path.join(dir,'bin');
  mkdirSync(fallback);
  const stub = (bin, name, label) => writeFileSync(path.join(bin,name),
    `#!/bin/sh\necho ${label}\n`, {mode:0o755});
  for (const name of ['node', 'npm']) stub(fallback,name,`path-${name}`);
  const installed = [];
  for (const version of ['node-v20.0.0','node-v26.9.9','node-v26.14.0','node-v27.0.0-rc.1','node-v28.0.0']) {
    const bin = path.join(dir,'sdk',version,'bin');
    mkdirSync(bin,{recursive:true});
    stub(bin,'node',version);
    if (version !== 'node-v28.0.0') stub(bin,'npm',`npm-from-${version}`);
    if (version.startsWith('node-v26')) installed.push(bin);
  }
  const run = () => spawnSync('bash',['-c','source scripts/tool-env.sh\nnode --version\nnpm --version'],{
    cwd:root, encoding:'utf8', env:{...process.env,HOME:dir,PATH:`${fallback}:${installed[1]}:${process.env.PATH}`},
  });
  let r = run();
  assert.equal(r.status,0,r.stderr);
  assert.equal(r.stdout.trim(),'node-v26.14.0\nnpm-from-node-v26.14.0');
  for (const bin of installed) rmSync(bin,{recursive:true,force:true});
  r = run();
  assert.equal(r.status,0,r.stderr);
  assert.equal(r.stdout.trim(),'path-node\npath-npm');
});

for (const owner of ['root', 'uidzeroalias']) {
  test(`SearXNG inventory rejects UID zero owner ${owner} before application execution`, t => {
    const dir = mkdtempSync(path.join(tmpdir(), 'discover-root-inspect-'));
    t.after(() => rmSync(dir, {recursive:true, force:true}));
    for (const [name, body] of Object.entries({
      id: 'echo 0', systemctl: `echo ${owner}`,
      runuser: 'echo APPLICATION_EXECUTED; exit 0'
    })) writeFileSync(path.join(dir, name), `#!/bin/sh\n${body}\n`, {mode:0o755});
    const r = spawnSync('bash', ['scripts/searxng-inspect.sh'], {cwd:root, encoding:'utf8', env:{...process.env, PATH:`${dir}:${process.env.PATH}`}});
    assert.notEqual(r.status, 0);
    assert.match(r.stderr, /non-root|UID zero/);
    assert.doesNotMatch(r.stdout, /APPLICATION_EXECUTED/);
  });
}

test('security scanner failure is not reported as a successful scan', () => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-scan-'));
  try {
    for (const [name, body] of Object.entries({ go: 'exit 0', scanner: '[ "$1" = "-version" ] && exit 0\nexit 23', npm: 'exit 0' })) {
      writeFileSync(path.join(dir, name), `#!/bin/sh\n${body}\n`, { mode: 0o755 });
    }
    const r = spawnSync('bash', ['scripts/security-check.sh'], {
      cwd: root, env: { ...process.env, HOME:dir, PATH: `${dir}:${process.env.PATH}`, GOVULNCHECK: path.join(dir, 'scanner') }, encoding: 'utf8',
    });
    assert.equal(r.status, 23, r.stderr);
  } finally { rmSync(dir, { recursive: true, force: true }); }
});

test('release scan verifies fixed assets and scans both with the selected SDK scanner', t => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-release-scan-'));
  t.after(() => rmSync(dir, {recursive:true, force:true}));
  const release = path.join(dir,'dist/v9.12');
  mkdirSync(release,{recursive:true});
  mkdirSync(path.join(dir,'scripts'));
  for (const script of ['security-check.sh','tool-env.sh']) {
    copyFileSync(path.join(root,'scripts',script),path.join(dir,'scripts',script));
  }
  const stub = (name, body) => {
    const file = path.join(dir,'sdk',name);
    mkdirSync(path.dirname(file),{recursive:true});
    writeFileSync(file, '#!/bin/sh\n' + body + '\n', {mode:0o755});
  };
  stub('go1.27.5/bin/go','echo go1.27.5');
  stub('govulncheck/bin/govulncheck','echo legacy; exit 42');
  stub('go-tools/go1.27.5/govulncheck',`echo "matched $*"
case "$*" in *amd64) exit 3;; esac`);
  const assets = ['discover-linux-amd64','discover-linux-arm64'];
  const sums = assets.map(name => {
    writeFileSync(path.join(release,name),name);
    return createHash('sha256').update(name).digest('hex') + '  ' + name + '\n';
  });
  writeFileSync(path.join(release,'SHA256SUMS'),sums.join(''));
  const run = (tag, override='') => spawnSync('bash',['scripts/security-check.sh','--release',tag],{
    cwd:dir, encoding:'utf8', env:{...process.env,HOME:dir,GOVULNCHECK:override},
  });
  assert.equal(run('../v9.12').status,2);
  let r = run('v9.12');
  assert.equal(r.status,3,r.stderr);
  for (const asset of assets) assert.ok(r.stdout.includes('matched -mode binary -show verbose ./' + asset));
  const legacy = path.join(dir,'sdk/govulncheck/bin/govulncheck');
  assert.equal(run('v9.12',legacy).status,42);
  rmSync(path.join(dir,'sdk/go-tools/go1.27.5/govulncheck'));
  assert.equal(run('v9.12').status,42);
  writeFileSync(path.join(release,assets[1]),'altered');
  r = run('v9.12');
  assert.notEqual(r.status,0);
  assert.doesNotMatch(r.stdout,/legacy/);
  rmSync(path.join(release,assets[1]));
  symlinkSync(assets[0],path.join(release,assets[1]));
  assert.match(run('v9.12').stderr,/symlink/);
});

test('npm-only audits both lockfiles without requiring a Go scanner', t => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-npm-audit-'));
  t.after(() => rmSync(dir, {recursive:true, force:true}));
  const moduleDir = path.join(dir,'node_modules','playwright');
  mkdirSync(moduleDir,{recursive:true});
  writeFileSync(path.join(dir,'package-lock.json'),'{}');
  writeFileSync(path.join(dir,'npm'),'#!/bin/sh\nprintf "%s\\n" "$*"\n',{mode:0o755});
  const r = spawnSync('bash',['scripts/security-check.sh','--npm-only'],{
    cwd:root, encoding:'utf8', env:{...process.env,HOME:dir,PATH:`${dir}:${process.env.PATH}`,
      GOVULNCHECK:path.join(dir,'nonexistent-scan'),PLAYWRIGHT_MODULE:moduleDir},
  });
  assert.equal(r.status,0,r.stderr);
  assert.ok(r.stdout.split('\n').includes('audit --include=dev'));
  assert.ok(r.stdout.split('\n').includes(`--prefix ${dir} audit --include=dev`));
  assert.doesNotMatch(r.stdout,/Go source reachability/);
});

test('shared scanner installer previews without writing and rejects symlink targets', t => {
  const dir = mkdtempSync(path.join(tmpdir(), 'discover-scanner-sdk-'));
  t.after(() => rmSync(dir,{recursive:true,force:true}));
  const bin = path.join(dir,'sdk','go1.27.4','bin');
  mkdirSync(bin,{recursive:true});
  writeFileSync(path.join(bin,'go'),'#!/bin/sh\n[ "$1" = version ] || exit 47\necho fixture-go\n',{mode:0o755});
  const run = args => spawnSync('./scripts/install-govulncheck.sh',args,{
    cwd:root, encoding:'utf8', env:{...process.env,HOME:dir},
  });
  let r = run([]);
  assert.equal(r.status,0,r.stderr);
  assert.match(r.stdout,/Plan only:.*govulncheck/);
  const target = path.join(dir,'sdk','govulncheck');
  assert.equal(existsSync(target),false);
  symlinkSync(bin,target);
  r = run(['--install']);
  assert.equal(r.status,1);
  assert.match(r.stderr,/Refusing symlink target/);
});

for (const [label, output, expected] of [
  ['available update', '{"example":{"current":"1.0.0","latest":"2.0.0"}}', 0],
  ['registry error', '{"error":{"code":"ENETUNREACH"}}', 1],
  ['empty failed response', '{}', 1],
]) {
  test(`tooling report distinguishes ${label} from a clean query`, () => {
    const dir = mkdtempSync(path.join(tmpdir(), 'discover-report-'));
    try {
      for (const [name, body] of Object.entries({
        go: 'exit 0', curl: 'echo "[]"',
        npm: `[ "$1" = "--version" ] && exit 0\nprintf '%s' '${output}'\nexit 1`,
      })) {
        writeFileSync(path.join(dir, name), `#!/bin/sh\n${body}\n`, { mode: 0o755 });
      }
      const r = spawnSync('bash', ['scripts/tooling-report.sh', '--online'], {
        cwd: root, env: { ...process.env, HOME:dir, PATH: `${dir}:${process.env.PATH}` }, encoding: 'utf8',
      });
      assert.equal(r.status, expected, r.stderr);
    } finally { rmSync(dir, { recursive: true, force: true }); }
  });
}
