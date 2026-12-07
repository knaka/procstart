#!/usr/bin/env bash
set -- __MISE_TASKS_BASH "$@"; eval "shift; \${$1-false} || ! $1=true" && return # shpp:source_guard

pushd "${BASH_SOURCE[0]%[/\\]*}" &>/dev/null || pushd . >/dev/null
. ../.lib/utils.sh
popd >/dev/null || exit

# [--cleanup-tag] [tags...] Delete the GitHub releases of the tags, e.g. v0.9.1, after a confirmation. If no tag is given, choose the releases from a list. --cleanup-tag also deletes the tags on GitHub.
task_release__delete() {
  local cleanup_tag=false
  OPTIND=1; while getopts _-: OPT
  do
    test "$OPT" = - && OPT="${OPTARG%%=*}" && OPTARG="${OPTARG#"$OPT"=}"
    case "$OPT" in
      (cleanup-tag) cleanup_tag=true;;
      (*) echo "Unexpected option: $OPT" >&2; return 1;;
    esac
  done
  shift $((OPTIND-1))
  if test $# -eq 0
  then
    local releases
    releases="$(gh release list --limit 1000 --json tagName --jq '.[].tagName')"
    if test -z "$releases"
    then
      echo "No releases found." >&2
      return 0
    fi
    local selected
    selected="$(echo "$releases" | gum choose --no-limit --header "Releases to delete (multiple selectable):")" || return 1
    if test -z "$selected"
    then
      echo "No releases are selected." >&2
      return 0
    fi
    local IFS="$CH_LF"
    # shellcheck disable=SC2086
    set -- $selected
    unset IFS
  fi
  local what="releases"
  "$cleanup_tag" && what="releases and tags"
  gum confirm --default=no "Delete the $what: $*?" || { echo "Cancelled." >&2; return 0; }
  local opts=(--yes)
  "$cleanup_tag" && opts+=(--cleanup-tag)
  local tag
  for tag in "$@"
  do
    gh release delete "$tag" "${opts[@]}"
  done
}

# Generate all the skills that are generated from the state of this project.
#MISE env.MISE_BIN = "{{ mise_bin }}"
#MISE dir = "{{ cwd }}"
task_skills__gen() {
  "$MISE_BIN" run "skills:*:gen"
}

# Task 1.
#MISE env.INVOCATION_PID = "{{ mise_pid }}"
#MISE depends = ["invocation:init"]
#MISE depends_post = ["invocation:cleanup"]
task_task1() {
  local dir
  dir="$(invocation_dir_path)" || return
  echo Foo
  # Write to a temporary name, then rename, so that a reader never sees a partial file.
  echo "Hello from foo" >"$dir"/foo.txt.tmp
  mv "$dir"/foo.txt.tmp "$dir"/foo.txt
}

# Task 2.
#MISE env.INVOCATION_PID = "{{ mise_pid }}"
#MISE depends = ["invocation:init", "task1"]
#MISE depends_post = ["invocation:cleanup"]
task_task2() {
  local dir
  dir="$(invocation_dir_path)" || return
  echo Bar "$(cat "$dir"/foo.txt)"
}

# [--minor|--major] Release HEAD as a new version: tag it with the next version after the latest tag of the form vMAJOR.MINOR.PATCH, incrementing the patch number, or the minor or major number with the option, and push the current branch and the tag to origin, which runs the release workflow.
task_release__create() {
  local part=patch
  OPTIND=1; while getopts _-: OPT
  do
    test "$OPT" = - && OPT="${OPTARG%%=*}" && OPTARG="${OPTARG#"$OPT"=}"
    case "$OPT" in
      (minor|major) part="$OPT";;
      (*) echo "Unexpected option: $OPT" >&2; return 1;;
    esac
  done
  shift $((OPTIND-1))
  local branch
  if ! branch="$(git symbolic-ref --quiet --short HEAD)"
  then
    echo "HEAD is detached. Check out a branch first." >&2
    return 1
  fi
  local tag
  tag="$(git tag --points-at HEAD --list 'v[0-9]*.[0-9]*.[0-9]*' | head -n 1)"
  if test -n "$tag"
  then
    echo "HEAD is already tagged with $tag." >&2
    return 1
  fi
  local latest
  latest="$(git tag --list 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | head -n 1)"
  if test -z "$latest"
  then
    echo "No tag of the form vMAJOR.MINOR.PATCH is found." >&2
    return 1
  fi
  local major minor patch
  IFS=. read -r major minor patch <<<"${latest#v}"
  case "$part" in
    (major) major=$((major + 1)); minor=0; patch=0;;
    (minor) minor=$((minor + 1)); patch=0;;
    (patch) patch=$((patch + 1));;
  esac
  local next="v$major.$minor.$patch"
  echo "Tagging HEAD with $next (the latest tag is $latest) and pushing $branch and $next to origin." >&2
  git tag "$next"
  git push origin "$branch" "$next"
}
