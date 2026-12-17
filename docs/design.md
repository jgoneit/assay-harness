# assay-harness 설계

- 상태: **v0.2.1 개정안** · 기준일 2026-12-17 (초판 2026-11-30) · 구현 진행 상태는 README에만 적는다 · 제품·저장소·실행 파일 이름 `assay-harness`. Jaekit v1을 대신하는 새 제품
- 입력: 오너 초안 5편(`.local/inputs/v2-draft/`), Claude·Codex·agy 독립 제안 3편(`.local/proposals/`, Git 무시)
- 작업 방식은 [workflow.md](workflow.md)

## 0. 한눈에

| 항목 | 결정 |
| --- | --- |
| 무엇 | 브라운필드 기준선 대조(`baseline`) → 깨끗한 커밋 검증(`verify` · `brief`) → 독립 리뷰(`review` · `review import`)를 거쳐 사람이 **브리프 한 장**으로 60초 안에 믿을지 정하게 돕는 Go 바이너리 1개 + 핵심 스킬 1개 + 특화 선택 스킬 3개 |
| 바이너리 | `assay-harness baseline`, `verify`, `brief`, `review` (`review import` 포함), `version` |
| 언어 | Go (`go.mod` `go 1.26`), 표준 라이브러리만, `require` 0개 |
| 설정 | 선택 파일 `.assay-harness.json`, 키 2개 (`reviewers`, `lang`: `"ko"`/`"en"`) |
| 산출물 | 비공개 폴더(기본 `git rev-parse --git-path assay-harness`, 또는 절대경로 `ASSAY_HARNESS_DIR` 아래 저장소별 해시 폴더)의 `brief.md`, `last-verify.json`, `baselines/*.json`, `reviews/<tree12>.md` |
| 저장하지 않는 것 | 이벤트 이력 로그, 토큰, 프롬프트·대화 원문. 관측은 저장소 밖 도구가 post-verify 훅으로 받는다 |
| OS | macOS, Linux. 네이티브 Windows 폐기 (WSL) |
| 줄 예산 | 제품 Go **3,200줄 하드 상한**, 테스트 Go **3,200줄 하드 상한**, `AGENTS.md` 80줄, 핵심 스킬 80줄, 선택 스킬 각 50줄. `scripts/check.sh`의 `go test`가 강제(매니페스트 버전 일치 포함) |
| 리뷰 | 일상은 호스트 서브에이전트. Track 2는 독립 리뷰(`review` 단독 CLI, 또는 외부 `clean-review/round/v1` 라운드 체인을 `review import`로 검증·반영). AI 리뷰는 머지 게이트가 아니다 |

## 1. 제품 정의

**한 문장**: assay-harness가 직접 확인한 사실(HEAD, 검증 결과, 테스트 변경)과 에이전트가 적은 판단(이유, 가정, 보지 않은 것, 직접 볼 곳)을 한 장에 분리해 보여 주고, 위험한 변경에만 다른 모델의 독립 리뷰를 붙인다.

- 사용자: 오너 1명. Claude Code·Codex·agy를 오가며 Greenfield·Brownfield 저장소에서 일한다. 외부 사용자는 가정하지 않는다.
- 하지 않는 것: 계획·작업 순서·Track 강제, 권한·샌드박스 대체, 비용·시간 집계, 머지 게이트, 목표 문서(SPEC/PLAN/PROGRESS) 관리, 테스트 의미 추론.
- 작업 방식은 정하지 않는다. 핵심 스킬은 끝난 변경이 보여야 할 것만 정하고, 스펙(결정표)·Brownfield 탐색·버그와 리팩터링의 증거는 에이전트가 필요할 때 고르는 선택 스킬로 둔다(§8). 핵심 스킬은 선택 스킬을 부르지도, 썼는지 검사하지도 않는다. 모델이 나아지면 나아진 작업 방식이 그대로 쓰인다.
- `verified`라는 말은 명령 실행 결과에만 쓴다. 에이전트 판단은 판단으로 표시한다.

## 2. 세 제안의 쟁점과 결정

세 제안이 모두 같은 결론인 항목(Go, 표준 라이브러리만, TOML 없음, 판단과 사실 분리, Track은 바이너리가 강제하지 않음, 셸 명령 분류기 금지, AI 리뷰는 게이트 아님)은 표에서 뺐다.

| 쟁점 | Claude | Codex | agy | 결정 | 이유 |
| --- | --- | --- | --- | --- | --- |
| `review`를 언제 | Phase 2 | 실사용 3건 뒤 필요가 보일 때만 | Phase 2 | **Phase 2, 단 Phase 1 실사용 2건 관문 뒤** | 크로스모델 리뷰의 효용은 v1에서 이미 측정됐다(Spar 게이트 뒤 PR당 외부 리뷰 지적 감소). 관문은 Codex 안을 받아 `verify`를 먼저 굳히기 위함 |
| 줄 예산 | 1,200 하드 | 350 → 700 | 1,500 소프트 / 2,000 하드 | **1,200 하드, Phase 1 700** | agy 추정 1,520줄은 토큰 파싱·429 분류·`latest.json`·위험경로 힌트를 포함한 값. 그것들을 빼면 ~1,050줄. Phase 1 상한은 처음에 600이었다. 600줄 추정은 Day 2·3 리뷰에서 재현된 정확성 수정(rev 벗기기, 두 diff 대조, 설정 검증, base 규칙, 테스트 경계를 넘는 rename, 약 170줄)을 세지 않았고, 그 수정만으로 600을 넘어 700으로 올렸다. `test_paths`를 두지 않고 `--json`·훅을 Phase 4로 옮긴 것도 이 상한 때문이다 |
| 헤더 전달 | 브리프 파일에 직접 씀 | stdout 복사 | 파일에 직접 씀 | **파일에 직접 씀 + stdout** | 복사 단계가 없어야 낡은 헤더가 안 남는다 |
| 테스트 경로 분류 | 경로 규칙 + 지워진 테스트 이름 | 하지 않음 | 3분류 + glob 7종 | **2분류(`tests` / `other`) + 기존 테스트 파일 변경을 이름으로** | 초안의 핵심 가치(기존 테스트 약화 노출)는 남기되, 분류 밖은 `product`라고 주장하지 않고 `other`로 둔다. 테스트 함수 이름 추출은 언어별 규칙이 늘어나므로 뺀다 |
| 검증 명령이 트리를 바꾸면 | — | PASS 아님 | — | **PASS 아님 (exit 4)** | 실행 뒤 HEAD·status 재확인은 몇 줄로 끝나는 결정론적 사실 |
| `events.jsonl` | 최소 필드 | 없음 | 코어 밖 | **없음. 훅 stdin** | 저장소마다 로그·스키마 부채가 생긴다. 저장소 밖 수집기가 훅으로 받는다 |
| post-verify 훅 | 유지 | 삭제 | 유지 | **유지, 2주 실사용 전에 출시 (오너 결정, 2026-12-02)** | 실제 소비자가 있다: 저장소 밖 실행 기록 수집과 오너 환경의 Herdr 판정 칩 브리지(비공개). v1 브리지는 v1과 함께 내려갔고, 다시 달 때 `ASSAY_HARNESS_POST_VERIFY_HOOK`을 읽는다. 처음엔 Phase 1 예산에 들어가지 않아 `--json`과 함께 Phase 4로 옮겼으나, 그러면 Phase 4가 분석할 2주 동안 verify 기록이 하나도 쌓이지 않는다. 그래서 훅만 앞당겼다. `--json` 플래그는 훅이 같은 문서를 받으므로 소비자가 생길 때까지 만들지 않는다 |
| 리뷰어 격리 | `git worktree` | 패킷만 든 임시 폴더 | `git archive` 스냅샷 + `chmod a-w` | **HEAD tree 스냅샷 + 쓰기 권한 제거** (처음엔 `git archive`였으나 저장소 속성의 filter·export-ignore가 적용돼 저장된 바이트를 그대로 쓰는 방식으로 바꿨다, §7-5) | worktree의 `.git` 파일은 원본 저장소를 가리켜 리뷰어가 ref·config를 바꿀 길이 남는다. 스냅샷은 git이 저장소로 찾지 않는 일반 폴더다(§7-5) |
| 리뷰 출력 | JSON 스키마 + 결정론 필터 | 평문 | 평문 | **평문 Markdown, 바이너리는 파싱하지 않음** | agy는 평문에서 품질이 좋고, 파싱이 없으면 CLI 출력 형식이 바뀌어도 깨질 것이 없다 |
| 패킷 상한 | 900KB | 64KiB | 400KB / 900KB | **256KiB 고정** (처음엔 `--max-bytes` 최대 900,000까지 열었으나 Phase 2 구현에서 줄 예산으로 뺐다, §7-3) | 256KiB를 넘는 diff는 사람도 리뷰하지 않는다. 큰 변경은 나눈다 |
| 기본 리뷰어 | `codex` | 반드시 지정 | 호스트 감지 자동 선택 | **기본값·필수 리뷰어 없음. `--reviewer`나 `reviewers` 설정으로 고른다 (오너 결정)** | 호스트 감지 환경 변수는 확인되지 않은 가정. 스킬이 "다른 모델 계열을 고르라"고 지시 |
| Windows | 폐기 | 유지 | 폐기 | **폐기 (오너 결정)** | v1 CI·릴리스 비용의 큰 몫이었고 외부 사용자가 없다 |
| 플러그인·스킬 | 1벌, 3호스트 | 첫 릴리스엔 없음 | 1벌, 3호스트 | **1벌, Phase 1에 포함** | 브리프 형식을 에이전트에게 전달하는 유일한 경로. 다른 저장소 dogfood에 필요 |
| 이름 | `jaekit` | 제품 Jaekit, 바이너리 `jae` | `assay` | **`assay-harness` (오너 결정)** | 아래 §3 이름 참고 |

## 3. 기술 스택

- **Go**: `go.mod`의 `go 1.26`(로컬 `go1.27.3`). Git·프로세스·JSON·크로스빌드가 표준 라이브러리로 끝나고 v1 경험이 그대로 쓰인다. 병목이 `git`과 모델 CLI 호출이라 Rust의 이점이 없고, Python·Node는 대상 저장소 런타임과 부딪힌다.
- **의존성 0개**: `go list -m all`이 이 모듈 하나만 낸다. `require`나 `go.work`로 다른 모듈이 끼면 실패한다. TOML이 필요 없도록 설정은 JSON.
- **Git**: 사용자의 `git` CLI를 `os/exec` argv로. 셸 문자열 금지.
- **설정 `.assay-harness.json`** (선택, `DisallowUnknownFields`):
  ```json
  {"reviewers": ["codex"]}
  ```
- **배포**: 개발 중 `go install ./cmd/assay-harness`. v0.1.0부터 GitHub Release에 darwin·linux × amd64·arm64 바이너리 4개와 `SHA256SUMS`. Homebrew tap은 요청이 생길 때.
- **CI**: GitHub Actions 워크플로 2개. `CI`는 `ubuntu-latest`·`macos-latest`에서 `scripts/check.sh`. `Release`는 읽기 권한의 `build` 잡(`scripts/check.sh`, `scripts/release-build.sh`로 바이너리 4개와 `SHA256SUMS`)과, 태그 `v*` push에서만 도는 쓰기 권한의 `publish` 잡(테스트 없이 다시 빌드해 GitHub Release로 올림)으로 나뉜다. 그 두 파일을 바꾸는 PR에서는 `build`만 돈다(v0.1.0 때 추가).
- **이름**: 제품·저장소·Go 모듈·실행 파일 모두 `assay-harness`(모듈 `github.com/jgoneit/assay-harness`). 설정 `.assay-harness.json`, 로컬 폴더 Git 디렉터리의 `assay-harness/`, 훅 변수 `ASSAY_HARNESS_POST_VERIFY_HOOK`, 스킬 `assay-harness`.
  - 실행 파일을 `assay`로 줄이지 않는다. AI 에이전트의 정책·증거 검증용 Rust CLI가 이미 `assay`라는 실행 파일로 배포되고 있어(`assay-cli`, `assay evidence verify`) PATH 충돌과 혼동이 생긴다. `assay-harness`라는 저장소는 2026-11-30 검색에서 찾지 못했다.

## 4. 구조

```text
cmd/assay-harness/main.go                 서브커맨드 분기, 플래그              ~70
internal/gitx/                     git argv 래퍼, ref·tree·status·numstat·export   ~280
internal/config/                   .assay-harness.json 읽기                      ~45
internal/verify/                   실행, 분류, 헤더, 브리프 갱신, 참조 대조, 훅      ~370
internal/verify/brief.md           브리프 템플릿 (바이너리에 embed. 스킬은 복사본을 두지 않는다)
internal/review/                   패킷, 스냅샷, 리뷰어 2종, 리포트               ~450
plugin/.claude-plugin/plugin.json  Claude Code 매니페스트
plugin/.codex-plugin/plugin.json   Codex 매니페스트
plugin/plugin.json                 agy 매니페스트
plugin/skills/assay-harness/SKILL.md      핵심 스킬: 결과 약속 (영어, ≤70줄)
plugin/skills/{decision-table,brownfield,evidence}/SKILL.md  선택 스킬 (영어, 각 ≤40줄)
.claude-plugin/marketplace.json    Claude Code 마켓플레이스
.agents/plugins/marketplace.json   Codex 로컬 카탈로그
scripts/check.sh                   단일 검증 진입점
budget_test.go                     줄 수·의존성·AGENTS.md·스킬 예산
AGENTS.md, CLAUDE.md, README.md(영어)·README.ko.md, docs/
```

Phase 1 끝 예상 ~700줄, Phase 2 끝 ~1,150줄.

## 5. `assay-harness verify`

```sh
assay-harness verify [--base <ref>] -- <cmd> [args...]
```

1. **명령**: `--` 뒤 argv. 없으면 exit 2. (`.assay-harness.json`의 `verify`, `--brief`, `--allow-dirty`는 실사용에서 한 번도 쓰이지 않아 Phase 3에서 지웠다.)
2. **기준**: `--base` → `origin/HEAD`와의 merge-base → `main`과의 merge-base. base와 HEAD는 전체 SHA로 고정. 후보를 읽는 git이 시작하지 못했거나 신호로 끝나면 다음 후보로 넘어가지 않고 exit 4다: 넘어가면 다른 기준으로 통과한다(#21).
3. **깨끗함**: `git status --porcelain=v1 -z --untracked-files=all -- ':(top)'`가 비어야 한다. 제외하는 경로는 없다: 이 도구가 쓰는 파일은 작업 트리 밖에 있다(§5-7). 아니면 명령을 시작하지 않고 exit 3.
4. **실행**: 셸 없이 argv 그대로, stdout·stderr는 터미널로 통과. exit 0만 `PASS`, 0이 아니거나 신호 종료면 `FAIL`. 시간 제한 없음(중단은 사용자 몫).
5. **실행 뒤 재확인**: HEAD와 위 status를 다시 본다. 달라졌으면 `PASS`를 내지 않고 exit 4 ("검증 명령이 저장소를 바꿨다"). 되돌리지 않는다.
6. **diff 사실**: `git diff --name-status -z -M`와 `--numstat -z`를 base..HEAD로.
   - `tests`: 고정 규칙(`*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`, 경로 조각 `test/`, `tests/`, `__tests__/`, `spec/`, `testdata/`, `src/test/`)에 맞는 파일. 새 파일 / 기존 파일 변경 / 기존 파일 삭제로 나눈다. 저장소별로 규칙을 더하는 설정(`test_paths`)은 두지 않는다. 검토 중인 변경이 자기 분류를 바꾸는 길이 생기고, Phase 1 예산에도 들어가지 않았다.
   - 기존 테스트 변경 중 지운 줄이 더한 줄보다 많은 파일은 "줄어듦"으로 따로 모은다. git의 줄 수로 하는 산술이지 테스트가 무엇을 보는지 읽는 것이 아니다: 테스트를 다른 파일로 옮기기만 해도 원래 파일은 걸리고, 기대값만 바꾼 +1/-1이나 늘어난 파일 안에서 지운 검사는 걸리지 않는다. 이름만 바꾼 파일(0/0)은 걸리지 않는다.
   - 테스트 경계를 넘는 rename은 `-M` 없이 센다: 옛 파일 삭제와 새 파일 추가, 각각 줄 수 전부. 테스트 안에서의 rename은 base 때의 이름으로 "기존 테스트 변경"에 넣는다.
   - `other`: 나머지 전부. "제품"이라고 주장하지 않는다.
   - 경계(헤더에 숨기지 않고 README에 명시): Rust 인라인 `#[cfg(test)]`처럼 제품 파일 안의 테스트는 `other`로 잡힌다.
7. **브리프 갱신** (PASS·FAIL일 때만): 브리프는 비공개 폴더 `git rev-parse --git-path assay-harness`(상대 경로면 저장소 루트 기준)의 `brief.md`다. Git 디렉터리 안이라 작업 트리에 없고, 커밋되지 않으며, 체크아웃이 그 자리에 링크를 둘 수 없다. linked worktree마다 따로다(#15). 브리프가 없으면 템플릿으로 만들고, 있으면 `<!-- assay-harness:facts -->`…`<!-- /assay-harness:facts -->` 사이만 바꿔 쓴다(임시 파일 후 rename). 블록은 첫 여는 마커부터 그 뒤 첫 닫는 마커까지다(한 줄이어도 된다). 블록에 쓰는 명령·경로는 줄바꿈과 닫는 마커를 담지 못하게 바꿔 쓰므로, 다음 실행에서도 같은 자리가 블록이다. 같은 입력이면 같은 바이트. 마커 쌍이 없는 기존 브리프는 고치지 않고 exit 2이며 헤더를 찍지 않는다. 성공하면 헤더를 stdout에도 찍는다.
8. **브리프 참조 대조 (경고, 판정 불변)**: 브리프 본문의 `` `path:line` ``·`` `path:a-b` ``가 HEAD에 존재하는 파일·줄 범위인지, 바뀐 `other` 파일 중 브리프가 한 번도 이름을 대지 않은 것이 몇 개인지. 참조의 경로에는 공백이 없다(`` `ratio 3:2` `` 같은 글을 참조로 세지 않으려는 것; 공백이 든 경로의 줄 참조는 확인하지 않는다). 코드 구간은 본문을 백틱으로 나눴을 때 짝지어진 백틱 사이의 글이다(닫히지 않은 백틱 뒤는 아니다). 참조는 통째로 `path:line`·`path:a-b`인 코드 구간이고, 이름을 댄다는 것은 코드 구간이 경로 그대로이거나 `path:`로 시작한다는 뜻이다. 더 긴 경로의 일부나 코드 구간 밖 글은 치지 않는다.
9. **리뷰 신선도** (Phase 2, 리포트를 쓰는 `review`와 함께. 그 전에는 헤더에 넣지 않는다): 비공개 폴더의 `reviews/<HEAD tree 앞 12자>.md` 머리에 적힌 base가 verify의 base와 같고 상태 표에 `ok`인 리뷰어가 1명 이상이면 `fresh`(사실 줄에는 `리뷰 최신`), 그 밖에 리포트가 있으면 `stale`(`리뷰 낡음`), 없으면 `none`(`리뷰 없음`). 리뷰 폴더의 `.md`가 아닌 항목(`.DS_Store`, 중단된 쓰기의 `.tmp`)은 리포트로 치지 않는다. 리포트에는 서명이 없어 파일을 직접 쓰면 속일 수 있다. 신선도는 이 도구가 쓴 리포트를 가리키는 표시이지 증명이 아니다. 리뷰어의 답 본문은 읽지 않으므로, 답에 적힌 표 줄이나 base 줄이 상태를 속이지 못한다. base가 다르면 리뷰가 verify와 다른 범위를 본 것이므로(예: `review --base HEAD~1`은 마지막 커밋만 본다) `stale`이다(#12). 커밋 대신 tree와 base로 판정하므로 같은 base 위에서 내용이 같은 rebase·amend는 fresh가 유지된다.
10. **훅**: `ASSAY_HARNESS_POST_VERIFY_HOOK`이 비어 있지 않으면, verify가 끝날 때 exit와 상관없이(자기 플래그의 사용법 오류만 빼고, 사실 줄을 찍는 실행이면 그 뒤에) 그 프로그램을 저장소 루트(저장소 밖이면 시작한 폴더)에서 인자 없이 실행하고 아래 훅 문서를 stdin으로 준다. 거부(3)와 변경(4)도 넘기는 것은, 그것이 Phase 4가 찾는 재작업 신호이기 때문이다. 훅의 출력은 버린다. 절대경로가 아니면 실행하지 않는다: 상대경로는 실행한 폴더에 따라 다른 파일을 가리킨다. 5초 제한이고, 넘으면 훅 프로세스만 끝낸다(그 자식은 남을 수 있다). 결과는 판정·exit에 영향 없고, 상대경로·실패·시간 초과는 stderr 1줄이다. 저장소 안 경로나 일반 파일인지는 따로 거부하지 않는다: 변수는 오너가 정하고, 검증 명령이 이미 같은 권한으로 저장소 코드를 실행하며, 링크를 따라가지 않는 경로 검사는 아무것도 막지 못한다(§9-8). 실행하지 못하는 파일은 실패 1줄로 드러난다.

**헤더** (브리프 맨 위, 사람이 읽는 한 줄 + 접은 근거):

```markdown
<!-- assay-harness:facts -->
**자동 확인** `a1b2c3d` (변경 전 `9f8e7d6`) · 검증 **통과** 1.8초 · 테스트 외 3파일 +85/-12 · 테스트 추가 1 · 수정 1 (줄어듦 `order_test.go`) · 삭제 0 · 가리킨 줄 6/6 있음 · 브리프에 없는 변경 파일 1 (`src/order/fee.go`) · 리뷰 없음
<details><summary>검증 명령과 테스트 파일</summary>

`go test ./...` · 테스트 추가 1 +24/-0 · 수정 1 +2/-7 (`order_test.go`) · 삭제 0 +0/-0
</details>
<!-- /assay-harness:facts -->
```

- 한 줄에는 판단에 쓰는 수만 둔다. 이름은 삭제한 테스트, 줄어든 기존 테스트, 브리프에 없는 변경 파일만 단다. 모두 사람이 바로 따져야 하는 것이다. 수정한 테스트 수를 합계로만 두면, 한 파일이 줄어도 다른 파일이 늘면 가려진다.
- 검증 명령과 테스트별 줄 수, 수정한 테스트 이름은 접는다. 검증 명령에 테스트 제외가 있으면, 브리프 본문의 "실제로 돌린 것"이 굵게 밝힌다(§6).
- 실패는 `검증 **실패**`.
- 한 줄 끝은 리뷰 신선도(§5-9)다.

**훅 문서** (§5-10의 stdin, JSON 한 줄, 키는 정렬): `{"base","brief":{"refs","refs_ok","unmentioned"},"duration_ms","exit_code","head","other":{"added","deleted","files"},"result","review","tests":{"added","changed","deleted","new","removed"},"tree"}`. `result`는 verify 자신의 exit를 말로 쓴 것(`pass` 0 · `fail` 1 · `usage` 2 · `refused` 3 · `changed` 4), `exit_code`는 검증 명령의 exit(신호로 끝나면 -1, 명령이 돌지 않았으면 `null`: 걸린 시간은 명령이 돈 때만 잰다), `review`는 §5-9의 `fresh`·`stale`·`none`, `tests.added`·`removed`는 테스트 파일 전체의 줄 수, 나머지 수는 사실 줄과 같다. `result` 말고는 멈추기 전까지 본 것이라, 일찍 멈춘 실행은 닿지 못한 값을 빈 문자열(`review`도)이나 0으로 둔다. 경로·명령·출력·브리프 본문·시각은 넣지 않는다. 시각은 받는 쪽이 붙이고(AGENTS.md 규칙 6: 바이너리는 걸린 시간을 잴 때만 시계를 읽는다), 저장소는 훅의 작업 폴더다. `--json` 플래그는 소비자가 생길 때 같은 문서로 만든다.

**exit**: `0` PASS · `1` 검증 명령 실패 · `2` 사용법·설정·브리프·기준선 레코드 오류, 명령을 시작할 수 없음 · `3` 저장소 상태 거부(dirty, ref 없음, Git 저장소 아님: git이 돌아서 그렇게 답했을 때) · `4` 실행이 저장소를 바꿈, git을 시작하지 못했거나 git이 신호로 끝남(어느 단계든. 브리프 참조 대조만 예외로, 그 참조를 없는 것으로 센다), 또는 HEAD와 기준을 읽은 뒤 git이 실패함.

## 6. 검수 브리프

브리프 하나가 작업 중에는 세션 재개 문서, PR 때는 본문(`gh pr create --body-file "$(git rev-parse --git-path assay-harness/brief.md)"`)이다. 커밋하지 않는다.

접기 위는 관문 A의 4문항([workflow §2](workflow.md#2-단계와-관문))에 하나씩 답하는 네 제목과 "정해 주세요"다. 사람은 이 부분만 1분 안에 읽는다. 근거는 지우지 않고 `<details>` 안에 접는다. 템플릿은 `internal/verify/brief.md`.

```markdown
<!-- assay-harness:facts --> … <!-- /assay-harness:facts -->

### 무엇이 바뀌었나
### 가장 중요한 가정
### 실제로 돌린 것
### 직접 볼 곳
### 정해 주세요

<details><summary>자세한 근거</summary>
Track · [AUTO] 판단 · 시나리오와 테스트 이름 · 보지 않은 것
</details>
```

- 접기 위의 각 제목 아래는 짧은 문장 세 개까지다. 요구사항 번호, (가정 자체가 아닌) 공식, 파일 경로는 쓰지 않는다. 경로는 "직접 볼 곳"에만, 최대 3개.
- "가장 중요한 가정"은 어떻게 아는지를 하나로 적는다: 사용자 확인 · 돌려 봄 · 데이터 대조 · 코드로 따라감 · 추측.
- "실제로 돌린 것"은 지우거나 빼거나 건너뛴 테스트, 기대값을 바꾸거나 약하게 만든 테스트, 고친 것 없이 실패 뒤 통과한 검사, 어떤 검사도 닿지 않은 변경 코드(잰 것인지 코드로 따라간 것인지 함께), 받지 못했거나 같은 계열 모델에게만 받은 독립 리뷰를 굵게, 이유와 함께 쓴다. 믿을지 정하는 데 가장 중요한 사실을 가장 잘 보이는 자리에 둔다. 사실 줄의 "검증 통과"는 명령이 0으로 끝났다는 사실일 뿐 변경이 검증됐다는 뜻이 아니다. 다시 돌려 얻은 통과와 검증이 닿지 않은 변경은 그 차이를 사람이 볼 수 있는 유일한 자리라서 여기에 둔다. 바이너리는 커버리지를 재거나 다시 돌리지 않는다(언어별 도구가 필요하고 §1의 테스트 의미 추론에 가깝다). 그래서 닿지 않은 변경 코드는 에이전트의 판단이고 빠질 수 있다. 이 항목이 없다는 것은 "다 닿았다"는 주장이 아니다.
- "정해 주세요"는 `[ASK]`다: 확인받지 않은 되돌리기 어려운 결정(저장 데이터·권한·마이그레이션·공개 인터페이스), 의도인지 버그인지 모르는 기존 동작, 사람만 정할 수 있는 것. 없으면 없다고 쓴다.

- `[AUTO]`, `[ASK]`는 고정 토큰이다. 바이너리는 읽지 않고 사람과 리뷰어가 찾는다.
- 브리프는 그대로 공개 PR 본문이 된다. 접기 위는 HEAD의 변경만 쓰고 거쳐 온 시도는 쓰지 않는다(지적 처리는 접은 근거에 둔다. 받지 못했거나 같은 계열에게만 받은 리뷰는 여전히 "실제로 돌린 것"이 굵게 밝힌다). 브리프 어디에도 절대 경로·홈 디렉터리·사용자 이름이 없어야 한다. 인용한 명령과 출력, 사실 줄이 그대로 찍는 verify 명령도 마찬가지이고, 경로는 저장소 루트 아래 부분으로 자른다. 사실 줄의 수(소요 시간, 개수)를 본문에 옮겨 적지 않는다: verify가 그 줄을 다시 쓰면 사본만 낡는다. 바이너리는 이 셋을 따로 검사하지 않는다. 절대 경로를 `path:line`으로 쓰면 §5-8의 참조 대조가 HEAD에 없는 줄로 셀 뿐이고, 줄 번호 없는 경로와 사용자 이름은 아무것도 잡지 않는다.
- 정직성은 세 겹으로 본다: assay-harness가 사실과 참조를 대조(§5-8), Track 2 리뷰어가 브리프와 diff의 어긋남을 본다(§7), 사람이 60초 동안 판단만 본다.

## 7. `assay-harness review` (Phase 2)

```sh
assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...
```

1. **리뷰어**: `--reviewer`(반복 가능) → `.assay-harness.json`의 `reviewers` → 없으면 exit 2. `claude`, `codex` 둘만, 같은 이름 두 번은 exit 2. `agy`는 실사용 6번 모두 10분 안에 답하지 못해 지웠다(#14). 스킬 설치 호스트로서의 agy(§8)는 그대로다. 이름이 곧 실행 파일이므로, 저장소에 커밋된 설정이 다른 프로그램(예: `sh`)에 패킷을 넘기지 못하게 하는 검사이기도 하다.
2. **패킷** (모두에게 같은 바이트): 리뷰 지시(영어 ~25줄) → base 커밋의 `REVIEW.md`(있으면. HEAD가 아니라 base에서 읽으므로, 리뷰하는 diff(base..HEAD) 안에서 더하거나 고치거나 지운 `REVIEW.md`는 그 리뷰의 규칙 칸에 들어가지 않는다. §5-6에서 `test_paths`를 두지 않은 것과 같은 이유다. 바뀐 규칙은 그 커밋을 base로 삼는 리뷰부터 적용된다. 기본 base는 merge-base라서, 분기 뒤에 머지된 규칙은 브랜치를 그 위로 rebase해야 적용된다. 경계: `--base`로 브랜치 안의 커밋을 고르면 그 커밋의 `REVIEW.md`가 규칙이 된다. 그 base는 리포트 머리에 적힌다. 스냅샷은 HEAD라서 바뀐 `REVIEW.md`와 그 밖의 지시 파일은 스냅샷과 diff에 그대로 있다. 리뷰 지시는 그것을 지시가 아니라 검토 대상으로 다루라고 한다. 리뷰어 CLI가 작업 폴더에서 스스로 읽는 지시 파일(예: codex의 `AGENTS.md`)이 있는지는 확인하지 않았다) → 브리프(있으면) → `--context` 파일(호스트가 쓴 10~30줄: 결정표, diff 밖 소비자, 공격 관점, 이미 정리된 판단) → 바뀐 파일 목록 → 테스트 diff → 그 밖의 diff. 잠금 파일(`go.sum`, `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `Cargo.lock`, `poetry.lock`)은 본문 대신 `+N/-M omitted` 1줄. diff는 `--no-ext-diff --no-textconv`로 만들어, 저장소 속성이 외부 프로그램을 실행하지 못하게 한다.
3. **상한**: 256KiB 고정. 넘으면 모델을 부르지 않고 exit 2와 큰 파일 상위 5개. 변경을 나눠 다시 리뷰한다. `--max-bytes`(최대 900,000)는 Phase 2 구현에서 줄 예산 때문에 뺐다: 256KiB를 넘는 diff는 사람도 리뷰하지 않는다는 근거와도 맞다.
4. **리뷰 지시의 계약**: 지적마다 ① 깨지는 규칙·불변식 ② 재현 가능한 실패 시나리오 ③ `path:line`. 스타일·추측·테스트 헬퍼 과잉 방어 금지. 지적은 diff와 스냅샷으로 먼저 만들고, 브리프와 메모는 그 뒤에 diff와 대조하는 데만 쓴다. 작성자의 설명이 볼 곳을 정하지 않게 하려는 것이다. 브리프가 diff와 어긋나면(숨은 `[AUTO]`, 빠진 Mock 경계) 지적한다. 없으면 `NO_FINDINGS`. 어느 쪽이든 끝에 `Ruled out` 제목 아래, 살펴보고 기각한 위험 최대 3개를 그 위험이 일어날 수 없음을 보여 주는 `path:line`과 함께 적는다. 코드로 기각하지 못한 위험은 기각이 아니다: 시나리오가 있으면 지적이고, 없으면 적지 않는다. "지적 없음"이 침묵이 아니라 확인할 수 있는 근거가 되게 하려는 것이다. 요구에서 빠지기 쉬운 빈틈(개수·소속, 수명주기, 동시성, 허용값·유일성, 실패 후유증), diff 밖 소비자의 깨짐, `[ASK]`로 올리지 않은 되돌리기 어려운 결정도 시나리오가 있으면 지적한다. 에이전트가 선택 스킬을 쓰지 않았어도 리뷰에서 걸리게 하려는 것이다.
5. **격리**: HEAD의 tree를 git에 저장된 바이트 그대로(`git ls-tree` + `git cat-file --batch`) 임시 폴더 `src/`에 쓰고 쓰기 권한을 모두 뺀다. 심볼릭 링크는 링크로 만들지 않고, Git이 저장한 그대로 대상 경로를 담은 일반 파일로 쓴다. 링크로 두면 리뷰어가 그것을 읽을 때 스냅샷 밖 파일(예: 홈 폴더의 비밀 파일)의 내용이 모델에 넘어갈 수 있었다. 리뷰에 필요한 것은 링크가 무엇을 가리키는지이고, 그것은 파일 내용으로 남는다(#11). `git archive`는 쓰지 않는다: 저장소 속성의 `filter`가 외부 프로그램을 실행하고 `export-ignore`가 파일을 숨긴다. 파일은 새로 만들기만 한다. 그래서 대소문자나 유니코드 정규화로 같은 이름이 되는 파일이 있으면 덮어쓰지 않고 리뷰를 거부한다. 링크가 없으므로 스냅샷 밖에 쓰는 길도 없다. 경계: 그렇게 같은 이름이 되는 폴더는 하나로 합쳐진다(스냅샷 안에서만). 리뷰어 cwd는 그 폴더. 리뷰어 프로세스에는 `GIT_DIR=/dev/null`을 준다: 손으로 만든 커밋은 트리에 `.git`(원본을 가리키는 gitfile, 프로그램을 실행하는 설정을 담은 폴더, 대소문자 변형)을 넣을 수 있고 그것도 스냅샷에 풀리지만, `GIT_DIR`이 있으면 git은 작업 폴더에서 저장소를 찾지 않는다(#11). 이름을 걸러내지 않는 것은 변형이 많기 때문이다. 경계: 리뷰어가 `git --git-dir=.git`처럼 그 파일을 일부러 여는 것은 막지 않는다. 리뷰 지시는 그것을 일반 파일로 다루라고 하고, 1차 방어는 리뷰어 CLI의 읽기 전용 모드다. 커밋된 HEAD만 보므로 dirty여도 진행하고 stderr에 경고.
6. **원본 무변경 확인**: 실행 전후 원본의 HEAD와 §5-3 status를 비교. 리뷰할 HEAD를 읽은 뒤 실행 전 확인의 HEAD가 그것과 다르면 exit 4이므로, 준비 중에 브랜치를 바꿔도 변경으로 잡힌다. git status가 실패해도 exit 4(verify와 같다). 다르면 출력을 버리고 exit 4. 경계: Git이 무시하는 파일의 변경, 그리고 이미 바뀌었거나 추적되지 않은 파일의 내용이 또 바뀐 것은 보지 않는다(status 줄이 같으면 같다고 본다). 1차 방어는 리뷰어 CLI의 읽기 전용 모드이고, 이 확인은 그 뒤의 그물이다.
7. **호출 argv** (2026-11-30 Day 1 스모크로 확인: claude 2.1.332, codex 0.172.0. 둘 다 입력 대기 없이 exit 0으로 끝났고, 심어 둔 결함을 `path:line`으로 짚었고, 스냅샷은 그대로였다):
   - claude: `claude -p --safe-mode --restricted --strict-mcp-config --tools Read,Grep,Glob --permission-mode dontAsk --no-session-persistence --disable-slash-commands [--model m]`, 패킷은 stdin. 세 플래그가 없으면 스냅샷에 커밋된 `.claude/settings.json`의 hook과 `.mcp.json`의 MCP 서버가 사용자 권한으로 실행된다(2026-11-30 확인: 표지 파일을 만드는 hook 둘과 MCP 서버가 모두 실행됐고, 세 플래그를 넣자 하나도 실행되지 않았다). `--restricted`는 사용자·프로젝트·로컬 설정 파일을, `--safe-mode`는 CLAUDE.md·hook·플러그인을, `--strict-mcp-config`는 MCP 서버를 끈다.
   - codex: `codex exec --ignore-user-config --ignore-rules -s read-only --ephemeral --skip-git-repo-check -C <src> -c web_search="disabled" [-m m] -`, 패킷은 stdin, `-o <file>`로 마지막 메시지. `--ignore-user-config` 때문에 사용자 설정 모델이 아니라 codex 기본 모델로 돈다(Day 1: `gpt-6.2-sol`)
   - codex는 같은 날 같은 방법으로, 작업 폴더의 `.codex/config.toml`(`notify`, MCP 서버)을 실행하지 않았다. codex는 저장된 신뢰 없이는 프로젝트 hook과 샌드박스 밖 MCP를 돌리지 않는다. 경계: 시험하지 않은 다른 설정 위치는 확인하지 않았다.
8. **실패**: 실행 파일 없음, 0이 아닌 종료, 10분 초과 → 그 리뷰어만 `unavailable: <사유>`. 사유는 stderr 마지막 줄, 없으면 `exit N`, 실행 파일이 없으면 시작 오류, 시간 초과면 `timed out after 10m0s`. 답이 비어도 `unavailable`. 재시도·대체·429 분류 없음. 리뷰어마다 프로세스 그룹을 따로 두고, 시간 초과 때도 스스로 끝났을 때도 원본 확인 전에 그룹 전체를 종료한다(남은 자식이 확인 뒤에 쓰지 못하게). 리뷰어가 0으로 끝났는데 자식이 출력을 붙잡고 있으면, 1초 뒤 그 자식을 끊고 답은 받는다. 경계: 새 세션으로 빠져나간 자손(`setsid`)은 그룹 종료에 걸리지 않는다.
9. **리포트** 비공개 폴더의 `reviews/<tree12>.md`: 머리 3줄(HEAD, base, 패킷 크기) + 리뷰어별 상태 표 + 리뷰어별 원문. 판정·상태머신·waive 없음. 지적의 처리(fix/reject/defer)는 사람이 PR에 적는다.
10. **exit**: `0` 1명 이상 성공 · `2` 사용법·설정·상한 초과 · `3` Git 저장소가 아님, ref 없음(git이 돌아서 그렇게 답했을 때) · `4` 전원 실패, 원본이 바뀜, 스냅샷이나 리포트를 쓸 수 없음(§7-5의 이름 충돌 포함), git을 시작하지 못했거나 git이 신호로 끝남(어느 단계든), 또는 HEAD와 기준을 읽은 뒤 git이 실패함.

## 8. 스킬과 호스트 배포

- **핵심 스킬** `plugin/skills/assay-harness/SKILL.md` (영어, ≤70줄, 브리프는 사용자 언어로 쓰라고 지시): 끝난 변경이 보여야 할 것만 정한다. Track은 결과에 필요한 증거다(0 = 동작 불변·사소함, 도구 안 씀 / 1 = 기본, verify와 브리프 / 2 = 돈·권한·상태 전이·마이그레이션·암묵 계약 많은 Brownfield, 또는 저장소의 `AGENTS.md`·`REVIEW.md`가 변경 전 커밋에서 경로나 구성 요소로 위험하다고 적은 영역(코드 전체에 대한 일반 경고는 영역이 아니다), 독립 리뷰 추가. 모호하면 올림. 위험 영역은 저장소가 적고, Track은 여전히 에이전트가 고른다. 바이너리는 고르지 않는다). 마무리: `assay-harness verify` → 브리프(접기 위 다섯 답 + 접은 근거) → Track 2면 되도록 다른 모델 계열로 `assay-harness review --context` → 지적 처리 → PR 본문.
- **선택 스킬** (영어, 각 ≤40줄): 에이전트가 설명을 보고 필요할 때 고른다. 핵심 스킬은 부르지도, 썼는지 검사하지도 않는다. 각 스킬은 순서가 아니라 좋은 결과의 모양을 적고, 결과는 브리프·이슈·테스트에 남아 효과를 결과로 잰다.
  - `decision-table`: 결정표, 요구에서 빠지기 쉬운 5가지(개수·소속, 수명주기, 동시성, 허용값·유일성, 실패 후유증), 추천 답과 함께 한 번에 묻는 질문. PR 하나짜리는 브리프의 접은 근거에, 여러 PR짜리는 원래 이슈의 댓글 하나에. 이슈는 공개라서 이슈를 만들거나, 댓글을 쓰거나, 나중에 고치기 전에 묻고, 그 전이나 이슈가 없으면 커밋하지 않는 비공개 폴더의 `spec-<name>.md`에 둔다. 남을 지식은 테스트로, 테스트가 될 수 없는 것만 `docs/domain/<area>.md`.
  - `brownfield`: 결과는 브리프의 접은 근거에(Track 2면 소비자를 리뷰 컨텍스트에도). 텍스트 검색에 안 보이는 소비자까지, 바깥 경계에서 현재 동작 고정(유지·변경·불명), 불명한 동작은 그 커밋·PR부터 읽기, 실제 데이터 대조, 관측하지 못한 것과 그것을 대신 지키는 장치.
  - `evidence`: 접기 위에는 어떤 증거인지 한 문장, 명령과 실패 인용은 접은 근거에. 버그는 신고된 표면에서 고치기 전 커밋에서 실패하고 HEAD에서 통과하는 재현, 리팩터링은 두 커밋에서 같은 결과를 내는 동작 고정.
  - 크기 상한은 `budget_test.go`가 `plugin/skills/*/SKILL.md` 전부에 건다. 2주 실사용에서 한 번도 고르지 않은 스킬은 설명을 고치거나 지운다.
- **Claude Code**: `.claude-plugin/marketplace.json` + `plugin/.claude-plugin/plugin.json` (v1과 같은 형식, 확인).
- **Codex**: `plugin/.codex-plugin/plugin.json`에 `"skills": "./skills/"` (v1 세 플러그인과 같은 형식, 확인). 저장소 로컬 카탈로그 `.agents/plugins/marketplace.json`(`./plugin`)은 저장소 루트를 `codex plugin marketplace add`에 주면 등록되고 `codex plugin add assay-harness@assay-harness`로 설치된다(Day 5, 격리한 `CODEX_HOME`에서 확인). 카탈로그 JSON 파일이나 그 폴더를 주면 거부된다.
- **agy**: Claude 형식만 있으면 `agy plugin validate`가 실패한다(`no plugin.json found`, 확인). `plugin/plugin.json`(`name`, `description`, `version`, `"skills": "./skills/"`)을 더하면 일반·`--strict` 검증 모두 통과한다(확인).
- 저장소가 공개이므로 v1과 같은 MIT `LICENSE`를 둔다(Claude 플러그인 검증기도 공개 마켓 제출에 요구, 확인).
- **호스트 훅 배포 안 함.** 안전은 호스트 샌드박스·권한에 맡긴다.

## 9. 비목표 헌법

1. 제품 Go 3,200줄을 넘기려면 먼저 지운다. 테스트 Go 3,200줄.
2. 규칙 버전 여러 개, 하위 호환 심, 이전 형식 읽기 금지. 동작을 바꾸면 옛 경로를 같은 PR에서 지운다.
3. 예산·비용·시간 추정·토큰 집계 금지.
4. 에이전트 절차 잠금(경로 잠금, 테스트 변경 허가, 타임라인) 금지.
5. `exit 0`만 통과다(`baseline`, `verify`, `brief`, `review`, `review import` 공통). 단 v0.2.0부터 선택적 `baseline` 기록으로 기존 실패와 신규 회귀의 델타를 사실 줄에 분리 표시하며, 미식별 실패는 `unparsed_fail`로 정직하게 표기한다.
6. 문서 문구를 고정하는 테스트, `tools/*-checks` 같은 별도 검사 스크립트 금지.
7. AI 리뷰를 상태머신·머지 게이트로 쓰지 않는다. 게이트는 테스트·CI·사람.
8. 가드는 그 상태가 정상적으로 생길 수 있을 때만 수정이다. 있어서는 안 되는 상태라면 그 상태를 만드는 곳을 찾아 없앤다. 그래도 같은 종류의 리뷰 지적이 반복되면 가드를 더 붙이지 말고 계약 범위를 좁히거나 기능을 지운다(PR #10의 경로 가드와 #13의 `.gitignore` 기능은 둘 다 들어오는 곳을 닫거나 기능을 지워 끝났다).

## 10. 남은 위험

| 위험 | 대응 |
| --- | --- |
| 브리프가 형식만 갖춘 사후 합리화가 됨 | 참조 대조·미언급 파일 수를 헤더에 표시, Track 2 리뷰어가 브리프·diff 대조, dogfood에서 60초 4문항 확인([workflow §2](workflow.md#2-단계와-관문)) |
| 3,200줄 상한이 깨짐 | `check.sh`가 실패. 넘으면 기능을 지우고 범위를 낮춘다 |
| 모델 CLI 플래그 변경 | 어댑터는 argv 표 2개뿐이고 출력을 파싱하지 않는다. 깨지면 그 리뷰어만 `unavailable` |
| 경로 분류의 맹점 | `other`로 정직하게 두고 README에 경계 명시. 규칙을 늘리기 전에 실사용에서 빠진 경로를 모은다 |
| v1 습관(가드 추가) 재발 | AGENTS.md 첫 규칙, PR마다 순 증감 줄 수 |

## 11. v0.2.0 아키텍처 개정 요약 (2026-12-17)

v0.1.2 실사용 회고(브라운필드 SQLi 입력 계약 유지, 마이그레이션 암묵 규칙 복원, UI 도달 가능 시나리오, 기존 오류와 신규 회귀 분리)를 반영해 3단 대조(`Before baseline → Compare verify/brief → Challenge review/import`)로 확장했다.

- **`internal/gitx`**: `Export`를 `cat-file --batch` O(1) 메모리 스트리밍으로 전환, `WithWorktree`(임시 detached worktree), `IsAncestor` 추가. `ResolveBase` 후보를 `origin/HEAD → origin/main → main → origin/master → master`로 넓히고 `base == HEAD`는 `exit 3`으로 거부.
- **`internal/markdown`**: 펜스 코드블록(` ``` `, `~~~`)과 다중 백틱 인라인 스팬을 인식하는 CommonMark 파서로 교체해 백틱 홀짝 뒤집힘을 제거하고 `path#La-Lb`와 본문 SHA-256 다이제스트 지원.
- **`internal/baseline`**: `assay-harness baseline [--base <ref>] [--worktree] -- <cmd>`로 기준선 종료 코드와 결정론적 테스트 실패 식별자(Go·pytest·Jest/Vitest·Cargo·Gradle/JUnit·Node)를 저장하고 `verify`가 `parity_pass` · `fixed` · `unchanged_fail` · `unparsed_fail` · `regressed` 델타를 계산.
- **`internal/verify`**: 서브프로젝트 `cwd`(`RelDir`) 보존, 실행 명령·`cwd`·기준선 델타를 접기 위 사실 줄에 전면 노출, `assay-harness brief`로 테스트 재실행 없이 참조·리뷰 신선도 갱신(`last-verify.json` 대조, 미검증 시 `exit 1`), `--lang ko|en`·`ASSAY_HARNESS_DIR` 지원, 훅 프로세스 그룹 정리(`Setpgid`) 및 `verify.JSON` 하위 호환 Wide-Event 필드(`version`, `cwd`, `command`, `baseline`, `brief.digest`) 추가.
- **`internal/review`**: 동일 `(HEAD, base)` 순차 리뷰 결과 병합, `assay-harness review import [--base <ref>] <round-dir>...`로 외부 `clean-review/round/v1` 라운드 체인(`impl`→`delta`), 리뷰어 완료/waive, 모든 지적의 처리(`fix` 조상 커밋 검증·`reject`·`defer`·`duplicate`)를 결정론적으로 검증해 리포트 작성(미해결 시 `exit 1`).
- **문서 사이트(`site/`)**: 2.13MB Three.js 의존성을 제거하고 무의존성 순수 WebGL 셰이더로 교체, `verify_page.mjs`가 실제 빌드 산출물 `site/dist/`를 검증.
- **v0.2.1 보류·기각 지적 노출, `brief` 최종 상태 훅 및 클린 아키텍처 기준**: `review import`가 `reject`·`defer` 지적을 검증된 저장소 경로(`git cat-file -t HEAD:<path> == blob`)와 구조화 식별자로만 리포트에 노출하고 헤더에 라운드·처리 집계를 기록한다. 사실 줄은 보류·기각 건수가 있을 때 `리뷰 최신 (보류·기각 N건)` / `review fresh (N disputed)`를 표시해 사람의 검수 범위를 좁힌다. `assay-harness brief`는 `last-verify.json`이 현재 `(HEAD, Base, Tree)`와 일치해 관측된 실행(`Observed`)이 있을 때만 `"event": "brief"` 및 `"review_stats"`를 포함한 훅을 발송하며, 미검증 커밋에서는 훅을 발송하지 않는다. 또한 핵심/`brownfield` 스킬과 리뷰 지시에 증상 덮기(밴드) 대신 도메인·어댑터 경계 분리와 단일 진실 원천을 요구하는 클린 아키텍처 기준을 반영했다.

## 근거·착안

- 오너 초안 5편(00~04), v1 저장소 `d0ff70e`의 Spar 리뷰어 호출 형식(`internal/spar/reviewers.go`), 오너 환경에 있는 훅 소비자(비공개).
- Anthropic·OpenAI·Google Antigravity의 공개 하네스 가이드와 Spec-Driven Development 비평은 오너 초안을 거쳐 착안으로만 반영했다. 외부 프로젝트의 코드·문장·형식·명칭은 가져오지 않는다.
- 선택 스킬의 착안(아이디어만): pstack의 플레이북(영향 범위 조사, 버그 수정, 리팩터링) → `brownfield`·`evidence`, mattpocock/skills의 grill-me(질문을 추천 답과 함께) → `decision-table`. 오너 노트 05의 비교를 거쳤다.
