#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OCTARQ_REPO="$(cd "$SCRIPT_DIR/.." && pwd)"
PARENT_DIR="$(cd "$OCTARQ_REPO/.." && pwd)"
OCTARQ_PRO_REPO="${OCTARQ_PRO_REPO:-$PARENT_DIR/octarq-pro}"
OCTARQ_PLUGINS_REPO="${OCTARQ_PLUGINS_REPO:-$PARENT_DIR/octarq-plugins}"

OLD_CORE_REF="${OLD_CORE_REF:-v0.8.0}"
OLD_PRO_REF="${OLD_PRO_REF:-v0.10.2}"
SCHEMA_V1_REF="${SCHEMA_V1_REF:-22da1b08f0b89bb27c0438de1ed832857c1a79d2}"
NEW_PRO_REF="${NEW_PRO_REF:-origin/main}"
SKIP_FETCH="${P07_SKIP_FETCH:-0}"

WORK_DIR="${P07_WORK_DIR:-$(mktemp -d "${TMPDIR:-/tmp}/octarq-p07-verify.XXXXXX")}"
KEEP="${P07_KEEP:-0}"
BIN_DIR="${P07_BIN_CACHE:-$WORK_DIR/bin}"
SRC_DIR="$WORK_DIR/src"
LOG_DIR="$WORK_DIR/logs"

TEST_SECRET_KEY="p07-verify-secret-key-0123456789abcdef0123456789abcdef"
TEST_ADMIN_EMAIL="admin@example.com"
TEST_ADMIN_PASSWORD="p07-verify-admin-password"
LINK_TARGET="https://example.com/p07-upgrade-target"

EXPECTED_BACKUP_LOG="pre-migration backup written"
EXPECTED_UPGRADE_WARNING="schema upgrade applied. Do not start the previous release on this database. Restore the backup to roll back."
EXPECTED_SCHEMA_NEWER="the database was migrated by a newer octarq release; start that release again, or restore the backup taken before the upgrade"

SERVER_PID=""

cleanup() {
  stop_server
  if [ "$KEEP" = "1" ]; then
    echo "kept work dir: $WORK_DIR"
  else
    rm -rf "$WORK_DIR"
  fi
}
trap cleanup EXIT

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

pass() {
  echo "PASS: $*"
}

fetch_origin() {
  local repo="$1"
  if [ "$SKIP_FETCH" = "1" ]; then
    return 0
  fi
  git -C "$repo" fetch --tags origin || fail "git fetch origin failed in $repo"
}

schema_version_at_ref() {
  local ref="$1" value
  value="$(git -C "$OCTARQ_REPO" show "$ref:server/internal/db/schema_version.go" 2>/dev/null | sed -n 's/^const SchemaVersion int64 = \([0-9][0-9]*\).*/\1/p')" || true
  case "$value" in
    ''|*[!0-9]*) return 1 ;;
  esac
  printf '%s\n' "$value"
}

rev_of() {
  local repo="$1" ref="$2" sha
  sha="$(git -C "$repo" rev-parse --verify "${ref}^{commit}" 2>/dev/null)" || fail "cannot resolve ref '$ref' in $repo"
  printf '%s\n' "$sha"
}

extract_ref() {
  local repo="$1" ref="$2" dest="$3"
  rm -rf "$dest"
  mkdir -p "$dest"
  git -C "$repo" archive "$ref" | tar -x -C "$dest"
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

sha256_stdin() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum | awk '{print $1}'
  else
    shasum -a 256 | awk '{print $1}'
  fi
}

pro_gomod_hash() {
  local sha="$1"
  git -C "$OCTARQ_PRO_REPO" show "$sha:go.mod" | sha256_stdin
}

pro_core_version_at() {
  local sha="$1"
  git -C "$OCTARQ_PRO_REPO" show "$sha:go.mod" | awk '
    { sub(/\r$/, "") }
    /^[ \t]*require[ \t]*\(/ { in_req = 1; next }
    in_req && /^[ \t]*\)/ { in_req = 0; next }
    $1 == "require" && $2 == "github.com/octarq-org/octarq/server" { print $3; exit }
    in_req && $1 == "github.com/octarq-org/octarq/server" { print $2; exit }
  '
}

free_port() {
  python3 -c 'import socket
s = socket.socket()
s.bind(("127.0.0.1", 0))
print(s.getsockname()[1])
s.close()'
}

bin_path() {
  local name="$1" sha="$2"
  if [ "$name" = "new-pro" ]; then
    local gomod_hash
    gomod_hash="$(pro_gomod_hash "$sha")"
    printf '%s/%s-%s-%s\n' "$BIN_DIR" "$name" "$sha" "${gomod_hash:0:12}"
    return 0
  fi
  printf '%s/%s-%s\n' "$BIN_DIR" "$name" "$sha"
}

build_binary() {
  local name="$1" sha="$2" out expected_core cached_core
  out="$(bin_path "$name" "$sha")"
  if [ -x "$out" ]; then
    if [ "$name" != "new-pro" ]; then
      return 0
    fi
    if [ -f "$out.core" ]; then
      expected_core="$(pro_core_version_at "$sha")"
      cached_core="$(cat "$out.core")"
      if [ -n "$expected_core" ] && [ "$cached_core" = "$expected_core" ]; then
        return 0
      fi
    fi
  fi
  rm -f "$out.core"
  mkdir -p "$BIN_DIR" "$SRC_DIR" "$LOG_DIR"
  echo "building $name ($sha)"
  case "$name" in
    old-core)
      extract_ref "$OCTARQ_REPO" "$sha" "$SRC_DIR/old-core"
      ( cd "$SRC_DIR/old-core/server" && CGO_ENABLED=0 go build -o "$out" . )
      ;;
    schema-v1)
      extract_ref "$OCTARQ_REPO" "$sha" "$SRC_DIR/schema-v1"
      ( cd "$SRC_DIR/schema-v1/server" && CGO_ENABLED=0 go build -o "$out" . )
      ;;
    old-pro)
      extract_ref "$OCTARQ_PRO_REPO" "$sha" "$SRC_DIR/old-pro"
      ( cd "$SRC_DIR/old-pro" && GOWORK=off CGO_ENABLED=0 go build -o "$out" ./cmd/octarq-pro )
      ;;
    new-pro)
      echo "release combination: octarq-pro=$sha with plugin tags and core pinned by octarq-pro/go.mod"
      rm -rf "$SRC_DIR/new"
      mkdir -p "$SRC_DIR/new/octarq-plugins"
      extract_ref "$OCTARQ_PRO_REPO" "$sha" "$SRC_DIR/new/octarq-pro"
      (
        cd "$SRC_DIR/new/octarq-pro"
        rm -f go.work go.work.sum
        local plugin_args=()
        local mod ver pkg tag
        while read -r mod ver; do
          pkg="${mod##*/}"
          tag="${pkg}/${ver}"
          git -C "$OCTARQ_PLUGINS_REPO" rev-parse --verify "${tag}^{commit}" >/dev/null 2>&1 || fail "pinned plugin tag '$tag' not found in $OCTARQ_PLUGINS_REPO"
          git -C "$OCTARQ_PLUGINS_REPO" archive "$tag" "$pkg" | tar -x -C "$SRC_DIR/new/octarq-plugins"
          plugin_args+=("-replace" "${mod}=../octarq-plugins/${pkg}")
        done < <(awk '
          { sub(/\r$/, "") }
          /^[ \t]*require[ \t]*\(/ { in_req = 1; next }
          in_req && /^[ \t]*\)/ { in_req = 0; next }
          $1 == "require" && $2 ~ /^github\.com\/octarq-org\/octarq-plugins\// { print $2, $3; next }
          in_req && $1 ~ /^github\.com\/octarq-org\/octarq-plugins\// { print $1, $2; next }
        ' go.mod)
        if [ "${#plugin_args[@]}" -gt 0 ]; then
          GOWORK=off go mod edit "${plugin_args[@]}"
        fi
        GOWORK=off CGO_ENABLED=0 go build -mod=mod -o "$out" ./cmd/octarq-pro
        GOWORK=off go list -m -f '{{.Version}}' github.com/octarq-org/octarq/server > "$out.core"
      )
      ;;
    *)
      fail "unknown binary $name"
      ;;
  esac
}

start_server() {
  local bin="$1" log="$2" dir="$3" port="$4"
  OCTARQ_LISTEN="127.0.0.1:$port" \
  OCTARQ_DB_DSN="$dir/octarq.db" \
  OCTARQ_STORAGE_DIR="$dir/storage" \
  OCTARQ_SECRET_KEY="$TEST_SECRET_KEY" \
  OCTARQ_ADMIN_USER="$TEST_ADMIN_EMAIL" \
  OCTARQ_ADMIN_PASSWORD="$TEST_ADMIN_PASSWORD" \
  "$bin" >"$log" 2>&1 &
  SERVER_PID=$!
  local i
  for i in $(seq 1 200); do
    if curl -fsS -o /dev/null "http://127.0.0.1:$port/api/auth/config" 2>/dev/null; then
      return 0
    fi
    if ! kill -0 "$SERVER_PID" 2>/dev/null; then
      echo "server exited before becoming ready: $bin" >&2
      tail -n 20 "$log" >&2 || true
      SERVER_PID=""
      return 1
    fi
    sleep 0.2
  done
  echo "server did not become ready: $bin" >&2
  return 1
}

stop_server() {
  if [ -n "${SERVER_PID:-}" ] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill -TERM "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  SERVER_PID=""
}

login_and_create_link() {
  local dir="$1" port="$2" jar="$dir/cookies.txt" csrf
  curl -fsS -c "$jar" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$TEST_ADMIN_EMAIL\",\"password\":\"$TEST_ADMIN_PASSWORD\"}" \
    "http://127.0.0.1:$port/api/auth/login" > "$dir/login.json"
  csrf="$(awk '$6 == "octarq_csrf" { print $7 }' "$jar")"
  [ -n "$csrf" ] || fail "login did not set the octarq_csrf cookie"
  curl -fsS -b "$jar" -H "X-CSRF-Token: $csrf" -H 'Content-Type: application/json' \
    -d "{\"url\":\"$LINK_TARGET\"}" \
    "http://127.0.0.1:$port/api/links/quick" > "$dir/link.json"
  python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))["slug"])' "$dir/link.json"
}

assert_redirect() {
  local url="$1" label="$2" out code location
  out="$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "$url")"
  code="${out%% *}"
  location="${out#* }"
  [ "$code" = "302" ] || fail "$label: expected redirect 302, got $code"
  [ "$location" = "$LINK_TARGET" ] || fail "$label: expected Location $LINK_TARGET, got $location"
  pass "$label: 302 -> $location"
}

checkpoint_db() {
  command -v sqlite3 >/dev/null 2>&1 || fail "sqlite3 CLI is required for WAL checkpoint"
  sqlite3 "$1/octarq.db" "PRAGMA wal_checkpoint(TRUNCATE);" >/dev/null || fail "WAL checkpoint failed on $1/octarq.db"
}

run_schema_v1_refusal() {
  local dir="$1" port="$2" before log="$LOG_DIR/schema-v1.log" code after
  before="$(sha256_of "$dir/octarq.db")"
  set +e
  OCTARQ_LISTEN="127.0.0.1:$port" \
  OCTARQ_DB_DSN="$dir/octarq.db" \
  OCTARQ_STORAGE_DIR="$dir/storage" \
  OCTARQ_SECRET_KEY="$TEST_SECRET_KEY" \
  OCTARQ_ADMIN_USER="$TEST_ADMIN_EMAIL" \
  OCTARQ_ADMIN_PASSWORD="$TEST_ADMIN_PASSWORD" \
  "$(bin_path schema-v1 "$SCHEMA_V1_SHA")" >"$log" 2>&1
  code=$?
  set -e
  [ "$code" -ne 0 ] || fail "schema-v1 binary exited 0 on the version $SCHEMA_VERSION database"
  pass "schema-v1 binary refused the version $SCHEMA_VERSION database (exit $code)"
  grep -q "$EXPECTED_SCHEMA_NEWER" "$log" || fail "refusal output is missing the schema-newer message"
  grep -q "$EXPECTED_VERSION_PAIR" "$log" || fail "refusal output is missing the version pair"
  pass "refusal output quotes the schema-newer message and the version pair"
  after="$(sha256_of "$dir/octarq.db")"
  [ "$before" = "$after" ] || fail "octarq.db changed across the refused start ($before -> $after)"
  pass "octarq.db sha256 unchanged across the refused start: $before"
}

run_core_upgrade() {
  local dir="$WORK_DIR/run-core" port slug backup version
  mkdir -p "$dir"
  port="$(free_port)"

  start_server "$(bin_path old-core "$OLD_CORE_SHA")" "$LOG_DIR/old-core.log" "$dir" "$port" || fail "v0.8.0 did not start on an empty data directory"
  slug="$(login_and_create_link "$dir" "$port")"
  assert_redirect "http://127.0.0.1:$port/$slug" "v0.8.0 serves the short link before the upgrade"
  stop_server

  start_server "$(bin_path new-pro "$NEW_PRO_SHA")" "$LOG_DIR/new-pro.log" "$dir" "$port" || fail "current release did not start on the v0.8.0 data directory"
  grep -q "$EXPECTED_BACKUP_LOG" "$LOG_DIR/new-pro.log" || fail "log is missing: $EXPECTED_BACKUP_LOG"
  pass "log contains: $EXPECTED_BACKUP_LOG"
  grep -q "$EXPECTED_UPGRADE_WARNING" "$LOG_DIR/new-pro.log" || fail "log is missing: $EXPECTED_UPGRADE_WARNING"
  pass "log contains: $EXPECTED_UPGRADE_WARNING"
  backup="$(find "$dir/backups" -maxdepth 1 -name 'octarq-premigrate-*.db' -print 2>/dev/null | sort | head -n 1)"
  [ -n "$backup" ] && [ -s "$backup" ] || fail "pre-migration backup is missing in $dir/backups"
  pass "pre-migration backup exists: $backup"
  assert_redirect "http://127.0.0.1:$port/$slug" "short link resolves after the upgrade"
  stop_server

  checkpoint_db "$dir"
  version="$(sqlite3 "$dir/octarq.db" "SELECT MAX(version) FROM schema_migrations;")"
  [ "$version" = "$SCHEMA_VERSION" ] || fail "expected schema version $SCHEMA_VERSION after the upgrade, got $version"
  pass "schema_migrations records version $version"

  run_schema_v1_refusal "$dir" "$port"

  cp "$backup" "$dir/octarq.db"
  rm -f "$dir/octarq.db-wal" "$dir/octarq.db-shm"
  start_server "$(bin_path old-core "$OLD_CORE_SHA")" "$LOG_DIR/old-core-restored.log" "$dir" "$port" || fail "v0.8.0 did not start after restoring the backup"
  assert_redirect "http://127.0.0.1:$port/$slug" "short link resolves after restoring the pre-migration backup on v0.8.0"
  stop_server
}

run_pro_baseline() {
  local dir="$WORK_DIR/run-pro" port slug version
  mkdir -p "$dir"
  port="$(free_port)"

  start_server "$(bin_path old-pro "$OLD_PRO_SHA")" "$LOG_DIR/old-pro.log" "$dir" "$port" || fail "octarq-pro v0.10.2 did not start on an empty data directory"
  slug="$(login_and_create_link "$dir" "$port")"
  assert_redirect "http://127.0.0.1:$port/$slug" "octarq-pro v0.10.2 serves the short link before the upgrade"
  stop_server

  checkpoint_db "$dir"
  version="$(sqlite3 "$dir/octarq.db" "SELECT MAX(version) FROM schema_migrations;")"
  [ "$version" = "$SCHEMA_VERSION" ] || fail "octarq-pro $OLD_PRO_REF records schema version $version, but the current release expects $SCHEMA_VERSION; the baseline path needs an already current database"
  pass "octarq-pro $OLD_PRO_REF already records schema version $version"

  start_server "$(bin_path new-pro "$NEW_PRO_SHA")" "$LOG_DIR/new-pro-on-pro.log" "$dir" "$port" || fail "current release did not start on the v0.10.2 data directory"
  assert_redirect "http://127.0.0.1:$port/$slug" "short link resolves after starting the current release on the v0.10.2 data directory"
  if grep -q "$EXPECTED_BACKUP_LOG" "$LOG_DIR/new-pro-on-pro.log"; then
    fail "unexpected pre-migration backup on an already current schema"
  fi
  if [ -d "$dir/backups" ]; then
    fail "unexpected backups directory for an already current schema"
  fi
  pass "no pre-migration backup written (schema version already current, no plugin migration pending)"
  stop_server
  echo "NOTE: octarq-pro $OLD_PRO_REF and the current release both record schema version $SCHEMA_VERSION, and no plugin declares Migrations(), so ApplyPluginMigrations has nothing to apply on this path."
}

fetch_origin "$OCTARQ_REPO"
fetch_origin "$OCTARQ_PRO_REPO"
fetch_origin "$OCTARQ_PLUGINS_REPO"

OLD_CORE_SHA="$(rev_of "$OCTARQ_REPO" "$OLD_CORE_REF")"
SCHEMA_V1_SHA="$(rev_of "$OCTARQ_REPO" "$SCHEMA_V1_REF")"
OLD_PRO_SHA="$(rev_of "$OCTARQ_PRO_REPO" "$OLD_PRO_REF")"
NEW_PRO_SHA="$(rev_of "$OCTARQ_PRO_REPO" "$NEW_PRO_REF")"

mkdir -p "$LOG_DIR"
build_binary old-core "$OLD_CORE_SHA"
build_binary schema-v1 "$SCHEMA_V1_SHA"
build_binary old-pro "$OLD_PRO_SHA"
build_binary new-pro "$NEW_PRO_SHA"

CORE_VERSION="$(cat "$(bin_path new-pro "$NEW_PRO_SHA").core")"
CORE_REF="$CORE_VERSION"
if [[ "$CORE_VERSION" =~ -([0-9a-f]{12})$ ]]; then
  CORE_REF="${BASH_REMATCH[1]}"
fi
NEW_CORE_SHA="$(rev_of "$OCTARQ_REPO" "$CORE_REF")"

SCHEMA_VERSION="$(schema_version_at_ref "$NEW_CORE_SHA")" || fail "cannot read SchemaVersion from server/internal/db/schema_version.go at $NEW_CORE_SHA"
SCHEMA_V1_VERSION="$(schema_version_at_ref "$SCHEMA_V1_SHA")" || fail "cannot read SchemaVersion from server/internal/db/schema_version.go at $SCHEMA_V1_SHA"
[ "$SCHEMA_V1_VERSION" -lt "$SCHEMA_VERSION" ] || fail "the schema-v1 fixture at $SCHEMA_V1_SHA records schema version $SCHEMA_V1_VERSION and cannot be refused by a binary at $SCHEMA_VERSION; update SCHEMA_V1_REF to an older reference"
EXPECTED_VERSION_PAIR="database version $SCHEMA_VERSION, this binary version $SCHEMA_V1_VERSION"

echo "pins: old-core=$OLD_CORE_SHA old-pro=$OLD_PRO_SHA schema-v1=$SCHEMA_V1_SHA new-core=$NEW_CORE_SHA ($CORE_VERSION) new-pro=$NEW_PRO_SHA"

echo "== core v0.8.0 data directory (release combination: new-pro pinned by go.mod) =="
run_core_upgrade
echo "== octarq-pro v0.10.2 data directory (release combination: new-pro pinned by go.mod) =="
run_pro_baseline
echo "octarq upgrade verification passed"
