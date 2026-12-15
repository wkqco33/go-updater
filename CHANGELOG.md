# 변경 이력 (Changelog)

이 문서는 [Keep a Changelog](https://keepachangelog.com/ko/1.1.0/) 형식과
[유의적 버전](https://semver.org/lang/ko/)을 따릅니다. 여기의 버전 번호는 Git 태그이자
릴리스 바이너리의 버전(`gu --version`)과 일치합니다.

## [Unreleased]

## [0.4.0] - 2026-12-15

### Added

- `gu private`, `gu private config`처럼 하위 명령만 가진 명령은 인자 없이 실행하면
  도움말을 출력하고, 알 수 없는 하위 명령은 종료 코드 `2`로 실패합니다.
- 실패한 실행 오류(종료 코드 1)에 저장소 이슈 링크를 한 줄 안내합니다(`--quiet`는 생략).
- `gu list --check-latest`로 `go.dev`의 최신 안정 버전과 설치된 버전을 비교합니다.
  최신 버전이 설치되어 있으면 `(설치됨)`, 아니면 `(설치 가능: gu install)`을
  함께 출력합니다.
- `gu list --json --check-latest`는 `latest`와 `latest_installed` 필드를 추가하며,
  플래그를 쓰지 않으면 기존 JSON 형식을 그대로 유지합니다.

### Changed

- 도움말과 사용법/인자/플래그 오류 문구를 한국어로 통일했습니다
  (`Usage:` → `사용법:`, `print help` → `도움말 출력` 등).
- 설치되어 있지 않은 버전 오류가 입력값을 그대로 보여주고 `gu list`를 안내합니다
  (예: `버전 9.9.9이(가) 설치되어 있지 않습니다. 'gu list'로 설치된 버전을 확인하세요`).
- `TERM=dumb`이면 색상 출력과 진행률을 끕니다.
- `install --dir` 도움말을 "이번 설치에만 적용할 설치 루트"로 명확히 했습니다.
- `private sync`/`private clean` 플래그 기본값을 `--help`에 표시합니다.

### Fixed

- Ctrl-C(SIGINT)나 SIGTERM을 받으면 다운로드·압축 해제·모듈 동기화를 중단하고
  임시 디렉터리를 정리한 뒤 종료 코드 `130`으로 종료합니다. 이전에는 프로세스가
  즉시 종료되어 `/tmp/go-updater-*` 임시 디렉터리가 남을 수 있었습니다.
- 프라이빗 캐시 설정/메타데이터 파일을 `0600` 권한으로 임시 파일 + rename으로
  저장합니다.
- 명령을 얕은 복사해 writer를 바꿀 때 원본 명령의 help/오류 출력 경로가 바뀌던
  어댑터 문제를 수정했습니다.
- `go.mod`의 최소 Go 버전을 1.26.12로 올려 `net/http`·`crypto/x509` 등 표준
  라이브러리 취약점이 있는 1.26.8 빌드를 더 이상 사용하지 않습니다.

## [0.3.0] - 2026-09-25

### Added

- `gu env` 명령군을 추가했습니다: `init`(셸 코드 출력), `show`(상태 확인),
  `set`(환경 파일 + 시작 파일 연결), `unset`(설정 제거).
- `gu env init`은 `zsh`, `bash`, `sh`, `fish`, `powershell`, `cmd`별 인용 규칙에 맞는
  코드를 출력하며, `$`·백틱·따옴표가 있는 경로도 `eval`/`source` 시 확장되지 않습니다.
- `gu env set`은 `$XDG_CONFIG_HOME/gu/env.*` 파일과 시작 파일의 gu 블록만 관리하고,
  수정 전 백업(`.gu-backup`)을 남기며 반복 실행해도 블록이 중복되지 않습니다.
- Windows에서는 `setx` 대신 `[Environment]::SetEnvironmentVariable('Path', ..., 'User')`로
  사용자 PATH를 갱신합니다.
- `gu env set --goroot`/`--gopath`, `gu env init --module`로 GOROOT/GOPATH/프라이빗
  모듈 캐시 변수를 선택적으로 설정할 수 있습니다.
- 설치 후 안내가 `gu env init`/`gu env set`을 우선 안내하도록 바뀌었습니다.

### Changed

- `XDG_CONFIG_HOME`이 설정되면 `gu env`가 관리하는 환경 파일 위치를
  `$XDG_CONFIG_HOME/gu/env.*`로 사용합니다.

### Security

- `gu env set`은 손상된 시작 파일(끝 마커 누락, 중복 블록)을 수정하지 않고 거부하며,
  쓰기는 임시 파일 + rename으로 수행해 중단 시에도 셸 설정이 잘리지 않습니다.

## [0.2.0] - 2026-09-12

### Added

- 전역 플래그를 추가했습니다: `--yes`/`-y`, `--no-input`, `--quiet`/`-q`,
  `--no-color`, `--dry-run`/`-n`, `--home`.
- `gu list --json`, `gu version --json` 기계 판독 출력을 추가했습니다.
- 설정·데이터 위치를 `GU_HOME`, 프라이빗 모듈 캐시 기본 위치를 `XDG_CACHE_HOME`으로
  재정의할 수 있습니다.
- `gu install`, `gu clean`, `gu private clean`에 `--dry-run` 계획 출력을 추가했습니다.
- 서브커맨드 도움말에 전체 실행 경로와 예시·문서 링크를 추가했습니다.
- CI에 태그 push 테스트, fuzz 스모크, `govulncheck`, Dependabot을 추가했습니다.
- 릴리스에 빌드 provenance 증명(SLSA 계열 attestation)을 추가했습니다. 아카이브
  내부 레이아웃은 기존 설치 도구 호환을 위해 바이너리 단일 파일로 유지합니다.

### Changed

- 진행·상태 메시지는 stderr, 결과는 stdout으로 분리했습니다. 다운로드 진행률은 stderr가
  TTY이고 `--quiet`가 아닐 때만 출력합니다.
- 여러 버전을 지우는 파괴적 작업(`clean --all`, `clean --unused`, `clean --system`,
  `private clean --all`)은 확인 프롬프트를 거치며, 비대화형 환경에서는 `--yes`를
  요구합니다.
- 종료 코드를 분리했습니다: 성공 `0`, 실행 오류 `1`, 사용법 오류 `2`.
- `gu install`, `gu list`, `gu use`, `gu clean`이 `--home`/`GU_HOME` 루트를 공유합니다.
- 릴리스 파이프라인이 빌드 전에 테스트를 실행하고, 체크아웃 자격 증명을 남기지 않으며,
  공유 빌드 캐시를 사용하지 않습니다.
- 문서 파일 이름을 `CHANGE_LOG.md`에서 `CHANGELOG.md`로 변경했습니다.

### Fixed

- `gu install 1.2`가 최신 버전(예: `go1.27.x`)을 설치하던 버전 접두사 매칭 버그를
  수정했습니다. 부분 버전 요청은 같은 마이너의 안정 패치만 선택합니다.
- `gu clean <설치되지 않은 버전>`과 활성 버전 삭제 시도가 결과 대신 stderr 경고로
  출력되도록 수정했습니다.
- `gu private env` 출력을 POSIX 단일 인용부호로 이스케이프해 `eval` 시 `$`·백틱 확장을
  차단했습니다.
- `--dir`로 설치한 루트를 `list`/`use`/`clean`이 보지 못하던 불일치를 `--home`으로
  정리했습니다.

### Security

- 빌드 최소 Go 버전을 1.26.8로 올렸습니다. 이전 1.26.1로 빌드한 바이너리는 표준
  라이브러리 취약점(`archive/tar`, `crypto/tls`, `crypto/x509` 등, go1.26.2에서
  수정)의 영향을 받았습니다. CI는 `govulncheck`로 회귀를 막습니다.
- 아카이브 추출은 경로 탈출과 비정규 엔트리를 거부합니다(기존 동작 유지, 테스트 보강).
- 외부 명령 실행 대상을 `go`로 고정했습니다.
- 캐시 전체 삭제가 파일 트리를 두 번 순회하지 않고 한 번에 측정·삭제하도록 변경했습니다.

## [0.1.5] - 2026-08-23

### Added

- 플랫폼별 릴리스 아카이브(Linux/macOS/Windows, amd64/arm64)와 SHA-256 checksum을
  추가했습니다.
- `internal/cli` 어댑터로 출력·홈·HTTP 경계를 주입할 수 있게 해 테스트를 강화했습니다.

### Changed

- TDD 커버리지를 확대하고 플랫폼 설치·아카이브 추출·fuzz 테스트를 추가했습니다.
- Go 파일 줄바꿈을 LF로 고정해 Windows에서도 `gofmt` 검사가 일관되게 통과합니다.

### Fixed

- 릴리스 생성이 저장소 체크아웃에 의존하지 않도록 수정했습니다.

## [0.1.4] - 2026-08-02

### Changed

- `install` 명령을 리팩터링하고 테스트를 추가했습니다.

## [0.1.3] - 2026-08-02

### Added

- winget으로 설치된 Go 감지·제거와 Windows 정션 폴백을 추가했습니다.

### Fixed

- Windows에서 기존 `current` 링크 교체가 실패할 때 실행 명령을 함께 출력하도록
  수정했습니다.

## [0.1.2] - 2026-08-01

### Added

- `private` 명령 그룹(`config init|set|show`, `sync`, `env`, `clean`)과 프라이빗 모듈
  캐시 기능을 추가했습니다.
- `clean --system`이 macOS에서 go.dev `.pkg` 설치 흔적(`/usr/local/go`,
  `/etc/paths.d/go`, `pkgutil` 리시트)을 개별 감지·정리합니다.
- Homebrew로 설치된 Go는 감지만 하고 `brew uninstall go`를 안내합니다.

### Changed

- 빌드·테스트 관리 도구를 `Makefile`에서 `Taskfile.yml`로 전환하고 바이너리 이름을
  `gu`로 변경했습니다.
- README와 명령어 레퍼런스를 갱신했습니다.

### Removed

- 기존 설치 기능을 `install` 명령으로 통합했습니다.

## [0.1.1] - 2026-03-18

### Added

- Go 버전 파싱·비교 유틸리티와 다운로드 진행률 표시를 추가했습니다.

## [0.1.0] - 2026-03-18

### Added

- `go.dev/dl/?mode=json` 기반 릴리스 조회, OS/아키텍처 매칭, 다운로드·SHA256 검증·
  압축 해제를 구현했습니다.
- `version` 명령과 `--debug` 로깅 플래그를 추가했습니다.
