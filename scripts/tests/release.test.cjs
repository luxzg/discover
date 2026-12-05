const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const { createHash } = require('node:crypto');
const { tmpdir } = require('node:os');
const { join, resolve } = require('node:path');
const { spawnSync } = require('node:child_process');
const root = resolve(__dirname, '../..');

function fixture(t) {
  const dir = fs.mkdtempSync(join(tmpdir(), 'discover-release-fixture-'));
  t.after(() => fs.rmSync(dir, {recursive:true, force:true}));
  const bin = join(dir,'bin');
  fs.mkdirSync(bin);
  const stub = (name, body) => fs.writeFileSync(join(bin,name), `#!/bin/bash\n${body}\n`, {mode:0o755});
  stub('id', 'echo "${TEST_UID:-1234}"');
  stub('uname', 'if [[ "$1" == -s ]]; then echo Linux; else echo "${TEST_ARCH:-x86_64}"; fi');
  stub('curl', `while [[ $# -gt 1 ]]; do
    if [[ "$1" == --output ]]; then out=$2; shift; fi
    shift
  done
  printf '%s\\n' "$1" >> requests
  case "$1" in
    https://github.com/luxzg/discover/releases/download/v2.53/SHA256SUMS) cp manifest "$out" ;;
    https://github.com/luxzg/discover/releases/download/v2.53/discover-linux-*) cp payload "$out" ;;
    *) exit 91 ;;
  esac`);
  const payload = '#!/bin/sh\necho "v2.53 (commit=0123456789, built=fixture)"\n';
  fs.writeFileSync(join(dir,'payload'),payload);
  const digest = createHash('sha256').update(payload).digest('hex');
  fs.writeFileSync(join(dir,'manifest'),`${digest}  discover-linux-amd64\n${digest}  discover-linux-arm64\n`);
  fs.writeFileSync(join(dir,'config.json'),'unchanged');
  return {
    dir, digest,
    run: (args, env = {}) => spawnSync('bash',[join(root,'install.sh'),...args],{
      cwd:dir, encoding:'utf8', env:{...process.env,PATH:`${bin}:${process.env.PATH}`,...env},
    }),
  };
}

test('release installer selects ARM64, refuses to clobber and stages without activating', t => {
  const f = fixture(t);
  let r = f.run(['v2.53'], {TEST_ARCH:'aarch64'});
  assert.equal(r.status,0,r.stderr);
  assert.match(fs.readFileSync(join(f.dir,'requests'),'utf8'), /discover-linux-arm64/);
  r = f.run(['v2.53']);
  assert.notEqual(r.status,0);
  assert.match(r.stderr,/already exists/);
  r = f.run(['--stage','v2.53']);
  assert.equal(r.status,0,r.stderr);
  assert.equal(r.stdout.trim(),f.digest);
  assert.equal(fs.readFileSync(join(f.dir,'discover'),'utf8'),fs.readFileSync(join(f.dir,'discover.next'),'utf8'));
  assert.equal(fs.readFileSync(join(f.dir,'config.json'),'utf8'),'unchanged');
});

for (const [label, args, env, message] of [
  ['root', ['v2.53'], {TEST_UID:'0'}, /unprivileged/],
  ['bad tag', ['v2.53/other'], {}, /Usage/],
  ['unsupported architecture', ['v2.53'], {TEST_ARCH:'riscv64'}, /ARM64/],
]) {
  test(`release installer rejects ${label} before downloading`, t => {
    const f = fixture(t);
    const r = f.run(args,env);
    assert.notEqual(r.status,0);
    assert.match(r.stderr,message);
    assert.equal(fs.existsSync(join(f.dir,'requests')),false);
  });
}

test('checksum mismatch preserves existing staged asset and cleans temp files', t => {
  const f = fixture(t);
  fs.writeFileSync(join(f.dir,'payload'),'wrong bytes');
  fs.writeFileSync(join(f.dir,'discover.next'),'old candidate');
  const r = f.run(['--stage','v2.53']);
  assert.notEqual(r.status,0);
  assert.match(r.stderr,/checksum does not match/);
  assert.equal(fs.readFileSync(join(f.dir,'discover.next'),'utf8'),'old candidate');
  assert.ok(!fs.readdirSync(f.dir).some(name => name.startsWith('.discover-download.')));
});
