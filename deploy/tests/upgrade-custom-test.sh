#!/usr/bin/env bash
set -euo pipefail

repo_root="$(CDPATH='' cd -- "$(dirname -- "$0")/../.." && pwd)"
script="${repo_root}/deploy/upgrade-custom.sh"

bash -n "$script"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# Build a fake v1.0.1 release tarball + checksums
pkg_dir="${tmp}/pkg"
mkdir -p "${pkg_dir}/resources"
cat > "${pkg_dir}/sub2api" <<'EOF'
#!/usr/bin/env bash
echo "sub2api 1.0.1 (commit test)"
EOF
chmod 755 "${pkg_dir}/sub2api"
echo '{"pricing":"ok"}' > "${pkg_dir}/resources/test.json"

tar -czf "${tmp}/sub2api_1.0.1_linux_amd64.tar.gz" -C "$pkg_dir" sub2api resources
good_sha="$(sha256sum "${tmp}/sub2api_1.0.1_linux_amd64.tar.gz" | awk '{print $1}')"
# Deliberately include UTF-8 BOM + CRLF to guard against Windows-generated checksums.txt
printf '\357\273\277%s  sub2api_1.0.1_linux_amd64.tar.gz\r\n' "$good_sha" > "${tmp}/checksums.txt"
printf '0000000000000000000000000000000000000000000000000000000000000000  sub2api_1.0.1_linux_amd64.tar.gz\n' > "${tmp}/bad-checksums.txt"

# Mock host environment (Linux x86_64 + docker + curl)
mock_bin="${tmp}/bin"
mkdir -p "$mock_bin"

cat > "${mock_bin}/uname" <<'EOF'
#!/usr/bin/env bash
case "${1:-}" in
  -s) echo "Linux" ;;
  -m) echo "x86_64" ;;
  *) echo "Linux" ;;
esac
EOF
chmod 755 "${mock_bin}/uname"

data_dir="${tmp}/host-data"
runtime_dir="${data_dir}/runtime"
mkdir -p "$runtime_dir"
cat > "${runtime_dir}/sub2api" <<'EOF'
#!/usr/bin/env bash
echo "sub2api 2026.12.62 (commit old)"
EOF
chmod 755 "${runtime_dir}/sub2api"
echo "orig-image-sha256" > "${runtime_dir}/image.sha256"

docker_log="${tmp}/docker.log"
cat > "${mock_bin}/docker" <<EOF
#!/usr/bin/env bash
echo "\$*" >> "${docker_log}"
case "\$1" in
  ps)
    printf '1Panel-sub2api-test\tghcr.io/johnmuyuan/sub2api:custom\n'
    printf '1Panel-postgres\tpostgres:16\n'
    ;;
  inspect)
    case "\$*" in
      *".Mounts"*) echo "${data_dir}" ;;
      *".Config.Env"*) echo "SUB2API_PERSISTENT_UPDATES=1" ;;
      *".State.Status"*) echo "running" ;;
      *".State.Health"*) echo "healthy" ;;
      *) echo "{}" ;;
    esac
    ;;
  port)
    echo ""
    ;;
  restart)
    echo "1Panel-sub2api-test"
    ;;
  exec)
    "${runtime_dir}/sub2api" --version
    ;;
esac
EOF
chmod 755 "${mock_bin}/docker"

cat > "${mock_bin}/curl" <<EOF
#!/usr/bin/env bash
out=""
url=""
write_out=""
while [ "\$#" -gt 0 ]; do
  case "\$1" in
    -o) out="\$2"; shift 2 ;;
    -w) write_out="\$2"; shift 2 ;;
    -H|--connect-timeout|--max-time|--retry|--retry-delay) shift 2 ;;
    -*) shift ;;
    *) url="\$1"; shift ;;
  esac
done
if [ "\$write_out" = "%{url_effective}" ]; then
  echo "https://github.com/JohnMuyuan/sub2api/releases/tag/v1.0.1"
  exit 0
fi
case "\$url" in
  *checksums.txt)
    if [ "\${MOCK_BAD_SHA:-0}" = "1" ]; then
      cp "${tmp}/bad-checksums.txt" "\$out"
    else
      cp "${tmp}/checksums.txt" "\$out"
    fi
    ;;
  *sub2api_1.0.1_linux_amd64.tar.gz)
    cp "${tmp}/sub2api_1.0.1_linux_amd64.tar.gz" "\$out"
    ;;
  *)
    exit 1
    ;;
esac
EOF
chmod 755 "${mock_bin}/curl"

# 1. Dry-run must leave binary untouched
PATH="${mock_bin}:${PATH}" bash "$script" --dry-run
grep -Fq "2026.12.62" "${runtime_dir}/sub2api"

# 2. Bad checksum must fail and leave binary untouched
if PATH="${mock_bin}:${PATH}" MOCK_BAD_SHA=1 bash "$script"; then
  echo "Expected checksum mismatch to fail" >&2
  exit 1
fi
grep -Fq "2026.12.62" "${runtime_dir}/sub2api"

# 3. Full Docker persistent upgrade (auto-detect container + latest version)
PATH="${mock_bin}:${PATH}" bash "$script"
grep -Fq "1.0.1" "${runtime_dir}/sub2api"
grep -Fq "2026.12.62" "${runtime_dir}/sub2api.backup"
[ "$(cat "${runtime_dir}/image.sha256")" = "orig-image-sha256" ]
grep -Fq "restart 1Panel-sub2api-test" "$docker_log"

# 4. Rollback must restore 2026.12.62
PATH="${mock_bin}:${PATH}" bash "$script" --rollback
grep -Fq "2026.12.62" "${runtime_dir}/sub2api"

# 5. Direct binary mode upgrade + rollback
bin_dir="${tmp}/direct"
mkdir -p "${bin_dir}/resources"
cat > "${bin_dir}/sub2api" <<'EOF'
#!/usr/bin/env bash
echo "sub2api 2026.12.62 (direct)"
EOF
chmod 755 "${bin_dir}/sub2api"
PATH="${mock_bin}:${PATH}" bash "$script" --binary "${bin_dir}/sub2api" --version v1.0.1
grep -Fq "1.0.1" "${bin_dir}/sub2api"
grep -Fq "2026.12.62" "${bin_dir}/sub2api.backup"
[ -f "${bin_dir}/resources/test.json" ]
PATH="${mock_bin}:${PATH}" bash "$script" --binary "${bin_dir}/sub2api" --rollback
grep -Fq "2026.12.62" "${bin_dir}/sub2api"

printf 'upgrade-custom.sh tests passed\n'
