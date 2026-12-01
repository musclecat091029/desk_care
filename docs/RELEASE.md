# DeskCare 1.11 배포

버전은 **1.9 → 1.10 → 1.11** 순서로 올라갑니다.

현재 소스코드: [GitHub 저장소](https://github.com/musclecat091029/desk_care).

Windows 64비트 실행 파일명은 `deskcare_window_1.11.exe`입니다. [GitHub Actions](https://github.com/musclecat091029/desk_care/actions)에서 빌드 결과의 **Artifacts**를 통해 다운로드하거나, 릴리스가 게시된 뒤 [v1.11 페이지](https://github.com/musclecat091029/desk_care/releases/tag/v1.11)에서 받을 수 있습니다.

GitHub Actions의 Releases 게시 기능은 저장소의 워크플로 쓰기 권한이 필요합니다. `HTTP 403 Resource not accessible by integration` 오류가 발생하면, 저장소 소유자가 **Settings → Actions → General → Workflow permissions → Read and write permissions**를 확인하고 다시 실행해야 합니다. 변경 권한이 없으면 저장소 소유자가 직접 릴리스를 게시할 수 있습니다.

테스트: `go test ./...`, `go vet ./...`. Windows 빌드: `build_windows.bat` (Go 1.23+, Python 3).

**서명되지 않은 테스트용 EXE**로 SmartScreen 경고가 표시될 수 있습니다. 중요한 파일은 먼저 백업하세요.
