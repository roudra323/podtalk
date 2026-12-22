#!/usr/bin/env sh
# Links .claude/skills to .agents/skills so Claude Code loads the shared skills.
# Other agents read .agents/skills directly. Safe to run more than once.
#
# The link is committed to git. Run this script if your clone shows
# .claude/skills as a plain text file instead of a link, which happens on
# Windows when git has core.symlinks=false. On Windows, run it from Git Bash
# with Developer Mode turned on so native links can be created.
set -eu

cd "$(dirname "$0")/.."
mkdir -p .claude

# Ask Git Bash / MSYS to create a real Windows symbolic link, not a copy.
MSYS=winsymlinks:nativestrict
export MSYS

if [ -L .claude/skills ]; then
  echo ".claude/skills is already a link to $(readlink .claude/skills)"
  exit 0
fi

if [ -f .claude/skills ]; then
  # git checked the link out as a plain file holding the target path.
  if [ "$(cat .claude/skills)" = "../.agents/skills" ]; then
    rm .claude/skills
  else
    echo "error: .claude/skills is a file with unexpected content; move it away first" >&2
    exit 1
  fi
elif [ -e .claude/skills ]; then
  echo "error: .claude/skills exists and is not a link; move it away first" >&2
  exit 1
fi

ln -s ../.agents/skills .claude/skills

if [ ! -L .claude/skills ]; then
  echo "error: could not create a symbolic link; on Windows, turn on Developer Mode and use Git Bash" >&2
  exit 1
fi

echo "linked .claude/skills -> ../.agents/skills"
