#!/bin/bash
# SUST CSE 250 - Usama's push script: remove old 2/2 code, CR and elections for CSE 23 only
# Usage:  ./PUSH_TO_GITHUB.sh /path/to/your/proj250
set -e

HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="${1:-}"
if [ -z "$REPO" ]; then
  read -r -p "Path to your cloned proj250 repository: " REPO
fi
cd "$REPO"
if [ ! -d ".git" ] || [ ! -d "backend" ] || [ ! -d "frontend" ]; then
  echo "❌ $REPO is not the proj250 repository."
  exit 1
fi
if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "❌ You have uncommitted changes. Commit or stash them first."
  exit 1
fi

echo "1. Getting Afif's latest work from GitHub (main)..."
git checkout main
git pull origin main
if ! grep -q 'RunningBatches = \[\]string{"2023"}' backend/internal/auth/validation.go; then
  echo "❌ Afif's 3/1 commit is not on main yet. Ask Afif to push first."
  exit 1
fi
if [ ! -d "backend/internal/course" ]; then
  echo "✅ This part is already on main. Nothing to do."
  exit 0
fi

echo "2. Setting your Git name/email..."
read -r -p "Your GitHub email (press Enter for editingshop005@gmail.com): " EMAIL
git config user.name "Usama"
git config user.email "${EMAIL:-editingshop005@gmail.com}"

echo "3. Creating branch usama/cleanup-3-1..."
git checkout -B usama/cleanup-3-1

echo "4. Adding the commit..."
# git am applies the patch as a real commit; -3 merges it safely with Afif's latest code.
if ! git am -3 "$HERE/patches/0001-remove-2-2-code-cse23-cr.patch"; then
  git am --abort || true
  echo "❌ The patch did not apply cleanly. Send this message to Afif."
  exit 1
fi
git commit --amend --reset-author --no-edit -q   # commit author = you

if command -v go >/dev/null 2>&1; then
  echo "5. Running Go tests..."
  (cd backend && go test ./...)
else
  echo "5. (Go not installed: skipping tests)"
fi

echo "6. Pushing to GitHub..."
git push -u origin usama/cleanup-3-1

echo "=========================================================="
echo "🎉 Done! Open GitHub and create a Pull Request:"
echo "   usama/cleanup-3-1  ->  main"
echo "   Copy the text from PR_DESCRIPTION.md into the PR."
echo "=========================================================="
