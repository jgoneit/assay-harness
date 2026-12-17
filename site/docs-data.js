/**
 * Structured Korean documentation chapters & Overview PR Workbench data
 * for assay-harness (v0.1.2).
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
        body: 'verify는 커밋되지 않은 변경이 있으면 실행을 거부합니다. 결과는 항상 HEAD(4c2e9a1)와 기준 커밋(b71d03f) 사이의 결정론적 diff에 고정됩니다.',
        check: '검수 포인트: PR의 마지막 커밋과 사실 줄의 HEAD SHA가 일치하는지 확인합니다.',
      },
      'facts-pass': {
        author: '바이너리 자동 기록',
        title: '셸 없는 명령 실행 통과와 소요 시간',
        body: '전달한 argv를 셸을 거치지 않고 그대로 실행하며 오직 exit 0만 통과로 인정합니다. 실행 뒤 HEAD나 작업 트리가 변했다면 exit 4로 거부합니다.',
        check: '검수 포인트: 통과 여부와 함께 실행 시간이 평소보다 비정상적으로 짧아지지 않았는지 봅니다.',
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
        title: '브리프 인용 줄(path:line) 실존 대조',
        body: '브리프 본문 백틱 안의 path:line 및 path:a-b 참조가 HEAD에 실제 존재하는지 기계적으로 확인합니다.',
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
        body: '현재 HEAD의 tree와 같은 base에 대해 한 명 이상 답한 review 리포트가 있으면 최신, 이전 코드나 다른 base 기준이면 낡음으로 표시합니다.',
        check: '검수 포인트: 돈·권한·상태 전이 같은 Track 2 변경이라면 반드시 리뷰 최신을 확인합니다.',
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
    meta: 'pull/149 · Adjust order cancellation fee · HEAD a1b2c3d (경고 4건 감지)',
    defaultKey: 'warn-shrink',
    items: {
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
        check: '검수 조치: 코드를 수정한 뒤 브리프 줄 번호를 고치지 않았으므로 참조 갱신과 verify 재실행을 요청합니다.',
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
        check: '검수 조치: Track 2 변경이므로 최신 커밋에서 assay-harness review 재실행을 요구합니다.',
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
        body: '코드를 위에서 아래로 읽더라도 (1) 테스트가 이 커밋에서 실제로 통과했는지, (2) 기존 테스트가 약해졌는지, (3) 만료 쿠폰 분기에 테스트가 닿았는지, (4) 에이전트가 혼자 정한 전제가 무엇인지는 diff에 드러나지 않습니다.',
        check: '비교 결론: 1분 브리프 모드로 전환하면 위 네 가지 답이 맨 위 한 화면에 분리되어 나타납니다.',
      },
    },
  },
};

export const INSTALL_COMMANDS = {
  go: {
    label: 'Go 1.26+',
    caption: 'Go 표준 라이브러리 단독 빌드 (외부 모듈 0개, macOS · Linux)',
    command: 'go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest',
  },
  release: {
    label: '릴리스 SHA256',
    caption: 'Go 없이 GitHub Releases에서 바이너리 검증 후 설치 (Linux는 sha256sum -c -)',
    command: `grep assay-harness_darwin_arm64 SHA256SUMS | shasum -a 256 -c -
chmod +x assay-harness_darwin_arm64
mv assay-harness_darwin_arm64 /usr/local/bin/assay-harness`,
  },
  claude: {
    label: 'Claude Code',
    caption: '핵심 스킬 + 선택 스킬 3종 통합 플러그인 설치',
    command: 'claude plugin install assay-harness --marketplace jgoneit/assay-harness',
  },
  codex: {
    label: 'Codex',
    caption: '마켓플레이스 등록 후 플러그인 추가',
    command: `codex plugin marketplace add jgoneit/assay-harness --ref main
codex plugin add assay-harness@assay-harness`,
  },
  agy: {
    label: 'agy',
    caption: 'Antigravity 플러그인 디렉터리 직접 설치',
    command: 'agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin',
  },
};

export const DOC_CHAPTERS = [
  {
    slug: 'quickstart',
    group: '시작하기',
    title: '설치와 첫 실행',
    shortDesc: '바이너리·호스트 플러그인 설치부터 첫 PR 본문 생성까지 5분 안에 시작합니다.',
    summary:
      '`assay-harness`는 Go 바이너리 하나와 스킬 묶음으로 이루어져 있습니다. macOS와 Linux(`arm64`, `amd64`)를 지원하며, 스킬을 설치하면 에이전트가 변경 마무리 단계에서 자동으로 `verify`와 브리프 작성을 진행합니다.',
    sections: [
      {
        id: 'install-binary',
        heading: '1. 바이너리 설치',
        paragraphs: [
          'Go `1.26` 이상이 설치되어 있다면 표준 라이브러리만으로 구성된 단일 바이너리를 바로 빌드해 설치할 수 있습니다. 외부 모듈 의존성은 **0개**입니다.',
        ],
        code: {
          caption: 'Go 1.26+ 설치',
          body: 'go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest',
        },
        extraParagraphs: [
          'Go 없이 사용하려면 GitHub Releases에서 내 시스템에 맞는 바이너리(`assay-harness_<os>_<arch>`)와 `SHA256SUMS`를 내려받아 체크섬을 검증한 뒤 `PATH`에 둡니다. Windows 네이티브 바이너리는 제공하지 않으며 WSL 동작은 별도 검증하지 않았습니다.',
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
          '사용하는 코딩 에이전트 호스트마다 플러그인을 설치합니다. 플러그인 하나에 핵심 스킬(`assay-harness`)과 선택 스킬 3종(`decision-table`, `brownfield`, `evidence`)이 모두 들어 있습니다.',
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
          '업데이트 시 바이너리는 같은 `go install ...@latest` 명령을 다시 실행하고, Claude Code는 `claude plugin marketplace update assay-harness` 후 `claude plugin update assay-harness@assay-harness`를 실행한 뒤 재시작합니다. `v0.1.0`에서 올라오는 경우 작업 트리에 있던 `.assay-harness/` 폴더와 `info/exclude` 항목은 지워도 됩니다.',
        ],
      },
      {
        id: 'private-storage',
        heading: '3. 비공개 저장 경로와 수동 첫 실행',
        paragraphs: [
          '브리프(`brief.md`), 리뷰 리포트(`reviews/<tree-12>.md`), 결정표 초안(`spec-<name>.md`)은 작업 트리가 아니라 Git 디렉터리 안(`git rev-parse --git-path assay-harness`)에 생성됩니다. 커밋에 섞일 일이 없고 `.gitignore` 규칙도 필요 없으며 linked worktree마다 분리됩니다.',
        ],
        code: {
          caption: '커밋부터 PR 생성까지 수동 실행 흐름',
          body: `git add -A && git commit -m "Restore coupons on full cancellation"
assay-harness verify -- pytest -q
$EDITOR "$(git rev-parse --git-path assay-harness/brief.md)"
assay-harness verify -- pytest -q
gh pr create --body-file "$(git rev-parse --git-path assay-harness/brief.md)"`,
        },
      },
    ],
  },
  {
    slug: 'brief',
    group: '핵심 개념',
    title: '브리프 규격과 1분 검수법',
    shortDesc: '바이너리가 쓰는 사실 줄과 에이전트가 채우는 5문항을 60초 안에 읽는 기준입니다.',
    summary:
      '브리프 한 장이 작업 중에는 세션 재개 문서이고 PR을 열 때는 그대로 본문이 됩니다. 맨 위의 사실 블록은 **바이너리만** 기록하며, 아래 다섯 제목은 에이전트가 짧은 3문장 이하로 채웁니다.',
    sections: [
      {
        id: 'facts-block',
        heading: '자동 확인 사실 줄 7개 항목',
        paragraphs: [
          '`verify`를 처음 돌리면 템플릿으로 브리프를 만들고, 이후 재실행할 때는 `<!-- assay-harness:facts -->`와 `<!-- /assay-harness:facts -->` 사이만 원자적으로 교체합니다. 같은 입력이면 항상 같은 바이트를 씁니다.',
        ],
        table: {
          headers: ['사실 줄 항목', '바이너리가 확인하는 내용'],
          rows: [
            ['`자동 확인 HEAD (변경 전 base)`', '검증 명령이 실행된 `HEAD` SHA와 diff 비교 기준 커밋'],
            ['`검증 통과 · 실패 N초`', '전달한 `argv`의 실제 종료 결과(`exit 0`만 통과)와 실행 시간'],
            ['`테스트 외 N파일 +x/-y`', '테스트 경로 규칙 바깥의 변경 파일 수와 증감 줄 수'],
            ['`테스트 추가 · 수정 · 삭제`', '새 테스트, 기존 테스트 수정, 삭제 집계. 지운 줄이 더 많으면 **줄어듦**과 파일명 노출'],
            ['`가리킨 줄 n/m 있음`', '브리프 백틱 안의 `path:line` 및 `path:a-b` 참조가 `HEAD`에 실존하는 비율'],
            ['`브리프에 없는 변경 파일 N`', '바뀐 테스트 외 파일 중 브리프가 한 번도 이름을 대지 않은 파일 수와 목록'],
            ['`리뷰 최신 · 낡음 · 없음`', '현재 `HEAD` tree와 같은 `base`로 한 명 이상 응답한 `review` 리포트 존재 여부'],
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
            ['**1**', '**맨 위 사실 줄**', '검증 통과, 테스트 수정·삭제 및 줄어듦 여부, 가리킨 줄 실존 비율, 미언급 파일 `0`, `Track 2`의 리뷰 최신 확인'],
            ['**2**', '**정해 주세요**', '사람이 반드시 답해야 하는 `[ASK]` 항목. 되돌리기 어려운 결정이 모여 있음'],
            ['**3**', '**가장 중요한 가정**', '출처가 사용자 확인·실행·데이터 대조·코드 추적·추측 중 무엇인지 확인. 추측이면 더 깊이 검토'],
            ['**4**', '**실제로 돌린 것**', '굵은 글씨로 드러난 삭제·제외·약화 테스트, 재실행 통과, 미도달 변경 코드, 같은 계열 리뷰 확인'],
            ['**5**', '**직접 볼 곳**', '최대 3곳의 `path:a-b` 구간. 시간이 있다면 이 위치만 열어 직접 확인'],
          ],
        },
      },
      {
        id: 'tokens-and-privacy',
        heading: '[ASK] · [AUTO] 토큰과 공개 PR 위생 규칙',
        paragraphs: [
          '접기 위 다섯 제목 아래에는 요구사항 ID나 수식을 넣지 않고 평이한 말로 3문장 이하만 씁니다. 파일 경로는 **직접 볼 곳** 아래에만 둡니다. 세부 근거는 지우지 않고 `<details><summary>자세한 근거</summary></details>` 안에 접습니다.',
        ],
        bullets: [
          '**[ASK]**: 저장 데이터, 권한, 마이그레이션, 공개 인터페이스처럼 되돌리기 어렵고 사람이 아직 확인하지 않은 결정, 또는 의도인지 버그인지 알 수 없는 기존 동작에 사용합니다. 없으면 없다고 적습니다.',
          '**[AUTO]**: 에이전트가 혼자 내린 결정을 접힌 근거 안에 `path:line`과 틀렸을 때 깨지는 영향과 함께 기록합니다.',
          '**경로 위생**: 브리프는 공개 PR 본문이 되므로 절대 경로, 홈 디렉터리, 사용자 이름이 본문이나 `verify`에 넘긴 명령에 들어가면 안 되며 저장소 루트 기준 상대 경로만 씁니다.',
          '**수치 복제 금지**: 사실 줄의 소요 시간이나 파일 개수를 본문에 복사해 적지 않습니다. `verify` 재실행 시 사실 줄만 바뀌어 복사본이 낡기 때문입니다.',
        ],
      },
    ],
  },
  {
    slug: 'skills',
    group: '핵심 개념',
    title: '핵심 스킬과 선택 스킬 3종',
    shortDesc: '일하는 절차는 자유롭게 두고 결과 증거와 사전 탐구 규율만 간결하게 고정합니다.',
    summary:
      '핵심 스킬(`70줄` 이하)은 선택 스킬(각 `40줄` 이하)을 강제 호출하거나 사용 여부를 검사하지 않습니다. 에이전트가 각 스킬의 설명을 보고 작업 성격에 맞을 때 스스로 선택해 적용합니다.',
    sections: [
      {
        id: 'skill-core',
        heading: 'assay-harness (핵심 스킬, 상한 70줄)',
        paragraphs: [
          '작업을 끝내거나 PR을 열 때 로드되어 `Track` 판정, 깨끗한 커밋에서의 `verify` 통과, 브리프 5문항 작성, `Track 2` 리뷰 및 지적 처리(`fix`·`reject`·`defer`) 보고, 최종 `verify` 재실행과 `gh pr create --body-file` 제출까지 결과 계약을 고정합니다.',
        ],
      },
      {
        id: 'skill-decision-table',
        heading: 'decision-table (선택 스킬, 상한 40줄)',
        paragraphs: [
          '바꾸는 규칙에 조건 조합이 여럿이거나 요청이 세부 동작을 다 말하지 않았을 때 사용합니다. 코드를 쓰기 전에 사람이 의도를 검수할 수 있는 조건-결과 표를 만들고, 각 행이 곧 테스트가 됩니다.',
        ],
        bullets: [
          '**5가지 누락 빈틈 점검**: (1) 개수와 소속, (2) 수명주기(생성·변경·종료), (3) 동시성, (4) 허용값과 유일성, (5) 실패 후 남는 상태를 표나 질문으로 끌어냅니다.',
          '**사람 결정만 일괄 질문**: 코드 실행이나 Git 이력으로 확인할 수 있는 내용은 묻지 않고, 사람이 결정해야 할 질문만 추천 답과 이유를 붙여 한 번에 묻습니다.',
          '**유지 위치 분리**: 단일 PR 범위는 브리프의 자세한 근거 접기에 두고, 여러 PR에 걸친 작업은 사전 확인 뒤 이슈 댓글 하나 또는 비공개 `spec-<name>.md`에 유지합니다. 도메인에 오래 남는 지식은 `docs/domain/<area>.md`에 10~20줄로 정리합니다.',
        ],
      },
      {
        id: 'skill-brownfield',
        heading: 'brownfield (선택 스킬, 상한 40줄)',
        paragraphs: [
          '테스트가 고정하지 않은 레거시 모듈, 공유 테이블, 암묵 계약이 많은 기존 코드를 바꿀 때 사용합니다. `Track 2` 변경이라면 찾아낸 소비자 목록을 `review`의 `--context` 파일로 함께 넘깁니다.',
        ],
        bullets: [
          '**숨은 소비자 추적**: 텍스트 검색에 잡히지 않는 API 응답 필드, DB 컬럼, 직렬화 바이트, 다른 언어 독자, 피처 플래그, 다단계 호출자까지 파악합니다.',
          '**바깥 경계 동작 고정**: API 응답·쿼리 결과·배치 출력 등 관측 가능한 경계에서 현재 동작을 `keep`, `change`, `unclear`로 나누고 `unclear` 항목은 도입 커밋과 PR 이력을 확인합니다.',
          '**실제 데이터 대조**: 접근 가능한 스키마·샘플 행·건수를 확인해 `null`, 레거시 코드, 중복, 단위 불일치를 드러냅니다.',
          '**관측 불가 영역 보호**: 확인하지 못한 부분은 솔직히 적고 seam PR, dry run, 피처 플래그, 단계적 롤아웃 같은 보호 장치를 밝힙니다. mock만 통과하는 테스트는 현재 동작의 증거로 인정하지 않습니다.',
        ],
      },
      {
        id: 'skill-evidence',
        heading: 'evidence (선택 스킬, 상한 40줄)',
        paragraphs: [
          '보고된 버그를 고치거나 동작을 유지하는 리팩터링을 할 때, 변경이 주장하는 바를 실제로 증명하는 전후 대조 증거를 남깁니다. 브리프의 **실제로 돌린 것**에는 한 문장으로 요약하고 명령과 실패 원문은 접힌 근거에 적습니다.',
        ],
        bullets: [
          '**버그 수정**: 보고된 실제 표면(같은 API, 화면, 명령)에서 수정 전 커밋 실패와 `HEAD` 통과를 재현하고, 단언 줄뿐 아니라 실제 오류나 잘못된 출력 원문을 인용합니다. 증거가 반증한 가설 코드나 추측성 코드는 제거합니다.',
          '**리팩터링**: 유지할 동작을 고정하는 특성화 테스트·출력 스냅샷·동일 입력 전후 비교를 리팩터링 전 커밋과 `HEAD` 양쪽에서 통과시킵니다. 타입 체크·린트·옮긴 코드에 닿지 않는 테스트만으로는 리팩터링 증거가 되지 않습니다.',
        ],
      },
    ],
  },
  {
    slug: 'verify',
    group: 'CLI 및 운영',
    title: 'assay-harness verify',
    shortDesc: '깨끗한 커밋 고정, 셸 없는 argv 실행, 저장소 변조 차단, 테스트 경로 분류 규칙입니다.',
    summary:
      '`assay-harness verify`는 프로젝트의 검증 명령을 단일 커밋에 고정해 실행하고, 실행 전후 저장소 무결성과 diff 통계를 브리프 사실 블록에 기록합니다.',
    sections: [
      {
        id: 'verify-syntax',
        heading: '명령 문법과 실행 계약',
        paragraphs: [
          '`--` 뒤의 인자를 셸 문자열로 해석하지 않고 OS exec `argv`로 그대로 실행합니다. 시간 제한은 없으며 `stdout`과 `stderr`는 터미널로 그대로 통과합니다.',
        ],
        code: {
          caption: 'verify 호출 문법',
          body: 'assay-harness verify [--base <ref>] -- <cmd> [args...]',
        },
        bullets: [
          '**깨끗한 커밋 강제**: `git status --porcelain=v1 -z --untracked-files=all`가 비어 있지 않으면 명령을 시작하지 않고 `exit 3`으로 거부합니다.',
          '**기준 커밋 우선순위**: `--base` 지정값 → `origin/HEAD`와의 merge-base → `main`과의 merge-base 순으로 해석하며 전체 SHA로 고정합니다.',
          '**실행 뒤 무변경 재확인**: 명령이 종료된 뒤 `HEAD`와 작업 트리를 다시 확인해 달라졌으면 통과를 취소하고 `exit 4`로 끝냅니다(변경된 파일은 되돌리지 않음).',
          '**마커 보호**: 기존 `brief.md`에 `<!-- assay-harness:facts -->` 닫는 마커 쌍이 없으면 파일을 수정하지 않고 `exit 2`로 중단합니다.',
        ],
      },
      {
        id: 'verify-exit-codes',
        heading: '종료 코드 계약 (0 ~ 4)',
        paragraphs: [
          '오직 `exit 0`만 통과이며 끝난 변경에는 통과한 `verify` 실행이 필요합니다. git 실행 실패나 신호 종료는 브리프 참조 대조 단계(없는 참조로 집계)를 제외하고 어느 단계에서든 `exit 4`를 반환합니다.',
        ],
        table: {
          headers: ['exit', '의미'],
          rows: [
            ['`0`', '**통과**: 깨끗한 커밋에서 명령이 `exit 0`으로 종료하고 실행 뒤 저장소 변화 없음'],
            ['`1`', '**실패**: 전달한 검증 명령이 0이 아닌 코드나 신호로 종료함 (사실 줄에는 검증 실패 기록)'],
            ['`2`', '**오류**: 사용법·브리프 오류(마커 누락 등) 또는 검증 명령 실행 불가'],
            ['`3`', '**거부**: 커밋하지 않은 변경 존재, `HEAD`나 기준 커밋 조회 불가, Git 저장소 아님'],
            ['`4`', '**변조·git 오류**: 실행 중 저장소 변경 감지, 또는 `HEAD`·`base` 조회 이후 git 실패'],
          ],
        },
      },
      {
        id: 'test-classification',
        heading: '테스트 파일 분류 및 참조 대조 규칙',
        paragraphs: [
          '검토 대상 변경이 스스로 테스트 분류를 바꾸지 못하도록 저장소별 `test_paths` 설정은 두지 않고 고정 규칙만 사용합니다. 분류 밖 파일은 제품 코드라고 단정하지 않고 `other`로 셉니다.',
        ],
        bullets: [
          '**파일명 패턴**: `*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`',
          '**경로 폴더 패턴**: `test/`, `tests/`, `__tests__/`, `spec/`, `testdata/` (예: `src/test/`) 아래 파일',
          '**경계 이동 집계**: 테스트 경계를 넘는 이름 변경(rename)은 옛 파일 삭제와 새 파일 추가로 각각 전체 줄 수를 셉니다. 테스트 내부 이동은 기존 테스트 변경으로 집계합니다.',
          '**참조 대조 범위**: 짝지어진 백틱 안의 공백 없는 `path:line` 또는 `path:a-b` 구간만 검사합니다. 미언급 변경 파일 여부는 백틱 구간이 경로 그대로이거나 `path:`로 시작하는지로 판정합니다.',
        ],
      },
    ],
  },
  {
    slug: 'review',
    group: 'CLI 및 운영',
    title: 'assay-harness review와 Track',
    shortDesc: 'Track 0·1·2 위험도 기준, 읽기 전용 HEAD 스냅샷 격리, 256KiB 패킷 계약입니다.',
    summary:
      '위험도가 높은 `Track 2` 변경은 다른 모델 계열의 독립 리뷰를 받습니다. `assay-harness review`는 커밋된 `HEAD`를 쓰기 권한 없는 임시 스냅샷으로 격리해 리뷰어 CLI에 넘깁니다.',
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
            ['`Track 1`', '기본 변경 (일반 기능, 단순 수정)', '통과한 `assay-harness verify`와 브리프'],
            [
              '`Track 2`',
              '돈(결제·가격·쿠폰), 권한, 상태 전이, 마이그레이션, 암묵 계약이 많은 기존 코드, `base` 커밋의 `AGENTS.md`·`REVIEW.md` 위험 영역',
              '`Track 1`에 더해 `assay-harness review` 독립 리뷰(되도록 다른 모델 계열; 같은 계열이면 브리프에 굵게 공개)',
            ],
          ],
        },
      },
      {
        id: 'review-syntax',
        heading: '명령 문법과 .assay-harness.json 설정',
        paragraphs: [
          '리뷰어는 `claude`와 `codex` 중에서 `--reviewer`(반복 가능)로 지정하거나 저장소 루트의 `.assay-harness.json`으로 정합니다. 기본 리뷰어는 없습니다.',
        ],
        code: {
          caption: 'review 호출 및 선택 설정 파일 (.assay-harness.json)',
          body: `# CLI 실행
assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...

# .assay-harness.json (허용 키는 reviewers 하나뿐; 모르는 키나 깨진 JSON은 exit 2)
{"reviewers": ["codex"]}`,
        },
      },
      {
        id: 'snapshot-isolation',
        heading: '읽기 전용 스냅샷 격리와 256KiB 패킷',
        paragraphs: [
          '모든 리뷰어에게 동일한 패킷(리뷰 지시, `base` 커밋의 `REVIEW.md`, 브리프, `--context` 파일, 바뀐 파일 목록, 테스트 diff, 나머지 diff)을 전달합니다. diff 안에서 고친 `REVIEW.md`는 그 리뷰에 적용되지 않습니다.',
        ],
        bullets: [
          '**256KiB 패킷 상한**: 패킷이 `256KiB`를 넘으면 모델을 호출하지 않고 `exit 2`로 끝냅니다. 큰 변경은 나누어야 합니다.',
          '**바이트 동일 스냅샷**: 커밋된 `HEAD`를 임시 폴더에 바이트 그대로 풀고 쓰기 권한(`chmod a-w`)을 제거합니다. 심볼릭 링크는 대상 경로 문자열을 담은 일반 파일로 풀어 스냅샷 바깥 경로 탈출을 막습니다.',
          '**읽기 전용 CLI 모드 및 타임아웃**: 리뷰어별 **10분 제한**으로 실행하며 Claude Code는 저장소 설정·hook·MCP를 끄는 안전 모드로 호출합니다.',
          '**원본 변조 시 폐기**: 리뷰 전후 원본 저장소의 `HEAD`와 작업 트리(추적 파일·미무시 새 파일)가 달라지면 리포트를 쓰지 않고 `exit 4`로 폐기합니다.',
          '**지적 형식과 리포트**: 각 지적은 깨지는 규칙, 재현 시나리오, `path:line`이 필요하며 스타일 지적은 제외합니다. 모든 답 끝에는 기각한 위험 최대 3개와 근거 `path:line`(`Ruled out`)이 붙으며, 결과는 `reviews/<tree 앞 12자>.md`에 평문 Markdown으로 저장됩니다.',
        ],
        table: {
          headers: ['review exit', '의미'],
          rows: [
            ['`0`', '리뷰어 한 명 이상 정상 응답 및 리포트 저장 완료'],
            ['`2`', '사용법·설정 오류 또는 패킷 `256KiB` 상한 초과'],
            ['`3`', 'Git 저장소 아님, 또는 `HEAD`나 기준 커밋 조회 불가'],
            ['`4`', '모든 리뷰어 실패, 실행 중 원본 저장소 변경, 스냅샷·리포트 쓰기 실패 또는 git 오류'],
          ],
        },
      },
    ],
  },
  {
    slug: 'hooks-and-limits',
    group: 'CLI 및 운영',
    title: '외부 관측 훅 · 설계 예산 · 알려진 한계',
    shortDesc: 'ASSAY_HARNESS_POST_VERIFY_HOOK JSON 스키마, 코드 크기 상한, Jaekit v1 비교, v0.1.2 한계입니다.',
    summary:
      '`assay-harness`는 자체 로그나 텔레메트리를 저장소에 남기지 않습니다. 실행 기록 수집이 필요하면 `post-verify` 훅으로 저장소 밖 도구에 넘기며, 바이너리와 스킬은 엄격한 크기 예산을 유지합니다.',
    sections: [
      {
        id: 'post-verify-hook',
        heading: 'Post-Verify 외부 관측 훅',
        paragraphs: [
          '`ASSAY_HARNESS_POST_VERIFY_HOOK` 환경 변수에 절대 경로 실행 파일을 지정하면 `verify` 종료 시(자기 플래그 사용법 오류 제외) 저장소 루트에서 인자 없이 실행하며 정렬된 단일 행 JSON을 `stdin`으로 전달합니다. 상대 경로는 실행하지 않으며 **5초 초과** 시 훅 프로세스를 종료합니다. 훅의 실패나 시간 초과는 `verify` exit 코드에 영향을 주지 않습니다.',
        ],
        code: {
          caption: 'stdin JSON 페이로드 예시와 jq JSONL 수집 스크립트',
          body: `# stdin payload (sorted keys, single line):
# {"base":"9f8e7d6...","brief":{"refs":6,"refs_ok":6,"unmentioned":1},"duration_ms":1820,"exit_code":0,"head":"a1b2c3d...","other":{"added":85,"deleted":12,"files":3},"result":"pass","review":"none","tests":{"added":26,"changed":1,"deleted":0,"new":1,"removed":7},"tree":"5e6f7a8..."}

#!/bin/sh
out="$HOME/.local/share/assay-harness"
mkdir -p "$out" && jq -c --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg repo "$PWD" \\
  '{ts: $ts, repo: $repo, verify: .}' >> "$out/verify.jsonl"`,
        },
        extraParagraphs: [
          '`result`는 verify 종료 상태(`pass`, `fail`, `usage`, `refused`, `changed`)이며 `exit_code`는 검증 명령의 종료 코드(신호 종료 `-1`, 미실행 `null`), `review`는 `fresh`·`stale`·`none`입니다. 경로·명령·출력·브리프 본문·시각은 포함하지 않으므로 시각과 저장소 경로는 훅이 붙입니다.',
        ],
      },
      {
        id: 'budgets-and-v1',
        heading: '크기 예산과 Jaekit v1 대비 변화',
        paragraphs: [
          '`assay-harness`는 Jaekit v1(`ha`, `spar`)의 후속(v2)입니다. 기능을 추가하려면 먼저 지울 것을 고르는 크기 상한을 `go test` 안의 `budget_test.go`로 강제합니다.',
        ],
        table: {
          headers: ['비교 항목', 'Jaekit v1', 'assay-harness (v0.1.2)'],
          rows: [
            ['**다스리는 대상**', '에이전트 절차 (목표 문서, 계획, 실행 예산, 수정 허용 경로)', '끝난 결과 (사실 줄, 브리프, 위험도별 리뷰)'],
            ['**남는 문서**', '`SPEC`, `PLAN`, `REVIEW`, `PROGRESS`, 실행 기록', '비공개 브리프 1장 (`= 그대로 PR 본문`)'],
            ['**리뷰 구조**', '단계·상한·게이트가 있는 Spar', '`256KiB` 단일 패킷과 평문 리포트'],
            [
              '**크기 상한**',
              '제품 Go 약 25,000줄, 명령 24개',
              '제품 Go `1,200줄` · 테스트 `1,500줄` · `AGENTS.md` `80줄` · 핵심 스킬 `70줄` · 선택 스킬 `40줄` · 외부 모듈 `0개`',
            ],
          ],
        },
      },
      {
        id: 'known-limits',
        heading: 'v0.1.2 기준 알려진 한계',
        paragraphs: [
          '도구가 보장하지 않는 경계를 사실 줄 뒤에 숨기지 않고 명시합니다.',
        ],
        bullets: [
          '**서명 없는 리뷰 마커**: 리뷰 최신 표시는 서명 없는 마커입니다. 리포트 파일을 손으로 작성해 위조하는 행위는 막지 못합니다.',
          '**줄 실존만 대조**: 가리킨 줄 대조는 해당 파일과 줄 범위가 `HEAD`에 존재하는지만 확인하며, 범위가 올바른 맥락을 가리키는지는 판정하지 않습니다.',
          '**고정 테스트 분류 규칙**: 파일명과 폴더 규칙만 봅니다. Rust 인라인 `#[cfg(test)]`는 `other`로, `spec/` 아래 비테스트 파일은 테스트로 집계됩니다.',
          '**원본 무변경 경계**: Git이 무시하는 파일의 변화나 이미 수정·미추적 상태였던 파일의 추가 변경을 감지하지 못하며, `setsid`로 새 세션에 분리된 리뷰어 자손 프로세스는 종료되지 않을 수 있습니다.',
          '**훅 자손 프로세스**: `post-verify` 훅의 5초 타임아웃은 훅 프로그램 본체만 종료하며 그 자식이 띄운 백그라운드 프로세스는 남을 수 있습니다.',
          '**스냅샷 내 설정 파일**: 리뷰어는 `HEAD` 스냅샷에서 일하므로 변경이 수정한 `REVIEW.md`·`AGENTS.md`도 스냅샷에 존재합니다. 리뷰 지시는 이를 검토 대상으로 다루도록 안내하며, `claude`는 `--safe-mode`로 `CLAUDE.md`를 끕니다(`codex`의 `AGENTS.md` 로드 여부는 미확인).',
          '**고정 한국어 템플릿**: 사실 블록과 브리프 템플릿 제목(접은 요약 포함)은 현재 한국어로 고정되어 있으며 에이전트는 답 본문을 사용자의 언어로 작성합니다.',
        ],
      },
    ],
  },
];
