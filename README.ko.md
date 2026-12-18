<p align="center"><strong>assay-harness</strong><br />바이너리·훅 없이 마크다운 스킬만으로 변경을 깔끔하게 검증하고 60초 안에 PR을 판단합니다.</p>

<p align="center">
  <a href="https://github.com/jgoneit/assay-harness/tags"><img src="https://img.shields.io/github/v/tag/jgoneit/assay-harness?label=version&amp;color=4F6CF7" alt="Latest tag" /></a>
  <a href="#설치"><img src="https://img.shields.io/badge/runtime-zero--code%20skills-0F766E" alt="Zero-code skills" /></a>
  <a href="#설치"><img src="https://img.shields.io/badge/agents-Claude%20Code%20%C2%B7%20Codex%20%C2%B7%20agy-8A63D2" alt="Claude Code, Codex and agy" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-168975" alt="MIT license" /></a>
</p>

<p align="center"><a href="README.md">English</a> · <strong>한국어</strong> · <a href="https://jgoneit.github.io/assay-harness/">문서 사이트</a><br /><a href="#설치">설치</a> · <a href="#동작-흐름">동작 흐름</a> · <a href="#브리프-읽는-법">브리프 읽는 법</a> · <a href="#스킬-구성">스킬 구성</a> · <a href="#알려진-한계">알려진 한계</a> · <a href="docs/design.md">설계 문서</a></p>

**assay-harness**는 Claude Code, Codex, Antigravity(`agy`)를 위한 **코드 0줄 마크다운 스킬 플러그인**입니다. 에이전트를 무거운 바이너리나 `Stop` 훅으로 억지 통제하지 않고, **사람이 PR을 검수하고 검증하는 시간을 60초로 줄이는 것** 하나에 집중합니다. 인터랙티브 가이드: [jgoneit.github.io/assay-harness](https://jgoneit.github.io/assay-harness/).

- **60초 1페이지 PR 브리프.** Git 내부 비공개 경로(`$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md`)에 작성해 그대로 `gh pr create --body-file`로 제출합니다. 접기 위 5개 항목만으로 무엇이 바뀌었는지, 핵심 가정의 출처, 실제 실행과 미검증·약화 테스트 경고, 직접 볼 최대 3곳, 사람 결정(`[ASK]`)을 바로 파악하고 상세 근거는 `<details>`에 접어 둡니다.
- **바이너리 0, 훅 마찰 0.** 오직 Git, 프로젝트 자체 테스트·린트 명령, 호스트 네이티브 읽기 전용 서브에이전트만 사용합니다. `go install`이나 턴을 막는 `Stop` 훅 없이 Java/Spring, TypeScript, Python, Go, Rust 어느 저장소에서나 바로 동작합니다.
- **완결된 SDD 흐름과 클린 경계.** 총 **150줄 미만 5개 스킬**이 절차를 잠그지 않으면서도 명세 전 구조 틀 잡기·의사결정 합의, 호출자 계약표·base 기준선 고정, 도메인·어댑터 클린 경계 수정, 그리고 확인하지 못한 부분의 굵은 글씨 고지까지 한 흐름으로 연결합니다.

## 왜 필요한가

실무 브라운필드 시스템에서는 코드를 짜는 시간보다 **변경이 기존 시스템을 깨뜨리지 않았는지 검수하고 확신하는 시간**이 훨씬 크게 듭니다.

- 기존 호출자 입력 계약과 암묵적 레거시 업무 규칙이 그대로 유지됐는가?
- 원래 깨져 있던 테스트와 이번 변경으로 새로 생긴 회귀가 분리됐는가?
- 깨끗한 커밋에서 프로젝트의 실제 검증 명령이 워킹트리 변조 없이 통과했는가?
- 에이전트가 임의로 내린 판단(`[AUTO]`)과 사람이 정해야 할 결정(`[ASK]`)이 숨겨지지 않았는가?

이론상으로는 바이너리와 강한 훅으로 에이전트를 통제하는 편이 안전해 보이지만, 현실은 깨져 있는 레거시 테스트·예외 상황·샌드박스 제약 투성이입니다. 과도한 게이트는 에이전트가 본질적인 위험 대신 게이트 통과 형식만 맞추게 만듭니다. `assay-harness`는 결정론적 강제를 **프로젝트 자체의 테스트·린트(CI)**에 맡기고, 에이전트가 확인한 것과 확인하지 못한 것을 60초 안에 투명하게 드러내는 데 집중합니다.

## 동작 흐름

```mermaid
%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
    actor You as 사람
    participant Agent as 코딩 에이전트
    participant Sub as 읽기 전용 서브에이전트

    You->>Agent: 작업 요청
    opt SDD 사전 틀 잡기 · 브라운필드 · 기존 실패 스위트
        Note over Agent: 현행 흐름·커밋 이력 파악 · 구조 대안 2~3개 비교 · 미결 의사결정 합의 · 계약 및 base 기준선 고정
    end
    Note over Agent: 클린 경계에서 원인 수정 후 브랜치 커밋
    Note over Agent: 깨끗한 HEAD에서 프로젝트 검증 명령 실행 (git status 비어 있음)
    opt 고위험 변경 (Track 2)
        Agent->>Sub: git diff + AGENTS.md/REVIEW.md + 소비자 포인터 (구현 서사 제외)
        Sub-->>Agent: 깨지는 규칙 · 실패 시나리오 · path:line 지적
        Note over Agent: 유효 지적 수정 후 재커밋 · 검증 재실행
    end
    Note over Agent: .git/assay-harness/brief.md 1페이지 작성
    Agent->>You: gh pr create --body-file .git/assay-harness/brief.md
    Note over You: 접기 위 5개 항목을 60초 읽고 판단
```

## Track 0 · 1 · 2

| Track | 대상 | 요구되는 마감 기준 |
| --- | --- | --- |
| **Track 0** | 동작 변화 없는 사소한 변경(오타·포맷·주석) | `assay-harness` 생략 |
| **Track 1** | 일반 기능·버그 수정·리팩터링 | 깨끗한 커밋에서 프로젝트 검증 명령 실행(기존 실패 스위트는 base 대조 포함) + 1페이지 브리프 |
| **Track 2** | 돈·권한·보안/SQL 하드닝·상태 전이·마이그레이션·암묵 계약 많은 브라운필드·`AGENTS.md`/`REVIEW.md` 위험 영역 | Track 1 + 구현 서사를 배제한 네이티브 읽기 전용 서브에이전트 단발 리뷰 1회 |

## 브리프 읽는 법

PR 본문은 Git과 실제 검증 실행에서 뽑은 1줄 요약으로 시작하며, 접기 위 5개 항목(각 3문장 이하)과 접힌 근거로 구성됩니다(요약 라벨·섹션 제목·접기 라벨은 모두 사용자의 언어로 작성되며 `[AUTO]`와 `[ASK]` 표기만 원문 그대로 유지).

| 순서 | 위치 | 60초 안에 확인할 것 |
| --- | --- | --- |
| 1 | **맨 위 검증 요약 줄** | HEAD·base SHA, 실제 실행 명령·통과 여부·기준선 대조, 변경 파일 통계, Track, 리뷰 상태(보류·기각 건수 포함) |
| 2 | **정해 주세요** | 되돌리기 어려운 결정(데이터·권한·마이그레이션·공개 API)이나 모호한 기존 동작의 `[ASK]` |
| 3 | **가장 중요한 가정** | 틀리면 변경이 깨지는 전제와 출처(사용자 확인 · 돌려 봄 · 실제 데이터 · 코드 추적 · 추측) |
| 4 | **실제로 돌린 것** | 삭제·제외·건너뛴 테스트, 기대값 약화, 재시도 통과, 미도달 변경 코드, 기존 실패, 미수행·동일 계열 리뷰의 **굵은 표시** |
| 5 | **직접 볼 곳** | `HEAD` 기준으로 확인한 핵심 `path:a-b` 최대 3곳과 각 위험 |

상세 근거(Track 사유, `[AUTO]` 판단과 영향 범위, 사전 계약·분기 원장, 테스트 시나리오, Mock 경계, 변경 파일 전체 목록, Track 2 리뷰 처리 내역)는 `<details><summary>자세한 근거</summary>` 안에 접어 둡니다.

## 설치

바이너리 설치 없이 사용 중인 에이전트 호스트에 스킬 플러그인만 추가합니다.

### Claude Code

```text
/plugin marketplace add jgoneit/assay-harness
/plugin install assay-harness@assay-harness
```

업데이트:

```sh
claude plugin marketplace update assay-harness
claude plugin update assay-harness@assay-harness
```

### Codex

```sh
codex plugin marketplace add jgoneit/assay-harness --ref main
codex plugin add assay-harness@assay-harness
```

업데이트:

```sh
codex plugin marketplace upgrade assay-harness
```

### Antigravity (`agy`)

```sh
git clone https://github.com/jgoneit/assay-harness.git ~/plugins/assay-harness
~/plugins/assay-harness/scripts/sync-local.sh
agy plugin validate --strict ~/.gemini/config/plugins/assay-harness
```

업데이트:

```sh
git -C ~/plugins/assay-harness pull --ff-only
~/plugins/assay-harness/scripts/sync-local.sh
```

## 스킬 구성

5개 스킬이 `plugin/skills/`에 포함되며 `scripts/check.sh`가 줄 예산을 강제합니다.

| 스킬 | 적용 시점 | 정의하는 것 |
| --- | --- | --- |
| `assay-harness` (핵심, ≤80줄) | 위험한 브라운필드 작업, 변경 마무리·PR 생성 시 | 오너십·클린 아키텍처 기본 원칙, Track 0/1/2, base 대조·클린 커밋 검증, Track 2 클린 컨텍스트 네이티브 서브에이전트 리뷰, 60초 브리프 |
| `frame` (≤35줄) | SDD 시작, 낯선 레거시 탐색, 구조적 트레이드오프 검토 시 | 현행 실행 흐름·커밋 이력 파악, 구조 대안 2~3개 비교, 사람만 결정할 미결 사항을 추천 답안과 함께 일괄 합의 |
| `brownfield` (≤50줄) | 레거시·SQL 하드닝·마이그레이션·UI 회귀 수정 전 | 호출자 입력 계약표, 분기 1:1 원장(`KEEP`/`CHANGE`/`UNCLEAR -> [ASK]`), 도달 가능 UI 흐름, 도메인·어댑터 클린 경계 및 단일 진실 원천, 결정론적 린터 래칫 |
| `decision-table` (≤50줄) | 다중 조건 규칙이나 미명시 요구사항 | 결정표, 자주 빠지는 5가지 틈(개수·소속, 수명주기, 동시성, 허용값·유일성, 실패 후유증), 추천 답과 함께 한 번에 묻는 질문 |
| `evidence` (≤50줄) | 버그 수정·보안 패치·리팩터링 | 신고된 표면에서의 base(`git worktree`) 실패 → `HEAD` 통과 전후 재현 및 바깥 경계 동치 증거 |

## 알려진 한계

- **의도적으로 바이너리 강제를 두지 않습니다.** 설계 원칙상 에이전트가 직접 Git과 프로젝트 테스트 명령을 실행하고 요약 줄을 적습니다. 컴파일된 바이너리가 줄 번호 실존을 검증하거나 `Stop` 훅으로 세션을 막지 않으며, 최종 머지 게이트는 프로젝트 CI와 사람 리뷰가 맡습니다.
- **네이티브 서브에이전트 리뷰는 단발·권고 성격입니다.** 다중 라운드 원장 지연 없이 교차 파일 결함·증상 덮기·계약 깨짐을 빠르게 짚어 주며, 더 강한 다중 모델 격리 리뷰가 필요할 때는 별도 리뷰 도구를 수동으로 호출해 병행할 수 있습니다.
- **Go CLI 아카이브 (`v0.2.1`).** 바이너리 기반 사실 줄 고정·`baseline` 파서·post-verify 훅이 필요하다면 [`v0.2.1`](https://github.com/jgoneit/assay-harness/tree/v0.2.1) 태그를 그대로 사용할 수 있습니다.

## 저장소 검증

```sh
scripts/check.sh
npm --prefix site run verify   # site/ 변경 시
```
