# 작업 방식

assay-harness를 **만드는 동안** Claude·Codex·agy가 일하는 방식. 제품 설계는 [design.md](design.md).

## 1. 역할

| 누구 | 맡는 일 | 하지 않는 일 |
| --- | --- | --- |
| **Claude** (리드) | 설계 문서, 작업 조각 정의(조각마다 결정표 + 수용 테스트 이름), Go 구현: `verify`(실행·재확인·헤더·브리프·참조 대조)와 그 `cmd` 연결, `SKILL.md`·README·AGENTS.md, 통합, 오너 보고 | 자기 구현의 리뷰 |
| **agy** | Go 구현: `gitx`, `review`(패킷·스냅샷·리뷰어 어댑터)와 그 `cmd` 연결 + table-driven 테스트, 디버깅 | 자기 PR 리뷰 |
| **Codex** | Day 1 CLI 스모크(3종 argv), 플러그인 매니페스트 검증(`claude`·`agy plugin validate`, Codex 설치), PR마다 "불필요한 가드·예산" 감사, 리뷰어(2026-12-01부터는 오너 결정 5에 따라 쓰지 않음) | 핵심 경로 단독 구현 |
| **오너** | 이름·공개·태그·머지, dogfood 대상, 60초 검수 체감 | — |

- Go는 패키지별로 나눈다: `gitx`·`review`는 agy, `verify`는 Claude, 점검·감사는 Codex(오너 결정, 2026-11-30). 한쪽이 멈추면(agy quota 429 등) 그 조각은 다른 쪽이 이어받고 PR에 적는다.
- 구현한 세션은 리뷰로 치지 않는다. 리뷰는 매 라운드 claude의 새 읽기 전용 세션으로 한다(오너 결정 5).
- 동시 브랜치는 최대 2개, 패키지가 겹치지 않게 나눈다(`gitx`·`review` ↔ `verify`·`plugin`·문서).
- 작업자는 Herdr `hc run` 템플릿(`codex-worker`, `agy-worker`)으로 띄우고 결과는 Markdown 파일로 받는다.

## 2. 단계와 관문

| 단계 | 기간 | 범위 | 수용 확인 |
| --- | --- | --- | --- |
| **Phase 0** | Day 1 | 골격, CI, 모델 CLI 스모크 | `scripts/check.sh` 로컬·CI 통과. 임시 폴더에서 claude·codex·agy 읽기 전용 argv를 실행해 결과(성공 여부, 파일 무변경)를 PR에 기록 |
| **Phase 1** | Day 2~5 | `verify`, 스킬, 플러그인 매니페스트 | 아래 시나리오 테스트 전부 통과, 제품 Go ≤700줄, `claude plugin validate`·`agy plugin validate` 통과. 이 저장소 PR부터 `assay-harness verify` 사용 |
| **관문 A** | Day 6~7 | 실사용 2건(이 저장소 1 + 오너 Brownfield 저장소 A 1) | 헤더 사실 오류 0건. 오너가 브리프만 60초 읽고 4문항(무엇이 바뀌었나 · 가장 중요한 가정 · 실제로 돈 명령 · 직접 열 파일)에 답함. 못 하면 기능을 더하지 말고 템플릿을 줄여 한 번 더 |
| **Phase 2** | Day 7~9 | `review` | 가짜 CLI 테스트(성공, 실행 파일 없음, 비0 종료, 시간 초과, 상한 초과, 원본 변경 → exit 4)와 헤더의 리뷰 fresh/stale/none 통과. 실제 CLI 3종으로 이 저장소 PR 1건 리뷰. 제품 Go ≤1,200줄 |
| **Phase 3** | Day 10 | Brownfield 1건 더 + 삭제 PR + v0.1.0 | 쓰면서 불편했던 항목을 지우는 PR 1개(순 감소). 태그는 오너 지시가 있을 때만 |
| **Phase 4** | 2주 실사용 뒤 | 저장소 밖 관측 | 훅(시나리오: 상대경로 무시, 5초 초과, 실패해도 exit 불변)은 그 2주 동안 기록을 쌓으려고 먼저 냈다(오너 결정, 2026-12-02, [design §2](design.md#2-세-제안의-쟁점과-결정)). 저장소 밖에 쌓인 훅 기록과 호스트 전사본을 `clickhouse local`로. 초안 04의 3문항(시간·토큰이 새는 곳, 사람 개입이 잦은 곳, 반복 재작업)부터 |

**Phase 1 시나리오 테스트** (실제 `git init` 저장소, mock 없음): 깨끗한 통과 · 명령 실패 · dirty 거부 · `--allow-dirty` 표시(Phase 3에서 옵션째 지움) · ref 없음 · 명령이 파일을 만들면 exit 4 · 새 테스트 / 기존 테스트 변경 / 기존 테스트 삭제가 이름으로 보임 · rename · 브리프 생성과 재실행 시 같은 바이트 · 참조 대조(존재, 줄 범위 밖, 없는 파일) · 미언급 파일 수.

**Phase 4에서 세지 않는 것** (수집이 쌓이는 동안 기준이 데이터에 맞춰 바뀌지 않게 먼저 적는다):
- 토큰 수, 실행 횟수, PR 수, 지적 수 같은 양은 사람·에이전트·모델의 점수로 쓰지 않는다. 양은 목표가 되는 순간 부풀려진다. 토큰과 시간은 새는 곳을 찾는 데만 쓰고, 리뷰 지적의 처리(fix · reject · defer · duplicate) 비율은 리뷰 설정을 바꿀지 정하는 근거로만 쓴다.
- 환경 실패(네트워크, 설치, 권한, 저장소 상태)와 코드 실패를 합쳐 세지 않는다. 합치면 준비 문제가 모델이나 에이전트의 실패로 읽힌다. 훅의 `result`만으로는 둘이 나뉘지 않는다: `fail`에는 둘 다 들어 있고, `usage`는 명령이 돈 뒤에도 나온다([설계 §5](design.md#5-assay-harness-verify)의 exit 표).
- 재작업과 사람 개입을 세는 식, 훅 기록과 전사본을 잇는 법은 실제 기록을 본 뒤 정하고, 정한 날과 함께 여기에 적는다. 그 전에는 위 둘만 지킨다.
- 바이너리는 이 중 아무것도 세거나 저장하지 않는다(`AGENTS.md` 규칙 8). 센 결과는 저장소 밖에 둔다.

## 3. PR 흐름

1. 조각 1개 = 브랜치 1개(`feat/<slug>`, `fix/<slug>`) = PR 1개. production Go 순증 ≤300줄. 테스트는 test Go 예산(1,500줄)이 막는다.
2. 구현 → `scripts/check.sh` → (Phase 1 이후) `assay-harness verify -- scripts/check.sh` → 브리프(Git 디렉터리의 `assay-harness/brief.md`) 작성(접기 위 다섯 답 + 접은 근거, [설계 §6](design.md#6-검수-브리프)).
3. PR 본문 = 브리프 + 한 줄 `prod Go before→after (net ±N / 1200) · test Go ±N · docs ±N`.
4. 리뷰 (Track 1·2 모두): 라운드마다 claude 리뷰어를 쓴다(오너 결정 5). clean-review 스킬이나 `assay-harness review --reviewer claude`. 리뷰어가 결과를 못 내면 PR에 이유를 적는다. Track 2(정의는 핵심 스킬, 이 저장소의 위험 영역은 `AGENTS.md`)는 지적이 0건이 될 때까지가 아니라 fix한 지적이 다시 확인될 때까지 라운드를 반복한다.
   - 지적마다 한 줄을 PR 본문의 접은 근거에 적는다(댓글이 아니다): `R<회차> <리뷰어>@<커밋 7자> 구현=<claude|codex|agy> [<high|medium|low>] <fix|narrow|reject|defer|dup:R<k>> — <지적> (<이유 또는 고친 커밋>)`. `구현`은 그 회차가 본 커밋을 쓴 쪽이다. 한 줄에 리뷰어 하나, 처리 하나다: 패널에서 여럿이 같은 것을 짚으면 리뷰어마다, 한 지적을 나눠 처리하면 처리마다 한 줄을 쓴다. 지적이 없는 회차도 처리 자리에 `none`을 쓴 한 줄을 남긴다. `narrow`는 경우를 더하지 않고 계약을 좁혀 닫은 것(`AGENTS.md` 규칙 1), `dup:R<k>`는 k회차에 처리한 전제가 근거 없이 다시 온 것이고, 틀린 지적은 `reject`다. 심각도는 리뷰어가 쓴 것을 셋 중 가장 가까운 것으로 옮기고, 없으면 대괄호째 뺀다. PR에 달린 자동 리뷰 봇의 지적은 회차 자리에 `bot`을 쓴다. 구현한 세션이 스스로 찾은 것은 리뷰가 아니라서 적지 않는다.
5. 머지는 오너. 오너가 상시 허락을 주면 CI 통과 + 지적 처리 완료 시 Claude가 머지한다.

## 4. 검증 명령과 예산

검증 명령은 하나: `scripts/check.sh`. CI도 같은 파일을 돈다.

`scripts/check.sh`는 두 단계만 돈다: `go vet ./...`, `go test -race -count=1 ./...`. 첫 실패에서 멈춘다.

형식(gofmt)과 예산은 셸이 아니라 `go test` 안의 `budget_test.go`가 본다. 대상은 Git이 추적하거나 추적할 `.go` 파일(`git ls-files --cached --others --exclude-standard`)이고, `git`이 실패하면 테스트가 실패한다.

| 예산 | 상한 | 읽지 못하면 |
| --- | --- | --- |
| gofmt 형식 (`go/format`) | 차이 0 | 실패 |
| 제품 Go 줄 수 (`_test.go`·`testdata/` 밖) | Phase 1은 700, Phase 2부터 1,200 | 실패. 0줄로 세어져도 실패 |
| 테스트 Go 줄 수 | 1,500 | 실패 |
| `go list -m all`의 모듈 | 이 모듈 하나 (`require`나 `go.work`로 다른 모듈이 끼면 실패) | 실패 |
| `AGENTS.md` | 80줄 | 실패 |
| 핵심 `SKILL.md` (Day 5에 추가) | 70줄 | 실패. 파일이 없어도 실패 |
| 선택 스킬 `plugin/skills/*/SKILL.md` (결과 약속 PR에 추가) | 각 40줄 | 실패 |

- 셸에서 Go 테스트로 옮긴 이유: `sh`에는 `pipefail`이 없어, 파이프 앞쪽 명령(예: 인덱스가 깨진 `git ls-files`)의 실패가 통과로 바뀐다(PR #1 리뷰에서 재현). Go 테스트는 두 OS에서 같은 코드로 돌고 읽기 오류가 곧 실패다.
- Git이 무시하는 개인 폴더(`.local/`)는 검증 입력이 아니다. 추적 중인 점 폴더는 센다: Go는 `internal/.x` 같은 패키지도 import해 빌드한다(재현).
- 작업 트리에서 지웠지만 아직 stage하지 않은 파일은 건너뛴다. 그 밖의 읽기 오류는 실패다.

- 줄 수는 `gofmt` 뒤 물리 줄 수. 한 줄 압축으로 피할 수 없다.
- 상한에 닿으면 먼저 지울 것을 고른다. 새 파서·분류기·호환 계층으로 해결하지 않는다.
- 모델 CLI 실제 호출은 테스트에 넣지 않는다(가짜 실행 파일). 실제 스모크는 단계마다 1회 손으로.

## 5. 첫 10 작업일

1. **Day 1** (Claude + Codex): 공개 저장소 `jgoneit/assay-harness`에 `go.mod`(`github.com/jgoneit/assay-harness`), `cmd/assay-harness`, AGENTS.md, CLAUDE.md, `scripts/check.sh`, CI. 3개 CLI 읽기 전용 argv 스모크, `agy plugin validate`로 Claude 형식 호환 확인.
2. **Day 2** (agy): `internal/gitx` — HEAD, tree, merge-base, status(제외 경로 포함), `--name-status`·`--numstat -z -M`.
3. **Day 3** (Claude): `verify` 실행·재확인·exit 코드, 테스트 경로 2분류.
4. **Day 4** (Claude): 헤더 렌더링, 브리프 생성·마커 교체, 참조 대조. `--json`·훅은 Phase 1 예산 때문에 Phase 4로 옮겼다(훅은 오너 결정으로 2026-12-02에 앞당겼다). **이날부터 이 저장소 PR에 `assay-harness verify`.**
5. **Day 5** (Claude + Codex): `SKILL.md`, 매니페스트 3종, 3호스트 설치 확인. 브리프 템플릿은 Day 4에 바이너리(`internal/verify/brief.md`)로 들어갔다.
6. **Day 6** (오너 + Claude): 관문 A 첫 실사용 — 오너 Brownfield 저장소 A Track 1 작업 1건.
7. **Day 7** (agy): `review` 패킷, 상한, `git archive` 스냅샷, 원본 무변경 확인. 관문 A 결과로 템플릿 정리.
8. **Day 8** (agy + Codex): 리뷰어 어댑터 3종, 시간 초과, 리포트, 가짜 CLI 테스트.
9. **Day 9** (Claude): 실제 CLI 3종으로 자기 PR 리뷰, `verify`의 fresh/stale 연결 확인.
10. **Day 10** (전체): DB 경계가 있는 오너 Brownfield 저장소 B Track 2 작업 1건, 불편 항목 삭제 PR, v0.1.0 준비.

## 6. 오너 결정

| # | 결정 | 권고 | 다른 안 |
| --- | --- | --- | --- |
| 1 | 제품·바이너리·저장소 이름 | **결정됨 (2026-11-30): `assay-harness`.** 실행 파일도 `assay-harness`(`assay`는 기존 CLI와 충돌, [design §3](design.md#3-기술-스택)) | — |
| 2 | 네이티브 Windows | **결정됨: 폐기.** macOS·Linux만, Windows는 WSL 안내 | — |
| 3 | 저장소와 공개 | **결정됨: 공개 저장소 `jgoneit/assay-harness`** (2026-11-30), MIT 라이선스(v1과 같음). v1 `jgoneit/jaekit`은 그대로 두고 `v1-final` 태그로 보관(태그는 오너 지시 때) | — |
| 4 | 첫 Brownfield 대상 | **결정됨: Track 1 오너 Brownfield 저장소 A, Track 2 DB 경계가 있는 오너 Brownfield 저장소 B** (실제 이름은 Git이 무시하는 개인 폴더에만 기록) | — |
| 5 | 리뷰어 | **결정됨: 제품에는 기본값·필수 리뷰어 없음**, `--reviewer`나 `reviewers` 설정으로 `claude`·`codex` 중에서 고른다. agy 리뷰어는 실사용에서 제때 답한 적이 없어 지웠다(2026-12-01, #14). **이 저장소의 리뷰는 오너가 달리 말할 때까지 claude만** 쓴다(2026-12-01) | — |

다섯 가지 모두 정해졌다. 태그는 오너 지시로만 단다(v0.1.0, v0.1.1: 2026-12-01, v0.1.2: 2026-12-02).

## 7. 로컬 기록

- `.local/`은 Git 무시. `.local/inputs/v2-draft/`는 오너 초안 사본, `.local/proposals/{claude,codex,agy}.md`는 이번 재설계의 독립 제안 원문.
- 작업 중 기록은 브리프 1장이 전부다. 타임라인·세션 요약 문서를 만들지 않는다.
- 공개 문서와 커밋 메시지에 대화 인용, 로컬 설정 경로, 개인 계획 기록을 넣지 않는다.
