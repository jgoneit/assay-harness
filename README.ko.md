<p align="center"><strong>assay-harness</strong><br />에이전트가 끝낸 변경을, 브리프 한 장으로 1분 안에 믿을지 정합니다.</p>

<p align="center">
  <a href="https://github.com/jgoneit/assay-harness/releases"><img src="https://img.shields.io/github/v/release/jgoneit/assay-harness?display_name=tag&amp;label=release&amp;color=4F6CF7" alt="최신 릴리스" /></a>
  <a href="#설치"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux-arm64%20%C2%B7%20amd64-596579" alt="macOS·Linux, arm64·amd64" /></a>
  <a href="#설치"><img src="https://img.shields.io/badge/agents-Claude%20Code%20%C2%B7%20Codex%20%C2%B7%20agy-8A63D2" alt="Claude Code·Codex·agy" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-168975" alt="MIT 라이선스" /></a>
</p>

<p align="center"><a href="README.md">English</a> · <strong>한국어</strong><br /><a href="#설치">설치</a> · <a href="#첫-사용">첫 사용</a> · <a href="#브리프-읽는-법">브리프 읽는 법</a> · <a href="#명령">명령</a> · <a href="#스킬">스킬</a> · <a href="#알려진-한계">알려진 한계</a> · <a href="docs/design.md">설계</a></p>

assay-harness는 Claude Code, Codex, agy 같은 코딩 에이전트가 끝낸 변경을 **코드를 다 읽지 않고도 믿을지 정할 수 있게** 해 주는 도구입니다. Go 바이너리 하나와 스킬 묶음으로 되어 있습니다.

- **사실은 assay-harness가 직접 확인해 씁니다.** 검증이 통과했는지, 테스트 파일을 몇 개 더하고 고치고 지웠는지, 브리프가 가리킨 줄이 실제로 있는지, 리뷰가 지금 코드에 대한 것인지를 브리프 맨 위에 한 줄로 적습니다.
- **판단은 에이전트가, 정해진 자리에 씁니다.** 질문 다섯 개에 답합니다. 무엇이 바뀌었는지, 틀리면 안 되는 가정이 무엇이고 어떻게 아는지, 실제로 무엇을 돌렸는지, 사람이 어디를 직접 봐야 하는지, 무엇을 정해 줘야 하는지입니다.
- **일하는 방식은 정하지 않습니다.** 끝났을 때 보여야 할 것만 정합니다. 결정표나 기존 코드 탐색 같은 방법은 에이전트가 필요할 때 고르는 선택 스킬로 둡니다. 모델이 좋아지면 그 강점이 그대로 쓰입니다.

현재 배포판은 **v0.1.1**입니다(2026-12-01). 실제 작업에 써 보며 다듬는 초기 단계이고, [Jaekit](https://github.com/jgoneit/jaekit) v1을 대신하는 v2입니다.

## 왜 필요한가

에이전트가 "다 했습니다"라고 하면 사람에게 남는 길은 둘입니다. diff를 처음부터 읽거나, 그냥 믿는 것입니다. 앞은 시간이 들고, 뒤는 위험합니다. 그리고 확인하고 싶은 것은 늘 비슷합니다.

- 검증을 정말 돌렸고, 지금 커밋에서 통과했나?
- 기존 테스트를 지우거나 약하게 만들지는 않았나?
- 에이전트가 혼자 정한 것 중에 틀리면 큰일 나는 것은 무엇인가?
- 내가 직접 봐야 하는 곳은 어디인가?

assay-harness는 이 질문들의 답을 한 장에 모읍니다. 자신이 확인한 사실과 에이전트의 판단을 나눠서 보여 줍니다. 사람은 그 한 장을 1분 동안 읽고 믿을지, 무엇을 더 볼지 정합니다.

## 사용 흐름

브리프는 변경을 믿을지 정할 때 읽는 한 장입니다. 맨 위의 사실 줄은 assay-harness가 쓰고, 나머지는 에이전트가 씁니다.

```mermaid
%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
    actor You as 사람
    participant Agent as 에이전트
    participant AH as assay-harness

    You->>Agent: 맡길 변경
    Note over Agent: 자기 방식대로 일하고<br/>커밋한다
    Agent->>AH: verify (프로젝트의 검증 명령 실행)
    AH-->>Agent: 맨 위에 사실 줄이 적힌 브리프
    Note over Agent: 브리프의 질문<br/>다섯 개에 답한다
    opt 위험한 변경만
        Agent->>AH: review (고른 리뷰어 모델로)
        AH-->>Agent: 그 모델의 지적
        Note over Agent: 지적마다 고치거나, 거절하거나, 미루고<br/>어느 쪽인지 브리프에 적는다
    end
    Agent->>AH: 브리프를 고치거나 새로 커밋할 때마다 verify 다시
    AH-->>Agent: 새로 쓴 사실 줄
    Agent->>You: 브리프를 본문으로 한 PR
    Note over You: 1분 동안 읽고 정한다
```

2~5단계에서 사람이 할 일은 없습니다. 에이전트가 변경을 마칠 때 assay-harness 스킬을 따라 스스로 진행합니다. 오타 수정처럼 동작이 바뀌지 않는 사소한 변경에는 assay-harness를 쓰지 않습니다([첫 사용](#첫-사용)의 Track 0).

1. **변경을 맡깁니다.** 평소처럼 에이전트에게 일을 맡깁니다.
2. **에이전트가 커밋하고 검증합니다.** 프로젝트의 검증 명령을 assay-harness로 돌립니다. 예를 들면 `assay-harness verify -- pytest -q`입니다. 커밋하지 않은 변경이 있으면 assay-harness는 실행을 거부합니다. 그래서 결과는 늘 커밋 하나에 대한 것입니다. exit 0만 통과이고, 끝난 변경에는 통과한 검증이 있어야 합니다.
3. **에이전트가 브리프를 씁니다.** 브리프는 verify를 처음 돌릴 때 만들어집니다. 사실 줄 아래에 에이전트가 질문 다섯 개의 답을 씁니다. 사람에게 묻는 것은 `[ASK]`로 적습니다.
4. **위험한 변경은 리뷰도 받습니다.** 다음 중 하나를 건드리는 변경이 위험한 변경입니다. 이런 곳은 틀리면 손해가 크거나 되돌리기 어렵습니다.
   - 돈: 결제, 가격, 쿠폰
   - 권한: 누가 무엇을 보거나 할 수 있는지
   - 상태 전이: 주문이 "결제됨"에서 "취소됨"으로 바뀌는 것
   - 마이그레이션: 저장된 데이터나 그 구조를 바꾸는 것
   - 암묵 계약이 많은 기존 코드: 다른 코드가 기대고 있지만 아무도 적어 두지 않은 동작
   - 변경 전 저장소의 `AGENTS.md`나 `REVIEW.md`가 위험하다고 적은 경로나 구성 요소(코드 전체에 대한 일반 경고는 들지 않는다)

   이것이 Track 2이고, [첫 사용](#첫-사용)에 나오는 세 증거 단계 중 가장 높은 단계입니다. 애매하면 높은 단계를 고릅니다. 에이전트는 리뷰어를 `claude`와 `codex` 중에서 골라 `assay-harness review`로 리뷰를 받습니다. 자기와 다른 모델 계열이 답할 수 있으면 그쪽을 고릅니다. 지적마다 고치거나 거절하거나 미루고, 어느 쪽인지 브리프에 적습니다. 리뷰를 받지 못했거나 같은 계열에게서만 받았으면 브리프에 굵게 밝힙니다.
5. **에이전트가 다시 검증하고 PR을 엽니다.** 브리프를 고치거나 새로 커밋할 때마다 verify를 다시 돌립니다. 다시 돌리면 맨 위의 사실 부분만 새로 쓰고 에이전트의 답은 그대로 두므로, 사실은 늘 마지막 커밋과 완성된 브리프에 맞습니다. 그다음 브리프를 본문으로 PR을 엽니다.
6. **읽고 정합니다.** 브리프를 1분쯤 읽습니다. `[ASK]`가 있으면 답하고, 머지하거나 브리프가 가리킨 곳을 더 봅니다. Track 2 변경이면 사실 줄 끝을 봅니다. `리뷰 최신`이 아니면 사실 줄이 마지막 변경에 대한 리뷰를 보여 주지 않는 것이니, 에이전트에게 다시 리뷰를 맡길 수 있습니다. 읽는 순서는 [브리프 읽는 법](#브리프-읽는-법)에 있습니다.

## 브리프 예시

가상의 쇼핑몰 저장소에서 "주문을 전액 취소하면 쓴 쿠폰을 되살려 줘"를 맡긴 결과입니다. 실제 작업이 아니라 형식을 보여 주려고 만든 예시입니다. PR에서는 `<details>` 부분이 접혀 보입니다.

````markdown
<!-- assay-harness:facts -->
**자동 확인** `4c2e9a1` (변경 전 `b71d03f`) · 검증 **통과** 12.4초 · 테스트 외 2파일 +38/-6 · 테스트 추가 1 · 수정 0 · 삭제 0 · 가리킨 줄 3/3 있음 · 브리프에 없는 변경 파일 0 · 리뷰 최신
<details><summary>검증 명령과 테스트 파일</summary>

`pytest -q` · 테스트 추가 1 +64/-0 · 수정 0 +0/-0 · 삭제 0 +0/-0
</details>
<!-- /assay-harness:facts -->

### 무엇이 바뀌었나
주문을 전액 취소하면 그 주문에 쓴 쿠폰이 다시 쓸 수 있는 상태로 돌아온다. 지금까지는 취소해도 쿠폰이 사용됨으로 남아 고객센터가 손으로 되살렸다.

### 가장 중요한 가정
부분 취소에서는 쿠폰을 되살리지 않는다는 것이다. 사용자 확인: 이슈에서 "전액 취소만"이라고 답했다.

### 실제로 돌린 것
`pytest -q` 전체가 통과했고, 새 테스트가 로컬 PostgreSQL에서 취소와 쿠폰 상태를 한 트랜잭션으로 확인했다. **만료된 쿠폰 분기에는 어떤 테스트도 닿지 않았다(코드로 따라감): 시드 데이터에 만료 쿠폰이 없다.**

### 직접 볼 곳
1. `shop/orders/cancel.py:41-63` — 취소와 쿠폰 되살리기가 한 트랜잭션인지. 하나만 되면 쿠폰이 두 번 쓰인다.
2. `shop/coupons/models.py:88-97` — 되살릴 때 만료일을 다시 보는지.

### 정해 주세요
- [ASK] 만료된 쿠폰도 되살려야 하나? 지금은 되살리지 않고 취소 기록에 남긴다.

<details><summary>자세한 근거</summary>

- Track 2 — 돈(쿠폰 금액)과 상태 전이를 바꾼다.
- [AUTO] 되살린 쿠폰의 사용 기한은 원래 기한을 그대로 둔다 — `shop/coupons/models.py:92`. 틀리면: 늦게 취소한 주문의 쿠폰이 곧바로 만료된다.
- 시나리오 → `test_full_cancel_restores_coupon`, `test_partial_cancel_keeps_coupon_used`, `test_double_cancel` (실제 DB: 로컬 PostgreSQL)
- 보지 않은 것: 결제 대행사의 취소 웹훅은 mock으로 대신했다.
- 리뷰(codex): 1라운드 1건 — 동시에 두 번 취소하면 쿠폰이 두 번 살아난다(고침, `test_double_cancel`). 고친 커밋으로 다시 받은 2라운드는 지적 없음.

</details>
````

## 브리프 읽는 법

1분이면 됩니다. 이 순서로 읽기를 권합니다.

| 순서 | 볼 곳 | 확인할 것 |
| --- | --- | --- |
| 1 | 맨 위 사실 줄 | 검증 **통과**인가. 테스트 **수정·삭제**가 0이 아니면 이유를 찾는다. `줄어듦` 뒤에 이름이 붙은 테스트는 더한 줄보다 지운 줄이 많다. "가리킨 줄"이 다 있고 "브리프에 없는 변경 파일"이 0인가. 끝이 `리뷰 최신`인가(Track 2) |
| 2 | 정해 주세요 | 내가 답해야 할 `[ASK]`. 되돌리기 어려운 결정은 여기에 있어야 한다 |
| 3 | 가장 중요한 가정 | 그 가정을 어떻게 아는지: 사용자 확인, 돌려 봄, 데이터 대조, 코드로 따라감, 추측. 추측이면 더 본다 |
| 4 | 실제로 돌린 것 | **굵은 글씨**는 지우거나 빼거나 건너뛴 테스트, 바꾸거나 약하게 만든 기대값, 고친 것 없이 실패 뒤 통과한 검사, 어떤 검사도 닿지 않은 변경 코드, 받지 못했거나 같은 계열 모델에게만 받은 리뷰다 |
| 5 | 직접 볼 곳 | 많아야 세 곳. 시간이 있으면 여기만 연다 |

사실 줄은 바이너리가 쓰고 아무도 손으로 고치지 않습니다. 에이전트가 쓴 부분은 판단이므로, 혼자 정한 것은 `[AUTO]`로 표시하고 틀렸을 때 무엇이 깨지는지를 함께 적습니다.

## 설치

macOS와 Linux(arm64, amd64)를 지원합니다. Windows용 바이너리는 없고, WSL에서의 동작은 따로 시험하지 않았습니다.

### 1. 바이너리

Go 1.26 이상이 있으면:

```sh
go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest
```

Go 없이 쓰려면 [Releases](https://github.com/jgoneit/assay-harness/releases)에서 내 시스템의 바이너리(`assay-harness_<os>_<arch>`)와 `SHA256SUMS`를 받아 확인한 뒤 `PATH`에 둡니다.

```sh
grep assay-harness_darwin_arm64 SHA256SUMS | shasum -a 256 -c -   # Linux는 sha256sum -c -
chmod +x assay-harness_darwin_arm64
mv assay-harness_darwin_arm64 /usr/local/bin/assay-harness
```

### 2. 스킬

쓰는 에이전트 호스트마다 플러그인을 설치합니다. 플러그인 하나에 핵심 스킬과 선택 스킬이 모두 들어 있습니다.

| 호스트 | 명령 |
| --- | --- |
| Claude Code | `claude plugin install assay-harness --marketplace jgoneit/assay-harness` |
| Codex | `codex plugin marketplace add jgoneit/assay-harness --ref main`, 이어서 `codex plugin add assay-harness@assay-harness` |
| agy | `agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin` |

브리프, 리뷰 리포트, 에이전트가 남기는 결정표는 Git 디렉터리 안, `git rev-parse --git-path assay-harness`가 알려 주는 폴더에 생깁니다. 작업 트리에 없으므로 커밋될 일이 없고 무시 규칙도 필요 없습니다. linked worktree마다 폴더가 따로 있습니다.

### 업데이트

- 바이너리: 같은 `go install … @latest`를 다시 실행하거나, 새 릴리스를 받습니다.
- Claude Code: `claude plugin marketplace update assay-harness`, 이어서 `claude plugin update assay-harness@assay-harness`. 적용하려면 Claude Code를 다시 시작합니다.
- v0.1.0에서 올라오면: 브리프는 전에 작업 트리의 `.assay-harness/`에 있었습니다. 그 폴더와 `info/exclude`의 그 줄은 지워도 됩니다.

## 첫 사용

스킬을 설치했다면 따로 부를 필요가 없습니다. 에이전트가 변경을 마무리하거나 PR을 열 때 핵심 스킬이 실리고, 아래 과정을 에이전트가 진행합니다. 직접 해 보려면:

```sh
git add -A && git commit -m "Restore coupons on full cancellation"   # 새 파일도 함께
assay-harness verify -- pytest -q          # 프로젝트의 검증 명령을 -- 뒤에
$EDITOR "$(git rev-parse --git-path assay-harness/brief.md)"   # 질문 다섯 개에 답한다
assay-harness verify -- pytest -q          # 다시 돌리면 사실 줄만 새로 쓴다
gh pr create --body-file "$(git rev-parse --git-path assay-harness/brief.md)"
```

변경의 위험도(Track)에 따라 필요한 증거가 다릅니다. Track은 에이전트가 고르고, 애매하면 높은 쪽을 고릅니다.

| Track | 대상 | 필요한 것 |
| --- | --- | --- |
| 0 | 동작이 바뀌지 않는 사소한 변경(오타, 주석, 포맷) | 없음. 이 도구를 쓰지 않는다 |
| 1 | 기본 | 통과한 `verify`와 브리프 |
| 2 | 돈, 권한, 상태 전이, 마이그레이션, 암묵 계약이 많은 기존 코드, 저장소가 위험하다고 적은 영역 | 위에 더해 `assay-harness review`로 받은 독립 리뷰. 되도록 다른 모델 계열로 받고, 같은 계열이면 브리프에 굵게 밝힌다 |

## 명령

### `assay-harness verify`

```sh
assay-harness verify [--base <ref>] -- <cmd> [args...]
```

- **깨끗한 커밋에서만 돕니다.** 커밋하지 않은 변경이 있으면 명령을 시작하지 않습니다.
- **명령은 셸 없이 그대로 실행합니다.** 시간 제한은 없고, 출력은 터미널로 그대로 나옵니다. exit 0만 통과입니다.
- **명령이 저장소를 바꾸면 통과가 아닙니다.** 실행 뒤 HEAD와 작업 트리를 다시 보고, 달라졌으면 exit 4로 끝냅니다. 되돌리지는 않습니다.
- **기준 커밋**은 `--base`, 없으면 `origin/HEAD`와의 merge-base, 그다음 `main`과의 merge-base입니다.
- **사실 줄**에 들어가는 것:

  | 항목 | 뜻 |
  | --- | --- |
  | 자동 확인 | 검증한 HEAD와 기준 커밋 |
  | 검증 통과·실패 | 명령의 결과와 걸린 시간 |
  | 테스트 외 N파일 | 테스트가 아닌 바뀐 파일 수와 줄 수 |
  | 테스트 추가·수정·삭제 | 새 테스트 파일, 기존 테스트 파일의 변경, 기존 테스트 파일의 삭제. 삭제한 테스트와, 더한 줄보다 지운 줄이 많은 기존 테스트(`줄어듦`)는 이름을 단다 |
  | 가리킨 줄 N/M 있음 | 브리프의 `` `path:line` ``·`` `path:a-b` `` 참조 중 HEAD에 있는 것 |
  | 브리프에 없는 변경 파일 | 바뀐 테스트 외 파일 중 브리프가 한 번도 이름을 대지 않은 것. 이름을 단다 |
  | 리뷰 최신·낡음·없음 | 최신: 지금 HEAD의 코드(tree)에 대해, 이 `verify`와 같은 기준 커밋으로, 한 명 이상 답한 `review` 리포트가 있다. 낡음: 리포트는 있지만 지금 코드와 기준에 답한 것이 없다. 없음: 리포트가 없다 |

- **테스트 파일은 이름과 폴더로만 가려냅니다.** `*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`이거나, `test`, `tests`, `__tests__`, `spec`, `testdata`라는 이름의 폴더(예: `src/test/`) 아래 있으면 테스트로 셉니다. 나머지는 `other`로 세고 "제품 코드"라고 주장하지 않습니다.
- **브리프 갱신**: 브리프가 없으면 템플릿으로 만들고, 있으면 `<!-- assay-harness:facts -->` 블록만 바꿔 씁니다. 같은 입력이면 같은 바이트입니다.
- **verify 뒤 훅**: `ASSAY_HARNESS_POST_VERIFY_HOOK`에 절대경로가 있으면, verify가 끝날 때 exit 코드와 상관없이 그 프로그램을 실행합니다(자기 플래그의 사용법 오류만 빼고). 사실을 쓰는 실행이면 그 뒤에 실행합니다. 저장소 루트(저장소 밖이면 `verify`를 실행한 폴더)에서 인자 없이 돌고, 그 실행을 한 줄 JSON으로 stdin에 받으며, 출력은 버립니다. 상대경로는 실행하지 않고, 5초가 지나면 끝냅니다. 훅이 무엇을 하든 exit 코드는 바뀌지 않습니다. 상대경로·실패·시간 초과는 stderr에 한 줄을 남깁니다. assay-harness는 자체 기록을 남기지 않으므로, 이 줄을 파일에 덧붙이는 훅이 나중에 분석할 실행 기록을 모으는 방법입니다.

  ```json
  {"base":"9f8e7d6…","brief":{"refs":6,"refs_ok":6,"unmentioned":1},"duration_ms":1820,"exit_code":0,"head":"a1b2c3d…","other":{"added":85,"deleted":12,"files":3},"result":"pass","review":"none","tests":{"added":26,"changed":1,"deleted":0,"new":1,"removed":7},"tree":"5e6f7a8…"}
  ```

  `result`는 `verify` 자신의 exit를 말로 쓴 것입니다: `pass`(0), `fail`(1), `usage`(2), `refused`(3), `changed`(4). `exit_code`는 검증 명령의 exit(신호로 끝나면 -1, 명령이 돌지 않았으면 `null`), `review`는 `fresh`·`stale`·`none`, `tests.added`·`tests.removed`는 테스트 파일 전체의 줄 수입니다. `result` 말고는 모두 `verify`가 멈추기 전까지 본 것이라, 일찍 멈춘 실행은 닿지 못한 값을 빈 문자열(`review`도)이나 0으로 둡니다. 경로, 명령, 출력, 브리프 본문, 시각은 넣지 않습니다. 시각은 훅이 붙이고, 훅의 작업 폴더가 곧 저장소입니다. 예를 들어 `jq`로:

  ```sh
  #!/bin/sh
  # Append each verify run, with the time and the repository, to a JSON Lines file.
  out="$HOME/.local/share/assay-harness"
  mkdir -p "$out" && jq -c --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg repo "$PWD" \
    '{ts: $ts, repo: $repo, verify: .}' >> "$out/verify.jsonl"
  ```

| exit | 뜻 |
| --- | --- |
| 0 | 통과 |
| 1 | 검증 명령이 실패 |
| 2 | 사용법·브리프 오류, 또는 명령을 시작할 수 없음 |
| 3 | 거부: 커밋하지 않은 변경, HEAD나 기준 커밋을 읽을 수 없음, Git 저장소가 아님 |
| 4 | 실행이 저장소를 바꿈, 또는 HEAD와 기준 커밋을 읽은 뒤 git이 실패함(브리프 참조 확인은 빼고: 거기서는 그 참조를 없는 것으로 센다) |

git을 시작하지 못했거나 git이 신호로 끝나면 어느 단계에서든 4입니다. 브리프 참조 확인에서만 그 대신 그 참조를 없는 것으로 셉니다.

### `assay-harness review`

```sh
assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...
```

- **리뷰어**는 `claude`, `codex` 중에서 `--reviewer`(여러 번 가능)로 고르거나 설정 파일로 정합니다. 기본 리뷰어는 없습니다.
- **모두에게 같은 패킷**을 줍니다. 리뷰 지시, base 커밋의 `REVIEW.md`(있으면. 리뷰하는 diff 안에서 고친 `REVIEW.md`는 그 리뷰에 적용되지 않고, 그 커밋을 base로 삼는 리뷰부터 적용됩니다), 브리프, `--context` 파일, 바뀐 파일 목록, 테스트 diff, 그 밖의 diff 순서입니다. 패킷이 256KiB를 넘으면 모델을 부르지 않고 exit 2로 끝냅니다. 그때는 변경을 나눕니다.
- **리뷰어는 읽기 전용 스냅샷에서 일합니다.**
  - 커밋된 HEAD를 Git에 저장된 바이트 그대로 임시 폴더에 풀고, 쓰기 권한을 뺍니다. 심볼릭 링크는 대상 경로를 담은 파일로 풀어서, 스냅샷 밖으로 이어지는 링크가 없습니다.
  - 리뷰어 CLI는 각자의 읽기 전용 모드로 부릅니다. 예를 들어 Claude Code는 저장소의 설정 파일, hook, MCP 서버를 읽지 않게 합니다.
  - 리뷰어마다 10분 제한이 있습니다.
- **원본이 바뀌면 결과를 버립니다.** 리뷰 전후에 원본 저장소의 HEAD와 작업 트리(추적 파일, 무시되지 않은 새 파일)를 비교해서, 달라졌으면 리포트를 쓰지 않고 exit 4로 끝냅니다. 리뷰가 도는 동안에는 커밋하거나 파일을 만들거나 고치지 마세요.
- **지적의 형식**: 지적마다 깨지는 규칙, 재현할 수 있는 실패 시나리오, `path:line`이 있어야 합니다. 스타일 지적은 받지 않습니다. 브리프와 diff가 어긋나는 것(밝히지 않은 `[AUTO]`, 빠진 mock 경계, 숨긴 테스트 약화)도 지적합니다. 리뷰어는 diff로 지적을 먼저 만든 뒤에 브리프를 대조하고, 지적이 있든 없든 답 끝에 살펴보고 기각한 위험을 최대 3개, 기각 근거가 되는 `path:line`과 함께 적습니다.
- **리포트**는 브리프와 같은 폴더의 `reviews/<tree 앞 12자>.md`에 씁니다. 리뷰어별 상태와 답 원문이 들어 있고, 판정이나 상태 기계는 없습니다. 지적을 고칠지, 거절할지, 미룰지는 브리프에 적습니다.

| exit | 뜻 |
| --- | --- |
| 0 | 리뷰어 한 명 이상 답함 |
| 2 | 사용법·설정 오류, 또는 패킷이 상한을 넘음 |
| 3 | Git 저장소가 아님, 또는 HEAD나 기준 커밋을 읽을 수 없음 |
| 4 | 모든 리뷰어 실패, 원본이 바뀜, 스냅샷이나 리포트를 쓸 수 없음, 또는 HEAD와 기준 커밋을 읽은 뒤 git이 실패함 |

git을 시작하지 못했거나 git이 신호로 끝나면 어느 단계에서든 4입니다.

### 설정

저장소 루트의 `.assay-harness.json`은 선택입니다. 키는 하나뿐입니다.

```json
{"reviewers": ["codex"]}
```

`review`는 `--reviewer`가 없을 때 이 목록을 씁니다. 모르는 키나 깨진 JSON은 exit 2입니다. `verify`는 설정을 읽지 않습니다.

## 스킬

핵심 스킬 하나와 선택 스킬 셋입니다. 핵심 스킬은 선택 스킬을 부르지도, 썼는지 검사하지도 않습니다. 에이전트가 각 스킬의 설명을 보고 필요할 때 고릅니다.

| 스킬 | 언제 쓰이나 | 무엇을 정하나 |
| --- | --- | --- |
| `assay-harness` (핵심) | 변경을 마무리하거나 PR을 열 때 | 끝난 변경이 보여야 할 것: Track, `verify` 통과, 브리프 다섯 답과 가장 중요한 가정을 어떻게 아는지, 되돌리기 어려운 결정의 `[ASK]`, Track 2 리뷰 |
| `decision-table` | 바꾸는 규칙에 조건이 여럿이거나, 요청이 동작을 다 말하지 않을 때 | 결정표, 요청이 잘 말하지 않는 다섯 가지(개수·소속, 수명주기, 동시성, 허용값·유일성, 실패 후유증), 추천 답과 함께 한 번에 묻는 질문 |
| `brownfield` | 지금 동작이나 호출하는 쪽을 잘 모르는 기존 코드를 바꿀 때 | 텍스트 검색에 안 보이는 소비자까지, 바깥 경계에서 고정한 현재 동작, 실제 데이터 대조, 관측하지 못한 것과 그것을 대신 지키는 장치 |
| `evidence` | 버그를 고치거나 리팩터링할 때 | 버그: 고치기 전 커밋에서 실패하고 지금 통과하는 재현. 리팩터링: 두 커밋에서 같은 결과를 내는 동작 고정 |

여러 PR에 걸친 일의 결정표는 그 일이 나온 이슈의 댓글 하나에 둡니다. 이슈는 공개이므로 이슈를 만들거나 댓글을 쓰거나 고치기 전에 사람에게 묻습니다.

## 알려진 한계

v0.1.1 이후 아직 태그하지 않은 변경까지 포함한 `main` 기준입니다.

- 사실 줄의 `리뷰 최신`은 서명 없는 표시입니다. 리포트 파일을 손으로 쓰면 속일 수 있습니다.
- "가리킨 줄"은 그 줄이 있는지만 봅니다. 범위가 엉뚱한 곳을 가리켜도 있으면 셉니다.
- 테스트 분류는 이름과 폴더만 봅니다. Rust 인라인 `#[cfg(test)]`처럼 제품 파일 안의 테스트는 `other`로 셉니다. 반대로 `spec/` 같은 폴더 안의 테스트가 아닌 파일은 테스트로 셉니다.
- 리뷰 전후의 원본 확인은 Git이 무시하는 파일의 변경과, 이미 바뀌었거나 추적되지 않은 파일이 또 바뀐 것을 보지 않습니다. `setsid`로 새 세션에 빠져나간 리뷰어 자손은 종료되지 않습니다([설계 §7-6·§7-8](docs/design.md)).
- verify 뒤 훅의 5초 제한은 훅 프로그램만 끝냅니다. 그 프로그램이 띄운 프로그램은 계속 돕니다.
- 리뷰어는 HEAD 스냅샷에서 일하므로, 변경이 고친 `REVIEW.md`나 `AGENTS.md`도 스냅샷에 남아 읽을 수 있습니다. 리뷰 지시는 그런 파일을 검토 대상으로 다루라고 합니다. `claude`는 `CLAUDE.md`를 끄는 `--safe-mode`로 실행합니다([설계 §7-7](docs/design.md)). `codex`가 작업 폴더의 `AGENTS.md`를 읽는지는 확인하지 않았습니다.
- 사실 블록과 브리프 템플릿의 제목(접은 요약 포함)은 한국어로 고정돼 있습니다. 에이전트는 답을 사용자의 언어로 씁니다.

## Jaekit v1과의 관계

assay-harness는 [Jaekit](https://github.com/jgoneit/jaekit)(`ha`, `spar`)의 후속입니다. 가장 큰 차이는 무엇을 다스리느냐입니다.

| | Jaekit v1 | assay-harness |
| --- | --- | --- |
| 다스리는 것 | 에이전트의 절차: 목표 문서, 계획, 실행 예산, 바꿀 수 있는 경로 | 끝난 결과: 사실 줄, 브리프, 위험도별 리뷰 |
| 남는 문서 | SPEC, PLAN, REVIEW, PROGRESS와 실행 기록 | 브리프 한 장(= PR 본문) |
| 리뷰 | 단계·상한·게이트가 있는 Spar | 패킷 하나와 평문 리포트 |
| 크기 | 제품 Go 약 2만 5천 줄, 명령 24개 | 제품 Go 1,200줄 이하, 명령 2개 |

v1의 검수 요약, 독립 리뷰, 누락 관점 다섯 가지는 이어받았고, 기준선·완료 기록·보호 회귀 목록은 내려놓았습니다. 이유와 결정 과정은 [설계 문서](docs/design.md)에 있습니다.

## 문서

| 문서 | 내용 |
| --- | --- |
| [docs/design.md](docs/design.md) | 결정 요약, 쟁점과 결정, 기술 스택, 명령 계약, 브리프 형식, 비목표 |
| [docs/workflow.md](docs/workflow.md) | 역할, 단계와 관문, PR 흐름, 검증 명령, 오너 결정 |
| [AGENTS.md](AGENTS.md) | 이 저장소에서 일하는 에이전트용 규칙 |

## 개발

```sh
scripts/check.sh
```

`go vet`과 `go test -race`를 돌립니다. 테스트 안에서 크기 상한도 확인합니다.

| 대상 | 상한 |
| --- | --- |
| 제품 Go | 1,200줄 |
| 테스트 Go | 1,500줄 |
| `AGENTS.md` | 80줄 |
| 핵심 스킬 | 70줄 |
| 선택 스킬 | 각 40줄 |

외부 모듈은 쓰지 않습니다(Go 표준 라이브러리만). CI는 같은 검사를 Ubuntu와 macOS에서 돌리고, `v*` 태그를 올리면 릴리스 바이너리를 만듭니다. 기능을 더하려면 먼저 지울 것을 고릅니다.

라이선스: [MIT](LICENSE)
