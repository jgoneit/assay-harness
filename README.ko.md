<p align="center"><strong>assay-harness</strong><br />에이전트가 끝낸 변경을 기준선 대조와 브리프 한 장으로 1분 안에 믿을지 정합니다.</p>

<p align="center">
  <a href="https://github.com/jgoneit/assay-harness/releases"><img src="https://img.shields.io/github/v/release/jgoneit/assay-harness?display_name=tag&amp;label=release&amp;color=4F6CF7" alt="최신 릴리스" /></a>
  <a href="#설치"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux-arm64%20%C2%B7%20amd64-596579" alt="macOS·Linux, arm64·amd64" /></a>
  <a href="#설치"><img src="https://img.shields.io/badge/agents-Claude%20Code%20%C2%B7%20Codex%20%C2%B7%20agy-8A63D2" alt="Claude Code·Codex·agy" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-168975" alt="MIT 라이선스" /></a>
</p>

<p align="center"><a href="README.md">English</a> · <strong>한국어</strong> · <a href="https://jgoneit.github.io/assay-harness/">문서 사이트</a><br /><a href="#설치">설치</a> · <a href="#첫-사용">첫 사용</a> · <a href="#브리프-읽는-법">브리프 읽는 법</a> · <a href="#명령">명령</a> · <a href="#스킬">스킬</a> · <a href="#알려진-한계">알려진 한계</a> · <a href="docs/design.md">설계</a></p>

assay-harness는 Claude Code, Codex, agy 같은 코딩 에이전트가 끝낸 변경을 **코드를 다 읽지 않고도 믿을지 정할 수 있게** 해 주는 공용 검증 하네스입니다. 외부 의존성 0개의 Go 바이너리 하나와 초경량 스킬 묶음으로 그린필드와 브라운필드 모두를 다룹니다.

- **3단 대조(Control-vs-Sample) 하네스.** 변경 전 기준선(`baseline`)을 기록하고, 깨끗한 커밋에서 서브프로젝트 경로를 유지한 채 검증(`verify` · 재실행 없는 `brief`)하며, 위험한 변경에는 독립 리뷰(`review` 또는 `review import`)를 연결합니다.
- **사실은 assay-harness가 직접 확인해 맨 위에 드러냅니다.** 실행한 명령과 경로(`cwd`), 통과·실패와 기준선 대비 회귀 델타(기존 실패 vs 신규 회귀), 테스트 추가·줄어듦·삭제, 유효한 줄 참조(`path:line`·`path#La-Lb`), 브리프에 없는 변경 파일, 리뷰 신선도를 사실 줄에 박습니다.
- **판단은 에이전트가 다섯 자리에만 씁니다.** 코딩 절차는 잠그지 않되, 브라운필드 계약·규칙 원장·도달 가능 경로를 고치기 전에 고정하는 특화 스킬(`brownfield`, `decision-table`, `evidence`)을 제공합니다.

현재 버전은 **v0.2.1**(2026-12-17)이며, [Jaekit](https://github.com/jgoneit/jaekit) v1을 대체합니다. 인터랙티브 가이드: [jgoneit.github.io/assay-harness](https://jgoneit.github.io/assay-harness/).

## 왜 필요한가

브라운필드 현업에서 진짜 어려운 부분은 코드 작성 자체가 아니라 **기존 입력 계약 유지, 암묵적 레거시 업무 규칙 복원, 실제 도달 가능한 UI 시나리오 검증, 그리고 원래 깨져 있던 기존 오류와 이번 변경이 만든 신규 오류의 구분**입니다.

- 실제로 어떤 명령을 어느 디렉터리에서 돌렸고, 지금 커밋에서 통과했나?
- 원래 깨져 있던 실패가 그대로 유지된 것인가, 아니면 이번 변경이 새 회귀를 만들었나?
- 기존 테스트를 지우거나 줄이지 않았고, 브리프가 가리킨 줄이 실제로 `HEAD`에 있나?
- 에이전트가 혼자 정한 `[AUTO]`와 사람이 결정해야 할 `[ASK]`가 무엇인가?

assay-harness는 바이너리가 확인한 사실과 에이전트의 판단을 한 장에 분리해 60초 안에 머지·검토 판단을 내리게 합니다.

## 사용 흐름

```mermaid
%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
    actor You as 사람
    participant Agent as 에이전트
    participant AH as assay-harness

    You->>Agent: 맡길 변경
    opt 브라운필드 · 마이그레이션 · 기존 실패 있는 저장소
        Note over Agent: 호출자 계약표 · 분기 원장 · 도달 경로 고정
        Agent->>AH: baseline (기준 커밋 대조군 실행 기록)
        AH-->>Agent: 기준선 레코드 저장
    end
    Note over Agent: 구현 후 브랜치에 커밋
    Agent->>AH: verify (현재 cwd에서 실행, 기준선과 델타 비교)
    AH-->>Agent: 사실 줄(명령·델타·테스트 수)이 담긴 브리프
    Note over Agent: 다섯 질문 + 접은 근거 작성
    Agent->>AH: brief (테스트 재실행 없이 참조·리뷰 상태 갱신)
    opt 위험한 변경 (Track 2)
        Agent->>AH: review (단독) 또는 review import (clean-review 체인)
        AH-->>Agent: HEAD 트리의 검증된 리뷰 리포트
        Agent->>AH: brief (리뷰 최신 반영)
    end
    Agent->>You: brief.md를 본문으로 한 PR
    Note over You: 1분 동안 읽고 판단
```

## 브리프 예시

기본 언어는 한국어(`ko`)이며, `--lang en` 또는 `ASSAY_HARNESS_LANG=en` / `.assay-harness.json` `"lang": "en"`으로 영문 사실 줄과 영문 템플릿을 쓸 수 있습니다.

````markdown
<!-- assay-harness:facts -->
**자동 확인** `4c2e9a1` (변경 전 `b71d03f`) · 검증 **통과** (`pytest -q`, 12.4초) · 기준선 동치 통과 · 테스트 외 2파일 +38/-6 · 테스트 추가 1 · 수정 0 · 삭제 0 · 가리킨 줄 3/3 있음 · 브리프에 없는 변경 파일 0 · 리뷰 최신
<details><summary>검증 명령과 테스트 파일</summary>

`pytest -q` · 테스트 추가 1 +64/-0 · 수정 0 +0/-0 · 삭제 0 +0/-0
</details>
<!-- /assay-harness:facts -->

### 무엇이 바뀌었나
주문을 전액 취소하면 쓴 쿠폰이 다시 쓸 수 있는 상태로 돌아오며, 기존 부분 취소 동작은 그대로 유지된다.

### 가장 중요한 가정
부분 취소에서는 쿠폰을 되살리지 않는다. 사용자 확인: 이슈에서 "전액 취소만"으로 확인.

### 실제로 돌린 것
`pytest -q`가 기준선 동치로 통과했다(로컬 PostgreSQL). **만료된 쿠폰 분기에는 어떤 테스트도 닿지 않았다(코드로 따라감): 시드 데이터에 만료 쿠폰이 없다.**

### 직접 볼 곳
1. `shop/orders/cancel.py:41-63` — 취소와 쿠폰 복원이 한 트랜잭션인지.
2. `shop/coupons/models.py:88-97` — 복원 시 만료일 재검사 여부.

### 정해 주세요
- [ASK] 만료된 쿠폰도 복원해야 하나? 현재는 건너뛰고 로그만 남긴다.

<details><summary>자세한 근거</summary>

- Track 2 — 돈(쿠폰)과 상태 전이 변경.
- [AUTO] 복원된 쿠폰은 원래 만료일을 유지 — `shop/coupons/models.py:92`.
- 시나리오 → `test_full_cancel_restores_coupon`, `test_partial_cancel_keeps_coupon_used`, `test_double_cancel` (실제 로컬 PostgreSQL)
- 보지 않은 것: 결제 대행사 웹훅은 mock으로 대체.
- 리뷰: clean-review 라운드 import 완료(1 fixed, 0 rejected, 0 deferred).

</details>
````

## 브리프 읽는 법

| 순서 | 볼 곳 | 확인할 것 |
| --- | --- | --- |
| 1 | 맨 위 사실 줄 | 실제로 돈 **명령과 경로(`cwd`)**, 통과·실패 및 **기준선 회귀 델타**, 테스트 수정(`줄어듦`)·삭제, `가리킨 줄 N/M`, `브리프에 없는 변경 파일 0`, Track 2의 `리뷰 최신` |
| 2 | 정해 주세요 | 되돌리기 어려운 결정과 의도가 불명확한 기존 동작 `[ASK]` |
| 3 | 가장 중요한 가정 | 확인 근거(사용자 확인·돌려 봄·데이터 대조·코드 추적·추측) |
| 4 | 실제로 돌린 것 | 삭제·약화 테스트, 재시도 통과, 미도달 코드, 미수신·동일 계열 리뷰의 **굵은 글씨** |
| 5 | 직접 볼 곳 | 최대 3개 `path:a-b` 구간 |

## 설치

macOS와 Linux(`arm64`, `amd64`)를 지원합니다. Windows 바이너리는 제공하지 않습니다.

### 1. 바이너리

Go 1.26 이상이 있으면:

```sh
go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest
assay-harness version
```

Go 없이 설치하려면 [Releases](https://github.com/jgoneit/assay-harness/releases)에서 `assay-harness_<os>_<arch>`와 `SHA256SUMS`를 받습니다.

```sh
grep assay-harness_darwin_arm64 SHA256SUMS | shasum -a 256 -c -   # Linux는 sha256sum -c -
chmod +x assay-harness_darwin_arm64
mv assay-harness_darwin_arm64 /usr/local/bin/assay-harness
```

### 2. 스킬

사용하는 에이전트 호스트마다 플러그인을 설치합니다.

| 호스트 | 명령 |
| --- | --- |
| Claude Code | `claude plugin install assay-harness --marketplace jgoneit/assay-harness` |
| Codex | `codex plugin marketplace add jgoneit/assay-harness --ref main`, 이어서 `codex plugin add assay-harness@assay-harness` |
| agy | `agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin` |

산출물(`brief.md`, `last-verify.json`, `baselines/`, `reviews/`)은 `git rev-parse --path-format=absolute --git-path assay-harness`에 저장되어 작업 트리를 오염시키지 않고 linked worktree마다 격리됩니다. `.git`이 읽기 전용인 샌드박스에서는 절대경로 `ASSAY_HARNESS_DIR`을 지정해 분리할 수 있습니다.

### 업데이트

- 바이너리: `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest` 재실행(로컬 체크아웃에서는 `./scripts/sync-local.sh` 실행).
- Claude Code: `claude plugin marketplace update assay-harness` → `claude plugin update assay-harness@assay-harness` → 재시작.

## 첫 사용

```sh
# 1. 선택(브라운필드·기존 실패 있는 저장소): 수정 전 기준선 기록(브랜치 위라면 --worktree)
assay-harness baseline -- pytest -q

# 2. 기준 커밋보다 앞선 브랜치에 커밋 후 검증(루트 또는 서브프로젝트 경로에서)
git switch -c feat/coupon-restore
git add -A && git commit -m "Restore coupons on full cancellation"
assay-harness verify -- pytest -q

# 3. 브리프 편집 후 테스트 재실행 없이 참조·리뷰 상태만 즉시 갱신
$EDITOR "$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)"
assay-harness brief

# 4. Track 2: 단독 review 또는 검증된 clean-review 라운드 import 후 브리프 갱신
assay-harness review import docs/reviews/pr-1/01-impl docs/reviews/pr-1/02-delta
assay-harness brief
gh pr create --body-file "$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)"
```

| Track | 대상 | 필요한 것 |
| --- | --- | --- |
| 0 | 동작 불변의 사소한 변경(오타, 주석, 포맷) | 없음 |
| 1 | 기본 변경 | `verify`(브라운필드·기존 실패 시 `baseline` 포함)와 브리프 |
| 2 | 돈, 권한, 보안/SQL 하드닝, 상태 전이, 마이그레이션, 암묵 계약 많은 기존 코드, base `AGENTS.md`/`REVIEW.md`의 위험 영역 | Track 1 + 독립 리뷰(`review` 또는 `review import`) |

## 명령

### `assay-harness baseline`

```sh
assay-harness baseline [--base <ref>] [--worktree] [--lang ko|en] -- <cmd> [args...]
```

- 기준 커밋의 대조군 실행을 기록합니다(깨끗한 기준 커밋 위에서 직접 실행, 또는 `--worktree`로 격리된 임시 detached worktree에서 실행). Go, pytest, Jest/Vitest, Cargo, Gradle/JUnit, `node --test`의 실패 항목을 결정론적으로 추출합니다.
- 통과(`exit 0`)와 기존 실패(`exit 1`) 모두 기준선 레코드를 저장합니다. `2`(사용법·실행 불가)·`3`(거부)·`4`(저장소 변경·git 중단)는 저장하지 않습니다.

### `assay-harness verify`

```sh
assay-harness verify [--base <ref>] [--lang ko|en] -- <cmd> [args...]
```

- 깨끗한 커밋과 `base != HEAD`를 요구합니다(`origin/HEAD` → `origin/main` → `main` → `origin/master` → `master` 순 merge-base 해석).
- 호출한 서브프로젝트 `cwd`를 그대로 보존해 명령을 실행하며, 실행 명령과 `cwd`를 접기 위 사실 줄에 바로 노출합니다.
- `(base, cwd, cmd)` 기준선이 있으면 `parity_pass`, `fixed`, `unchanged_fail`(양쪽 모두 구조화된 실패 항목이 추출되고 신규 실패가 0일 때만), `unparsed_fail`(세부 항목 미식별), `regressed` 델타를 표시합니다.
- CommonMark 펜스 코드블록 인식 파서로 `` `path:line` ``, `` `path:a-b` ``, `` `path#La-Lb` ``를 검사해 에러 로그의 홀수 백틱이 파싱을 깨지 않습니다.
- **Post-verify 훅(`ASSAY_HARNESS_POST_VERIFY_HOOK`)**: 절대경로 실행 파일을 저장소 루트에서 5초 프로세스 그룹 타임아웃으로 실행하고 정렬된 단일 행 JSON을 `stdin`으로 넘깁니다.

  ```json
  {"base":"9f8e7d6...","baseline":"parity_pass","brief":{"digest":"...","refs":6,"refs_ok":6,"unmentioned":0},"command":["go","test","./..."],"cwd":".","duration_ms":1820,"event":"verify","exit_code":0,"head":"a1b2c3d...","other":{"added":85,"deleted":12,"files":3},"result":"pass","review":"fresh","review_stats":{"deferred":0,"disputed":0,"duplicate":0,"fixed":2,"rejected":0,"rounds":2},"tests":{"added":26,"changed":1,"deleted":0,"new":1,"removed":7},"tree":"5e6f7a8...","version":"0.2.1"}
  ```

  ```sh
  #!/bin/sh
  out="$HOME/.local/share/assay-harness"
  mkdir -p "$out" && jq -c --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg repo "$PWD" \
    '{ts: $ts, repo: $repo, verify: .}' >> "$out/verify.jsonl"
  ```

| exit | 뜻 |
| --- | --- |
| 0 | 통과 |
| 1 | 검증 명령 실패(사실 줄과 기준선 델타는 기록) |
| 2 | 사용법·설정·브리프·기준선 레코드 오류, 또는 명령 시작 불가 |
| 3 | 거부: 미커밋 변경, `base == HEAD`, 기준 커밋 없음, Git 저장소 아님 |
| 4 | 실행이 저장소를 바꿈, 또는 git 실패·중단 |

### `assay-harness brief`

```sh
assay-harness brief [--base <ref>] [--lang ko|en]
```

- 테스트를 다시 돌리지 않고 수 밀리초 안에 `brief.md`의 줄 참조, 미언급 파일, 리뷰 신선도(보류·기각 건수 포함)를 갱신합니다.
- `last-verify.json`이 현재 `(HEAD, Base, Tree)`와 일치할 때만 이전 검증 결과를 유지하며 `"event": "brief"`로 Post-verify 훅을 발송해 불필요한 테스트 재실행 없이 최종 브리프·리뷰 상태를 수집기에 반영합니다. 일치하지 않으면 `검증 **미실행**`을 적고 `exit 1`을 반환하며 훅은 호출하지 않습니다.

### `assay-harness review` 및 `assay-harness review import`

```sh
assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...
assay-harness review import [--base <ref>] <round-dir>...
```

- **단독 `review`**: `git cat-file --batch` O(1) 메모리 스트리밍으로 커밋된 `HEAD`의 `chmod a-w` 스냅샷을 만들어 `claude`/`codex`를 실행합니다(`GIT_DIR=/dev/null`, 심볼릭 링크 평문화, `base` 커밋의 `REVIEW.md` 로드, 256KiB 패킷 상한, 10분 제한). 같은 `(HEAD, base)`에 순차 실행한 리뷰어 결과는 덮어쓰지 않고 병합합니다.
- **구조화 리뷰 `review import`**: 외부 `clean-review/round/v1` 라운드 디렉터리(`round.json`, `findings.json`, `ledger.jsonl`)를 결정론적으로 검증합니다. `base`에서 `HEAD`(또는 `HEAD^{tree}`)까지 끊김 없는 `impl` → `delta` 체인, 리뷰어 완료/waive, 모든 지적의 처리(`fix` 조상 커밋 확인·`reject` 근거·`defer` 대상 및 인용·순환 없는 `duplicate`)를 통과해야만 검증된 저장소 경로와 보류·기각(`reject`/`defer`) 요약을 포함한 리포트를 기록하고, 보류·기각이 있으면 사실 줄에 `리뷰 최신 (보류·기각 N건)`을 표시합니다. 하나라도 빠지면 `exit 1`로 거부합니다.

### `assay-harness version`

```sh
assay-harness version   # 또는 --version / -v
```

### 설정

저장소 루트의 선택 파일 `.assay-harness.json`(`DisallowUnknownFields`):

```json
{"reviewers": ["codex"], "lang": "ko"}
```

## 스킬

| 스킬 | 적용 시점 | 정의하는 것 |
| --- | --- | --- |
| `assay-harness` (핵심) | 위험한 브라운필드 작업 전, 변경 마무리·PR 생성 시 | 3단 대조(`baseline` → `verify`/`brief` → `review`/`review import`), Track 0/1/2, 60초 브리프 |
| `brownfield` | 레거시·SQL 하드닝·마이그레이션·UI 회귀 코드 수정 전 | 호출자 입력 계약표, 분기 1:1 원장(`KEEP`/`CHANGE`/`[ASK]`), 도달 가능 경로와 전후 스냅샷, 증상 덮기(밴드) 대신 도메인·어댑터 경계 분리(단일 진실 원천), 결정론적 린터 래칫 |
| `decision-table` | 다중 조건 규칙이나 미명시 요구사항 | 결정표, 자주 빠지는 5가지 틈, 추천 답과 함께 한 번에 묻는 질문 |
| `evidence` | 버그 수정·보안 패치·리팩터링 | `baseline`과 `verify`로 증명하는 전후 재현 및 동치 증거 |

## 알려진 한계

v0.2.1 기준입니다.

- 사실 줄의 `리뷰 최신`은 로컬 리포트 표에 대한 서명 없는 표시입니다(단 `review import`는 기록 전 전체 커밋 체인과 지적 처리를 검증합니다).
- 줄 참조 검사는 `HEAD`에 해당 줄이 존재하는지만 확인하며 의미적 타당성은 보지 않습니다.
- 기준선 실패 항목 추출은 주요 러너 형식(Go, pytest, Jest/Vitest, Cargo, Gradle/JUnit, `node --test`)을 인식하며, 미인식 러너의 양쪽 실패는 신규 회귀 0건으로 주장하지 않고 `unparsed_fail`로 표기합니다.
- 테스트 분류는 파일명·폴더 규칙 기반(`*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`, `*Test.java`, `*Tests.java`, `*IT.java`, `test/`, `tests/`, `__tests__/`, `spec/`, `testdata/`)이며 Rust 인라인 `#[cfg(test)]`는 `other`로 집계됩니다.
- `setsid`로 새 세션에 분리된 자손 프로세스는 프로세스 그룹 종료에 걸리지 않습니다.

## Jaekit v1과의 관계

| | Jaekit v1 | assay-harness v0.2.1 |
| --- | --- | --- |
| 다스리는 것 | 에이전트 절차(계획서, 경로 잠금, 실행 예산) | 검증 가능한 전후 대조 결과(기준선 델타, 브리프, 독립 리뷰) |
| 남는 산출물 | SPEC, PLAN, REVIEW, PROGRESS, 실행 로그 | 브리프 한 장(`brief.md`) + 비추적 기준선·리뷰 기록 |
| 크기 | 제품 Go 약 2만 5천 줄, 명령 24개 | 표준 라이브러리 전용 Go 3,200줄 이하, 명령 5개 |

## 문서

| 문서 | 내용 |
| --- | --- |
| [문서 사이트](https://jgoneit.github.io/assay-harness/) | 인터랙티브 PR 브리프 워크벤치, 3단 대조 아키텍처, 한국어 레퍼런스 가이드 |
| [docs/design.md](docs/design.md) | 결정 요약, v0.2.0 개정 내역, 명령 계약, 비목표 |
| [docs/workflow.md](docs/workflow.md) | 역할, 단계와 관문, PR 흐름, 오너 결정 |
| [AGENTS.md](AGENTS.md) | 이 저장소에서 일하는 에이전트용 규칙 |

## 개발

```sh
scripts/check.sh
npm --prefix site run verify
```

| 대상 | 상한 |
| --- | --- |
| 제품 Go | 3,200줄 |
| 테스트 Go | 3,200줄 |
| `AGENTS.md` | 80줄 |
| 핵심 스킬 | 80줄 |
| 선택 스킬 | 각 50줄 |

라이선스: [MIT](LICENSE)
