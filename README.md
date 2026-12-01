# DeskCare 1.12

**Windows 10/11 (64비트) 저장공간 관리 앱** · 네이비 사이드바 · 흰색 종이 테마/다크모드 · 고양이 아이콘

## 1.12 개선 사항

- **자동 보호 스위치 유지:** 상단의 '자동 보호 사용'과 '보호 항목 표시' 스위치를 삭제하거나 숨기지 않았습니다.
- **항상 보이는 보호 버튼:** 사이드바에 '자동 보호: 켜짐/꺼짐' 버튼을 추가해 어느 화면에서도 바로 보호를 변경할 수 있습니다.
- **재실행 없는 보호 설정:** 분석 후 보호 해제 안내에 동의하면 현재 목록에 즉시 반영됩니다. 보호를 다시 켜는 것도 즉시 적용됩니다.
- **중복 자동 재검사:** 보호 설정이 바뀌면 이전에 검사를 완료한 중복 결과를 자동으로 다시 확인합니다. 중요한 파일/중복 그룹의 원본 1개는 보호합니다.
- **실행 시 새 버전 알림창:** 앱이 실행될 때 GitHub Releases를 자동 확인합니다. Windows EXE가 첨부된 새로운 버전이 있으면 업데이트 안내창이 열립니다.
- **이 버전 건너뛰기:** 안내창에서 체크하고 나중에를 누르면 해당 버전은 이후 실행 시 알리지 않습니다. 새 버전이 게시되면 다시 알립니다. 수동 업데이트 확인으로 건너뛰기를 해제할 수 있습니다.

## 다운로드 및 사용

**[DeskCare 1.12 Windows 실행 파일 다운로드](https://github.com/musclecat091029/desk_care/releases/download/v1.12/deskcare_window_1.12.exe)**

[GitHub v1.12 릴리스 상세](https://github.com/musclecat091029/desk_care/releases/tag/v1.12) · [SHA-256 체크섬](https://github.com/musclecat091029/desk_care/releases/download/v1.12/SHA256SUMS.txt)

GitHub Actions에서 테스트·Windows 빌드·사전 출시(Pre-release) 게시가 성공했고 EXE 및 체크섬 첨부를 확인했습니다. 현재 버전을 완전히 종료하고 새 버전을 한 번 실행하면 됩니다. **보호 스위치를 켜고 끌 때는 재실행할 필요가 없습니다.**

기본 보호 모드가 켜진 상태로 시작하고, 실행 중 보호 해제는 일반적인 TXT/CSV/MD 파일의 추가 보호만 완화합니다. Windows 시스템/프로그램/설정/백업/개발·동기화 경로 및 위험 확장자는 계속 차단됩니다. 삭제 전 백업을 권장합니다.

건너뛰기 선택은 Windows 사용자 설정 폴더의 `DeskCare/update_preferences.json`에 보관합니다. 클라우드에 개인 파일 목록을 전송하지 않습니다.

**버전 순서:** 1.9 → 1.10 → 1.11 → **1.12** → 1.13.

## 개발

Go 1.23, Windows 64비트, Python 3(아이콘 포함 빌드)

```powershell
go test ./...
.\build_windows.bat
```

자세한 안내: [사용 설명서](docs/USAGE.md) · [릴리스 안내](docs/RELEASE.md) · [보안 안내](docs/SECURITY.md) · [변경 내역](CHANGELOG.md).

**주의:** 실행 파일은 디지털 서명되지 않아 Windows SmartScreen 경고가 나타날 수 있습니다. Windows 실기기에서 충분한 보안/안정성 검증이 완료된 것으로 간주하면 안 됩니다.
