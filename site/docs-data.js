/**
 * Structured Korean documentation chapters & Overview PR Workbench data
 * for assay-harness (v0.2.1).
 *
 * Strictly zero em-dashes (U+2014) or en-dashes (U+2013) in all strings.
 */

export const PR_WORKBENCH = {
  clean: {
    meta: 'pull/142 · Restore coupons on full cancellation · HEAD 4c2e9a1',
    defaultKey: 'facts-commit',
    items: {
      'facts-commit': {
        author: '바이너리 자동 기록',
        title: '커밋 고정 확인 (HEAD · base)',
        body: 'verify는 커밋되지 않은 변경이나 base와 HEAD가 같은 빈 비교를 실행 전에 거부합니다. 결과는 항상 HEAD(4c2e9a1)와 기준 커밋(b71d03f) 사이의 결정론적 diff에 고정됩니다.',
        check: '검수 포인트: PR의 마지막 커밋과 사실 줄의 HEAD SHA가 일치하는지 확인합니다.',
      },
      'facts-pass': {
        author: '바이너리 자동 기록',
        title: '실행 명령 · 경로 · 소요 시간 전면 노출',
        body: 'v0.2.0부터 실행한 명령(pytest -q)과 서브프로젝트 경로(cwd)를 접기 안으로 숨기지 않고 첫 줄에 바로 드러냅니다. 오직 exit 0만 통과이며 실행 뒤 트리가 바뀌면 exit 4로 거부합니다.',
        check: '검수 포인트: 실제로 원하는 테스트 스위트가 올바른 디렉터리에서 돌았는지 즉시 확인합니다.',
      },
      'facts-baseline': {
        author: '바이너리 자동 기록',
        title: '기준선 대조 (기존 오류와 신규 회귀 분리)',
        body: '수정 전 baseline을 기록해 두면 verify가 기준 커밋과 현재 HEAD의 실패 항목을 대조해 기준선 동치 통과, 해결, 기존 실패 유지, 신규 실패, 미식별 실패를 표시합니다.',
        check: '검수 포인트: 기존 실패가 있는 브라운필드 저장소에서도 이번 변경이 새 회귀를 만들지 않았는지 바로 구분합니다.',
      },
      'facts-other': {
        author: '바이너리 자동 기록',
        title: '테스트 외 변경 파일 규모',
        body: '테스트 경로 규칙 바깥에 있는 변경 파일 수와 증감 줄 수입니다. 제품 코드라고 단정하지 않고 other로 집계합니다.',
        check: '검수 포인트: 아래 브리프에 없는 변경 파일이 0인지와 함께 변경 범위를 가늠합니다.',
      },
      'facts-tests': {
        author: '바이너리 자동 기록',
        title: '테스트 추가 · 수정 · 삭제 집계',
        body: '새 테스트 추가, 기존 테스트 수정, 기존 테스트 삭제를 구분해 기록합니다. 기존 테스트에서 지운 줄이 더한 줄보다 많으면 줄어듦 표시와 파일 이름을 바로 노출합니다.',
        check: '검수 포인트: 수정이나 삭제가 0이 아니면 실제로 돌린 것 항목에서 이유를 확인합니다.',
      },
      'facts-refs': {
        author: '바이너리 자동 기록',
        title: '브리프 인용 줄(path:line · path#La-Lb) 실존 대조',
        body: 'CommonMark 펜스 코드블록을 인식하는 파서가 브리프 본문 백틱 안의 path:line, path:a-b, path#La-Lb 참조가 HEAD에 실제 존재하는지 기계적으로 확인합니다.',
        check: '검수 포인트: 분자와 분모가 같아야(3/3) 낡은 줄 번호를 가리키지 않은 상태입니다.',
      },
      'facts-unmentioned': {
        author: '바이너리 자동 기록',
        title: '브리프 미언급 변경 파일 탐지',
        body: '바뀐 테스트 외 파일 중 브리프 어디에서도 백틱으로 이름이 언급되지 않은 파일을 세어 파일명을 함께 적습니다.',
        check: '검수 포인트: 0이 아니면 의도치 않은 파일 수정이 섞였을 가능성이 높습니다.',
      },
      'facts-review': {
        author: '바이너리 자동 기록',
        title: '독립 리뷰 신선도 (최신 · 낡음 · 없음)',
        body: '현재 HEAD의 tree와 같은 base에 대해 단독 review 또는 clean-review 체인을 검증한 review import 리포트가 있으면 최신으로 표시합니다.',
        check: '검수 포인트: 돈·권한·보안·마이그레이션 같은 Track 2 변경이라면 반드시 리뷰 최신을 확인합니다.',
      },
      'sec-changed': {
        author: '에이전트 판단 (접기 위)',
        title: '무엇이 바뀌었나',
        body: '호출자나 사용자가 체감하는 동작 변화를 구체적인 효과 한 가지와 함께 짧은 3문장 이내로 요약합니다.',
        check: '검수 포인트: 요청한 목표와 실제 바뀐 동작이 어긋나지 않는지 10초 안에 확인합니다.',
      },
      'sec-assumption': {
        author: '에이전트 판단 (접기 위)',
        title: '가장 중요한 가정과 출처',
        body: '틀리면 변경 전체가 잘못되는 단 하나의 가정과, 그 가정을 어떻게 아는지(사용자 확인, 실행, 실제 데이터 대조, 코드 추적, 추측)를 밝힙니다.',
        check: '검수 포인트: 출처가 추측으로 적혀 있다면 머지 전에 직접 확인해야 합니다.',
      },
      'sec-ran': {
        author: '에이전트 판단 (접기 위)',
        title: '실제로 돌린 것과 굵은 글씨 경고',
        body: '실행한 검사와 결과 외에, 삭제·제외·약화한 테스트, 수정 없이 재실행해 통과한 검사, 테스트가 닿지 않은 변경 코드, 같은 계열 리뷰를 굵게 표시합니다.',
        check: '검수 포인트: 굵은 글씨로 적힌 미도달 분기(만료 쿠폰)가 수용 가능한 위험인지 판단합니다.',
      },
      'sec-look': {
        author: '에이전트 판단 (접기 위)',
        title: '직접 볼 곳 (최대 3곳)',
        body: '전체 diff 대신 가장 위험한 path:a-b 구간을 최대 3곳만 짚어 위험 이유와 함께 제시합니다.',
        check: '검수 포인트: 시간이 있다면 파일 전체가 아니라 이 2개 구간만 열어 트랜잭션과 만료 검사를 확인합니다.',
      },
      'sec-ask': {
        author: '에이전트 판단 (사람 결정 요청)',
        title: '정해 주세요 ([ASK])',
        body: '저장 데이터·권한·마이그레이션·공개 인터페이스처럼 되돌리기 어려운 결정이나 의도가 불분명한 기존 동작을 [ASK]로 올립니다.',
        check: '검수 포인트: 사실 줄 다음으로 가장 먼저 읽고 답해야 하는 항목입니다.',
      },
    },
  },
  warning: {
    meta: 'pull/149 · Adjust order cancellation fee · HEAD a1b2c3d (경고 5건 감지)',
    defaultKey: 'warn-delta',
    items: {
      'warn-delta': {
        author: '바이너리 경고 신호',
        title: '기준선 대비 신규 실패 1건 발생 (기존 실패 2건 유지)',
        body: 'base 기준선에는 원래 실패하던 테스트 2건이 있었지만, 이번 커밋에서 새 테스트 실패 1건이 추가되었습니다. 기준선 대조 덕분에 기존 잡음과 신규 회귀가 즉시 갈립니다.',
        check: '검수 조치: 새로 깨진 테스트를 고친 뒤 다시 verify를 통과시켜야 합니다.',
      },
      'warn-shrink': {
        author: '바이너리 경고 신호',
        title: '기존 테스트 줄어듦 감지 (order_test.go)',
        body: 'order_test.go에서 더한 줄(+2)보다 지운 줄(-7)이 많아 사실 줄에 파일 이름이 자동으로 노출되었습니다.',
        check: '검수 조치: 실패하는 기존 테스트를 지워 통과시켰는지, 단순 이동인지 실제로 돌린 것에서 확인합니다.',
      },
      'warn-refs': {
        author: '바이너리 경고 신호',
        title: '가리킨 줄 불일치 (2/3 있음)',
        body: '브리프가 인용한 3개의 path:line 참조 중 1개가 현재 HEAD 커밋에 존재하지 않습니다.',
        check: '검수 조치: 브리프 줄 번호를 고친 뒤 assay-harness brief로 재실행 없이 참조를 갱신합니다.',
      },
      'warn-unmentioned': {
        author: '바이너리 경고 신호',
        title: '브리프에 없는 변경 파일 (src/order/fee.go)',
        body: 'diff에는 src/order/fee.go가 포함되어 있지만 브리프 본문과 접힌 근거 어디에도 언급되지 않았습니다.',
        check: '검수 조치: 수수료 로직이 의도치 않게 건드려졌는지 즉시 확인해야 합니다.',
      },
      'warn-stale': {
        author: '바이너리 경고 신호',
        title: '리뷰 낡음 (이전 커밋 기준 리포트)',
        body: '독립 리뷰를 받은 뒤 추가 커밋이 올라와 현재 HEAD tree와 리뷰 리포트가 일치하지 않습니다.',
        check: '검수 조치: Track 2 변경이므로 최신 커밋에서 review 또는 delta 라운드 review import를 요구합니다.',
      },
    },
  },
  diff: {
    meta: 'pull/142 · Files changed (5 files, +148 -264, 412 lines raw diff)',
    defaultKey: 'diff-problem',
    items: {
      'diff-problem': {
        author: '기존 Diff 리뷰의 한계',
        title: '412줄 diff만으로는 알 수 없는 네 가지',
        body: '코드를 위에서 아래로 읽더라도 (1) 어떤 명령이 이 커밋에서 통과했고 기존 실패와 신규 실패가 구분되는지, (2) 기존 테스트가 약해졌는지, (3) 만료 쿠폰 분기에 테스트가 닿았는지, (4) 에이전트가 혼자 정한 전제가 무엇인지는 diff에 드러나지 않습니다.',
        check: '비교 결론: 1분 브리프 모드로 전환하면 위 네 가지 답이 맨 위 한 화면에 분리되어 나타납니다.',
      },
    },
  },
};

export const INSTALL_COMMANDS = {
  go: {
    label: '1. Go 1.26+',
    caption: '1단계 바이너리 · Go 표준 라이브러리 단독 빌드 (외부 모듈 0개, macOS · Linux)',
    command: `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest
assay-harness version`,
  },
  release: {
    label: '1. 릴리스 SHA256',
    caption: '1단계 바이너리 · Go 없이 GitHub Releases에서 체크섬 검증 후 설치 (Linux는 sha256sum -c -)',
    command: `grep assay-harness_darwin_arm64 SHA256SUMS | shasum -a 256 -c -
chmod +x assay-harness_darwin_arm64
mv assay-harness_darwin_arm64 /usr/local/bin/assay-harness`,
  },
  claude: {
    label: '2. Claude Code',
    caption: '2단계 호스트 스킬 · 핵심 스킬 + 선택 스킬 3종 통합 플러그인 설치',
    command: 'claude plugin install assay-harness --marketplace jgoneit/assay-harness',
  },
  codex: {
    label: '2. Codex',
    caption: '2단계 호스트 스킬 · 마켓플레이스 등록 후 플러그인 추가',
    command: `codex plugin marketplace add jgoneit/assay-harness --ref main
codex plugin add assay-harness@assay-harness`,
  },
  agy: {
    label: '2. agy',
    caption: '2단계 호스트 스킬 · Antigravity 플러그인 디렉터리 직접 설치',
    command: 'agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin',
  },
};

export const DOC_CHAPTERS = [
  {
    slug: 'quickstart',
    group: '시작하기',
    title: '설치와 첫 실행',
    shortDesc: '바이너리·호스트 플러그인 설치부터 baseline, verify, brief, review import까지 5분 안에 시작합니다.',
    summary:
      '`assay-harness` v0.2.1은 Go 바이너리 하나(명령 5개)와 경량 스킬 묶음으로 이루어져 있습니다. macOS와 Linux(`arm64`, `amd64`)를 지원하며, 플러그인을 설치하면 에이전트가 브라운필드 사전 고정부터 `verify`·브리프 작성까지 일관되게 진행합니다.',
    sections: [
      {
        id: 'install-binary',
        heading: '1. 바이너리 설치',
        paragraphs: [
          'Go `1.26` 이상이 설치되어 있다면 표준 라이브러리만으로 구성된 단일 바이너리를 바로 빌드해 설치할 수 있습니다. 외부 모듈 의존성은 **0개**입니다.',
        ],
        code: {
          caption: 'Go 1.26+ 설치 및 버전 확인',
          body: `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest
assay-harness version`,
        },
        extraParagraphs: [
          'Go 없이 사용하려면 [GitHub Releases](https://github.com/jgoneit/assay-harness/releases)에서 내 시스템에 맞는 바이너리(`assay-harness_<os>_<arch>`)와 `SHA256SUMS`를 내려받아 체크섬을 검증한 뒤 `PATH`에 둡니다. Windows 네이티브 바이너리는 제공하지 않습니다.',
        ],
        extraCode: {
          caption: '릴리스 바이너리 체크섬 검증 및 배치 (Linux는 sha256sum -c -)',
          body: `grep assay-harness_darwin_arm64 SHA256SUMS | shasum -a 256 -c -
chmod +x assay-harness_darwin_arm64
mv assay-harness_darwin_arm64 /usr/local/bin/assay-harness`,
        },
      },
      {
        id: 'install-plugins',
        heading: '2. 에이전트 호스트 스킬 플러그인',
        paragraphs: [
          '사용하는 코딩 에이전트 호스트마다 플러그인을 설치합니다. 플러그인 하나에 핵심 스킬(`assay-harness`)과 선택 스킬 3종(`brownfield`, `decision-table`, `evidence`)이 모두 들어 있습니다.',
        ],
        table: {
          headers: ['호스트', '설치 명령'],
          rows: [
            ['**Claude Code**', '`claude plugin install assay-harness --marketplace jgoneit/assay-harness`'],
            [
              '**Codex**',
              '`codex plugin marketplace add jgoneit/assay-harness --ref main && codex plugin add assay-harness@assay-harness`',
            ],
            ['**agy**', '`agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin`'],
          ],
        },
        extraParagraphs: [
          '업데이트 시 바이너리는 같은 `go install ...@latest` 명령(로컬 체크아웃에서는 `./scripts/sync-local.sh`)을 다시 실행하고, Claude Code는 `claude plugin marketplace update assay-harness` 후 `claude plugin update assay-harness@assay-harness`를 실행한 뒤 재시작합니다.',
        ],
      },
      {
        id: 'private-storage',
        heading: '3. 비공개 저장 경로와 3단 대조 첫 실행',
        paragraphs: [
          '브리프(`brief.md`), 마지막 검증 기록(`last-verify.json`), 기준선(`baselines/*.json`), 리뷰 리포트(`reviews/<tree-12>.md`)는 작업 트리가 아니라 `git rev-parse --path-format=absolute --git-path assay-harness`에 저장됩니다. 커밋에 섞이지 않고 linked worktree마다 격리됩니다. `.git`이 읽기 전용인 샌드박스에서는 절대 경로 `ASSAY_HARNESS_DIR` 환경 변수로 분리할 수 있습니다.',
        ],
        code: {
          caption: '기준선 기록부터 verify, brief 갱신, review import, PR 생성까지',
          body: `# 1. 선택(브라운필드·기존 실패 있는 저장소): 기준 커밋 대조군 기록
assay-harness baseline --worktree -- pytest -q

# 2. 브랜치에 커밋 후 검증(루트 또는 서브프로젝트 경로에서 실행 가능)
git switch -c feat/coupon-restore
git add -A && git commit -m "Restore coupons on full cancellation"
assay-harness verify -- pytest -q

# 3. 브리프 편집 후 테스트 재실행 없이 줄 참조·리뷰 상태만 즉시 갱신
$EDITOR "$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)"
assay-harness brief

# 4. Track 2: 단독 review 또는 clean-review 라운드 import 후 브리프 반영
assay-harness review import docs/reviews/pr-1/01-impl docs/reviews/pr-1/02-delta
assay-harness brief
gh pr create --body-file "$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)"`,
        },
        extraParagraphs: [
          '전체 설계 배경과 비목표 헌법은 저장소의 [설계 문서(docs/design.md)](https://github.com/jgoneit/assay-harness/blob/main/docs/design.md)에서 확인할 수 있습니다.',
        ],
      },
    ],
  },
  {
    slug: 'brief',
    group: '핵심 개념',
    title: '브리프 규격과 1분 검수법',
    shortDesc: '바이너리가 쓰는 사실 줄과 에이전트가 채우는 5문항을 60초 안에 읽는 기준입니다.',
    summary:
      '브리프 한 장이 작업 중에는 세션 재개 문서이고 PR을 열 때는 그대로 본문이 됩니다. 맨 위의 사실 블록은 **바이너리만** 기록하며, 기본 한국어(`ko`)와 영문(`--lang en`) 템플릿을 모두 지원합니다.',
    sections: [
      {
        id: 'facts-block',
        heading: '자동 확인 사실 줄 8개 항목',
        paragraphs: [
          '`verify`는 처음 실행 시 템플릿으로 브리프를 만들고, 이후에는 `<!-- assay-harness:facts -->`와 `<!-- /assay-harness:facts -->` 사이만 원자적으로 교체합니다. 본문을 고친 뒤에는 `assay-harness brief`로 테스트를 다시 돌리지 않고 참조와 리뷰 상태만 갱신할 수 있습니다.',
        ],
        table: {
          headers: ['사실 줄 항목', '바이너리가 확인하는 내용'],
          rows: [
            ['`자동 확인 HEAD (변경 전 base)`', '검증 명령이 실행된 `HEAD` SHA와 diff 비교 기준 커밋 (`base != HEAD` 필수)'],
            ['`검증 통과 · 실패 (명령, cwd, N초)`', '실행한 명령·서브프로젝트 경로(`cwd`)·종료 판정(`exit 0`만 통과)·소요 시간'],
            ['`기준선 동치 · 해결 · 유지 · 미식별 · 신규 실패`', '`(base, cwd, cmd)` 기준선이 있으면 기존 실패와 신규 회귀 델타를 표시'],
            ['`테스트 외 N파일 +x/-y`', '테스트 경로 규칙 바깥의 변경 파일 수와 증감 줄 수'],
            ['`테스트 추가 · 수정 · 삭제`', '새 테스트, 기존 테스트 수정, 삭제 집계. 지운 줄이 더 많으면 **줄어듦**과 파일명 노출'],
            ['`가리킨 줄 n/m 있음`', '펜스 코드블록을 제외한 본문 백틱 안 `path:line`, `path:a-b`, `path#La-Lb`의 `HEAD` 실존 비율'],
            ['`브리프에 없는 변경 파일 N`', '바뀐 테스트 외 파일 중 브리프가 한 번도 이름을 대지 않은 파일 수와 목록'],
            ['`리뷰 최신 · 낡음 · 없음`', '현재 `HEAD` tree와 같은 `base`로 기록된 `review` 또는 `review import` 리포트 신선도 (보류·기각이 있으면 `리뷰 최신 (보류·기각 N건)` 표시)'],
          ],
        },
      },
      {
        id: 'reading-order',
        heading: '60초 권장 읽는 순서',
        paragraphs: [
          '브리프는 위에서 아래로 읽어도 되지만, 위험 신호를 가장 빨리 거르기 위해 아래 다섯 순서를 권장합니다.',
        ],
        table: {
          headers: ['순서', '볼 곳', '확인할 기준'],
          rows: [
            ['**1**', '**맨 위 사실 줄**', '실제 돈 명령과 `cwd`, 통과·기준선 델타, 테스트 수정(`줄어듦`)·삭제, 가리킨 줄 실존 비율, 미언급 파일 `0`, `Track 2`의 리뷰 최신'],
            ['**2**', '**정해 주세요**', '사람이 반드시 답해야 하는 `[ASK]` 항목. 되돌리기 어려운 결정이나 의도 불명 기존 동작'],
            ['**3**', '**가장 중요한 가정**', '출처가 사용자 확인·실행·데이터 대조·코드 추적·추측 중 무엇인지 확인. 추측이면 더 깊이 검토'],
            ['**4**', '**실제로 돌린 것**', '굵은 글씨로 드러난 삭제·제외·약화 테스트, 재실행 통과, 미도달 변경 코드, 같은 계열 리뷰 확인'],
            ['**5**', '**직접 볼 곳**', '최대 3곳의 `path:a-b` 구간. 시간이 있다면 이 위치만 열어 직접 확인'],
          ],
        },
      },
      {
        id: 'tokens-and-privacy',
        heading: '[ASK] · [AUTO] 토큰, 언어 선택, 공개 PR 위생',
        paragraphs: [
          '접기 위 다섯 제목 아래에는 요구사항 ID나 수식을 넣지 않고 평이한 말로 3문장 이하만 씁니다. 파일 경로는 **직접 볼 곳** 아래에만 둡니다. 세부 근거(계약표, 분기 원장, 시나리오, 리뷰 처리)는 `<details><summary>자세한 근거</summary></details>` 안에 접습니다.',
        ],
        bullets: [
          '**[ASK]**: 저장 데이터, 권한, 마이그레이션, 공개 인터페이스처럼 되돌리기 어렵고 사람이 아직 확인하지 않은 결정, 또는 의도인지 버그인지 알 수 없는 기존 동작에 사용합니다. 없으면 없다고 적습니다.',
          '**[AUTO]**: 에이전트가 혼자 내린 결정을 접힌 근거 안에 `path:line`과 틀렸을 때 깨지는 영향과 함께 기록합니다.',
          '**언어 선택 (`ko` / `en`)**: 기본은 한국어(`ko`)이며 `--lang en`, `ASSAY_HARNESS_LANG=en`, 또는 `.assay-harness.json`의 `"lang": "en"` 순으로 우선 적용됩니다.',
          '**경로 위생과 수치 복제 금지**: 브리프는 그대로 공개 PR 본문이 되므로 절대 경로·홈 디렉터리·사용자 이름을 넣지 않고 저장소 기준 상대 경로만 씁니다. 사실 줄의 수치를 본문에 복사하지 않습니다.',
        ],
      },
    ],
  },
  {
    slug: 'skills',
    group: '핵심 개념',
    title: '핵심 스킬과 선택 스킬 3종',
    shortDesc: '일하는 절차는 잠그지 않고 브라운필드 계약 고정과 결과 증거 규율만 간결하게 유지합니다.',
    summary:
      '핵심 스킬(`80줄` 이하)은 선택 스킬(각 `50줄` 이하)을 강제 호출하거나 사용 여부를 검사하지 않습니다. 에이전트가 작업 성격에 맞을 때 스스로 고르며, 모델이 발전할수록 절차 오버헤드 없이 더 빠르게 동작합니다.',
    sections: [
      {
        id: 'skills-overview',
        heading: '4개 스킬 구성과 줄 예산',
        paragraphs: [
          '모든 스킬의 줄 상한은 `budget_test.go`가 `scripts/check.sh` 실행마다 자동으로 강제합니다.',
        ],
        table: {
          headers: ['스킬', '상한', '적용 시점과 핵심 산출물'],
          rows: [
            ['`assay-harness` (핵심)', '80줄', '위험한 브라운필드 사전 준비와 PR 마무리. 3단 대조(`baseline` → `verify`/`brief` → `review`/`review import`)와 60초 브리프'],
            ['`brownfield`', '50줄', 'SQL 하드닝·마이그레이션·UI 회귀·레거시 수정 전. 호출자 입력 계약표, 분기 1:1 원장, 도달 가능 UI 경로, 린터 래칫'],
            ['`decision-table`', '50줄', '다중 조건 규칙·미명시 요구사항. 결정표, 누락 빈틈 5가지, 추천 답이 붙은 일괄 질문'],
            ['`evidence`', '50줄', '버그 수정·보안 패치·리팩터링. `baseline`과 `verify`로 증명하는 전후 재현 및 동치 증거'],
          ],
        },
      },
      {
        id: 'skill-core',
        heading: 'assay-harness (핵심 스킬)',
        paragraphs: [
          '브라운필드·기존 실패가 있는 저장소에서는 수정 전 `baseline` 기록을 안내하고, 마무리 단계에서는 `Track 0/1/2` 판정, 깨끗한 커밋에서의 `verify` 통과, 브리프 5문항 작성, `brief` 재검증, `Track 2` 독립 리뷰(`review` 또는 `review import`)와 PR 본문 제출까지 결과 계약을 고정합니다.',
        ],
      },
      {
        id: 'skill-brownfield',
        heading: 'brownfield (선택 스킬)',
        paragraphs: [
          '코드 작성보다 기존 시스템 이해와 계약 보존이 더 어려운 레거시·보안·마이그레이션·UI 회귀 작업에서 수정 **전**에 증거 원장을 고정합니다. `Track 2` 변경이라면 소비자 목록과 계약표를 리뷰 `--context`에도 넘깁니다.',
        ],
        bullets: [
          '**호출자·입력 계약 매트릭스**: 텍스트 검색에 안 보이는 API 응답, DB 컬럼, MyBatis 동적 SQL 파라미터(`${}` vs `#{}`), 직렬화 포맷까지 조사해 허용 입력·정규화·에러 형태를 유지합니다.',
          '**레거시 분기 1:1 원장**: 마이그레이션 시 기존 코드의 분기·기본값·부작용을 `KEEP`, `CHANGE`, `[ASK]`로 빠짐없이 매핑하고 모호한 규칙은 도입 커밋과 실제 데이터부터 확인합니다.',
          '**도달 가능한 UI 시나리오와 전후 스냅샷**: 라우트·권한·피처 플래그로 실제 사용자가 도달할 수 있는 흐름만 추려 수정 전후 스냅샷과 콘솔·네트워크 오류 대조를 남깁니다.',
          '**결정론적 린터 래칫**: MyBatis `${}` 금지나 금지 API 패턴처럼 다시 깨질 수 있는 규칙은 가능하면 정적 린트·테스트 래칫으로 고정해 재발을 막습니다.',
          '**클린 경계와 단일 진실 원천**: 얽힌 레거시 코드에 증상 덮기식 임시 분기나 플래그를 덧붙이지 않고, 순수 도메인 규칙을 SQL·HTTP·UI 어댑터에서 분리하는 최소 경계를 뽑고 중복 검증 경로를 하나로 통합합니다.',
        ],
      },
      {
        id: 'skill-decision-evidence',
        heading: 'decision-table 및 evidence (선택 스킬)',
        paragraphs: [
          '`decision-table`은 다중 조건 규칙에서 빠지기 쉬운 5가지 빈틈(개수·소속, 수명주기, 동시성, 허용값·유일성, 실패 후유증)을 표로 드러내고 사람만 답할 수 있는 질문을 추천 답과 함께 한 번에 묻습니다.',
        ],
        bullets: [
          '**evidence 버그·보안 수정**: 신고된 실제 표면(같은 API, 쿼리, 화면, CLI)에서 수정 전 커밋 실패와 `HEAD` 통과를 재현하고 오류 원문을 접힌 근거에 인용합니다.',
          '**evidence 리팩터링**: 유지할 동작을 고정하는 특성화 테스트나 출력 스냅샷을 `baseline` 커밋과 `HEAD` 양쪽에서 통과시켜 동치를 증명합니다.',
          '**mock 단독 증거 금지**: mock 응답만 통과하는 테스트나 옮긴 코드에 닿지 않는 린트·타입 체크만으로는 동작 유지 증거로 인정하지 않습니다.',
        ],
      },
    ],
  },
  {
    slug: 'verify',
    group: 'CLI 및 운영',
    title: 'baseline · verify · brief',
    shortDesc: '기준선 대조군 기록, 서브프로젝트 경로를 유지하는 깨끗한 커밋 검증, 재실행 없는 브리프 갱신 규격입니다.',
    summary:
      'v0.2.0은 기존 실패와 신규 회귀를 분리하는 `baseline`, 서브프로젝트 `cwd`를 유지해 커밋을 검증하는 `verify`, 테스트 재실행 없이 참조와 리뷰 상태를 즉시 갱신하는 `brief`의 3단 흐름으로 동작합니다.',
    sections: [
      {
        id: 'baseline-syntax',
        heading: '1. assay-harness baseline (변경 전 기준선 기록)',
        paragraphs: [
          '이미 깨져 있는 테스트가 섞인 브라운필드 저장소나 리팩터링 작업 전에 기준 커밋의 테스트 결과를 기록합니다. 이미 브랜치에서 작업 중이라면 `--worktree`로 격리된 임시 detached worktree에서 기준 커밋을 바로 실행할 수 있습니다.',
        ],
        code: {
          caption: 'baseline 호출 문법',
          body: `# 깨끗한 기준 커밋 위에서 직접 기록
assay-harness baseline [--base <ref>] [--lang ko|en] -- <cmd> [args...]

# 작업 브랜치에 있거나 워킹트리가 더러울 때 임시 worktree로 기준 커밋 실행
assay-harness baseline --worktree [--base <ref>] -- <cmd> [args...]`,
        },
        bullets: [
          '**지원 테스트 러너 파서**: Go(`go test`), `pytest`, Jest/Vitest, Cargo(`cargo test`), Gradle/JUnit, `node --test`의 실패 식별자를 결정론적으로 추출해 저장합니다.',
          '**Exit 0만 통과 유지**: 기준선 자체가 실패(`exit 1`)해도 종료 코드는 여전히 `1`을 반환하며, 기존 실패 목록은 `.git/assay-harness/baselines/`에 안전하게 기록됩니다.',
          '**정직한 미식별 표기**: 지원하지 않는 러너나 빌드 오류처럼 개별 실패 항목을 추출하지 못한 경우, 이후 `verify`는 신규 회귀 0건으로 주장하지 않고 `unparsed_fail`로 표시합니다.',
        ],
      },
      {
        id: 'verify-syntax',
        heading: '2. assay-harness verify 및 brief',
        paragraphs: [
          '`verify`는 `--` 뒤 인자를 셸 문자열로 해석하지 않고 OS exec `argv`로 그대로 실행하며, 호출한 서브프로젝트 작업 디렉터리(`cwd`)를 그대로 유지합니다. 브리프 문장을 다듬거나 리뷰를 추가한 뒤에는 `assay-harness brief`로 수 밀리초 안에 사실 줄의 참조와 리뷰 신선도만 다시 계산합니다.',
        ],
        code: {
          caption: 'verify와 brief 호출 문법',
          body: `assay-harness verify [--base <ref>] [--lang ko|en] -- <cmd> [args...]
assay-harness brief [--base <ref>] [--lang ko|en]`,
        },
        bullets: [
          '**깨끗한 커밋 및 `base != HEAD` 강제**: 미커밋 변경이 있거나 기준 커밋과 `HEAD`가 같으면 명령을 시작하지 않고 `exit 3`으로 거부합니다.',
          '**기준 커밋 해석 순서**: `--base` → `origin/HEAD` → `origin/main` → `main` → `origin/master` → `master` 순의 merge-base를 전체 SHA로 고정합니다.',
          '**실행 뒤 무변경 재확인**: 명령 종료 뒤 `HEAD`와 작업 트리가 바뀌었으면 `PASS`를 취소하고 `exit 4`로 끝냅니다(변경된 파일은 되돌리지 않음).',
          '**`brief` 안전 장치와 최종 상태 훅**: `last-verify.json`의 `(HEAD, Base, Tree)`가 현재 커밋과 일치할 때만 이전 검증 통과 상태를 유지하고 `"event": "brief"`로 Post-verify 훅을 발송해 최종 참조·리뷰 상태를 수집합니다. 미검증 상태에서는 `미실행`(`UNVERIFIED`)을 쓰고 `exit 1`을 반환하며 훅은 발송하지 않습니다.',
        ],
      },
      {
        id: 'verify-exit-codes',
        heading: '3. 종료 코드 계약 및 테스트·참조 분류 규칙',
        paragraphs: [
          '모든 명령(`baseline`, `verify`, `brief`, `review`, `review import`)에서 오직 `exit 0`만 통과입니다. 브리프 참조 대조는 CommonMark 펜스 코드블록(백틱 세 개·`~~~`)과 다중 백틱 스팬을 인식해 에러 로그 안의 홀수 백틱이 파싱을 깨지 않습니다.',
        ],
        table: {
          headers: ['exit', '의미 (baseline · verify · brief 공통 계약)'],
          rows: [
            ['`0`', '**통과**: 깨끗한 커밋에서 명령이 `exit 0`으로 종료하고 저장소 변화 없음 (`brief`는 현재 커밋 검증 기록 일치)'],
            ['`1`', '**실패**: 검증·기준선 명령 실패(사실 줄과 기준선 델타는 기록), 또는 `brief` 실행 시 현재 커밋이 미검증 상태'],
            ['`2`', '**오류**: 사용법·설정·브리프·기준선 레코드 오류(마커 누락·손상 JSON 등) 또는 명령 시작 불가'],
            ['`3`', '**거부**: 미커밋 변경, `base == HEAD`, 기준 커밋 없음, 또는 Git 저장소 아님'],
            ['`4`', '**변조·git 오류**: 실행 중 저장소 변경 감지, 또는 git 시작 실패·신호 종료'],
          ],
        },
        bullets: [
          '**고정 테스트 파일명 패턴**: `*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`, `*Test.java`, `*Tests.java`, `*IT.java`',
          '**고정 테스트 폴더 패턴**: `test/`, `tests/`, `__tests__/`, `spec/`, `testdata/` (예: `src/test/`) 아래 파일',
          '**참조 형식**: 공백 없는 `path:line`, `path:a-b`, `path#La-Lb` 백틱 코드 구간을 `HEAD` 줄 수와 대조합니다.',
        ],
      },
    ],
  },
  {
    slug: 'review',
    group: 'CLI 및 운영',
    title: 'review · review import · Track',
    shortDesc: 'Track 0·1·2 기준, O(1) 스트리밍 읽기 전용 스냅샷, 외부 clean-review 라운드 체인 검증 규격입니다.',
    summary:
      '위험도가 높은 `Track 2` 변경은 독립 리뷰를 거칩니다. v0.2.0은 단독 읽기 전용 CLI 리뷰(`review`)와 외부 멀티모델 리뷰 라운드 체인을 결정론적으로 검증해 반영하는 `review import` 두 경로를 모두 지원합니다.',
    sections: [
      {
        id: 'track-levels',
        heading: 'Track 0 · 1 · 2 증거 수준',
        paragraphs: [
          '에이전트가 변경 위험도에 따라 `Track`을 고르며, 애매할 때는 항상 **높은 Track**을 선택합니다. 바이너리가 Track을 강제하지 않고 브리프 접힌 근거에 Track과 이유를 남깁니다.',
        ],
        table: {
          headers: ['Track', '적용 대상', '필요한 증거'],
          rows: [
            ['`Track 0`', '동작 변화가 없는 사소한 변경 (오타, 주석, 포맷)', '없음. `assay-harness`를 쓰지 않음'],
            ['`Track 1`', '기본 변경 (일반 기능, 단순 수정)', '통과한 `verify`(기존 실패 시 `baseline` 포함)와 브리프'],
            [
              '`Track 2`',
              '돈, 권한, 보안/SQL 하드닝, 상태 전이, 마이그레이션, 암묵 계약 많은 기존 코드, `base` `AGENTS.md`·`REVIEW.md` 위험 영역',
              '`Track 1`에 더해 독립 리뷰(`review` 또는 `review import`). 같은 모델 계열만 썼다면 브리프에 굵게 공개',
            ],
          ],
        },
      },
      {
        id: 'review-syntax',
        heading: '단독 review와 .assay-harness.json 설정',
        paragraphs: [
          '단독 `review`는 `--reviewer`(`claude`, `codex`) 또는 저장소 루트의 `.assay-harness.json`으로 리뷰어를 고릅니다. 같은 `(HEAD, base)`에 리뷰어를 순차적으로 실행하면 이전 리뷰어 결과를 덮어쓰지 않고 한 리포트에 병합합니다.',
        ],
        code: {
          caption: 'review · review import 호출 및 .assay-harness.json 설정',
          body: `# 단독 읽기 전용 리뷰 실행
assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...

# 외부 clean-review/round/v1 라운드 체인 검증 및 반영
assay-harness review import [--base <ref>] <round-dir>...

# .assay-harness.json (허용 키는 reviewers, lang 두 개뿐; 알 수 없는 키는 exit 2)
{"reviewers": ["codex"], "lang": "ko"}`,
        },
      },
      {
        id: 'snapshot-isolation',
        heading: '스냅샷 격리, 256KiB 패킷, review import 검증 계약',
        paragraphs: [
          '단독 `review`는 `git cat-file --batch` O(1) 메모리 스트리밍으로 `HEAD` 스냅샷을 풀고 쓰기 권한(`chmod a-w`)을 제거하며, `base` 커밋의 `REVIEW.md`만 규칙으로 읽습니다. `review import`는 외부 `clean-review/round/v1` 라운드 디렉터리를 바이너리가 직접 검사한 뒤에만 공식 리뷰 리포트를 작성합니다.',
        ],
        bullets: [
          '**스냅샷 격리와 `GIT_DIR=/dev/null`**: 심볼릭 링크는 대상 경로 문자열을 담은 일반 파일로 풀어 스냅샷 밖 파일 노출을 막고, `GIT_DIR=/dev/null`과 `--no-ext-diff --no-textconv`로 저장소 설정 실행을 차단합니다.',
          '**256KiB 패킷 상한과 10분 제한**: 패킷이 `256KiB`를 넘으면 모델을 호출하지 않고 `exit 2`로 상위 5개 큰 파일을 알립니다. 리뷰어별 프로세스 그룹을 분리해 종료 시 정리하며 원본 저장소가 바뀌면 `exit 4`로 폐기합니다.',
          '**`review import` 체인 검증**: 첫 라운드의 `base`부터 마지막 라운드의 `head`(또는 `HEAD^{tree}`)까지 `impl` → `delta` 커밋 체인이 끊기지 않았는지, 모든 리뷰어가 완료(`ok`) 또는 `waived`인지, 라운드별 모든 지적(`findings.json` + `ledger.jsonl`)이 유효하게 처리(`fix` 조상 커밋 확인·`reject` 근거·`defer` 대상/인용·순환 없는 `duplicate`)됐는지 검사합니다.',
          '**보류·기각 지적 노출과 경로 정제**: 검증에 하나라도 실패하면 리포트를 쓰지 않고 `exit 1`을 반환하며, 통과 시 `reject`·`defer` 지적은 `HEAD`에 실존하는 저장소 경로(`git cat-file -t`)와 구조화 식별자로만 노출해 로컬 경로 유출 없이 사람의 검수 범위를 좁힙니다.',
        ],
        table: {
          headers: ['review / import exit', '의미'],
          rows: [
            ['`0`', '단독 리뷰 1명 이상 성공, 또는 `review import` 전체 체인·지적 처리 검증 통과'],
            ['`1`', '`review import` 검증 실패 (체인 단절, 미완료 리뷰어, 미처리 지적 등; 리포트 미작성)'],
            ['`2`', '사용법·설정 오류, 패킷 `256KiB` 상한 초과, 또는 손상된 라운드 JSON'],
            ['`3`', 'Git 저장소 아님, `base == HEAD`, 또는 `HEAD`·기준 커밋 조회 불가'],
            ['`4`', '단독 리뷰 전원 실패, 원본 저장소 변경, 스냅샷·리포트 쓰기 실패, 또는 git 오류'],
          ],
        },
      },
    ],
  },
  {
    slug: 'hooks-and-limits',
    group: 'CLI 및 운영',
    title: '외부 관측 훅 · 설계 예산 · 알려진 한계',
    shortDesc: 'ASSAY_HARNESS_POST_VERIFY_HOOK Wide-Event JSON 스키마, v0.2.1 예산, Jaekit v1 비교, 알려진 한계입니다.',
    summary:
      '`assay-harness`는 저장소 안에 로그나 텔레메트리를 쌓지 않습니다. 실행 관측은 `post-verify` 훅의 Wide-Event JSON으로 저장소 밖 도구에 넘기며, 바이너리와 스킬은 `budget_test.go`가 강제하는 크기 예산을 지킵니다.',
    sections: [
      {
        id: 'post-verify-hook',
        heading: 'Post-Verify 외부 관측 훅 (Wide-Event JSON)',
        paragraphs: [
          '`ASSAY_HARNESS_POST_VERIFY_HOOK` 환경 변수에 절대 경로 실행 파일을 지정하면 `verify` 종료 시(플래그 사용법 오류 제외) 저장소 루트에서 인자 없이 실행하고 정렬된 단일 행 JSON을 `stdin`으로 넘깁니다. 5초 초과 시 프로세스 그룹 전체(`Setpgid`)를 정리하며, 훅 실패는 `verify` exit 코드에 영향을 주지 않습니다.',
        ],
        code: {
          caption: 'stdin Wide-Event JSON 페이로드 예시 (정렬 키, 단일 행, 하위 호환 확장)',
          body: `{"base":"9f8e7d6...","baseline":"parity_pass","brief":{"digest":"e3b0c44...","refs":6,"refs_ok":6,"unmentioned":0},"command":["go","test","./..."],"cwd":".","duration_ms":1820,"event":"verify","exit_code":0,"head":"a1b2c3d...","other":{"added":85,"deleted":12,"files":3},"result":"pass","review":"fresh","review_stats":{"deferred":0,"disputed":0,"duplicate":0,"fixed":2,"rejected":0,"rounds":2},"tests":{"added":26,"changed":1,"deleted":0,"new":1,"removed":7},"tree":"5e6f7a8...","version":"0.2.1"}`,
        },
        extraParagraphs: [
          'v0.2.1에서 `event`(`verify`·`brief`)와 `review_stats`(`rounds`·`fixed`·`rejected`·`deferred`·`duplicate`·`disputed`)가 추가되었으며, 기존 `version`, `cwd`, `command`, `baseline`, `brief.digest`와 하위 호환됩니다. `result`는 `pass`·`fail`·`usage`·`refused`·`changed`이고 `exit_code`는 검증 명령의 종료 코드(신호 종료 `-1`, 미실행 `null`)입니다. 시각은 훅 수신 측에서 붙입니다.',
        ],
        extraCode: {
          caption: '실행 가능한 jq JSONL 수집 훅 스크립트 (chmod +x 후 절대 경로 지정)',
          body: `#!/bin/sh
out="$HOME/.local/share/assay-harness"
mkdir -p "$out" && jq -c --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg repo "$PWD" \\
  '{ts: $ts, repo: $repo, verify: .}' >> "$out/verify.jsonl"`,
        },
      },
      {
        id: 'budgets-and-v1',
        heading: '크기 예산과 Jaekit v1 대비 변화',
        paragraphs: [
          '`assay-harness`는 Jaekit v1(`ha`, `spar`)을 대체하는 공용 검증 하네스입니다. 기능 추가 시 코드 비대화와 호스트 매니페스트 불일치를 막기 위해 `scripts/check.sh`의 `budget_test.go`가 줄 수, 외부 모듈 0개, 3개 호스트 버전 일치를 매번 검사합니다.',
        ],
        table: {
          headers: ['비교 항목', 'Jaekit v1', 'assay-harness (v0.2.1)'],
          rows: [
            ['**다스리는 대상**', '에이전트 절차 (목표 문서, 계획, 실행 예산, 수정 허용 경로)', '3단 대조 결과 (기준선 델타, 브리프, 독립 리뷰)'],
            ['**남는 문서**', '`SPEC`, `PLAN`, `REVIEW`, `PROGRESS`, 실행 기록', '비공개 브리프 1장 (`= 그대로 PR 본문`) + 기준선·리뷰 기록'],
            ['**리뷰 구조**', '단계·상한·게이트가 있는 Spar', '단독 `256KiB` 읽기 전용 리뷰 + `review import` 체인 검증'],
            [
              '**크기 상한**',
              '제품 Go 약 25,000줄, 명령 24개',
              '제품 Go `3,200줄` · 테스트 `3,200줄` · `AGENTS.md` `80줄` · 핵심 스킬 `80줄` · 선택 스킬 `50줄` · 명령 `5개` · 외부 모듈 `0개`',
            ],
          ],
        },
      },
      {
        id: 'known-limits',
        heading: 'v0.2.1 기준 알려진 한계',
        paragraphs: [
          '도구가 보장하지 않는 경계를 사실 줄 뒤에 숨기지 않고 명시합니다.',
        ],
        bullets: [
          '**서명 없는 로컬 리뷰 마커**: 사실 줄의 `리뷰 최신`은 로컬 리포트 파일에 대한 서명 없는 표시입니다(단 `review import`는 기록 전 전체 커밋 체인과 지적 처리를 검증합니다).',
          '**줄 실존만 대조**: 가리킨 줄 대조는 파일과 줄 범위가 `HEAD`에 존재하는지만 확인하며 의미적 타당성은 보지 않습니다.',
          '**기준선 실패 파서 범위**: Go, pytest, Jest/Vitest, Cargo, Gradle/JUnit, `node --test`를 인식하며, 미인식 러너의 양쪽 실패는 신규 회귀 0건으로 주장하지 않고 `unparsed_fail`로 표기합니다.',
          '**고정 테스트 분류 규칙**: 파일명과 폴더 규칙만 봅니다. Rust 인라인 `#[cfg(test)]`는 `other`로, `spec/` 아래 비테스트 파일은 테스트로 집계됩니다.',
          '**`setsid` 자손 프로세스와 원본 무변경 경계**: `setsid`로 새 세션에 분리된 자손 프로세스는 프로세스 그룹 종료에 걸리지 않을 수 있으며, Git 무시 파일이나 이미 수정된 미추적 파일의 추가 변경은 상태 비교에 잡히지 않습니다.',
        ],
      },
    ],
  },
];
