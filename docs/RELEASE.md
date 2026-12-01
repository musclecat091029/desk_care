# DeskCare 1.10 배포

**최신 버전:** 1.10 (버전 순서: 1.9 → 1.10 → 1.11)

GitHub 배포 링크:
- [릴리스 페이지](https://github.com/musclecat091029/desk_care/releases/tag/v1.10)
- [Windows EXE](https://github.com/musclecat091029/desk_care/releases/download/v1.10/deskcare_window_1.10.exe)
- [SHA-256 체크섬](https://github.com/musclecat091029/desk_care/releases/download/v1.10/SHA256SUMS.txt)

**이 문서의 링크는 v1.10 릴리스 게시가 완료된 이후 유효합니다.** 릴리스에 EXE가 있는지 확인하세요.

이번 버전은 중복 목록에서 ‘보관용 보호’ 표시를 제거했지만, **중복 그룹의 마지막 1개 보존과 시스템·프로그램 보호 규칙은 유지**합니다.

배포 실행 파일은 디지털 서명이 없어 SmartScreen 경고가 나타날 수 있으며, Windows 실기기에서의 포괄적인 안정성·보안 검증은 별도로 필요합니다. 중요한 파일을 백업한 뒤 사용하세요.

Windows PowerShell에서 체크섬 확인:

    Get-FileHash .\deskcare_window_1.10.exe -Algorithm SHA256

릴리스 페이지의 SHA256SUMS.txt와 비교하세요.

빌드: Go 1.23, Python 3을 준비하고 프로젝트 루트에서 build_windows.bat을 실행합니다. 고양이 아이콘 리소스는 assets/windows/에 있습니다.

과거의 **v0.10은 잘못 등록된 버전 표기**였으며, 과거 **v2.0은 이전 번호 체계**에서 게시된 버전입니다. 기존 2.0 사용자는 1.10을 한 번 수동으로 설치해야 합니다.
