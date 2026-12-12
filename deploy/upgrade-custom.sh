#!/usr/bin/env bash
set -euo pipefail

# One-click upgrade script for custom Sub2API builds (e.g. migrating from 2026.x.x to 1.x.x).
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash -s -- --version 1.0.1
#   curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash -s -- --mirror https://gh-proxy.com/

REPO="${SUB2API_REPO:-JohnMuyuan/sub2api}"
TARGET_VERSION="${SUB2API_VERSION:-latest}"
MIRROR="${SUB2API_MIRROR:-}"
CONTAINER_NAME="${SUB2API_CONTAINER:-}"
BINARY_PATH="${SUB2API_BINARY:-}"
SERVICE_NAME="${SUB2API_SERVICE:-}"
DRY_RUN=0
ROLLBACK=0
TMP_DIR=""
STAGE_BIN=""

cleanup() {
  [ -n "${STAGE_BIN:-}" ] && rm -f "$STAGE_BIN" 2>/dev/null || true
  [ -n "${TMP_DIR:-}" ] && rm -rf "$TMP_DIR" 2>/dev/null || true
}
trap cleanup EXIT

log() {
  printf '[sub2api-upgrade] %s\n' "$*"
}

warn() {
  printf '[sub2api-upgrade] WARN: %s\n' "$*" >&2
}

die() {
  printf '[sub2api-upgrade] ERROR: %s\n' "$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
Sub2API Custom One-Click Upgrader

Usage:
  upgrade-custom.sh [options]

Options:
  --version <ver>       Target version (e.g. 1.0.1 or v1.0.1). Default: latest
  --repo <owner/repo>   GitHub repo. Default: JohnMuyuan/sub2api
  --mirror <url>        Optional GitHub download mirror prefix (e.g. https://gh-proxy.com/)
  --container <name>    Docker/1Panel container name (auto-detected if omitted)
  --binary <path>       Upgrade a direct Linux binary path instead of Docker
  --service <name>      systemd service name for --binary mode (auto-detected if omitted)
  --rollback            Restore previous sub2api.backup binary and restart
  --dry-run             Detect target and print upgrade plan without modifying files
  -h, --help            Show this help message

Examples:
  curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash
  curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash -s -- --version 1.0.1
  curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash -s -- --container 1Panel-sub2api-xxxx
  curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash -s -- --mirror https://gh-proxy.com/
  curl -fsSL https://raw.githubusercontent.com/JohnMuyuan/sub2api/custom/deploy/upgrade-custom.sh | bash -s -- --rollback
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      [ "$#" -ge 2 ] || die "--version requires a value"
      TARGET_VERSION="$2"
      shift 2
      ;;
    --repo)
      [ "$#" -ge 2 ] || die "--repo requires a value"
      REPO="$2"
      shift 2
      ;;
    --mirror)
      [ "$#" -ge 2 ] || die "--mirror requires a value"
      MIRROR="$2"
      shift 2
      ;;
    --container)
      [ "$#" -ge 2 ] || die "--container requires a value"
      CONTAINER_NAME="$2"
      shift 2
      ;;
    --binary)
      [ "$#" -ge 2 ] || die "--binary requires a value"
      BINARY_PATH="$2"
      shift 2
      ;;
    --service)
      [ "$#" -ge 2 ] || die "--service requires a value"
      SERVICE_NAME="$2"
      shift 2
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --rollback)
      ROLLBACK=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      die "Unknown option: $1 (use --help for usage)"
      ;;
  esac
done

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "Required command not found: $1"
}

mirror_url() {
  local raw="$1"
  if [ -z "$MIRROR" ]; then
    printf '%s' "$raw"
    return
  fi
  local prefix="${MIRROR%/}"
  printf '%s/%s' "$prefix" "$raw"
}

normalize_version() {
  local v="${1#v}"
  v="${v#V}"
  printf '%s' "$v"
}

validate_version() {
  local v="$1"
  printf '%s' "$v" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$' \
    || die "Invalid resolved version: '$v'"
}

resolve_latest_version() {
  local effective=""
  local tag=""
  local release_url
  release_url="$(mirror_url "https://github.com/${REPO}/releases/latest")"

  # Prefer redirect resolution first to avoid GitHub API 60/hr unauthenticated rate limits.
  effective="$(curl -fsSLI --connect-timeout 15 --max-time 30 -o /dev/null -w '%{url_effective}' "$release_url" 2>/dev/null || true)"
  if printf '%s' "$effective" | grep -Eq '/releases/tag/[^/?#]+'; then
    tag="$(printf '%s' "$effective" | sed -n 's|.*/releases/tag/\([^/?#]*\).*|\1|p' | head -n 1)"
  fi

  if [ -z "$tag" ]; then
    local api_json=""
    api_json="$(curl -fsSL --connect-timeout 15 --max-time 30 -H 'Accept: application/vnd.github+json' "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null || true)"
    tag="$(printf '%s' "$api_json" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  fi

  [ -n "$tag" ] || die "Failed to resolve latest release tag for ${REPO}. Pass --version 1.0.1 explicitly or use --mirror."
  normalize_version "$tag"
}

verify_sha256() {
  local file_path="$1"
  local expected="$2"
  local actual=""
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$file_path" | awk '{print $1}')"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$file_path" | awk '{print $1}')"
  else
    die "Neither sha256sum nor shasum is installed"
  fi
  if [ "${actual,,}" != "${expected,,}" ]; then
    die "SHA256 mismatch for $(basename "$file_path"): expected=${expected}, actual=${actual}"
  fi
}

check_platform() {
  local os_name arch_name
  os_name="$(uname -s)"
  arch_name="$(uname -m)"
  if [ "$os_name" != "Linux" ]; then
    die "Unsupported OS: ${os_name}. This script targets Linux servers."
  fi
  case "$arch_name" in
    x86_64|amd64) ;;
    *)
      die "Unsupported CPU architecture: ${arch_name}. Published custom releases currently target linux_amd64."
      ;;
  esac
}

detect_docker_container() {
  if [ -n "$CONTAINER_NAME" ]; then
    docker inspect "$CONTAINER_NAME" >/dev/null 2>&1 || die "Docker container not found: ${CONTAINER_NAME}"
    return 0
  fi

  local matches=()
  local line name image lower
  while IFS=$'\t' read -r name image; do
    [ -n "$name" ] || continue
    lower="$(printf '%s %s' "$name" "$image" | tr '[:upper:]' '[:lower:]')"
    case "$lower" in
      *sub2api*)
        case "$lower" in
          *reauth*|*postgres*|*redis*|*caddy*|*nginx*|*mysql*|*mariadb*|*watchtower*|*exporter*)
            continue
            ;;
        esac
        matches+=("$name")
        ;;
    esac
  done < <(docker ps -a --format '{{.Names}}\t{{.Image}}' 2>/dev/null || true)

  if [ "${#matches[@]}" -eq 1 ]; then
    CONTAINER_NAME="${matches[0]}"
    return 0
  fi

  if [ "${#matches[@]}" -gt 1 ]; then
    warn "Multiple Sub2API containers detected:"
    for name in "${matches[@]}"; do
      printf '  - %s\n' "$name" >&2
    done
    die "Please specify one with --container <name>"
  fi

  return 1
}

detect_binary_target() {
  if [ -n "$BINARY_PATH" ]; then
    [ -f "$BINARY_PATH" ] || die "Binary not found: ${BINARY_PATH}"
    return 0
  fi
  local candidate
  for candidate in /usr/local/bin/sub2api /opt/sub2api/sub2api ./sub2api; do
    if [ -x "$candidate" ]; then
      BINARY_PATH="$candidate"
      return 0
    fi
  done
  return 1
}

resolve_docker_runtime_dir() {
  local data_dir=""
  data_dir="$(docker inspect -f '{{range .Mounts}}{{if eq .Destination "/app/data"}}{{.Source}}{{end}}{{end}}' "$CONTAINER_NAME")"
  [ -n "$data_dir" ] || die "Container '${CONTAINER_NAME}' does not mount /app/data on the host."

  local persistent_flag=""
  persistent_flag="$(docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' "$CONTAINER_NAME" | sed -n 's/^SUB2API_PERSISTENT_UPDATES=//p' | tail -n 1)"
  local runtime_dir="${data_dir}/runtime"

  if [ "$persistent_flag" != "1" ] && [ ! -f "${runtime_dir}/sub2api" ]; then
    die "Container '${CONTAINER_NAME}' does not have SUB2API_PERSISTENT_UPDATES=1 and ${runtime_dir}/sub2api was not found. Enable SUB2API_PERSISTENT_UPDATES=1 (with /app/data mounted), restart once, then re-run this script."
  fi

  if [ ! -f "${runtime_dir}/sub2api" ]; then
    die "Persistent binary not found at ${runtime_dir}/sub2api. Start container '${CONTAINER_NAME}' once to initialize runtime/sub2api, then re-run."
  fi

  printf '%s' "$runtime_dir"
}

get_file_owner() {
  local path="$1"
  local owner=""
  owner="$(stat -c '%u:%g' "$path" 2>/dev/null || true)"
  if [ -z "$owner" ]; then
    owner="1000:1000"
  fi
  printf '%s' "$owner"
}

read_binary_version() {
  local bin="$1"
  "$bin" --version 2>/dev/null | head -n 1 || true
}

do_rollback_docker() {
  local runtime_dir="$1"
  local target_bin="${runtime_dir}/sub2api"
  local backup_bin="${runtime_dir}/sub2api.backup"
  [ -f "$backup_bin" ] || die "No backup binary found at ${backup_bin}"

  log "Rolling back Docker container '${CONTAINER_NAME}' using ${backup_bin}"
  if [ "$DRY_RUN" -eq 1 ]; then
    log "[dry-run] Would restore ${backup_bin} -> ${target_bin} and restart ${CONTAINER_NAME}"
    return 0
  fi

  local owner stage_bin
  owner="$(get_file_owner "$target_bin")"
  stage_bin="${runtime_dir}/.sub2api.rollback.$$"
  cp -a "$backup_bin" "$stage_bin"
  chmod 755 "$stage_bin"
  chown "$owner" "$stage_bin" 2>/dev/null || true
  mv -f "$stage_bin" "$target_bin"
  docker restart "$CONTAINER_NAME" >/dev/null
  log "Rollback complete for container '${CONTAINER_NAME}'."
}

do_rollback_binary() {
  local target_bin="$1"
  local backup_bin="${target_bin}.backup"
  [ -f "$backup_bin" ] || die "No backup binary found at ${backup_bin}"

  log "Rolling back binary ${target_bin} using ${backup_bin}"
  if [ "$DRY_RUN" -eq 1 ]; then
    log "[dry-run] Would restore ${backup_bin} -> ${target_bin}"
    return 0
  fi

  local svc_stopped=0
  if [ -n "$SERVICE_NAME" ] && command -v systemctl >/dev/null 2>&1; then
    if systemctl is-active --quiet "$SERVICE_NAME"; then
      systemctl stop "$SERVICE_NAME"
      svc_stopped=1
    fi
  fi

  local target_dir stage_bin owner
  target_dir="$(dirname "$target_bin")"
  owner="$(get_file_owner "$target_bin")"
  stage_bin="${target_dir}/.sub2api.rollback.$$"
  cp -a "$backup_bin" "$stage_bin"
  chmod 755 "$stage_bin"
  chown "$owner" "$stage_bin" 2>/dev/null || true
  mv -f "$stage_bin" "$target_bin"

  if [ "$svc_stopped" -eq 1 ]; then
    systemctl start "$SERVICE_NAME"
  fi
  log "Rollback complete: $(read_binary_version "$target_bin")"
}

verify_docker_after_restart() {
  local expected_version="$1"
  local host_port=""
  host_port="$(docker port "$CONTAINER_NAME" 8080/tcp 2>/dev/null | head -n 1 | sed -n 's/.*:\([0-9][0-9]*\)$/\1/p' || true)"

  local attempt state health ver=""
  for attempt in $(seq 1 20); do
    state="$(docker inspect -f '{{.State.Status}}' "$CONTAINER_NAME" 2>/dev/null || true)"
    health="$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$CONTAINER_NAME" 2>/dev/null || true)"
    if [ "$state" = "running" ] && [ -n "$host_port" ]; then
      ver="$(curl -fsS --max-time 3 "http://127.0.0.1:${host_port}/api/v1/settings/public" 2>/dev/null | sed -n 's/.*"version":"\([^"]*\)".*/\1/p' | head -n 1 || true)"
      if [ "$ver" = "$expected_version" ]; then
        log "Verified running version via HTTP (127.0.0.1:${host_port}): ${ver} (health=${health})"
        return 0
      fi
    fi
    if [ "$state" = "running" ] && [ "$health" = "healthy" ] && [ -z "$host_port" ]; then
      break
    fi
    sleep 1.5
  done

  state="$(docker inspect -f '{{.State.Status}}' "$CONTAINER_NAME" 2>/dev/null || true)"
  [ "$state" = "running" ] || die "Container '${CONTAINER_NAME}' is not running after restart (state=${state}). Check: docker logs --tail 50 ${CONTAINER_NAME}"

  local exec_ver=""
  exec_ver="$(docker exec "$CONTAINER_NAME" /app/data/runtime/sub2api --version 2>/dev/null | head -n 1 || true)"
  log "Container '${CONTAINER_NAME}' is running. Binary version: ${exec_ver:-unknown}"
}

download_and_extract() {
  local version="$1"
  local tmp_dir="$2"
  local tag="v${version}"
  local archive_name="sub2api_${version}_linux_amd64.tar.gz"
  local archive_url checksums_url
  archive_url="$(mirror_url "https://github.com/${REPO}/releases/download/${tag}/${archive_name}")"
  checksums_url="$(mirror_url "https://github.com/${REPO}/releases/download/${tag}/checksums.txt")"

  log "Downloading ${archive_name} from ${REPO} (${tag})..."
  curl -fL --retry 3 --retry-delay 2 --connect-timeout 15 "$archive_url" -o "${tmp_dir}/${archive_name}"
  curl -fsSL --retry 3 --retry-delay 2 --connect-timeout 15 "$checksums_url" -o "${tmp_dir}/checksums.txt"

  local expected_sha=""
  expected_sha="$(tr -d '\r' < "${tmp_dir}/checksums.txt" | awk -v name="$archive_name" 'NR==1{sub(/^\357\273\277/,"")} $2 == name { print $1; exit }')"
  [ -n "$expected_sha" ] || die "Could not find ${archive_name} entry in checksums.txt"

  log "Verifying SHA256 (${expected_sha})..."
  verify_sha256 "${tmp_dir}/${archive_name}" "$expected_sha"

  tar -xzf "${tmp_dir}/${archive_name}" -C "$tmp_dir"
  [ -f "${tmp_dir}/sub2api" ] || die "Archive ${archive_name} does not contain top-level sub2api binary"
  chmod 755 "${tmp_dir}/sub2api"

  local smoke_ver=""
  smoke_ver="$(read_binary_version "${tmp_dir}/sub2api")"
  [ -n "$smoke_ver" ] || die "Downloaded sub2api binary failed --version smoke check"
  log "Extracted binary OK: ${smoke_ver}"
}

main() {
  check_platform
  require_cmd curl
  require_cmd tar

  local mode=""
  local runtime_dir=""

  if [ -n "$BINARY_PATH" ]; then
    mode="binary"
    detect_binary_target
  elif command -v docker >/dev/null 2>&1 && detect_docker_container; then
    mode="docker"
    runtime_dir="$(resolve_docker_runtime_dir)"
  elif detect_binary_target; then
    mode="binary"
  else
    die "Could not auto-detect a Sub2API Docker container or local binary. Pass --container <name> or --binary <path>."
  fi

  if [ "$mode" = "binary" ] && [ -z "$SERVICE_NAME" ] && command -v systemctl >/dev/null 2>&1; then
    if systemctl list-unit-files sub2api.service >/dev/null 2>&1 && systemctl list-unit-files sub2api.service | grep -q 'sub2api.service'; then
      SERVICE_NAME="sub2api"
    fi
  fi

  if [ "$ROLLBACK" -eq 1 ]; then
    if [ "$mode" = "docker" ]; then
      do_rollback_docker "$runtime_dir"
    else
      do_rollback_binary "$BINARY_PATH"
    fi
    return 0
  fi

  local version=""
  if [ "$TARGET_VERSION" = "latest" ]; then
    log "Checking latest release for ${REPO}..."
    version="$(resolve_latest_version)"
  else
    version="$(normalize_version "$TARGET_VERSION")"
  fi
  validate_version "$version"

  if [ "$mode" = "docker" ]; then
    local target_bin="${runtime_dir}/sub2api"
    local current_ver
    current_ver="$(read_binary_version "$target_bin")"
    log "Mode: Docker persistent runtime"
    log "Container: ${CONTAINER_NAME}"
    log "Runtime binary: ${target_bin}"
    [ -n "$current_ver" ] && log "Current: ${current_ver}"
    log "Target: v${version}"

    if [ "$DRY_RUN" -eq 1 ]; then
      log "[dry-run] Would download v${version}, verify SHA256, backup to ${target_bin}.backup, replace ${target_bin} (preserving image.sha256), and restart ${CONTAINER_NAME}."
      return 0
    fi

    [ -w "$runtime_dir" ] || die "No write permission to ${runtime_dir}. Re-run with sudo (e.g. curl ... | sudo bash)."

    local owner
    TMP_DIR="$(mktemp -d /tmp/sub2api-upgrade.XXXXXX)"

    download_and_extract "$version" "$TMP_DIR"

    owner="$(get_file_owner "$target_bin")"
    STAGE_BIN="${runtime_dir}/.sub2api.new.$$"
    cp "${TMP_DIR}/sub2api" "$STAGE_BIN"
    chmod 755 "$STAGE_BIN"
    chown "$owner" "$STAGE_BIN" 2>/dev/null || true

    cp -a "$target_bin" "${target_bin}.backup"
    mv -f "$STAGE_BIN" "$target_bin"
    STAGE_BIN=""
    log "Backed up previous binary to ${target_bin}.backup and installed v${version}."

    log "Restarting container '${CONTAINER_NAME}'..."
    docker restart "$CONTAINER_NAME" >/dev/null
    verify_docker_after_restart "$version"
    log "Upgrade to v${version} succeeded! Future 1.x updates can now use the built-in admin panel updater."
    return 0
  fi

  # Direct binary / systemd mode
  local target_bin="$BINARY_PATH"
  local target_dir current_ver
  target_dir="$(dirname "$target_bin")"
  current_ver="$(read_binary_version "$target_bin")"
  log "Mode: Direct Linux binary"
  log "Binary: ${target_bin}"
  [ -n "$SERVICE_NAME" ] && log "systemd service: ${SERVICE_NAME}"
  [ -n "$current_ver" ] && log "Current: ${current_ver}"
  log "Target: v${version}"

  if [ "$DRY_RUN" -eq 1 ]; then
    log "[dry-run] Would download v${version}, verify SHA256, backup to ${target_bin}.backup, and replace ${target_bin}."
    return 0
  fi

  [ -w "$target_dir" ] || die "No write permission to ${target_dir}. Re-run with sudo."

  local owner svc_was_active=0
  TMP_DIR="$(mktemp -d /tmp/sub2api-upgrade.XXXXXX)"

  download_and_extract "$version" "$TMP_DIR"

  if [ -n "$SERVICE_NAME" ] && command -v systemctl >/dev/null 2>&1; then
    if systemctl is-active --quiet "$SERVICE_NAME"; then
      log "Stopping systemd service '${SERVICE_NAME}'..."
      systemctl stop "$SERVICE_NAME"
      svc_was_active=1
    fi
  fi

  owner="$(get_file_owner "$target_bin")"
  STAGE_BIN="${target_dir}/.sub2api.new.$$"
  cp "${TMP_DIR}/sub2api" "$STAGE_BIN"
  chmod 755 "$STAGE_BIN"
  chown "$owner" "$STAGE_BIN" 2>/dev/null || true

  cp -a "$target_bin" "${target_bin}.backup"
  mv -f "$STAGE_BIN" "$target_bin"
  STAGE_BIN=""

  if [ -d "${TMP_DIR}/resources" ] && [ -d "${target_dir}/resources" ]; then
    cp -a "${TMP_DIR}/resources/." "${target_dir}/resources/"
    chown -R "$owner" "${target_dir}/resources" 2>/dev/null || true
  fi

  if [ "$svc_was_active" -eq 1 ]; then
    log "Starting systemd service '${SERVICE_NAME}'..."
    systemctl start "$SERVICE_NAME"
  fi

  log "Installed: $(read_binary_version "$target_bin")"
  log "Upgrade to v${version} succeeded! Backup kept at ${target_bin}.backup."
}

main "$@"
