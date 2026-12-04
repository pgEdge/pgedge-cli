#!/bin/sh
# Unit tests for scripts/doc-sources-entry.sh, against a cut-down copy
# of pgedge-doc-sources' sources.yaml.
set -u

root="$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)"
script="${root}/scripts/doc-sources-entry.sh"
failures=0

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

cat > "${work}/fixture.yaml" <<'EOF'
# pgEdge Documentation Sources
sources:

  - id: pgedge-mcp-bridge-alpha6
    name: "pgEdge MCP Bridge"
    upstream_tag: "v1.0.0-alpha6"
    tools: [pgedge-docs]

  - id: pgedge-cli-050-beta3
    name: "pgEdge CLI"
    version: "0.5.0-beta.3"
    upstream_git_source: "https://github.com/pgEdge/pgedge-cli.git"
    upstream_tag: "v0.5.0-beta.3"
    kb_tag: "v0.5.0-beta.3"
    max_versions: 3
    tools: [kb-builder, pgedge-docs]

  - id: pgedge-cli-dev
    name: "pgEdge CLI"
    version: "dev"
    upstream_git_source: "https://github.com/pgEdge/pgedge-cli.git"
    upstream_branch: "main"

  # trailing comment
EOF

fail() {
    echo "FAIL - $1"
    failures=$((failures + 1))
}

# Runs the script on a fresh copy of the fixture; leaves it at
# ${work}/sources.yaml and the exit status in rc.
run() {
    cp "${work}/fixture.yaml" "${work}/sources.yaml"
    "${script}" "$1" "${work}/sources.yaml" > "${work}/out" 2>&1
    rc=$?
}

# Insert: the new entry is the old one's copy, above it, and nothing
# else in the file moves.
run v0.6.0-beta.1
[ "${rc}" -eq 0 ] || fail "insert: exit ${rc}: $(cat "${work}/out")"
{
    sed -n '1,8p' "${work}/fixture.yaml"
    cat <<'EOF'
  - id: pgedge-cli-060-beta1
    name: "pgEdge CLI"
    version: "0.6.0-beta.1"
    upstream_git_source: "https://github.com/pgEdge/pgedge-cli.git"
    upstream_tag: "v0.6.0-beta.1"
    kb_tag: "v0.6.0-beta.1"
    max_versions: 3
    tools: [kb-builder, pgedge-docs]

EOF
    sed -n '9,$p' "${work}/fixture.yaml"
} > "${work}/want.yaml"
diff -u "${work}/want.yaml" "${work}/sources.yaml" > "${work}/diff" ||
    fail "insert: unexpected file: $(cat "${work}/diff")"

# Re-run on the result: exit 3 and no change, so a re-run release
# opens no duplicate.
cp "${work}/sources.yaml" "${work}/once.yaml"
"${script}" v0.6.0-beta.1 "${work}/sources.yaml" > "${work}/out" 2>&1
rc=$?
[ "${rc}" -eq 3 ] || fail "re-run: exit ${rc}, want 3"
cmp -s "${work}/once.yaml" "${work}/sources.yaml" ||
    fail "re-run: file changed"

# A tag the fixture already lists is skipped the same way.
run v0.5.0-beta.3
[ "${rc}" -eq 3 ] || fail "listed: exit ${rc}, want 3"
cmp -s "${work}/fixture.yaml" "${work}/sources.yaml" ||
    fail "listed: file changed"

# A stable tag's id carries no suffix.
run v1.0.0
[ "${rc}" -eq 0 ] || fail "stable: exit ${rc}: $(cat "${work}/out")"
grep -qx '  - id: pgedge-cli-100' "${work}/sources.yaml" ||
    fail "stable: no pgedge-cli-100 entry"
grep -qx '    version: "1.0.0"' "${work}/sources.yaml" ||
    fail "stable: no version 1.0.0"

# Something that is not a release tag is refused before any edit.
run v1.0
[ "${rc}" -eq 2 ] || fail "bad tag: exit ${rc}, want 2"
cmp -s "${work}/fixture.yaml" "${work}/sources.yaml" ||
    fail "bad tag: file changed"

# v0.5.0-beta3 derives pgedge-cli-050-beta3, which v0.5.0-beta.3 holds.
run v0.5.0-beta3
[ "${rc}" -eq 1 ] || fail "id collision: exit ${rc}, want 1"
grep -q 'already used' "${work}/out" ||
    fail "id collision: wrong message: $(cat "${work}/out")"
cmp -s "${work}/fixture.yaml" "${work}/sources.yaml" ||
    fail "id collision: file changed"

# With only the dev entry there is nothing to copy.
grep -v -e '050-beta3' -e '0.5.0-beta.3' "${work}/fixture.yaml" \
    > "${work}/devonly.yaml"
cp "${work}/devonly.yaml" "${work}/sources.yaml"
"${script}" v0.6.0 "${work}/sources.yaml" > "${work}/out" 2>&1
rc=$?
[ "${rc}" -eq 1 ] || fail "no versioned entry: exit ${rc}, want 1"
grep -q 'no versioned pgedge-cli entry' "${work}/out" ||
    fail "no versioned entry: wrong message: $(cat "${work}/out")"
cmp -s "${work}/devonly.yaml" "${work}/sources.yaml" ||
    fail "no versioned entry: file changed"

if [ "${failures}" -ne 0 ]; then
    echo "doc_sources_entry_test: ${failures} failure(s)"
    exit 1
fi
echo "doc_sources_entry_test: ok"
