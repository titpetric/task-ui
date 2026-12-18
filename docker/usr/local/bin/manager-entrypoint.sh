#!/bin/sh
# manager-entrypoint.sh provisions the container, then builds and supervises task-ui.
set -eu

run_scripts() {
	dir="$1"
	[ -d "$dir" ] || return 0
	for script in "$dir"/*.sh; do
		[ -f "$script" ] || continue
		echo "entrypoint: $script"
		if ! sh -x "$script"; then
			echo "entrypoint: $script failed" >&2
			exit 1
		fi
	done
}

run_scripts /app/entrypoint.d
run_scripts /data/entrypoint.d

if [ ! -f /data/gitconfig ]; then
	git config --file /data/gitconfig user.name "${TASK_UI_GIT_NAME:-task-ui dev}"
	git config --file /data/gitconfig user.email "${TASK_UI_GIT_EMAIL:-dev@localhost}"
fi
git config --file /data/gitconfig --replace-all safe.directory '*'
# A run's terminal is short: a pager would block the job on --More--.
git config --file /data/gitconfig --replace-all core.pager cat
# A run's environment may not carry GIT_CONFIG_GLOBAL, so it reads this copy.
cp /data/gitconfig /etc/gitconfig

# The workspace home says what the workspace is: the repository the checkout came from.
home_dir="$TASK_UI_WORKSPACE/titpetric/agent-data"
mkdir -p "$home_dir"
if [ ! -d "$home_dir/.git" ]; then
	git clone --depth 1 https://github.com/titpetric/task-ui.git "$home_dir" ||
		echo "manager: the workspace home clone failed; /f/titpetric has no README" >&2
fi

bin=/app/bin/task-ui
next=/app/bin/task-ui.next
reload=/app/run/reload
pidfile=/app/run/task-ui.pid
mkdir -p /app/bin /app/run

trap 'kill -TERM "$(cat "$pidfile" 2>/dev/null)" 2>/dev/null || true; exit 0' TERM INT

# build precompiles the templates, then compiles the server beside the running one.
build() {
	cd "$TASK_UI_CHECKOUT" || return 1
	( cd phpfront/app && phpscript run tools/precompile.php ) || return 1
	CGO_ENABLED=0 go build -buildvcs=false \
		-ldflags "-X main.commit=$(git rev-parse --short HEAD 2>/dev/null || true)" \
		-o "$next" . || return 1
	mv -f "$next" "$bin"
}

start() {
	"$bin" &
	pid=$!
	echo "$pid" > "$pidfile"
}

# wait_build retries on every reload marker, so a fixed tree starts without a restart.
wait_build() {
	while ! build; do
		echo "manager: build failed; fix it and run task-ui-dev reload" >&2
		while [ ! -e "$reload" ]; do sleep 1; done
		rm -f "$reload"
	done
}

rm -f "$reload"
wait_build
start

while :; do
	sleep 1
	if [ -e "$reload" ]; then
		rm -f "$reload"
		if build; then
			kill -TERM "$pid" 2>/dev/null || true
			wait "$pid" 2>/dev/null || true
			rm -f "$pidfile"
			start
		else
			echo "manager: build failed; the old server keeps serving" >&2
		fi
		continue
	fi
	if ! kill -0 "$pid" 2>/dev/null; then
		wait "$pid" 2>/dev/null || true
		rm -f "$pidfile"
		echo "manager: task-ui exited, restarting in 2s" >&2
		sleep 2
		wait_build
		start
	fi
done
