@echo off
setlocal
cd /d "%~dp0"
set "PALBOX_GO=go"
where go >nul 2>&1
if errorlevel 1 (
  set "PALBOX_GO=%TEMP%\palworld-editor-go-1.23.12\go\bin\go.exe"
  if not exist "%TEMP%\palworld-editor-go-1.23.12\go\bin\go.exe" goto missing_go
)
echo Starting Palbox Editor from current source...
"%PALBOX_GO%" run -tags production .
if errorlevel 1 goto failed
exit /b 0
:missing_go
echo Go 1.23 or newer is required. Install Go or add it to PATH.
:failed
echo Could not start the editor.
pause
exit /b 1
