# DeskCare 2.0 배포

DeskCare 2.0은 Windows 10/11 64비트용 서명되지 않은 포터블 실행 파일입니다.

**공식 GitHub v2.0 릴리스:** https://github.com/musclecat091029/desk_care/releases/tag/v2.0

[deskcare_window_2.0.exe 다운로드](https://github.com/musclecat091029/desk_care/releases/download/v2.0/deskcare_window_2.0.exe) · [SHA256SUMS.txt 다운로드](https://github.com/musclecat091029/desk_care/releases/download/v2.0/SHA256SUMS.txt)

Windows PowerShell에서 SHA-256 확인:

```powershell
Get-FileHash .\deskcare_window_2.0.exe -Algorithm SHA256
```

GitHub Actions의 Windows 테스트·빌드가 통과하여 v2.0을 **사전 출시(Pre-release)**로 게시했습니다. 바이너리는 코드 서명이 없으며 Windows SmartScreen 경고가 나타날 수 있습니다. Windows 실기기 보안·안정성의 포괄적인 검증이 완료된 제품이라고 주장하지 않습니다.

Go 소스는 같은 폴더의 패키지로 구성되어 있으므로 임의로 이동하지 말고, Go 1.23 및 Python 3을 설치한 후 프로젝트 루트에서 `build_windows.bat`을 실행합니다.
