#!/usr/bin/env bash
# Check the active local repositories sequentially. Run from a clean tree.
set -euo pipefail

root="${1:-..}"
repos=(gothic gothic.run)

for repo in "${repos[@]}"; do
	dir="$root/$repo"
	if [ ! -d "$dir" ]; then
		echo "skip $repo (missing $dir)"
		continue
	fi
	if [ -n "$(git -C "$dir" status --porcelain)" ]; then
		echo "error: $repo has uncommitted changes" >&2
		exit 1
	fi
	if git -C "$dir" grep -nE '^replace github\.com/metruzanca/gothic(/ui)? =>' -- '*go.mod' >/dev/null 2>&1; then
		echo "error: $repo commits a local gothic replace" >&2
		git -C "$dir" grep -nE '^replace github\.com/metruzanca/gothic(/ui)? =>' -- '*go.mod' >&2
		exit 1
	fi
	if find "$dir" -path '*/.git' -prune -o -name '*.gth' -print | grep -q .; then
		echo "error: $repo still contains .gth files" >&2
		find "$dir" -path '*/.git' -prune -o -name '*.gth' -print >&2
		exit 1
	fi
done

echo "== gothic"
(cd "$root/gothic" && mise run check)
if [ -n "$(git -C "$root/gothic" status --porcelain)" ]; then
	echo "error: generated artifacts changed in gothic" >&2
	git -C "$root/gothic" status --short >&2
	exit 1
fi

echo "== gothic.run"
(cd "$root/gothic.run" && mise run check)

echo "all repositories ok"
