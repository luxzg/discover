const { test } = require('node:test');
const assert = require('node:assert/strict');
const { mkdtempSync, writeFileSync, readFileSync, mkdirSync, rmSync, symlinkSync, linkSync, copyFileSync, existsSync, readdirSync } = require('node:fs');
const { tmpdir } = require('node:os');
const { join, resolve } = require('node:path');
const { spawnSync } = require('node:child_process');
const root = resolve(__dirname, '../..');

test('real build helper refuses output aliases before following them', t => {
  const dir = mkdtempSync(join(tmpdir(), 'discover-build-alias-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, 'scripts')); mkdirSync(join(dir, 'bin'));
  copyFileSync(join(root, 'scripts/build.sh'), join(dir, 'scripts/build.sh'));
  copyFileSync(join(root, 'scripts/tool-env.sh'), join(dir, 'scripts/tool-env.sh'));
  writeFileSync(join(dir, 'bin/git'), '#!/bin/bash\necho fixture\n', { mode: 0o755 });
  writeFileSync(join(dir, 'bin/go'), '#!/bin/bash\nexit 91\n', { mode: 0o755 });
  const target = join(dir, 'sentinel'); writeFileSync(target, 'untouched');
  symlinkSync(target, join(dir, 'alias'));
  linkSync(target, join(dir, 'hardlink'));
  for (const name of ['alias', 'hardlink']) {
    const r = spawnSync('bash', ['scripts/build.sh', '--output', join(dir, name)], {
      cwd: dir, encoding: 'utf8', env: { ...process.env, PATH: `${dir}/bin:${process.env.PATH}` }
    });
    assert.notEqual(r.status, 0);
    assert.match(r.stderr, /alias|symlink|links/);
    assert.equal(readFileSync(target, 'utf8'), 'untouched');
  }
});

test('SSH arguments are validated before connecting', () => {
  const r = spawnSync('bash', ['scripts/run_remote_update.sh', '-ip', '-oProxyCommand=bad', '-user', 'operator'], { cwd: root, encoding: 'utf8' });
  assert.notEqual(r.status, 0);
  assert.match(r.stderr, /Invalid SSH/);
});

test('backup refuses privileged ownership transfers before creating snapshots', t => {
  const dir = mkdtempSync(join(tmpdir(), 'discover-backup-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  writeFileSync(join(dir, 'id'), '#!/bin/bash\nif [[ "$*" == "-u" ]]; then echo 0; elif [[ "$*" == "-un" ]]; then echo root; else echo 65534; fi\n', { mode: 0o755 });
  writeFileSync(join(dir, 'sqlite3'), '#!/bin/bash\nexit 99\n', { mode: 0o755 });
  writeFileSync(join(dir, 'fixture.db'), 'fixture');
  const r = spawnSync('bash', ['scripts/backup-database.sh', '--database', join(dir, 'fixture.db'), '--backup-dir', join(dir, 'backups'), '--owner', 'nobody'], {
    cwd: root, encoding: 'utf8', env: { ...process.env, PATH: `${dir}:${process.env.PATH}` }
  });
  assert.notEqual(r.status, 0);
  assert.match(r.stderr, /ownership transfers are not supported/);
});

test('wrapper sends trusted local orchestration, not a root command for a service-owned script', t => {
  const dir = mkdtempSync(join(tmpdir(), 'discover-wrapper-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const log = join(dir, 'args');
  writeFileSync(join(dir, 'ssh'), '#!/bin/bash\nprintf "%s\\n" "$@" > "$TEST_LOG"\n', { mode: 0o755 });
  const r = spawnSync('bash', ['scripts/run_remote_update.sh', '-ip', 'example.test', '-user', 'operator','--release','v2.53'], {
    cwd: root, encoding: 'utf8', env: { ...process.env, PATH: `${dir}:${process.env.PATH}`, TEST_LOG: log }
  });
  assert.equal(r.status, 0, r.stderr);
  const args = readFileSync(log, 'utf8');
  assert.match(args, /operator@example.test/);
  assert.match(args, /sudo bash -c/);
  assert.match(args, /discover-deploy --release v2\.53/);
  assert.ok(args.indexOf('pull --ff-only') < args.indexOf('systemctl stop'));
  assert.doesNotMatch(args, /exec bash \/home\/discover/);
});

const rotationCases = ['none-rotation', 'none-tamper', 'none-extra', 'none-invalid-history', 'none-link', 'release-wal'];
for (const failure of ['build', 'backup', 'integrity', 'start', 'wrong-pid', 'private-root', 'unsafe-owner', 'unsafe-mode', 'unsafe-symlink', 'unsafe-dangling', 'unsafe-dotdot', 'unsafe-cr', 'none', 'none-slashes', 'none-nested', 'none-diagnostics', 'none-replaced', 'release-ok', 'release-checksum', ...rotationCases]) {
  test(`deployment ${failure}: ordering and recovery with isolated command doubles`, t => {
    const dir = mkdtempSync(join(tmpdir(), 'discover-deploy-'));
    t.after(() => rmSync(dir, { recursive: true, force: true }));
    const bin = join(dir, 'bin'); const app = join(dir, 'app');
    mkdirSync(bin); mkdirSync(app); mkdirSync(join(app, 'scripts'));
    const log = join(dir, 'log');
    const executable = (path, body) => writeFileSync(path, `#!/bin/bash\n${body}\n`, { mode: 0o755 });
    executable(join(bin, 'id'), 'if [[ $# == 1 ]]; then echo 0; else echo 1001; fi');
    // Only this isolated fixture's metadata is simulated. Real link tests remain.
    executable(join(bin, 'stat'), `case "$2" in
 %a) if [[ "$FAILURE" == unsafe-mode && "\${@: -1}" == "$TEST_DIR" ]]; then echo 777; else echo 755; fi;;
 %u) if [[ "$FAILURE" == unsafe-owner && "\${@: -1}" == "$TEST_DIR" ]]; then echo 1000; else echo 0; fi;;
 *) exec /usr/bin/stat "$@";;
esac`);
    executable(join(bin, 'flock'), 'exit 0');
    executable(join(bin, 'sleep'), 'exit 0');
    executable(join(bin, 'runuser'), `shift 3
case "$1" in
 test) [[ "$FAILURE" != private-root ]]; exit $?;;
 git) echo pull >> "$TEST_LOG"; exit 0;;
 env) echo build >> "$TEST_LOG"; [[ "$FAILURE" != build ]]; exit $?;;
 bash)
   [[ "$2" == -s && "\${@: -1}" == v2.53 ]] || exit 60
   echo download >> "$TEST_LOG"
   if [[ "$FAILURE" == release-checksum ]]; then printf '%064d\\n' 0
   else hash=$(sha256sum discover.next); echo "\${hash%% *}"; fi;;
 *) exec "$@";;
esac`);
    executable(join(bin, 'chown'), 'exit 0');
    const wal = failure === 'release-wal';
    const database = join(app, 'test.db');
    let writer;
    if (wal) {
      const sqlite = process.getBuiltinModule?.('node:sqlite');
      if (!sqlite || spawnSync('sqlite3', ['-version']).error?.code === 'ENOENT') {
        return t.skip('requires node:sqlite and sqlite3 CLI');
      }
      writer = new sqlite.DatabaseSync(database);
      t.after(() => writer.close());
      writer.exec('PRAGMA journal_mode=WAL; CREATE TABLE items(n); INSERT INTO items VALUES(42)');
      assert.ok(existsSync(database + '-wal'));
    } else writeFileSync(database, 'fixture');
    executable(join(bin, 'sqlite3'), wal ? `
if [[ "$*" == *.backup* ]]; then echo backup >> "$TEST_LOG"; fi
PATH=\${PATH#*:}
exec sqlite3 "$@"` : `if [[ "$*" == *quick_check* ]]; then
  if [[ "$FAILURE" == integrity ]]; then echo corrupt; else echo ok; fi
else
  echo backup >> "$TEST_LOG"
  [[ "$FAILURE" != backup ]] || exit 1
  dest=\${!#}
  dest=\${dest#*\\'}
  cp "$APP_DIR/test.db" "\${dest%\\'}"
fi`);
    executable(join(bin, 'journalctl'), '[[ "$FAILURE" != none-diagnostics ]]');
    executable(join(bin, 'ss'), 'if [[ "$FAILURE" == wrong-pid ]]; then echo pid=1234,; else echo pid=123,; fi');
    executable(join(bin, 'systemctl'), `echo "systemctl $*" >> "$TEST_LOG"
if [[ "$1" == show ]]; then echo 123; fi
if [[ "$FAILURE" == none-replaced && "$1" == start ]]; then echo replacement > "$APP_DIR/discover.next"; fi
if [[ "$FAILURE" == none-diagnostics && "$1" == status ]]; then exit 1; fi
if [[ "$FAILURE" == start && "$1" == start && ! -f "$APP_DIR/failed" ]]; then touch "$APP_DIR/failed"; exit 1; fi`);
    executable(join(app, 'discover'), 'echo old');
    executable(join(app, 'discover.next'), 'if [[ "$1" == --database-path ]]; then echo "$APP_DIR/test.db"; else echo new; fi');
    writeFileSync(join(app, 'config.json'), '{}');
    const sentinel = join(app, 'sentinel'); writeFileSync(sentinel, 'untouched');
    // A service-owned stale recovery alias must not redirect recovery writes.
    symlinkSync(sentinel, join(app, 'discover.recovery'));
    if (failure === 'unsafe-symlink') { mkdirSync(join(dir, 'target')); symlinkSync(join(dir, 'target'), join(dir, 'backups')); }
    if (failure === 'unsafe-dangling') symlinkSync(join(dir, 'absent'), join(dir, 'backups'));
    let backupRoot = join(dir, 'backups');
    if (failure === 'unsafe-dotdot') backupRoot = `${dir}/../backups`;
    if (failure === 'unsafe-cr') backupRoot += '\r';
    if (failure === 'none-slashes') backupRoot = `${dir}//backups///`;
    if (failure === 'none-nested') backupRoot = `${dir}/new-parent/backups`;
    if (failure === 'private-root') mkdirSync(backupRoot, {mode:0o700});
    // Isolate both the privileged lock and process identity; shorten timeout.
    const script = readFileSync(join(root, 'scripts/deploy.sh'), 'utf8').replace('/run/lock/discover-deploy.lock', join(dir, 'lock'))
      .replace('/proc/$pid/exe', '"$APP_DIR/discover"').replace('attempt<180', 'attempt<4');
    writeFileSync(join(dir, 'deploy.sh'), script);
    const release = failure.startsWith('release-');
    const args = release ? ['--release','v2.53'] : [];
    const deploy = mode => spawnSync('bash', [join(dir, 'deploy.sh'), ...args], { encoding: 'utf8', env: { ...process.env, APP_DIR: app, BACKUP_ROOT: backupRoot, PATH: `${bin}:${process.env.PATH}`, TEST_DIR: dir, TEST_LOG: log, FAILURE: mode } });
    const r = deploy(failure);
    const events = readFileSync(log, 'utf8');
    if (release) assert.doesNotMatch(events, /pull|build/);
    if (failure === 'build' || failure.startsWith('unsafe-') || failure === 'release-checksum' || failure === 'private-root') {
      if (failure === 'private-root') assert.equal(require('node:fs').statSync(backupRoot).mode & 0o777, 0o700);
      assert.notEqual(r.status, 0); assert.doesNotMatch(events, /systemctl stop/);
      if (failure.startsWith('unsafe-')) assert.match(r.stderr, /backup.*(trusted|symlink|root-owned|invalid)|invalid backup/i);
      if (failure === 'release-checksum') assert.match(r.stderr, /Candidate changed/);
      if (failure === 'unsafe-symlink') assert.deepEqual(require('node:fs').readdirSync(join(dir, 'target')), []);
      if (failure === 'unsafe-owner' || failure === 'unsafe-mode') assert.equal(require('node:fs').existsSync(join(dir, 'backups')), false);
    }
    else {
      assert.ok(events.indexOf(release ? 'download' : 'build') < events.indexOf('systemctl stop'));
      assert.ok(events.indexOf('systemctl stop') < events.indexOf('backup'));
      assert.match(events, /systemctl start/);
      const success = failure.startsWith('none') || failure === 'release-ok' || wal;
      assert.equal(r.status === 0, success, r.stderr);
      assert.equal(existsSync(join(app, 'discover.next')), !success || failure === 'none-replaced', r.stderr);
      if (failure === 'none-replaced') assert.match(readFileSync(join(app,'discover.next'),'utf8'), /replacement/);
      if (failure === 'integrity') assert.match(r.stderr, /integrity check failed/);
      if (failure === 'wrong-pid') assert.match(r.stderr, /readiness check failed/);
      if (failure === 'none-diagnostics') assert.match(r.stderr, /journal display failed/);
      assert.match(readFileSync(join(app, 'discover'), 'utf8'), success ? /echo new/ : /echo old/);
    }
    if (!wal) assert.equal(readFileSync(database, 'utf8'), 'fixture');
    assert.equal(readFileSync(sentinel, 'utf8'), 'untouched');
    if (failure === 'none-nested') assert.equal(require('node:fs').statSync(join(dir, 'new-parent')).mode & 0o777, 0o711);
    if (rotationCases.includes(failure)) {
      const snapshots = () => readdirSync(backupRoot).filter(n => n.startsWith('release-'));
      const first = snapshots()[0];
      const legacy = join(backupRoot,'release-legacy00');
      mkdirSync(legacy);
      writeFileSync(join(legacy,'config.json'),'legacy');
      symlinkSync(legacy,join(backupRoot,'release-symlink0'));
      const again = mode => {
        const before = snapshots();
        copyFileSync(join(app,'discover'),join(app,'discover.next'));
        const result = deploy(mode);
        assert.equal(result.status === 0, mode === 'none', result.stderr);
        const added = snapshots().filter(n => !before.includes(n));
        assert.equal(added.length,1);
        return added[0];
      };
      const second = again('none');
      const failed = again('wrong-pid');
      assert.ok(snapshots().includes(first));
      if (failure === 'none-tamper') writeFileSync(join(backupRoot,second,'data','discover.sqlite3'),'changed');
      if (failure === 'none-extra') writeFileSync(join(backupRoot,first,'.manual'),'preserve');
      if (failure === 'none-link') {
        rmSync(join(backupRoot, first, 'config.json'));
        symlinkSync(join(app, 'config.json'), join(backupRoot, first, 'config.json'));
      }
      if (failure === 'none-invalid-history') {
        const ledger = readdirSync(backupRoot).find(n => n.startsWith('.discover-history-'));
        writeFileSync(join(backupRoot, ledger), '../sentinel ' + '0'.repeat(64));
      }
      const third = again('none');
      assert.equal(snapshots().includes(first),failure !== 'none-rotation' && !wal);
      if (failure === 'none-extra') assert.ok(existsSync(join(backupRoot,first,'discover.previous')));
      if (wal) {
        const data = join(backupRoot, third, 'data');
        assert.deepEqual(readdirSync(data), ['discover.sqlite3']);
        const check = spawnSync('sqlite3', ['-readonly', 'file:discover.sqlite3?immutable=1', 'SELECT n FROM items'], {cwd: data, encoding: 'utf8'});
        assert.equal(check.stdout.trim(), '42', check.stderr);
      }
      if (failure === 'none-rotation' || wal) {
        const fourth = again('none');
        assert.ok(!snapshots().includes(second));
        assert.ok(snapshots().includes(fourth));
      } else assert.ok(snapshots().includes(second));
      for (const n of [failed,third,'release-legacy00','release-symlink0']) assert.ok(snapshots().includes(n),n);
      assert.equal(readFileSync(join(legacy,'config.json'),'utf8'),'legacy');
    }
  });
}
