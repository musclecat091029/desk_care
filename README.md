# DeskCare

Windows 노트북을 위한 **저장공간 분석·안전한 파일 정리 프로그램**

**v2.0** · Windows 10/11 (64비트) · 한국어 · 포터블 EXE

> **Windows EXE 다운로드:** [deskcare_window_2.0.exe](https://github.com/musclecat091029/desk_care/releases/download/v2.0/deskcare_window_2.0.exe) · [GitHub v2.0 릴리스 및 SHA-256](https://github.com/musclecat091029/desk_care/releases/tag/v2.0). **현재는 코드 서명 및 Windows 실기기 종합 검증 전의 사전 출시(Pre-release)**입니다.

## 주요 기능

| 기능 | 설명 |
| --- | --- |
| 용량 분석 | 파일 유형별 저장공간 확인, 전체 파일 탐색 |
| 스마트 정리 | 큰 파일, 오래된 파일, 오래된 다운로드, 설치 파일 확인 |
| 중복 검사 | SHA-256 해시로 내용이 같은 중복 파일 확인 |
| 설치된 앱 | Windows 등록 앱 목록, 용량, 등록된 설치 경로 표시 |
| 안전한 정리 | 보호 조건을 충족하는 파일만 사용자가 선택 후 휴지통 이동 |
| **GitHub 업데이트 확인** | 실행 시 + 실행 중 24시간마다 최신 릴리스 점검, 새 버전 알림 |
| **보호 해제 안내** | 명시적 확인 후 TXT·CSV·MD의 추가 보호만 해제, 핵심 보호 유지 |
| **라이트·다크모드** | 기본 흰색 종이 스타일과 다크모드, 사용자 선택 기억 |

## 2.0의 업데이트 안내

- 앱 실행 시 GitHub의 공개 **Releases** 정보를 조회합니다.
- 최신 버전 태그가 **현재 실행 버전보다 높고, 해당 버전의 EXE가 릴리스에 첨부된 경우에만** 앱 안에 알림이 표시됩니다.
- 상단 **↻ 업데이트**로 직접 확인할 수도 있습니다. 인터넷 연결이 없어도 파일 분석·정리는 가능합니다.
- 업데이트는 **공식 릴리스 페이지로 이동**해 사용자가 직접 확인합니다. EXE 자동 다운로드·실행·무단 설치는 하지 않습니다.
- 앱이 꺼져 있는 동안에는 확인하지 않습니다. Windows 시스템 알림이나 백그라운드 서비스는 제공하지 않습니다.

## 보호 설정

기본값은 **자동 보호 켜기**입니다. 보호 해제 안내창에 동의하면 사용자가 분석한 일반 폴더에서 TXT·CSV·Markdown 파일을 추가로 선택할 수 있습니다.

**시스템·프로그램·설치·압축·설정·백업·개발·클라우드 및 링크 경로는 해제할 수 없습니다.** 중복 파일의 마지막 사본을 지키는 규칙도 유지합니다. 프로그램을 다시 시작하면 추가 보호가 자동으로 켜집니다.

## 실행

1. [GitHub Releases](https://github.com/musclecat091029/desk_care/releases)에서 실제로 게시된 최신 EXE를 확인합니다.
2. 이전 DeskCare를 종료하고 새 EXE를 실행합니다.
3. **폴더 선택 → 분석 → 결과 확인 → 필요한 파일만 휴지통으로 이동** 순서로 사용합니다.

코드 서명이 없는 EXE는 Windows SmartScreen 경고가 표시될 수 있습니다. 출처·체크섬·백신 검사 결과를 확인하세요. 중요한 자료는 별도 백업을 권장합니다.

## 개발

Go 1.23 / Python 3 (아이콘 포함 빌드 시)

```powershell
go test ./...
.\build_windows.bat
```

소스 구조는 `main.go`, `updates.go`, `safety*.go`, `platform_*.go`, `ui/`, `assets/windows/`, `scripts/`, `*_test.go`입니다.

[사용법](docs/USAGE.md) · [안전](docs/SAFETY.md) · [보안](docs/SECURITY.md) · [배포](docs/RELEASE.md) · [변경 기록](CHANGELOG.md)

**라이선스:** 아직 별도로 지정되지 않았습니다.
