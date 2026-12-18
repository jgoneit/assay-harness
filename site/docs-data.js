/**
 * Structured Korean documentation chapters & Overview PR Workbench data
 * for assay-harness (zero-code Markdown skills).
 *
 * Strictly zero em-dashes (U+2014) or en-dashes (U+2013) in all strings.
 */

export const PR_WORKBENCH = {
  clean: {
    meta: 'pull/142 · Restore coupons on full cancellation · HEAD 4c2e9a1',
    defaultKey: 'facts-commit',
    items: {
      'facts-commit': {
        author: 'Git · 검증 실행 근거',
        title: '커밋 고정 확인 (HEAD · base)',
        body: 'git status가 비어 있는 깨끗한 커밋에서 프로젝트 자체 테스트 명령을 실행합니다. 요약 줄은 항상 HEAD(4c2e9a1)와 기준 커밋(b71d03f) 사이의 실제 diff에 고정됩니다.',
        check: '검수 포인트: PR의 마지막 커밋과 요약 줄의 HEAD SHA가 일치하는지 확인합니다.',
      },
      'facts-pass': {
        author: 'Git · 검증 실행 근거',
        title: '실행 명령과 통과 여부 전면 노출',
        body: '실제로 돌린 프로젝트 검증 명령(pytest -q)과 통과 여부를 접기 안으로 숨기지 않고 첫 줄에 바로 드러냅니다. 실행 뒤 git status가 깨끗하게 유지된 경우만 통과로 적습니다.',
        check: '검수 포인트: 원하는 테스트 스위트가 올바른 디렉터리에서 통과했는지 즉시 확인합니다.',
      },
      'facts-baseline': {
        author: 'Git · 검증 실행 근거',
        title: '기준선 대조 (기존 오류와 신규 회귀 분리)',
        body: '기존 실패가 있는 브라운필드 저장소에서는 수정 전 base 커밋(또는 임시 git worktree)에서 검증 명령을 먼저 돌려 기존 실패 목록과 신규 회귀를 분리합니다.',
        check: '검수 포인트: 원래 깨져 있던 테스트와 이번 변경으로 새로 깨진 테스트가 명확히 구분되는지 확인합니다.',
      },
      'facts-files': {
        author: 'Git · 검증 실행 근거',
        title: '변경 파일 규모 (+A/-D)',
        body: 'git diff --shortstat 기준으로 base 커밋 대비 변경된 전체 파일 수와 증감 줄 수를 맨 위 요약 줄에 적습니다. 전체 파일 목록은 접힌 자세한 근거에 빠짐없이 남깁니다.',
        check: '검수 포인트: 요청한 범위 밖의 파일이 섞여 있지 않은지 변경 파일 수와 접힌 목록으로 확인합니다.',
      },
      'facts-track': {
        author: '에이전트 위험도 분류',
        title: 'Track 2 위험도 분류 명시',
        body: '돈·인증·보안·스키마·마이그레이션·다중 파일 리팩터링 등 고위험 변경은 Track 2로 분류해 요약 줄에 표시합니다.',
        check: '검수 포인트: 고위험 변경이 Track 1로 낮춰져 서브에이전트 리뷰가 빠지지 않았는지 확인합니다.',
      },
      'facts-review': {
        author: 'Track 2 서브에이전트 리뷰',
        title: '읽기 전용 네이티브 서브에이전트 리뷰 상태',
        body: 'Track 2 변경에서는 구현 서사를 배제한 네이티브 읽기 전용 서브에이전트에게 git diff와 규칙만 넘겨 단발 리뷰를 받고 수정·보류 건수를 요약 줄에 적습니다.',
        check: '검수 포인트: 최신 커밋 기준 리뷰인지와 보류(defer)·기각(reject) 건수가 0인지 확인합니다.',
      },
      'sec-changed': {
        author: '에이전트 판단 (접기 위)',
        title: '무엇이 바뀌었나',
        body: '호출자나 사용자가 체감하는 동작 변화를 유지되는 기존 계약, 구체적인 효과와 함께 짧은 3문장 이내로 요약합니다.',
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
        body: '실행한 검사와 결과 외에, 삭제·제외·약화한 테스트, 수정 없이 재실행해 통과한 검사, 테스트가 닿지 않은 변경 코드, 미수행·동일 계열 리뷰를 굵게 표시합니다.',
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
        check: '검수 포인트: 요약 줄 다음으로 가장 먼저 읽고 답해야 하는 항목입니다.',
      },
    },
  },
  warning: {
    meta: 'pull/149 · Adjust order cancellation fee · HEAD a1b2c3d (경고 5건 감지)',
    defaultKey: 'warn-delta',
    items: {
      'warn-delta': {
        author: '검수 경고 신호',
        title: '기준선 대비 신규 실패 1건 발생 (기존 실패 2건 유지)',
        body: 'base 기준선에는 원래 실패하던 테스트 2건이 있었지만, 이번 커밋에서 새 테스트 실패 1건이 추가되었습니다. base 대조 덕분에 기존 잡음과 신규 회귀가 즉시 갈립니다.',
        check: '검수 조치: 새로 깨진 테스트를 고친 뒤 깨끗한 커밋에서 다시 검증해야 합니다.',
      },
      'warn-ran': {
        author: '검수 경고 신호',
        title: '굵은 글씨 고지 (테스트 약화 · 미도달 변경 코드)',
        body: '기존 테스트를 삭제·제외·약화했거나 변경된 분기에 어떤 테스트도 닿지 않았다면 실제로 돌린 것 항목에 굵게 드러내야 합니다.',
        check: '검수 조치: 실패하는 기존 테스트를 지워 통과시켰는지, 미도달 분기에 추가 테스트가 필요한지 판단합니다.',
      },
      'warn-assumption': {
        author: '검수 경고 신호',
        title: '가장 중요한 가정의 출처가 추측임',
        body: '변경의 성패를 가르는 핵심 전제가 사용자 확인이나 실행 근거가 아닌 추측으로 남아 있습니다.',
        check: '검수 조치: 머지 전에 도메인 담당자나 실제 데이터로 해당 가정을 확정합니다.',
      },
      'warn-ask': {
        author: '검수 경고 신호',
        title: '[ASK] 되돌리기 어려운 결정이 사람 답을 기다림',
        body: '저장 데이터, 권한, 마이그레이션, 모호한 레거시 규칙처럼 에이전트가 임의로 정할 수 없는 사안이 [ASK]로 올라와 있습니다.',
        check: '검수 조치: 정해 주세요 항목의 질문에 답한 뒤 필요한 코드를 반영합니다.',
      },
      'warn-review': {
        author: '검수 경고 신호',
        title: 'Track 2 리뷰 미수행 또는 보류(defer) 건수 존재',
        body: '고위험 변경(Track 2)인데 읽기 전용 네이티브 서브에이전트 리뷰가 생략되었거나 해결되지 않은 보류 항목이 남아 있습니다.',
        check: '검수 조치: 최신 커밋 diff로 읽기 전용 서브에이전트 리뷰를 실행하고 보류 건의 수용 여부를 결정합니다.',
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
  claude: {
    label: 'Claude Code',
    caption: 'Claude Code · 마켓플레이스 등록 및 5종 스킬 플러그인 설치',
    command: `/plugin marketplace add jgoneit/assay-harness
/plugin install assay-harness@assay-harness`,
  },
  codex: {
    label: 'Codex',
    caption: 'Codex · Git 마켓플레이스 등록 및 5종 스킬 플러그인 설치',
    command: `codex plugin marketplace add jgoneit/assay-harness --ref main
codex plugin add assay-harness@assay-harness`,
  },
  agy: {
    label: 'agy',
    caption: 'Antigravity (agy) · 로컬 동기화 스크립트 실행 및 매니페스트 검증',
    command: `git clone https://github.com/jgoneit/assay-harness.git ~/plugins/assay-harness
~/plugins/assay-harness/scripts/sync-local.sh
agy plugin validate --strict ~/.gemini/config/plugins/assay-harness`,
  },
  local: {
    label: '로컬 동기화',
    caption: '업데이트 · Claude Code / Codex / agy 최신 스킬 동기화',
    command: `claude plugin marketplace update assay-harness && claude plugin update assay-harness@assay-harness
codex plugin marketplace upgrade assay-harness
git -C ~/plugins/assay-harness pull --ff-only && ~/plugins/assay-harness/scripts/sync-local.sh`,
  },
};

export const DOC_CHAPTERS = [
  {
    slug: 'quickstart',
    group: '시작하기',
    title: '설치와 첫 실행',
    shortDesc: '바이너리 없이 호스트 플러그인만 설치하고 60초 브리프로 첫 PR을 여는 방법입니다.',
    summary:
      '`assay-harness`는 Claude Code, Codex, agy에서 바로 쓸 수 있는 **코드 0줄 순수 마크다운 스킬 플러그인**입니다. 바이너리나 Stop 훅 없이 [플러그인 스킬 소스](https://github.com/jgoneit/assay-harness/tree/main/plugin/skills) 5종만으로 사람의 PR 검수와 검증 시간을 60초로 줄입니다.',
    sections: [
      {
        id: 'install-plugins',
        heading: '1. 에이전트 호스트 스킬 플러그인 설치',
        paragraphs: [
          '사용 중인 코딩 에이전트 호스트에 [GitHub 저장소](https://github.com/jgoneit/assay-harness) 플러그인을 추가합니다. 플러그인 하나에 핵심 스킬(`assay-harness`)과 선택 스킬 4종(`frame`, `brownfield`, `decision-table`, `evidence`)이 모두 들어 있으며 총 150줄 미만입니다.',
        ],
        table: {
          headers: ['호스트', '설치 명령'],
          rows: [
            ['**Claude Code**', '`/plugin marketplace add jgoneit/assay-harness` 후 `/plugin install assay-harness@assay-harness`'],
            [
              '**Codex**',
              '`codex plugin marketplace add jgoneit/assay-harness --ref main && codex plugin add assay-harness@assay-harness`',
            ],
            [
              '**agy**',
              '`git clone https://github.com/jgoneit/assay-harness.git ~/plugins/assay-harness && ~/plugins/assay-harness/scripts/sync-local.sh`',
            ],
          ],
        },
        extraParagraphs: [
          '바이너리 설치나 환경변수 훅 설정이 필요 없어 Java/Spring, TypeScript, Python, Go, Rust 어느 프로젝트에서도 런타임 충돌 없이 즉시 동작합니다.',
        ],
      },
      {
        id: 'private-storage',
        heading: '2. 비공개 브리프 경로와 3단 검증 첫 실행',
        paragraphs: [
          '브리프(`brief.md`)와 탐색 메모(`recon.md`)는 작업 트리가 아니라 `$(git rev-parse --path-format=absolute --git-path assay-harness)` 아래에 둡니다. 커밋에 섞이지 않고 linked worktree마다 자동으로 격리됩니다.',
        ],
        code: {
          caption: '기준선 대조, 깨끗한 커밋 검증, 브리프 작성, PR 생성까지',
          body: `# 1. 선택(브라운필드·기존 실패 스위트): 임시 worktree로 base 커밋 기준 출력 확인
git worktree add --detach /tmp/base-check origin/main
(cd /tmp/base-check && pytest -q); git worktree remove /tmp/base-check

# 2. 브랜치에 깨끗하게 커밋 후 프로젝트 자체 검증 실행
git switch -c feat/coupon-restore
git add -A && git commit -m "Restore coupons on full cancellation"
pytest -q && git status --short

# 3. 비공개 경로에 1페이지 브리프 작성 후 그대로 PR 본문으로 제출
mkdir -p "$(git rev-parse --path-format=absolute --git-path assay-harness)"
gh pr create --body-file "$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md"`,
        },
      },
    ],
  },
  {
    slug: 'brief',
    group: '시작하기',
    title: '브리프 규격과 1분 검수법',
    shortDesc: '검증 요약 1줄과 접기 위 5개 질문으로 60초 안에 머지 신뢰를 판단합니다.',
    summary:
      '브리프 한 장이 작업 중 인계 문서이자 그대로 PR 본문이 됩니다. 맨 위 1줄 요약과 접기 위 5개 항목(각 3문장 이하)만 읽고 60초 안에 판단하며, 상세 근거는 `<details>` 안에 접어 둡니다.',
    sections: [
      {
        id: 'brief-reading-order',
        heading: '1. 60초 검수 순서',
        paragraphs: [
          '모든 diff를 처음부터 끝까지 읽는 대신 아래 순서로 5가지를 먼저 확인합니다.',
        ],
        table: {
          headers: ['순서', '항목', '확인할 내용'],
          rows: [
            ['1', '**맨 위 검증 요약 줄**', 'HEAD·base SHA, 실제 실행한 검증 명령·통과 여부·기준선 대조, 변경 파일 수, Track, 리뷰 상태'],
            ['2', '**정해 주세요 (`[ASK]`)**', '데이터·권한·마이그레이션·공개 API처럼 되돌리기 어려운 결정이나 모호한 기존 동작'],
            ['3', '**가장 중요한 가정**', '틀리면 변경이 깨지는 전제와 출처(사용자 확인 · 돌려 봄 · 실제 데이터 · 코드 추적 · 추측)'],
            ['4', '**실제로 돌린 것**', '삭제·제외·약화한 테스트, 재시도 통과, 미도달 변경 코드, 기존 실패, 미수행 리뷰의 **굵은 표시**'],
            ['5', '**직접 볼 곳**', '`HEAD` 기준으로 확인한 핵심 `path:a-b` 최대 3곳과 각 위험'],
          ],
        },
      },
      {
        id: 'brief-hygiene',
        heading: '2. 접은 근거와 공개 위생 규칙',
        paragraphs: [
          'Track 사유, `[AUTO]` 자체 판단(`path:line` 및 영향 범위), 호출자 계약·분기 원장, 테스트 시나리오, Mock 경계, 변경 파일 전체 목록, Track 2 리뷰 처리(`fix`/`reject`/`defer`)는 `<details><summary>자세한 근거</summary>` 안에 넣습니다.',
          '브리프는 그대로 PR 본문이 되므로 절대 경로, 홈 디렉터리 경로, 사용자 이름, 비공개 계획 인용을 절대 넣지 않습니다.',
        ],
      },
    ],
  },
  {
    slug: 'skills',
    group: '핵심 워크플로',
    title: '핵심 스킬과 선택 스킬 4종',
    shortDesc: '총 150줄 미만 5개 스킬이 SDD 사전 구조 틀 잡기부터 브라운필드 계약과 60초 브리프까지 연결합니다.',
    summary:
      '에이전트의 코딩 순서를 묶지 않고, SDD 사전 구조 틀 잡기, 명세·계약 고정, 끝난 결과의 기준만 5개의 짧은 스킬로 나눕니다. 선택 스킬 4종은 필요할 때만 로드되어 평소 컨텍스트 비용이 거의 들지 않습니다.',
    sections: [
      {
        id: 'skills-roster',
        heading: '1. 5개 스킬과 줄 예산',
        paragraphs: [
          '모든 스킬은 `scripts/check.sh`가 줄 상한을 검사해 컨텍스트 비대화를 원천 차단합니다.',
        ],
        table: {
          headers: ['스킬', '예산 상한', '역할'],
          rows: [
            ['`assay-harness` (핵심)', '80줄', '오너십·클린 아키텍처 원칙, Track 0/1/2, 3단 흐름, 60초 브리프 규격'],
            ['`frame`', '35줄', '현행 흐름·커밋 이력 파악, 구조 대안 2~3개 비교, SDD 미결 의사결정 일괄 합의'],
            ['`brownfield`', '50줄', '호출자 입력 계약표, 분기 1:1 원장, 도달 가능 UI 흐름, 클린 경계·단일 진실 원천, 결정론적 린터 래칫'],
            ['`decision-table`', '50줄', '다중 조건 결정표, 자주 빠지는 5가지 빈틈, 추천 답과 함께 한 번에 묻는 질문'],
            ['`evidence`', '50줄', '신고된 표면에서의 base 실패 → HEAD 통과 전후 재현 및 리팩터링 바깥 경계 동치 증거'],
          ],
        },
      },
      {
        id: 'frame-highlights',
        heading: '2. 사전 구조 틀 잡기와 SDD 의사결정 정렬 (frame)',
        paragraphs: [
          '방향이 틀어진 채 400줄을 먼저 작성하거나 레거시 함수에 임시 분기를 덧붙이는 일을 막기 위해 명세·코딩 전 3단 틀 잡기를 수행합니다.',
        ],
        bullets: [
          '**현행 실행 흐름과 커밋 이력 파악**: 진입점부터 상태·IO 경계까지 흐름을 짚고, 의아한 레거시 분기는 죽은 코드로 단정하기 전에 `git log -S`/`blame`으로 도입 의도부터 확인합니다.',
          '**구조 대안 2~3개 비교**: 첫 번째 떠오른 패치에 잠기지 않고 경계·데이터 모양·호출자 파급·삭제 가능 코드·외부 검증 표면이 다른 대안 2~3개를 짧게 대조해 추천안과 뒤집히는 가정을 밝힙니다.',
          '**사람 결정 사항 일괄 합의**: 코드나 Git 히스토리로 답할 수 있는 내용은 스스로 해결하고, 사람만 결정할 수 있는 비즈니스·API·범위 분기만 추천 답안과 함께 한 번에 합의해 `decision-table`·`brownfield`·`assay-harness` 브리프로 연결합니다.',
        ],
      },
      {
        id: 'brownfield-highlights',
        heading: '3. 브라운필드와 클린 아키텍처 기본 원칙',
        paragraphs: [
          '증상을 덮는 임시 분기나 호출자 우회 플래그를 덧붙이는 대신 원인부 경계를 고치는 5가지 실전 규율을 담고 있습니다.',
        ],
        bullets: [
          '**호출자 입력 계약표**: SQL 인젝션 하드닝이나 API 리팩터링 전 컨트롤러·매퍼·배치·UI 호출자를 전수 추적해 유지할 정상 입력과 차단할 비정상 입력을 동시에 고정합니다.',
          '**레거시 분기 1:1 원장**: 마이그레이션 시 기존 코드의 분기·기본값·부작용을 `KEEP`, `CHANGE`, `UNCLEAR -> [ASK]`로 빠짐없이 매핑하고 모호한 규칙은 도입 커밋과 실제 데이터부터 확인합니다.',
          '**도달 가능한 UI 시나리오와 전후 스냅샷**: 라우트·권한·상태 전이로 실제 사용자가 도달할 수 있는 흐름만 추려 수정 전후 관측 결과와 base 대비 오류 델타를 남깁니다.',
          '**결정론적 린터 래칫**: MyBatis `${}` 금지나 금지 경계 호출처럼 다시 깨질 수 있는 규칙은 문서가 아니라 프로젝트의 정적 린트·테스트 명령에 고정합니다.',
          '**클린 경계와 단일 진실 원천**: 얽힌 레거시 코드에 증상 덮기식 임시 분기나 플래그를 덧붙이지 않고, 순수 도메인 규칙을 SQL·HTTP·UI 어댑터에서 분리하는 최소 경계를 뽑고 중복 검증 경로를 하나로 통합합니다.',
        ],
      },
    ],
  },
  {
    slug: 'verify',
    group: '핵심 워크플로',
    title: '기준선 대조 · 클린 커밋 검증',
    shortDesc: 'worktree 기준선 비교와 깨끗한 커밋 검증, 프로젝트 린터 래칫 구성을 안내합니다.',
    summary:
      '별도 바이너리 없이 Git과 프로젝트 자체 검증 명령만으로 깨끗한 커밋 검증과 브라운필드 기준선 대조를 수행합니다.',
    sections: [
      {
        id: 'clean-commit-verify',
        heading: '1. worktree 기준선과 깨끗한 커밋 검증',
        paragraphs: [
          '이미 실패 중인 테스트가 있는 저장소에서는 수정 전 base 커밋(또는 `git worktree add --detach`)에서 검증 명령을 먼저 실행해 기존 실패 식별자를 기록합니다. 구현 후에는 커밋을 마쳐 `git status --short`가 비어 있는 상태에서 동일한 검증 명령을 실행하고, 실행 뒤에도 작업 트리가 변조되지 않았는지 확인합니다.',
        ],
        table: {
          headers: ['상황', '대조 방법', '브리프 표기'],
          rows: [
            ['깨끗한 저장소', '커밋된 `HEAD`에서 프로젝트 검증 명령 `exit 0` 확인', '`검증 통과`'],
            ['기존 실패가 있는 브라운필드', 'base `worktree` 실패 목록과 `HEAD` 실패 목록을 대조', '`기준선 기존 실패 N건 유지 · 신규 실패 0`'],
            ['버그 수정 전후 재현', 'base에서 재현 실패 출력 인용 후 `HEAD`에서 통과 확인', '`기준선 실패 해결` + 인용 출력'],
          ],
        },
      },
      {
        id: 'ratchet-script',
        heading: '2. 프로젝트 단일 검증 진입점과 린터 래칫',
        paragraphs: [
          '반복되는 결함 유형(예: 금지된 문자열 보간이나 아키텍처 경계 역류)은 프롬프트 잔소리가 아니라 저장소의 단일 검증 스크립트(`scripts/check.sh`)에 결정론적 검사로 올려 재발을 막습니다.',
        ],
        code: {
          caption: '프로젝트 루트 scripts/check.sh 예시 (단일 진입점 + fail-closed 정적 래칫)',
          body: `#!/bin/sh
set -eu
# 1. 재발 방지 정적 래칫 (예: 금지 패턴 차단, 매치 0 또는 오류 2 모두 실패)
rc=0
grep -rn '\${' src/mapper/ || rc=$?
[ "$rc" -eq 1 ]
# 2. 프로젝트 테스트 스위트 실행
pytest -q`,
        },
      },
    ],
  },
  {
    slug: 'review',
    group: '핵심 워크플로',
    title: 'Track 0·1·2 · 네이티브 서브에이전트 리뷰',
    shortDesc: '위험도별 Track 기준과 구현 서사를 배제한 단발 읽기 전용 서브에이전트 리뷰 방법입니다.',
    summary:
      '다중 라운드 상태머신이나 외부 리뷰 게이트의 지연 대신, Track 2 고위험 변경에만 호스트 네이티브 읽기 전용 서브에이전트를 1회 호출해 클린 컨텍스트로 결함을 점검합니다.',
    sections: [
      {
        id: 'track-matrix',
        heading: '1. Track 0 · 1 · 2 선택 기준',
        paragraphs: [
          '모호할 때는 한 단계 높은 Track을 고릅니다. Track은 에이전트가 변경 위험도에 따라 판단하며, 어떤 경우에도 AI 리뷰 자체가 머지를 막는 게이트가 되지는 않습니다.',
        ],
        table: {
          headers: ['Track', '대상', '필수 마감 증거'],
          rows: [
            ['**Track 0**', '오타·주석·포맷 등 동작 변화 없는 사소한 수정', '스킬 생략'],
            ['**Track 1**', '일반 기능·버그 수정·리팩터링', '깨끗한 커밋 검증 + 1페이지 브리프'],
            ['**Track 2**', '돈·권한·보안/SQL·상태 전이·마이그레이션·암묵 계약 브라운필드·위험 경로', 'Track 1 + 읽기 전용 네이티브 서브에이전트 단발 리뷰 1회'],
          ],
        },
      },
      {
        id: 'subagent-review',
        heading: '2. 클린 컨텍스트 읽기 전용 서브에이전트 리뷰 규약',
        paragraphs: [
          '리뷰 서브에이전트(`agy`의 `invoke_subagent`, Claude Code의 `Agent`, Codex 서브에이전트)를 띄울 때는 구현자의 설명이나 브리프 정당화 문구를 넘기지 않고, 오직 `git diff <base>..HEAD`와 `AGENTS.md`/`REVIEW.md`, diff 밖 소비자 포인터만 전달합니다.',
        ],
        code: {
          caption: 'Track 2 읽기 전용 서브에이전트에 전달할 최소 프롬프트 구조',
          body: `Review git diff origin/main..HEAD strictly read-only against AGENTS.md and REVIEW.md.
Report ONLY real defects backed by:
1. Violated rule or invariant (including symptom-site band-aids, boundary leaks, duplicated invariants, contract breaks)
2. Concrete failure scenario (input/state/sequence -> wrong outcome)
3. Exact path:line evidence
Do not report style nits or speculative hardening.`,
        },
      },
    ],
  },
  {
    slug: 'hooks-and-limits',
    group: '운영과 한계',
    title: '무코드 설계 이유 · 줄 예산 · 한계',
    shortDesc: '바이너리와 강제 훅을 두지 않는 이유, 줄 예산, 알려진 한계와 v0.2.1 아카이브를 정리합니다.',
    summary:
      '이론상으로는 바이너리와 강한 훅으로 에이전트를 통제하는 편이 안전해 보이지만, 현실의 작업은 예외 투성이입니다. 결정론적 강제는 프로젝트 자체 CI에 맡기고, 공용 하네스는 불확실성을 정직하게 드러내는 가벼운 마크다운 스킬로 남깁니다.',
    sections: [
      {
        id: 'why-zero-code',
        heading: '1. 왜 바이너리와 강제 훅 없이 마크다운 스킬인가',
        paragraphs: [
          '최신 코딩 모델은 표준 도구(`read`, `edit`, `bash`, `git`, 네이티브 서브에이전트) 위에서 훈련되어 있습니다. 커스텀 바이너리와 Stop 훅을 빼고 순수 마크다운 스킬만 남긴 이유는 네 가지입니다.',
        ],
        bullets: [
          '**모델의 기본 도구 분포 활용**: 낯선 커스텀 CLI 대신 Git과 프로젝트 자체 테스트 러너를 직접 써 도구 호출 실수와 컨텍스트 낭비를 없앱니다.',
          '**호스트·샌드박스 마찰 0**: Claude Code, Codex(Seatbelt), agy, 원격 컨테이너 어디서나 PATH·권한·훅 스키마 충돌 없이 즉시 동작합니다.',
          '**형식적 게이트 우회 방지**: 강한 Stop 훅은 에이전트가 진짜 위험 대신 게이트 통과 조건만 맞추게 만듭니다. 대신 가정의 출처와 미도달 코드를 굵게 드러내 사람의 60초 판단을 돕습니다.',
          '**진실 원천은 프로젝트 테스트와 CI**: 반드시 막아야 하는 규칙은 공용 하네스 바이너리가 아니라 프로젝트 자체의 린터와 `scripts/check.sh`에 고정합니다.',
        ],
      },
      {
        id: 'design-budget',
        heading: '2. 설계 예산과 단일 검증 스크립트',
        paragraphs: [
          '`assay-harness` 저장소 자체는 `scripts/check.sh`로 코드 0줄과 스킬 줄 상한, 매니페스트 버전 일치를 자동 검증합니다.',
        ],
        table: {
          headers: ['항목', '상한 / 기준', '목적'],
          rows: [
            ['트래킹 Go 코드 (`*.go`, `go.mod`)', '**0개**', '하네스 유지보수 세금 및 런타임 충돌 원천 제거'],
            ['`AGENTS.md` · 핵심 `SKILL.md`', '각 **80줄 이하**', '매 턴 로드되는 컨텍스트 비용 최소화'],
            ['선택 스킬 4종 (`SKILL.md`)', '`frame` **35줄** · 나머지 각 **50줄 이하**', '작업 성격별 온디맨드 로딩 유지'],
            ['3호스트 매니페스트 버전', '**단일 버전 일치**', 'Claude Code · Codex · agy 플러그인 동기화 보장'],
          ],
        },
      },
      {
        id: 'archive-and-limits',
        heading: '3. 알려진 한계와 v0.2.1 Go CLI 아카이브',
        paragraphs: [
          '무코드 스킬은 가볍고 깨지지 않지만, 컴파일된 바이너리가 `HEAD` 파일의 줄 번호를 기계적으로 대조하거나 `Stop` 훅으로 세션을 물리적으로 막지 않습니다. 따라서 테스트 통과 여부의 최종 보증은 저장소 CI(`GitHub Actions` 등)와 사람 리뷰가 맡습니다.',
          '바이너리 기반 사실 줄 고정(`<!-- assay-harness:facts -->`), `baseline` 파서, `ASSAY_HARNESS_POST_VERIFY_HOOK`이 필요하다면 [v0.2.1 태그](https://github.com/jgoneit/assay-harness/tree/v0.2.1)에 영구 보관된 이전 Go CLI를 꺼내 쓸 수 있습니다.',
        ],
        code: {
          caption: '저장소 자체 검증 실행 및 필요 시 v0.2.1 아카이브 태그 확인',
          body: `# 현재 zero-code 스킬 저장소 검증
./scripts/check.sh

# 이전 Go CLI 아카이브 확인 (v0.2.1)
git checkout v0.2.1`,
        },
      },
    ],
  },
];
