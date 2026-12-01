# DeskCare 1.11 — Windows 실행 파일 배포

**GitHub v1.11 사전 출시(Pre-release) 게시 완료**

- [Windows 64비트 EXE 다운로드](https://github.com/musclecat091029/desk_care/releases/download/v1.11/deskcare_window_1.11.exe)
- [릴리스 상세](https://github.com/musclecat091029/desk_care/releases/tag/v1.11)
- [SHA-256 체크섬](https://github.com/musclecat091029/desk_care/releases/download/v1.11/SHA256SUMS.txt)
- [소스코드](https://github.com/musclecat091029/desk_care)

빌드 이름: `deskcare_window_1.11.exe`. Windows용 Go 테스트, 정적 검사, JS 문법 확인 및 빌드를 통과했습니다. 릴리스 파일은 2026-12-01 GitHub Actions에서 생성했습니다.

PowerShell에서 해시 확인:

```powershell
Get-FileHash .\deskcare_window_1.11.exe -Algorithm SHA256
```

검사 결과를 릴리스의 `SHA256SUMS.txt`와 비교하세요. GitHub 빌드와 로컬 빌드는 컴파일 환경 차이로 체크섬이 서로 다를 수 있습니다.

이번 버전에서는 보호 해제/재활성화를 **재실행 없이 즉시 적용**하며, 이전에 완료된 중복 검사는 자동 재검사합니다. 필수 시스템 보호는 유지됩니다.

**주의:** 디지털 서명되지 않은 사전 출시 빌드로 SmartScreen 경고가 표시될 수 있습니다. Windows 실기기의 포괄적인 안정성·보안 검증을 완료한 제품은 아닙니다. 중요한 자료는 백업 후 사용하세요.

버전 표기는 `1.9 → 1.10 → 1.11 → 1.12` 순서를 따릅니다.
