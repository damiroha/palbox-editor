@echo off
setlocal
cd /d "%~dp0"
set "PALBOX_GO=go"
where go >nul 2>&1
if errorlevel 1 (
  set "PALBOX_GO=%TEMP%\palworld-editor-go-1.23.12\go\bin\go.exe"
  if not exist "%TEMP%\palworld-editor-go-1.23.12\go\bin\go.exe" goto missing_go
)
echo Building PalboxEditor.exe...
"%PALBOX_GO%" build -tags production -trimpath -ldflags "-H=windowsgui" -o PalboxEditor.build.exe .
if errorlevel 1 goto failed
move /y "PalboxEditor.build.exe" "PalboxEditor.exe" >nul
if errorlevel 1 goto failed
echo Build complete: PalboxEditor.exe
pause
exit /b 0
:missing_go
echo Go 1.23 or newer is required. Install Go or add it to PATH.
goto failed
:failed
echo Build failed. If the editor is running, close it and try again.
pause
exit /b 1
