#!/usr/bin/env bash
# Take the screenshots the README shows.
#
#   scripts/demo.sh
#
# Builds task-ui, serves a copy of testdata/demo from throwaway instances
# over one database, sets the instance up through the API with curl,
# starts real runs with scripts/run.sh, and captures every view with
# scripts/chromium.sh in both themes. Writes docs/assets/*.png.
#
# It is also what tests the front end: the instance it builds is the only one
# with the data every page needs, so it crawls every link from it, as the admin
# and as the viewer. scripts/test-coverage.sh runs it as the shots suite.
#
# Needs chromium, curl, atkins, task and git in PATH.
#
# TASK_UI_SHOT_FILTER is an ERE on the shot names. When set, only the shots
# it matches are taken and only their files under docs/assets are replaced;
# the rest of the set is left alone. The filter also reaches
# scripts/inventory-shots.sh, which this script runs at the end. A filter that
# matches no name — '^$' — is the whole run with no screenshot taken and
# nothing under docs/assets touched, which is the crawl and the comparison on
# their own.
#
# TASK_UI_COVER_DIR builds the server with coverage and writes the counters
# of every instance there, for scripts/test-coverage.sh. An instrumented
# binary writes its counters when it exits, so the cleanup waits for the
# instances it signalled rather than leaving them to be reaped.
# TASK_UI_SHOT_SKIP_INVENTORY leaves scripts/inventory-shots.sh to the
# caller, which is what measures it as a suite of its own.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

for tool in chromium curl atkins task git; do
  command -v "$tool" >/dev/null || { echo "$tool not found in PATH" >&2; exit 1; }
done

if [ -n "${TASK_UI_SHOT_FILTER:-}" ]; then
  rc=0
  printf '' | grep -Eq -- "$TASK_UI_SHOT_FILTER" 2>/dev/null || rc=$?
  if [ "$rc" -ge 2 ]; then
    echo "invalid TASK_UI_SHOT_FILTER: ${TASK_UI_SHOT_FILTER}" >&2
    exit 2
  fi
fi

work="$(mktemp -d)"
pids=()
cleanup() {
  for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
  if [ -n "${TASK_UI_COVER_DIR:-}" ]; then
    for pid in "${pids[@]}"; do wait "$pid" 2>/dev/null || true; done
  fi
  rm -rf "$work"
}
trap cleanup EXIT

# build is the server, instrumented when a coverage directory is asked
# for. -coverpkg is the whole module, so the profile this leaves has the
# same denominator as the one a test suite writes and the two merge.
build=(go build -o "$work/task-ui")
if [ -n "${TASK_UI_COVER_DIR:-}" ]; then
  mkdir -p "$TASK_UI_COVER_DIR"
  build=(go build -cover -coverpkg=./... -o "$work/task-ui")
fi
"${build[@]}" .

# The demo is served from a copy, so the runs and the screenshots leave
# the checkout clean.
cp -r testdata/demo "$work/demo"

# Login is mandatory: three users in the password file, the roles from
# the environment, which the first start imports into the database. The
# scripts sign in and keep the session in a cookie jar; a screenshot
# carries its cookie through the proxy scripts/chromium.sh starts.
for user in admin ops guest; do
  TASK_UI_WORKSPACE="$work/demo" TASK_UI_DATA="$work/data" "$work/task-ui" passwd "$user" demo >/dev/null
done

# The projects are git repositories, so each has a checkout to show and
# every run of it pulls first.
git() { command git -c user.name=demo -c user.email=demo@example -c init.defaultBranch=main "$@"; }
# repo commits $work/repos/<name> and serves it bare beside it.
repo() {
  git -C "$work/repos/$1" init -q
  git -C "$work/repos/$1" add .
  git -C "$work/repos/$1" commit -q -m "$2"
  git clone -q --bare "$work/repos/$1" "$work/repos/$1.git"
}
mkdir -p "$work/repos"
mv "$work/demo/src/infra" "$work/repos/infra"
printf '.env\n' >"$work/repos/infra/.gitignore"
repo infra "Provisioning and deploy jobs"
mv "$work/demo/src/backups" "$work/repos/backups"
mv "$work/demo/src/tools" "$work/repos/tools"
mv "$work/demo/src/website" "$work/repos/website"
repo backups "Nightly database dumps and offsite sync"
repo tools "Tooling scripts and builds"
repo website "The static site"
rm -rf "$work/demo/src" "$work/demo/home"

# The acme workspace's context repository and its two projects are
# repositories of their own: the context cloned into acme/agent-data, the
# projects under acme/tree.
mv "$work/demo/acme" "$work/repos/acme"
mv "$work/repos/acme/api" "$work/repos/acme-api"
mv "$work/repos/acme/web" "$work/repos/acme-web"
repo acme "The tooling every Acme project shares"
repo acme-api "The API's jobs"
repo acme-web "The front end's targets"

# serve starts an instance on a port over the shared database and waits
# for it to answer. Extra arguments are KEY=value. Every instance starts
# before the first run: a starting instance marks runs in progress killed.
serve() {
  local port="$1"
  shift
  env TASK_UI_WORKSPACE="$work/demo" \
    TASK_UI_LISTEN="127.0.0.1:${port}" \
    TASK_UI_DATA="$work/data" \
    TASK_UI_SSH_DIR="$work/ssh" \
    TASK_UI_ADMINS=admin \
    TASK_UI_VIEWERS=guest \
    ${TASK_UI_COVER_DIR:+GOCOVERDIR="$TASK_UI_COVER_DIR"} \
    "$@" "$work/task-ui" >"$work/task-ui-${port}.log" 2>&1 &
  pids+=("$!")
  for _ in $(seq 1 50); do
    curl -fs -o /dev/null "http://127.0.0.1:${port}/healthz" && return 0
    sleep 0.1
  done
  echo "task-ui on ${port} did not start" >&2
  cat "$work/task-ui-${port}.log" >&2
  exit 1
}

admin=3101
viewer=3102
login=3103
prompter=3104
# The clock is pinned to a Friday evening, out of the website's hours,
# for the Run force capture: the coming Friday, so the runs the demo
# makes now fall in the activity charts' thirty days before it.
friday="$(date -d friday +%F)"
serve "$admin" TASK_UI_NOW="${friday}T22:00:00+02:00"
serve "$viewer"
serve "$login"
# The prompt instance answers the Prompt box with a Claude Code stand-in,
# which the acme workspace's home holds while it is empty, below.
serve "$prompter"
export TASK_UI_BASE="http://127.0.0.1:${admin}"

# Sessions live in the shared database, so one sign in reads every
# instance: the pages and the API take a jar, a shot takes its cookie.
scripts/login.sh "$work/jar-admin" admin demo
scripts/login.sh "$work/jar-guest" guest demo
export TASK_UI_COOKIE_JAR="$work/jar-admin"
admin_cookie="$(awk -F'\t' '$6 == "task_ui_session" { print $6 "=" $7; exit }' "$work/jar-admin")"
guest_cookie="$(awk -F'\t' '$6 == "task_ui_session" { print $6 "=" $7; exit }' "$work/jar-guest")"
export TASK_UI_COOKIE="$admin_cookie"

# api calls the admin instance the way the pages do.
api() {
  local method="$1" path="$2"
  shift 2
  curl -sS --fail-with-body -b "$work/jar-admin" -o "$work/api.out" -X "$method" -H "Origin: ${TASK_UI_BASE}" -H "Content-Type: application/json" "$@" "${TASK_UI_BASE}/api${path}" \
    || { echo "api ${method} ${path} failed:" >&2; cat "$work/api.out" >&2; exit 1; }
}

# A workspace for the instance's own projects, then the projects from
# their repositories: the clone is the test.
api POST /workspaces -d '{"folder":"core","title":"Core","description":"Infrastructure, tooling and websites."}'
mkdir -p "$work/demo/core/tree/infra" "$work/demo/core/tree/backups" "$work/demo/core/tree/tools" "$work/demo/core/tree/website"
api POST /projects -d "{\"url\":\"file://$work/repos/infra.git\",\"id\":\"infra\",\"workspace\":\"core\"}"
api POST /projects -d "{\"url\":\"file://$work/repos/backups.git\",\"id\":\"backups\",\"workspace\":\"core\"}"
api POST /projects -d "{\"url\":\"file://$work/repos/tools.git\",\"id\":\"tools\",\"workspace\":\"core\"}"
api POST /projects -d "{\"url\":\"file://$work/repos/website.git\",\"id\":\"website\",\"workspace\":\"core\"}"
# Say who may run the infra project's jobs.
api PUT /projects/core/infra -d '{"allow":["ops"],"job_allow":{"rotate-certs":["admin"]}}'
# The tools folder reads its Makefile alone by default; its sources name
# the package scripts and the scripts folder too.
api PUT /projects/core/tools -d '{"sources":["make","npm","script"]}'

# An SSH key for the keys page, which git pulls with; the instance's
# encryption key encrypts the variables. Then one for every workspace,
# three for core, one a plain env entry, so the runs and the page have
# both kinds.
api POST /keys/generate -d '{"name":"deploy","type":"ed25519","comment":"task-ui","git":true}'
api POST /secrets -d '{"scope":"all","name":"CDN_PURGE_URL","content":"https://cdn.example/purge"}'
api POST /secrets -d '{"scope":"workspace:core","name":"REGION","content":"eu-central-1"}'
api POST /secrets -d '{"scope":"workspace:core","name":"DEPLOY_TOKEN","content":"s3cret"}'
api POST /secrets -d '{"scope":"workspace:core","name":"RELEASE","content":"v1.42.0","is_secret":false}'

# Two schedules, one of them off.
api POST /schedules -d '{"folder":"core/backups","job":"verify","expression":"0 3 * * *"}'
api POST /schedules -d '{"folder":"core/infra","job":"plan","expression":"@hourly","enabled":false}'

# Two workflows: a release chain, and one that runs it as a step, asks
# Claude about the build and ends with a summary, which the editor shows.
api POST /workflows -d '{"name":"release","steps":[{"folder":"core/infra","job":"plan"},{"folder":"core/infra","job":"deploy"},{"folder":"core/tools","job":"make:build"}]}'
release="$(grep -o '"id":"[a-z0-9]*"' "$work/api.out" | head -1 | cut -d'"' -f4)"
api POST /workflows -d "{\"name\":\"ship\",\"description\":\"Tests the tools, releases them, and says how it went.\",\"steps\":[{\"kind\":\"job\",\"folder\":\"core/tools\",\"job\":\"make:test\"},{\"kind\":\"workflow\",\"workflow\":\"${release}\"},{\"kind\":\"prompt\",\"folder\":\"core/tools\",\"prompt\":\"List the images the build pushed, with their tags.\"},{\"kind\":\"summary\",\"folder\":\"core/tools\"}]}"
ship="$(grep -o '"id":"[a-z0-9]*"' "$work/api.out" | head -1 | cut -d'"' -f4)"
# The ship workflow on a schedule, for the Schedule block of its edit page.
api POST /schedules -d "{\"workflow\":\"${ship}\",\"expression\":\"0 7 * * 1-5\"}"

# Real runs, so the history has something to show: a forced run that kills
# the one before it, a plain one, a failure, and runs in the other folders.
scripts/run.sh core/infra deploy >/dev/null 2>&1 &
first=$!
sleep 1.5
scripts/run.sh core/infra deploy force >/dev/null 2>&1
scripts/run.sh core/infra plan >/dev/null 2>&1
scripts/run.sh core/infra rotate-certs >/dev/null 2>&1 || true
scripts/run.sh core/backups verify >/dev/null 2>&1
scripts/run.sh core/tools make:test >/dev/null 2>&1
scripts/run.sh core/tools script:cleanup >/dev/null 2>&1
scripts/run.sh core/tools script:report >/dev/null 2>&1
# The core workspace runs in office hours only while the website runs:
# the admin instance's clock is pinned to a Friday night, so a run of it
# asks for a reason.
api PUT /workspaces/core -d '{"title":"Core","description":"Infrastructure, tooling and websites.","hours":"mon-fri 9-17\nfri 9-13"}'
scripts/run.sh core/website lint >/dev/null 2>&1 || true
scripts/run.sh core/website lint force "customer waiting on the fix" >/dev/null 2>&1 || true
api PUT /workspaces/core -d '{"title":"Core","description":"Infrastructure, tooling and websites.","hours":""}'
wait "$first" || true

# A run of the release workflow, so its page has one to show.
api POST "/workflows/${release}/runs"
for _ in $(seq 1 200); do
  curl -fsS -b "$work/jar-admin" "${TASK_UI_BASE}/api/workflows/${release}/runs?limit=1" | grep -q '"state":"running"' || break
  sleep 0.3
done

# The newest deploy run, for the run page and the dialog.
run="$(curl -fsS -b "$work/jar-admin" "${TASK_UI_BASE}/api/runs?folder=core/infra&job=deploy&limit=1" | grep -o '"id":"[a-z0-9]*"' | head -1 | cut -d'"' -f4)"

export TASK_UI_SHOTS="$work"
shots=()
shot() {
  local name="$1"
  shift
  if [ -n "${TASK_UI_SHOT_FILTER:-}" ] && ! [[ $name =~ $TASK_UI_SHOT_FILTER ]]; then
    return 0
  fi
  shots+=("$(scripts/chromium.sh "$1" "$name" "${@:2}")")
}

# Runs in progress for the dashboard: an interactive shell that waits for
# input, and a deploy that is part way through.
scripts/run.sh core/infra shell >/dev/null 2>&1 &
pids+=("$!")
scripts/run.sh core/infra deploy >/dev/null 2>&1 &
pids+=("$!")
sleep 1.5

for theme in dark light; do
  shot "dashboard-${theme}" / "$theme"
done
# More runs than a page holds, so the runs shot shows Next under the
# table, in a window tall enough for it.
for _ in 1 2 3; do scripts/run.sh core/backups verify >/dev/null 2>&1; done
shot runs-dark /runs dark 1440x1500
scripts/run.sh core/tools make:build >/dev/null 2>&1

for theme in dark light; do
  shot "folder-${theme}" /f/core/infra "$theme"
  shot "job-${theme}" /f/core/infra/deploy "$theme"
  shot "run-${theme}" "/runs/${run}#run=${run}" "$theme" 1440x900 2500
done
shot tools-dark /f/core/tools dark 1440x1000
shot run-page-dark "/runs/${run}" dark
shot artifacts-dark /artifacts dark
shot schedules-dark /schedules dark
shot schedules-light /schedules light
shot workflow-dark "/workflows/${release}" dark
shot workflow-edit-dark "/workflows/${ship}/edit" dark 1440x1200
shot workflow-edit-light "/workflows/${ship}/edit" light 1440x1200
shot settings-dark /settings dark
shot retention-dark /settings/retention dark 1440x1300
shot retention-light /settings/retention light 1440x1300
shot telemetry-dark /settings/telemetry dark 1440x1600
shot telemetry-light /settings/telemetry light 1440x1600
shot sidebar-settings-dark "/users/admin/settings#sidebar" dark 1440x1100
shot sidebar-settings-light "/users/admin/settings#sidebar" light 1440x1100
# The module: a plugin written in PHP, rendered into the instance's
# layout. The demo instance extracts the modules it ships into its data
# folder on start, so the link is there without any setup.
shot module-refinement-dark /m/titpetric/refinement dark
shot module-refinement-light /m/titpetric/refinement light
shot instance-dark /settings/instance dark 1440x2400
shot projects-dark /settings/workspaces dark
shot project-new-dark /w/core/settings/projects/new dark
shot project-edit-dark /w/core/settings/projects/infra dark
shot keys-generate-dark /settings/keys/generate dark
shot keys-upload-dark /settings/keys/upload dark
shot secret-new-dark "/settings/secrets/new?scope=workspace:core" dark
shot users-dark /settings/users dark
# The roles' permissions, the admin's profile, with the activity of the
# runs above, and the edit page of ops, with a policy of its own over
# the runner role's: shell denied, the secrets readable.
shot permissions-dark /settings/permissions dark 1440x2400
api PUT /permissions/users/ops -d '{"shell":"deny","secret/view":"allow"}'
for theme in dark light; do
  shot "profile-${theme}" /users/admin "$theme" 1440x1200
  shot "user-edit-${theme}" /users/ops/edit "$theme" 1440x2000
done
shot user-new-dark /settings/users/new dark
api PUT /integrations/forgejo -d '{"values":{"url":"https://git.example","token":"demo"}}'
shot notes-dark /threads dark
api PUT /workspaces/core -d '{"title":"Core","description":"Infrastructure, tooling and websites.","hours":"mon-fri 9-17\nfri 9-13"}'
shot out-of-hours-dark "/f/core/website/lint#start=core/website/lint" dark 1440x900 2000
shot mobile-dashboard-dark / dark 390x844
shot mobile-menu-dark "/f/core/infra#menu" dark 390x844
shot mobile-folder-dark /f/core/infra dark 390x1100

# The viewer's instance over the same database: its own session attaches read only.
TASK_UI_BASE="http://127.0.0.1:${viewer}" TASK_UI_COOKIE="$guest_cookie" shot viewer-job-dark /f/core/infra/deploy dark

# The instance nobody is signed in to, for the sign in screen.
for theme in dark light; do
  TASK_UI_BASE="http://127.0.0.1:${login}" TASK_UI_COOKIE="" shot "login-${theme}" /login "$theme"
done

# The workspace comes last, so the shots above keep a sidebar without
# one: the acme directory with an empty home, its two projects cloned
# into its tree, and a Claude token for the admin, which the Prompt box
# needs: open on the workspace's page, folded on every other. The prompt
# instance asks one prompt there, so the box shows a question and its
# answer. The home repository comes after the prompt: while the home is
# empty, its .profile puts a claude stand-in first in the PATH of the
# runs, which prints the answer in markdown; the clone replaces it.
api POST /workspaces -d '{"folder":"acme","title":"Acme","description":"The tooling every Acme project shares"}'
mkdir -p "$work/demo/acme/agent-data/bin"
printf 'PATH="$HOME/bin:$PATH"\n' >"$work/demo/acme/agent-data/.profile"
cat >"$work/demo/acme/agent-data/bin/claude" <<'ANSWER'
#!/bin/sh
cat <<'MD'
The tooling every Acme project shares:

- **Skills** in `.atkins/skills/`: `git`, `compose` and `dockerfile`, which apply in each project's checkout.
- **Jobs** in `atkins.yml`: `bootstrap` clones the projects beside it, `policy` checks them before a release.
- **Projects**: `api` and `web`, each with a `release` job of its own.
MD
ANSWER
chmod +x "$work/demo/acme/agent-data/bin/claude"
mkdir -p "$work/demo/acme/tree/api" "$work/demo/acme/tree/web"
api POST /projects -d "{\"url\":\"file://$work/repos/acme-api.git\",\"id\":\"api\",\"workspace\":\"acme\"}"
api POST /projects -d "{\"url\":\"file://$work/repos/acme-web.git\",\"id\":\"web\",\"workspace\":\"acme\"}"
api PUT /integrations/claude -d '{"values":{"token":"sk-ant-oat01-demo","who":"admin,runner"}}'
# Integrations after the token, with the admin and runner roles checked:
# the Claude row's Who shows admin getting it by its own box, ops as a
# runner, and guest without.
for theme in dark light; do
  shot "integrations-${theme}" /settings/integrations "$theme" 1440x1600
done
# The workspace's own: two variables of acme, an SSH key every run in
# acme gets and one more, and a local .env in the api checkout, which its
# Files panel lists sealed.
api POST /secrets -d '{"scope":"workspace:acme","name":"REGISTRY_URL","content":"registry.acme.example"}'
api POST /secrets -d '{"scope":"workspace:acme","name":"DATABASE_URL","content":"postgres://api@db/api"}'
api POST /workspaces/acme/keys/generate -d '{"type":"ed25519","name":"git","comment":"acme git"}'
api POST /workspaces/acme/keys/generate -d '{"type":"ed25519","name":"deploy","comment":"acme deploy"}'
printf 'DATABASE_URL=postgres://localhost/api\n' >"$work/demo/acme/tree/api/tree/.env"

TASK_UI_BASE="http://127.0.0.1:${prompter}" api POST /workspaces/acme/prompt -d '{"prompt":"what does this workspace hold, in a few lines"}'
for _ in $(seq 1 100); do
  curl -fsS -b "$work/jar-admin" "${TASK_UI_BASE}/api/prompts?folder=acme" | grep -q '"state":"done"' && break
  sleep 0.2
done
# A workflow of one prompt in acme, run from the prompt instance while
# the stand-in answers, so the Workflows page has a run with an answer
# to show open under Recent runs.
api POST /workflows -d '{"name":"acme brief","description":"Asks Claude what the Acme workspace holds.","steps":[{"kind":"prompt","folder":"acme","prompt":"what does this workspace hold, in a few lines"}]}'
brief="$(grep -o '"id":"[a-z0-9]*"' "$work/api.out" | head -1 | cut -d'"' -f4)"
TASK_UI_BASE="http://127.0.0.1:${prompter}" api POST "/workflows/${brief}/runs"
for _ in $(seq 1 200); do
  curl -fsS -b "$work/jar-admin" "${TASK_UI_BASE}/api/workflows/${brief}/runs?limit=1" | grep -q '"state":"running"' || break
  sleep 0.3
done
shot workflows-dark /workflows dark 1440x1500
shot workflows-light /workflows light 1440x1500

# The tooling repository as the home repository, the HOME of acme's
# runs, where atkins finds the skills of the actions bar: the clone
# replaces the empty home with the stand-in.
api PUT /workspaces/acme/home -d "{\"url\":\"file://$work/repos/acme.git\"}"
# A directory beside the projects in tree with nothing to run, which the
# sidebar lists under acme all the same; the home it leaves out.
mkdir -p "$work/demo/acme/tree/design"
printf '# Design\n\nMockups and the style guide.\n' >"$work/demo/acme/tree/design/README.md"

shot workspaces-dark /settings/workspaces dark 1440x1000
shot workspace-edit-dark /w/acme/settings dark 1440x1500
shot workspace-edit-light /w/acme/settings light 1440x1500
shot mobile-workspace-edit-dark /w/acme/settings dark 390x1600
# The workspaces list after the projects at the root: a window tall
# enough for the sidebar to reach acme and its projects.
shot sidebar-workspace-dark /f/acme/api dark 1440x1900
shot workspace-prompt-dark /f/acme dark
# The workspace page's [...] menu open, with its SSH keys and Secrets,
# its Home section, the home's files, the workspace's SSH keys, and the
# secrets page filtered to what reaches it.
shot workspace-menu-dark "/f/acme#actions=head" dark
shot workspace-home-dark /f/acme dark 1440x1700
shot workspace-keys-dark /w/acme/settings dark 1440x2000
shot workspace-secrets-dark "/w/acme/settings/secrets" dark
# The core workspace's page as a dashboard of the root: each project in
# its Files list.
shot folder-dashboard-dark /f/core dark 1440x800
# The api project's Files: .git and .env sealed, ./serve marked to run,
# and its README in the preview window.
shot files-dark /f/acme/api dark
shot file-dark "/f/acme/api#file=README.md" dark
# The Jobs table of a directory inside the api project under the git
# line of its checkout: the git, compose and dockerfile skills of acme's
# .atkins/skills that apply there, and @shell, which the admin gets.
# Then the field of @compose:custom with a line typed in, and what it
# runs as argv under it.
shot actions-dark /f/acme/api/deploy dark 1440x1100
shot args-dark "/f/acme/api/deploy#args=@compose:custom;ps%20-a%20%27;%20id%27" dark 1440x1100

# A second workspace, labs, with no SSH key, so the keys page shows a
# workspace without one.
mkdir -p "$work/repos/labs"
printf '# Labs\n\nExperiments that share nothing yet.\n' >"$work/repos/labs/README.md"
repo labs "Experiments"
api POST /workspaces -d "{\"url\":\"file://$work/repos/labs.git\",\"folder\":\"labs\",\"title\":\"Labs\"}"
shot keys-dark /settings/keys dark 1440x1100
# A key's edit form: Who gets it, the element every such form shares.
shot key-edit-dark /settings/keys/deploy_ed25519 dark 1440x1000
shot secrets-dark /settings/secrets dark 1440x1300
shot secrets-light /settings/secrets light 1440x1300
# A row's [...] menu open, #actions=<n> opening row n's: a key's, its
# details on top and Remove last, in both themes; a run of a job beside
# View;
# on a phone, a sheet along the bottom.
for theme in dark light; do
  shot "keys-menu-${theme}" "/settings/keys#actions=1" "$theme" 1440x1500
  shot "job-menu-${theme}" "/f/core/infra/deploy#actions=1" "$theme" 1440x1400
done
shot mobile-actions-dark "/settings/users#actions=2" dark 390x844

mkdir -p docs/assets
# A filtered run only overwrites the shots it took.
if [ -z "${TASK_UI_SHOT_FILTER:-}" ]; then
  rm -f docs/assets/*.png
fi
for file in "${shots[@]}"; do
  name="$(basename "$file" .png)"
  out="docs/assets/${name#task-ui-}.png"
  if command -v magick >/dev/null 2>&1; then
    magick "$file" -strip -colors 256 -define png:compression-level=9 "$out"
  else
    cp "$file" "$out"
  fi
  echo "$out"
done
if [ -z "${TASK_UI_SHOT_FILTER:-}" ] || [[ dashboard-dark =~ $TASK_UI_SHOT_FILTER ]]; then
  cp docs/assets/dashboard-dark.png docs/assets/task-ui.png
fi

# The Inventory page's shots, from a hub and hosts of their own.
# scripts/test-coverage.sh runs it as a suite of its own, so it skips it
# here rather than counting it twice.
if [ -z "${TASK_UI_SHOT_SKIP_INVENTORY:-}" ]; then
  scripts/inventory-shots.sh
fi

# Every link on every page answers, the workspace's included. The instance this
# script built is what makes the crawl worth anything: the demo data reaches
# the branches a page draws only when a row exists, and a page crawled on data
# it has none of is a page half drawn.
#
# Then the same walk as the viewer, over the same database: a page an admin
# reaches and a reader does not is a link the viewer's sidebar still offers.
#
# Last of everything, and every pass runs whatever the one before it found: a
# broken link is a finding of the run and not the end of it, so the screenshots
# are written first and the viewer's walk is never skipped by the admin's.
differ=0
scripts/crawl.sh || differ=$((differ + $?))
TASK_UI_BASE="http://127.0.0.1:${viewer}" TASK_UI_COOKIE_JAR="$work/jar-guest" scripts/crawl.sh || differ=$((differ + $?))

# The count of broken links is the exit code. A status wraps past 255 and
# 0 is among what it wraps to, so a sweep that broke everywhere caps there
# and still fails.
if [ "${differ}" -gt 255 ]; then
  differ=255
fi

exit "${differ}"
