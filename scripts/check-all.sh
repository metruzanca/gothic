#!/usr/bin/env bash
# Check every local gothic consumer sequentially. Run from a clean tree.
set -euo pipefail

root="${1:-..}"
repos=(gothic cathedral laravel-gothic gothic.run gothic-todomvc get-hired sherpa)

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

run_generate() {
	local repo="$1"
	shift
	local dir="$root/$repo"
	for rel in "$@"; do
		if [ -d "$dir/$rel" ]; then
			(cd "$dir/$rel" && go generate .)
		fi
	done
	if [ -n "$(git -C "$dir" status --porcelain)" ]; then
		echo "error: generated artifacts changed in $repo" >&2
		git -C "$dir" status --short >&2
		exit 1
	fi
}

echo "== gothic"
(cd "$root/gothic" && mise run check)
run_generate gothic ui

echo "== cathedral"
(cd "$root/cathedral" && mise run check)
run_generate cathedral examples/guestbook examples/todo examples/components examples/nested examples/pages examples/router examples/virtual examples/gothicbook

echo "== laravel-gothic"
(cd "$root/laravel-gothic" && mise run check)
run_generate laravel-gothic example/todomvc

echo "== gothic.run"
(cd "$root/gothic.run" && mise run check)

echo "== gothic-todomvc"
(cd "$root/gothic-todomvc" && go generate ./src && go build ./... && go vet ./... && go test -count=1 ./...)
if [ -n "$(git -C "$root/gothic-todomvc" status --porcelain)" ]; then
	echo "error: generated artifacts changed in gothic-todomvc" >&2
	git -C "$root/gothic-todomvc" status --short >&2
	exit 1
fi

echo "== get-hired"
(cd "$root/get-hired" && go generate ./... && go build ./... && go vet ./... && go test -count=1 ./...)
if [ -n "$(git -C "$root/get-hired" status --porcelain)" ]; then
	echo "error: generated artifacts changed in get-hired" >&2
	git -C "$root/get-hired" status --short >&2
	exit 1
fi

echo "== sherpa"
(cd "$root/sherpa" && go generate ./internal/admin && go build ./... && go vet ./... && go test -count=1 ./...)
if [ -n "$(git -C "$root/sherpa" status --porcelain)" ]; then
	echo "error: generated artifacts changed in sherpa" >&2
	git -C "$root/sherpa" status --short >&2
	exit 1
fi

echo "all repositories ok"
