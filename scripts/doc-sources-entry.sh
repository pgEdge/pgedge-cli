#!/usr/bin/env bash
# Adds a release tag to pgEdge/pgedge-doc-sources' sources.yaml, which
# decides which pgedge-cli versions docs.pgedge.com publishes.
#
#     scripts/doc-sources-entry.sh <tag> <sources.yaml>
#
# The newest versioned pgedge-cli entry is copied above itself with
# only id, version, upstream_tag and kb_tag changed. The edit is
# line-based so the file's comments and ordering survive, which a YAML
# round trip would not keep.
#
# Exit 0: entry added. Exit 3: the tag is already listed, file
# untouched. Anything else is an error, file untouched.
set -euo pipefail

if [ "$#" -ne 2 ]; then
    echo "usage: $0 <tag> <sources.yaml>" >&2
    exit 2
fi
tag="$1"
file="$2"

if ! [[ "${tag}" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)(-([0-9A-Za-z.]+))?$ ]]; then
    echo "error: ${tag} is not a release tag" >&2
    exit 2
fi
version="${tag#v}"
# The doc-sources convention: v0.6.0-beta.1 is pgedge-cli-060-beta1.
id="pgedge-cli-${BASH_REMATCH[1]}${BASH_REMATCH[2]}${BASH_REMATCH[3]}"
if [ -n "${BASH_REMATCH[5]}" ]; then
    id="${id}-${BASH_REMATCH[5]//./}"
fi

out="$(mktemp "${file}.XXXXXX")"
trap 'rm -f "${out}"' EXIT

rc=0
awk -v tag="${tag}" -v version="${version}" -v id="${id}" '
    function val(s) {
        sub(/^[^:]*:[ \t]*/, "", s)
        gsub(/"/, "", s)
        return s
    }
    { line[NR] = $0 }
    /^  - id: / { n++; start[n] = NR; ids[n] = val($0); end[n] = NR; open = 1; next }
    /^[ \t]*$/ { open = 0; next }
    open {
        end[n] = NR
        if ($0 ~ /^    upstream_git_source: /) src[n] = val($0)
        if ($0 ~ /^    upstream_tag: /) utag[n] = val($0)
    }
    END {
        for (i = 1; i <= n; i++) {
            cli = src[i] == "https://github.com/pgEdge/pgedge-cli.git"
            if (cli && utag[i] == tag) exit 3
            if (ids[i] == id) {
                print "error: id " id " is already used by another entry" > "/dev/stderr"
                exit 1
            }
            if (cli && utag[i] != "" && !t) t = i
        }
        if (!t) {
            print "error: no versioned pgedge-cli entry to copy" > "/dev/stderr"
            exit 1
        }
        for (i = 1; i < start[t]; i++) print line[i]
        for (i = start[t]; i <= end[t]; i++) {
            l = line[i]
            if (l ~ /^  - id: /) l = "  - id: " id
            else if (l ~ /^    version: /) l = "    version: \"" version "\""
            else if (l ~ /^    upstream_tag: /) l = "    upstream_tag: \"" tag "\""
            else if (l ~ /^    kb_tag: /) l = "    kb_tag: \"" tag "\""
            print l
        }
        print ""
        for (i = start[t]; i <= NR; i++) print line[i]
    }
' "${file}" > "${out}" || rc=$?

if [ "${rc}" -eq 3 ]; then
    echo "${tag} is already listed in ${file}"
    exit 3
fi
if [ "${rc}" -ne 0 ]; then
    exit "${rc}"
fi
mv "${out}" "${file}"
echo "added ${id} to ${file}"
