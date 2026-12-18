# assay-harness 설계 (v0.3.0)

- 상태: **v0.3 개정안** · 기준일 2026-12-18 (Go CLI 아카이브: `v0.2.1`, 초판 2026-11-30)
- 한 문장: **바이너리·훅·상태머신 없이**, 5개의 짧은 마크다운 스킬만으로 에이전트가 초기 해부·설계 정렬과 변경 전 계약 고정을 거쳐 깨끗한 커밋에서 프로젝트 자체 테스트를 검증하고 사람이 60초 안에 판단할 1페이지 브리프를 작성하게 만든다.

## 1. 왜 v0.3.0에서 Go 바이너리와 훅을 걷어냈는가

`Jaekit v1`(Go 2.46만 줄 + 검사 도구·계약서)의 과도한 절차 통제와 유지보수 역전을 반성하며 `assay-harness` v0.1~v0.2(Go 1,175줄 → 3,182줄)로 경량화했지만, 실사용에서 두 가지 구조적 비용이 다시 드러났다.

1. **메타-하네스 세금(Harness Tax)**: Go 바이너리(`3,182줄`)와 바깥의 리뷰 원장·훅 스크립트가 맞물리면서, 제품 코드보다 하네스 자체의 파서·경로 해시·훅 호환성 엣지 케이스를 고치는 데 시간과 리뷰 라운드가 소모됐다.
2. **모델 역량 상승과 절차 마찰**: 최신 프론티어 모델(Claude Opus 5.5, Gemini 4 등)은 50줄 안팎의 명확한 스킬 계약만 주어져도 깨끗한 커밋 검증, 브라운필드 계약 고정, 60초 브리프 작성을 스스로 수행한다. 반면 `Stop` 훅과 다중 라운드 리뷰 게이트는 중간 탐색 커밋이나 빠른 반복 작업에서 마찰을 만들었다.

이에 `v0.2.1` 태그에 결정론적 Go CLI를 영구 보관하고, `v0.3.0`은 **코드 0줄 순수 마크다운 스킬 플러그인**으로 전환했다.

## 2. 아키텍처 구성

| 구성 요소 | 경로 | 역할 | 예산 상한 |
| --- | --- | --- | --- |
| 핵심 스킬 | `plugin/skills/assay-harness/SKILL.md` | 오너십·클린 아키텍처, Track 0/1/2, 3단 흐름(Before → Verify & Brief → Track 2 Challenge), 60초 브리프 규격 | ≤ 80줄 |
| 선택 스킬 4종 | `plugin/skills/{architect,brownfield,decision-table,evidence}/SKILL.md` | 초기 코드·역사 해부(`how`/`why`)·설계 대안 2~3개 비교·`grill-me`식 플랜 인터뷰, 브라운필드 계약·분기 원장, 다중 조건 결정표, 버그·리팩터링 전후 증거 | `architect` ≤ 35줄 · 나머지 각 ≤ 50줄 |
| 3호스트 매니페스트 | `plugin/plugin.json`, `plugin/.claude-plugin/plugin.json`, `plugin/.codex-plugin/plugin.json`, `.claude-plugin/marketplace.json`, `.agents/plugins/marketplace.json` | Claude Code · Codex · agy 플러그인 배포 메타데이터 (버전 단일 일치) | JSON 검증 |
| 저장소 검증 | `scripts/check.sh` | Go 코드 0줄 확인, 스킬 줄 예산, YAML frontmatter, 은퇴 CLI 문구 부재, 매니페스트 버전 일치 검사 | CI(Ubuntu/macOS) |
| 문서 사이트 | `site/` | 정적 가이드 문서 및 인터랙티브 1분 브리프 비교 워크벤치 (GitHub Pages) | `npm run verify` |

## 3. 3단 흐름 (Zero-Code)

1. **Stage 0~1 — Dissect & Before**: 방향이 불확실하거나 낯선 코드라면 `architect`로 실행 경로(`how`)·Git 역사(`why`)를 해부하고 설계 대안 2~3개를 비교해 사람만 답할 수 있는 설계 분기만 `grill-me`식으로 먼저 합의한다. 레거시·마이그레이션·기존 실패 스위트에서는 수정 전에 호출자 계약표·분기 1:1 원장(`KEEP`/`CHANGE`/`UNCLEAR -> [ASK]`)을 정리하고, base 커밋(또는 임시 `git worktree`)에서 프로젝트 검증 명령의 기준 출력을 먼저 확인한다.
2. **Stage 2 — Verify & Brief**: 브랜치에 깨끗하게 커밋(`git status --short` 비어 있음)한 뒤 프로젝트 자체 검증 명령을 실행하고 실행 후에도 트리가 변조되지 않았는지 확인한다. Git 메타데이터와 실제 출력으로 `$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md`(미추적)를 작성한다.
3. **Stage 3 — Challenge (Track 2)**: 돈·권한·보안·상태 전이·마이그레이션·암묵 계약 브라운필드 변경에서는 **호스트 네이티브 읽기 전용 서브에이전트 1회**에 구현 서사를 뺀 `git diff <base>..HEAD`·`AGENTS.md`/`REVIEW.md`·외부 소비자 포인터만 넘겨 결함(증상 덮기, 경계 누수, 중복 불변식, 계약 깨짐)을 찾고, 수정 또는 보류·기각 근거를 `<details>`에 남긴다.

## 4. 비목표 헌법

1. 플러그인 안에 실행 바이너리, 호스트 `Stop` 훅, 다중 라운드 리뷰 상태머신을 다시 넣지 않는다.
2. 스킬 줄 예산(`AGENTS.md` 80줄, 핵심 스킬 80줄, `architect` 35줄, 나머지 선택 스킬 각 50줄)을 넘기지 않는다.
3. 에이전트의 코딩·디버깅 절차를 잠그지 않는다. 결과의 모양(60초 브리프)과 클린 아키텍처 경계 기준만 적는다.
4. 머지 게이트는 프로젝트 CI와 사람이 맡는다. AI 리뷰는 단발·권고 수단이다.
