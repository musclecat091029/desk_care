# DeskCare 1.12 배포

버전 순서: **1.9 → 1.10 → 1.11 → 1.12**.

Windows 64비트 실행 파일명: `deskcare_window_1.12.exe`.

- [GitHub Releases](https://github.com/musclecat091029/desk_care/releases)
- [GitHub Actions Windows 빌드](https://github.com/musclecat091029/desk_care/actions)

**v1.12 릴리스 게시 완료:** [Windows EXE 다운로드](https://github.com/musclecat091029/desk_care/releases/download/v1.12/deskcare_window_1.12.exe) · [SHA256SUMS.txt](https://github.com/musclecat091029/desk_care/releases/download/v1.12/SHA256SUMS.txt) · [릴리스 상세](https://github.com/musclecat091029/desk_care/releases/tag/v1.12). GitHub Actions 테스트 및 Windows 빌드·사전 출시 게시가 성공했습니다.

GitHub Actions에 EXE가 빌드되어도 Releases가 없을 수 있습니다. 그런 경우 [Actions](https://github.com/musclecat091029/desk_care/actions)에서 성공한 Windows 빌드 하단의 Artifacts ZIP을 사용합니다.

PowerShell에서 다운로드 파일 검증:

```powershell
Get-FileHash .\deskcare_window_1.12.exe -Algorithm SHA256
```

체크섬은 실제 업로드된 배포 파일의 `SHA256SUMS.txt`와 비교하세요. 다른 컴파일 환경의 파일은 체크섬이 다를 수 있습니다.

**코드 서명되지 않은 테스트용 실행 파일**입니다. Windows 실기기의 종합 보안 검증은 별도이며 SmartScreen 경고가 표시될 수 있습니다.
