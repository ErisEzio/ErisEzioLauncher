@echo off
rem Compile l'installateur (Go 1.21 ou plus). Il faut d'abord placer dans payload\ :
rem   ErisEzioLauncher.exe (le launcher compilé) et Guide_Launcher_Bot_Peche.pdf
go build -ldflags "-s -w -H windowsgui" -o ErisEzioLauncher-Setup.exe .
if %errorlevel%==0 echo Compilation terminee : ErisEzioLauncher-Setup.exe
pause
