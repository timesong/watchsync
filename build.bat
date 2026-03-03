@echo off
setlocal EnableDelayedExpansion

:: ─────────────────────────────────────────────────────────────────────────────
::  watchsync build script for Windows
::  Usage:
::    build.bat               -- build for current machine (windows/amd64)
::    build.bat all           -- cross-compile for all platforms
::    build.bat test          -- run unit tests
::    build.bat test-race     -- run unit tests with race detector
::    build.bat vet           -- run go vet
::    build.bat clean         -- remove build artifacts
:: ─────────────────────────────────────────────────────────────────────────────

set BINARY=watchsync
set DIST=dist

:: Resolve version from git tag, fall back to "dev"
for /f "delims=" %%i in ('git describe --tags --always --dirty 2^>nul') do set VERSION=%%i
if "%VERSION%"=="" set VERSION=dev

set LDFLAGS=-s -w -X main.version=%VERSION%

set CMD=%~1
if "%CMD%"=="" set CMD=build

goto :%CMD% 2>nul || (
    echo [ERROR] Unknown target: %CMD%
    goto :usage
)

:: ─── build (local windows/amd64) ─────────────────────────────────────────────
:build
echo [build] Building %BINARY%.exe  (windows/amd64)  version=%VERSION% ...
set CGO_ENABLED=0
go build -ldflags "%LDFLAGS%" -o %BINARY%.exe .
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Build failed.
    exit /b %ERRORLEVEL%
)
echo [build] OK ^-^> %BINARY%.exe
goto :eof

:: ─── build-all (cross-compile) ───────────────────────────────────────────────
:all
if not exist %DIST% mkdir %DIST%

call :_cross linux   amd64 ""
call :_cross linux   arm64 ""
call :_cross windows amd64 .exe

echo.
echo [build-all] Artifacts in .\%DIST%\
dir /b %DIST%
goto :eof

:_cross
set _OS=%1
set _ARCH=%2
set _EXT=%3
set _OUT=%DIST%\%BINARY%-%_OS%-%_ARCH%%_EXT%
echo [build-all] %_OS%/%_ARCH% ^-^> %_OUT%
set CGO_ENABLED=0
set GOOS=%_OS%
set GOARCH=%_ARCH%
go build -ldflags "%LDFLAGS%" -o %_OUT% .
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Cross-build failed for %_OS%/%_ARCH%.
    exit /b %ERRORLEVEL%
)
set GOOS=
set GOARCH=
goto :eof

:: ─── test ────────────────────────────────────────────────────────────────────
:test
echo [test] Running unit tests ...
go test ./... -count=1 -timeout 60s
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Tests failed.
    exit /b %ERRORLEVEL%
)
echo [test] All tests passed.
goto :eof

:: ─── test-race ───────────────────────────────────────────────────────────────
:test-race
echo [test-race] Running unit tests with race detector ...
go test ./... -count=1 -race -timeout 60s
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Race tests failed.
    exit /b %ERRORLEVEL%
)
echo [test-race] All tests passed.
goto :eof

:: ─── vet ─────────────────────────────────────────────────────────────────────
:vet
echo [vet] Running go vet ...
go vet ./...
if %ERRORLEVEL% neq 0 (
    echo [ERROR] go vet found issues.
    exit /b %ERRORLEVEL%
)
echo [vet] OK
goto :eof

:: ─── clean ───────────────────────────────────────────────────────────────────
:clean
echo [clean] Removing build artifacts ...
if exist %BINARY%.exe   del /f /q %BINARY%.exe
if exist coverage.out   del /f /q coverage.out
if exist %DIST%         rmdir /s /q %DIST%
echo [clean] Done.
goto :eof

:: ─── usage ───────────────────────────────────────────────────────────────────
:usage
echo.
echo Usage: build.bat [target]
echo.
echo   (no args)    Build watchsync.exe for windows/amd64
echo   all          Cross-compile: linux/amd64, linux/arm64, windows/amd64
echo   test         Run all unit tests
echo   test-race    Run all unit tests with race detector
echo   vet          Run go vet
echo   clean        Remove build artifacts
echo.
exit /b 1
