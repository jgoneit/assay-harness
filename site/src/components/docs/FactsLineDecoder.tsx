import { useState } from 'react';
import './docs-widgets.css';
import { renderInline } from './inline';

export interface FactsLineDecoderProps {
  lang?: 'en' | 'ko';
}

interface FactsToken {
  id: string;
  raw: string;
  glossEn: string;
  label: { en: string; ko: string };
  how: { en: string; ko: string };
  watch: { en: string; ko: string };
  limit?: { en: string; ko: string };
}

const TOKENS: FactsToken[] = [
  {
    id: 'commits',
    raw: '자동 확인 `4c2e9a1` (변경 전 `b71d03f`)',
    glossEn: 'Checked by assay-harness: HEAD 4c2e9a1, base b71d03f',
    label: { en: 'Checked HEAD & base commit', ko: '검증한 HEAD와 기준 커밋' },
    how: {
      en: 'Resolves HEAD to a full commit SHA and finds the base commit (`--base`, else common ancestor with `origin/HEAD`, else `main`). Refuses to run (exit 3) when uncommitted changes exist.',
      ko: '현재 커밋(HEAD)과 비교 기준 커밋(`--base` → `origin/HEAD` → `main` 순)을 고정합니다. 커밋하지 않은 변경이 남아 있으면 실행을 거부(exit 3)합니다.',
    },
    watch: {
      en: 'Confirm the short SHA matches the tip of the PR branch and the base is the right target.',
      ko: 'PR 브랜치의 최신 커밋과 비교 기준이 맞는지 확인합니다.',
    },
  },
  {
    id: 'verdict',
    raw: '검증 **통과** 12.4초',
    glossEn: 'Check PASSED in 12.4s',
    label: { en: 'Check result & duration', ko: '검증 결과와 걸린 시간' },
    how: {
      en: 'Runs the command after `--` directly without a shell and with no timeout. Only exit 0 renders `검증 **통과**`; non-zero or signal renders `검증 **실패**`. If the repo changes during the run, `verify` exits 4 instead of passing.',
      ko: '`--` 뒤 명령을 셸 없이 직접 실행합니다(시간 제한 없음). exit 0만 `검증 **통과**`, 나머지는 `검증 **실패**`입니다. 실행 도중 저장소가 바뀌면 통과가 아니라 exit 4로 끝납니다.',
    },
    watch: {
      en: 'A finished change needs `통과`. Check the folded command below to confirm the right suite ran.',
      ko: '끝난 변경은 반드시 `통과`여야 합니다. 아래 접힌 명령이 프로젝트의 실제 검증 명령인지 확인합니다.',
    },
  },
  {
    id: 'other',
    raw: '테스트 외 2파일 +38/-6',
    glossEn: '2 non-test files changed (+38/-6 lines)',
    label: { en: 'Non-test diff counts (`other`)', ko: '테스트 외 변경 파일 수와 줄 수' },
    how: {
      en: 'Counts changed files between base and HEAD that do not match the test path rules. Deliberately labeled `other`, without claiming every file is product code.',
      ko: '기준 커밋과 현재 커밋 사이에서 테스트 규칙에 들지 않는 바뀐 파일과 줄 수를 셉니다. 설정·문서 등이 섞일 수 있어 "제품 코드"라 단정하지 않고 `테스트 외`로 둡니다.',
    },
    watch: {
      en: 'Gives an immediate scale check before you decide how closely to inspect.',
      ko: '변경 규모를 한눈에 가늠합니다.',
    },
  },
  {
    id: 'tests',
    raw: '테스트 추가 1 · 수정 0 · 삭제 0',
    glossEn: 'Tests: 1 added · 0 changed · 0 deleted',
    label: { en: 'Test file additions, changes & deletions', ko: '테스트 추가 · 수정 · 삭제' },
    how: {
      en: 'Classifies paths matching `*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`, or containing `test/`, `tests/`, `__tests__/`, `spec/`, `testdata/`, `src/test/`. Deleted test paths, and changed test files that lost more lines than they gained (`줄어듦`), are named directly on this line; all changed test names are listed inside the fold.',
      ko: '`*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`이거나 경로에 `test/`, `tests/`, `__tests__/`, `spec/`, `testdata/`, `src/test/`가 있으면 테스트로 셉니다. 삭제한 테스트와, 수정했지만 늘어난 줄보다 줄어든 줄이 더 많은 테스트(`줄어듦`)는 사실 줄에, 수정한 테스트 전체는 접힌 줄에 이름을 적습니다.',
    },
    watch: {
      en: 'Whenever test changes or deletions are non-zero, check `실제로 돌린 것` for the bold explanation.',
      ko: '테스트 수정이나 삭제가 0이 아니면 `실제로 돌린 것`의 굵은 설명에서 이유를 반드시 확인합니다.',
    },
    limit: {
      en: 'v0.1.2 limit: name and folder rules only. Inline tests inside product files (such as Rust `#[cfg(test)]`) count as `other`, and non-test files under `spec/` count as tests.',
      ko: 'v0.1.2 한계: 이름과 폴더만 봅니다. Rust 인라인 `#[cfg(test)]`처럼 제품 파일 안 테스트는 `other`로, `spec/` 아래 비테스트 파일은 테스트로 셉니다.',
    },
  },
  {
    id: 'refs',
    raw: '가리킨 줄 3/3 있음',
    glossEn: '3/3 referenced lines exist at HEAD',
    label: { en: 'Brief line-reference check', ko: '가리킨 줄 대조' },
    how: {
      en: 'Scans backtick `path:line` or `path:a-b` references in the brief body and checks against committed HEAD that each file and line range actually exists.',
      ko: '브리프 본문에 백틱으로 적힌 `경로:줄`·`경로:시작-끝`이 커밋된 HEAD에 실제로 존재하는 파일과 줄 범위인지 확인합니다.',
    },
    watch: {
      en: 'If `n < m`, at least one pointer in the brief is stale or broken.',
      ko: '`n < m`이면 브리프가 가리키는 위치 중 낡았거나 없는 줄이 있습니다.',
    },
    limit: {
      en: 'v0.1.2 limit: checks only that the line exists at HEAD; a range pointing at the wrong logic still counts.',
      ko: 'v0.1.2 한계: 그 줄이 존재하는지만 봅니다. 엉뚱한 범위를 가리켜도 있으면 셉니다.',
    },
  },
  {
    id: 'unmentioned',
    raw: '브리프에 없는 변경 파일 0',
    glossEn: '0 changed non-test files unmentioned in brief',
    label: { en: 'Unmentioned changed files', ko: '브리프에 없는 변경 파일' },
    how: {
      en: 'Checks every changed non-test (`other`) path against backtick spans in the brief (exact `path` or starting with `path:`). Any changed file never named is listed inline in parentheses.',
      ko: '바뀐 테스트 외(`other`) 파일마다 브리프 백틱 구간에 `path` 그대로 또는 `path:`로 시작하는 언급이 있는지 봅니다. 빠진 파일은 사실 줄 괄호 안에 이름을 바로 적습니다.',
    },
    watch: {
      en: 'Catches files the agent touched without explaining them in the brief.',
      ko: '에이전트가 고치고도 브리프에 말하지 않은 파일을 바로 포착합니다.',
    },
  },
  {
    id: 'review',
    raw: '리뷰 최신',
    glossEn: 'Review: fresh',
    label: { en: 'Review freshness (`최신` · `낡음` · `없음`)', ko: '리뷰 최신 여부 (`최신` · `낡음` · `없음`)' },
    how: {
      en: 'Looks up `reviews/<12-char tree>.md` in the private brief folder. `최신` (fresh) when the report base matches this `verify` base and at least one reviewer answered `ok`; `낡음` (stale) when older reports exist; `없음` (none) when none exist.',
      ko: '비공개 폴더의 `reviews/<트리 앞 12자>.md`를 확인합니다. 리포트의 기준 커밋이 현재 `verify`와 같고 `ok` 리뷰어가 1명 이상이면 `최신`, 예전 리포트만 있으면 `낡음`, 없으면 `없음`입니다.',
    },
    watch: {
      en: 'For Track 2 changes, if this is not `리뷰 최신`, the facts line does not show a review of the final change.',
      ko: 'Track 2 변경에서 끝이 `리뷰 최신`이 아니면 마지막 변경에 대한 리뷰가 없는 것이니 재리뷰를 요청할 수 있습니다.',
    },
    limit: {
      en: 'v0.1.2 limit: unsigned marker. A hand-written report file in `reviews/` can fake `리뷰 최신`.',
      ko: 'v0.1.2 한계: 서명 없는 표시입니다. 리포트 파일을 손으로 쓰면 속일 수 있습니다.',
    },
  },
];

const COPY = {
  en: {
    eyebrow: 'Interactive · Facts Line Decoder',
    barTitle: '<!-- assay-harness:facts --> (v0.1.2 binary output)',
    glossOn: 'Hide EN gloss',
    glossOff: 'Show EN gloss',
    hint: 'Click any token on the dark facts bar to see how verify computes it.',
    howLabel: 'How assay-harness computes it',
    watchLabel: 'What to check in 60 seconds',
    limitLabel: 'Known limit (v0.1.2)',
    foldSummary: '검증 명령과 테스트 파일 (Check command and test files)',
    foldBody: 'pytest -q · 테스트 추가 1 +64/-0 · 수정 0 +0/-0 · 삭제 0 +0/-0',
    sourceTag: 'Binary · Deterministic',
  },
  ko: {
    eyebrow: '인터랙티브 · 사실 줄 해부기',
    barTitle: '<!-- assay-harness:facts --> (v0.1.2 바이너리 출력)',
    glossOn: '영문 뜻 숨기기',
    glossOff: '영문 뜻 함께 보기',
    hint: '어두운 사실 줄의 각 항목을 눌러 verify가 어떻게 계산하는지 확인하세요.',
    howLabel: 'assay-harness가 확인하는 방법',
    watchLabel: '60초 검수에서 볼 점',
    limitLabel: '알려진 한계 (v0.1.2)',
    foldSummary: '검증 명령과 테스트 파일',
    foldBody: 'pytest -q · 테스트 추가 1 +64/-0 · 수정 0 +0/-0 · 삭제 0 +0/-0',
    sourceTag: '바이너리 · 결정론적 사실',
  },
} as const;

export default function FactsLineDecoder({ lang = 'en' }: FactsLineDecoderProps) {
  const [activeId, setActiveId] = useState<string>(TOKENS[0].id);
  const [showGloss, setShowGloss] = useState<boolean>(lang === 'en');
  const t = COPY[lang];
  const current = TOKENS.find((tok) => tok.id === activeId) ?? TOKENS[0];

  return (
    <div className="not-content ah-widget" lang={lang} data-pagefind-ignore="">
      <div className="ah-widget__header">
        <span className="ah-widget__eyebrow">{t.eyebrow}</span>
        <div className="ah-widget__controls">
          <button
            type="button"
            className="ah-btn"
            aria-pressed={showGloss}
            onClick={() => setShowGloss((v) => !v)}
          >
            {showGloss ? t.glossOn : t.glossOff}
          </button>
        </div>
      </div>

      <div className="ah-widget__body">
        <div className="ah-facts-bar">
          <div className="ah-facts-bar__meta">
            <span>{t.barTitle}</span>
            <span>{t.sourceTag}</span>
          </div>

          <div className="ah-facts-tokens" role="group" aria-label={t.hint}>
            {TOKENS.map((tok) => (
              <button
                key={tok.id}
                type="button"
                className="ah-token"
                aria-pressed={tok.id === current.id}
                onClick={() => setActiveId(tok.id)}
              >
                <span lang="ko">{renderInline(tok.raw)}</span>
                {showGloss && <span className="ah-token__gloss">{tok.glossEn}</span>}
              </button>
            ))}
          </div>

          <details className="ah-facts-fold">
            <summary>{t.foldSummary}</summary>
            <code lang="ko">{t.foldBody}</code>
          </details>
        </div>

        <p className="ah-panel__muted">{t.hint}</p>

        <div className="ah-panel" aria-live="polite">
          <div className="ah-panel__top">
            <h4 className="ah-panel__title">{renderInline(current.label[lang])}</h4>
            <span className="ah-badge ah-badge--pass" lang="ko">
              {renderInline(current.raw)}
            </span>
          </div>

          <dl className="ah-kv-list">
            <div className="ah-kv">
              <dt>{t.howLabel}</dt>
              <dd>{renderInline(current.how[lang])}</dd>
            </div>
            <div className="ah-kv">
              <dt>{t.watchLabel}</dt>
              <dd>{renderInline(current.watch[lang])}</dd>
            </div>
          </dl>

          {current.limit && (
            <div className="ah-note-box">
              <strong>{t.limitLabel}:</strong> {renderInline(current.limit[lang])}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
