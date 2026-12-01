# DeskCare 1.10 빌드 및 배포 상태

버전 규칙: **1.9 → 1.10 → 1.11**.

## 현재 다운로드 상태

- **GitHub 소스코드:** 1.10 반영 완료
- **Windows Go 테스트·EXE 빌드:** GitHub Actions 성공
- **GitHub Actions EXE 아티팩트:** [성공한 빌드 및 다운로드](https://github.com/musclecat091029/desk_care/actions/runs/46578546169) 하단의 **Artifacts → deskcare-windows-unsigned-ci**를 누르세요 (ZIP 다운로드)
- **v1.10 Releases:** 아직 게시되지 않음. 워크플로의 릴리스 생성 단계에서 **HTTP 403 / Resource not accessible by integration** 오류
- 잘못 게시된 **v0.10 릴리스:** 아직 존재함. v1.10의 릴리스가 성공적으로 게시된 다음 삭제하도록 배포 스크립트에 설정했습니다.

## 릴리스 권한 해결 (저장소 소유자)

1. [저장소의 Actions 설정](https://github.com/musclecat091029/desk_care/settings/actions)으로 이동합니다.
2. **General → Workflow permissions**로 이동합니다.
3. 선택할 수 있다면 **Read and write permissions**를 선택하고 **Save**합니다.
4. [Publish DeskCare 1.10 워크플로](https://github.com/musclecat091029/desk_care/actions/workflows/publish-v1.10.yml)를 다시 실행합니다.

선택지가 비활성화되어 있거나 변경 뒤에도 HTTP 403 오류가 난다면 GitHub App/저장소 정책에서 릴리스 작성 권한이 막혀 있을 수 있습니다. 그런 경우 저장소 소유자가 릴리스를 직접 작성해야 합니다.

## 수동 릴리스 게시 (대안)

1. [New release](https://github.com/musclecat091029/desk_care/releases/new)를 엽니다.
2. 새 태그 **v1.10**, 제목 **DeskCare 1.10**을 지정합니다.
3. EXE 파일 이름이 반드시 **deskcare_window_1.10.exe**인지 확인하여 첨부합니다.
4. SHA-256 체크섬을 생성하여 함께 첨부합니다.
5. 코드 서명이 없고 Windows 실기기 보안 검증이 완료되지 않은 **Pre-release**임을 명시하고 게시합니다.

Windows 체크섬 확인:

    Get-FileHash .\deskcare_window_1.10.exe -Algorithm SHA256

**GitHub Actions 빌드에서 내려받은 EXE의 SHA-256:**
`744eccc29a4d29eeb6aca03423fcbf307e3eb8047352926e7ec031a8d974503c`

이 값은 2026-12-01 GitHub Actions 빌드 아티팩트에서 내려받아 확인한 해당 EXE 기준입니다.

릴리스가 성공하면 다운로드 링크:
- https://github.com/musclecat091029/desk_care/releases/tag/v1.10
- https://github.com/musclecat091029/desk_care/releases/download/v1.10/deskcare_window_1.10.exe

EXE에는 디지털 서명이 없어 SmartScreen 경고가 나올 수 있습니다. 중요한 파일은 반드시 백업하세요.
