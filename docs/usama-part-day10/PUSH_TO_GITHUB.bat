@echo off
REM SUST CSE 250 - Usama's push script for Windows: remove old 2/2 code, CR and elections for CSE 23 only
REM Usage: double-click, or  PUSH_TO_GITHUB.bat C:\path\to\proj250
setlocal
set "HERE=%~dp0"
set "REPO=%~1"
if "%REPO%"=="" set /p "REPO=Path to your cloned proj250 repository: "
cd /d "%REPO%" || (echo Folder not found & pause & exit /b 1)
if not exist ".git" (echo This is not the proj250 repository & pause & exit /b 1)
git diff --quiet || (echo You have uncommitted changes. Commit or stash them first. & pause & exit /b 1)
git diff --cached --quiet || (echo You have staged changes. Commit or stash them first. & pause & exit /b 1)

echo 1. Getting Afif's latest work from GitHub (main)...
git checkout main || goto fail
git pull origin main || goto fail
findstr /c:"RunningBatches = []string{\"2023\"}" backend\internal\auth\validation.go >nul || (echo Afif's 3/1 commit is not on main yet. Ask Afif to push first. & pause & exit /b 1)
if not exist "backend\internal\course" (echo This part is already on main. Nothing to do. & pause & exit /b 0)

echo 2. Setting your Git name/email...
set "EMAIL="
set /p "EMAIL=Your GitHub email (press Enter for editingshop005@gmail.com): "
if "%EMAIL%"=="" set "EMAIL=editingshop005@gmail.com"
git config user.name "Usama"
git config user.email "%EMAIL%"

echo 3. Creating branch usama/cleanup-3-1...
git checkout -B usama/cleanup-3-1 || goto fail

echo 4. Adding the commit...
git am -3 "%HERE%patches\0001-remove-2-2-code-cse23-cr.patch" || goto amfail
git commit --amend --reset-author --no-edit -q || goto fail

where go >nul 2>nul
if %errorlevel%==0 (
  echo 5. Running Go tests...
  pushd backend
  go test ./... || (popd & goto fail)
  popd
) else (
  echo 5. Go not installed: skipping tests
)

echo 6. Pushing to GitHub...
git push -u origin usama/cleanup-3-1 || goto fail
echo ==========================================================
echo Done! Open GitHub and create a Pull Request:
echo    usama/cleanup-3-1  -^>  main
echo    Copy the text from PR_DESCRIPTION.md into the PR.
echo ==========================================================
pause
exit /b 0

:amfail
git am --abort
echo The patch did not apply cleanly. Send this message to Afif.
:fail
echo Something failed. Nothing was pushed.
pause
exit /b 1
