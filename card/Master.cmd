@echo off
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0prepare.ps1" -Role Master
if errorlevel 1 echo Vorbereitung fehlgeschlagen.
pause
