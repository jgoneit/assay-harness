import { useState } from 'react';
import './docs-widgets.css';
import { renderInline } from './inline';

export interface TrackPickerProps {
  lang?: 'en' | 'ko';
}

type FactorId =
  | 'trivial'
  | 'behaviour'
  | 'money'
  | 'permissions'
  | 'state'
  | 'migrations'
  | 'brownfield'
  | 'named'
  | 'unsure';

interface Factor {
  id: FactorId;
  tier: 0 | 1 | 2 | 'bump';
  title: { en: string; ko: string };
  desc: { en: string; ko: string };
}

const FACTORS: Factor[] = [
  {
    id: 'trivial',
    tier: 0,
    title: { en: 'No behaviour change (trivial)', ko: '동작 불변 · 사소한 변경' },
    desc: { en: 'Typos, comments, formatting only', ko: '오타, 주석, 포맷 수정만 해당' },
  },
  {
    id: 'behaviour',
    tier: 1,
    title: { en: 'Changes code behaviour', ko: '동작이 바뀌는 일반 변경' },
    desc: { en: 'Feature, bug fix, or refactor outside Track 2 domains', ko: 'Track 2 영역 밖의 기능·버그 수정·리팩터링' },
  },
  {
    id: 'money',
    tier: 2,
    title: { en: 'Money', ko: '돈' },
    desc: { en: 'Payments, prices, coupons, billing', ko: '결제, 가격, 쿠폰' },
  },
  {
    id: 'permissions',
    tier: 2,
    title: { en: 'Permissions', ko: '권한' },
    desc: { en: 'Who may see or do what', ko: '누가 무엇을 보거나 할 수 있는지' },
  },
  {
    id: 'state',
    tier: 2,
    title: { en: 'State transitions', ko: '상태 전이' },
    desc: { en: 'e.g. an order moving from paid to cancelled', ko: '예: 주문이 결제됨에서 취소됨으로 바뀜' },
  },
  {
    id: 'migrations',
    tier: 2,
    title: { en: 'Migrations', ko: '마이그레이션' },
    desc: { en: 'Changing stored data or its structure', ko: '저장된 데이터나 그 구조를 바꿈' },
  },
  {
    id: 'brownfield',
    tier: 2,
    title: { en: 'Existing code with implicit contracts', ko: '암묵 계약이 많은 기존 코드' },
    desc: { en: 'Unwritten behaviour other code relies on', ko: '다른 코드가 기대고 있지만 적어 두지 않은 동작' },
  },
  {
    id: 'named',
    tier: 2,
    title: { en: 'Area the repository names as risky', ko: '저장소가 위험하다고 적어 둔 영역' },
    desc: {
      en: "A path or component that the repository's AGENTS.md or REVIEW.md named as risky before the change",
      ko: '변경 전부터 저장소의 AGENTS.md나 REVIEW.md가 위험하다고 지목한 경로·구성요소',
    },
  },
  {
    id: 'unsure',
    tier: 'bump',
    title: { en: 'Unsure / borderline risk', ko: '애매함 · 경계선' },
    desc: { en: 'When unsure, take the higher Track', ko: '애매하면 한 단계 높은 Track을 고름' },
  },
];

const COPY = {
  en: {
    eyebrow: 'Interactive · Track Picker',
    reset: 'Reset',
    prompt: 'Select what your change touches:',
    evidenceLabel: 'Required evidence',
    commandsLabel: 'Commands',
    boundaryLabel: 'Who enforces this',
    boundaryText:
      'The binary never chooses or enforces a Track. The agent selects the Track, and you check the evidence in the brief (and `리뷰 최신` on the facts line for Track 2).',
    tracks: {
      0: {
        badge: 'Track 0',
        title: 'Skip assay-harness',
        summary: 'Trivial changes that do not alter behaviour (typos, comments, formatting) do not use assay-harness at all.',
        evidence: 'Nothing required from assay-harness. Commit and merge as usual.',
        command: '# No assay-harness command needed for Track 0',
      },
      1: {
        badge: 'Track 1',
        title: 'Default evidence: verify + brief',
        summary: 'Standard behaviour-changing work needs a passing check on a clean commit and a completed brief.',
        evidence: 'Passing `assay-harness verify` (exit 0) + the five answers above the fold + detailed evidence in the fold.',
        command: 'assay-harness verify -- <project check command>',
      },
      2: {
        badge: 'Track 2',
        title: 'High-risk evidence: verify + brief + independent review',
        summary: 'Mistakes here are costly or hard to undo. Add a read-only review from another model family when one can answer.',
        evidence:
          'Passing `verify` + brief + `assay-harness review` (`claude` or `codex`, another model family where possible; disclose same-family or missing review in bold) + fix/reject/defer each finding + rerun `verify` so the facts line ends in `리뷰 최신`.',
        command:
          'assay-harness review --reviewer <claude|codex> --context <notes.md>\nassay-harness verify -- <project check command>',
      },
    },
  },
  ko: {
    eyebrow: '인터랙티브 · Track 고르기',
    reset: '초기화',
    prompt: '이번 변경이 건드리는 항목을 고르세요:',
    evidenceLabel: '필요한 증거',
    commandsLabel: '실행 명령',
    boundaryLabel: '누가 정하나',
    boundaryText:
      '바이너리는 Track을 고르거나 강제하지 않습니다. 에이전트가 Track을 고르고, 사람은 브리프(Track 2는 사실 줄 끝의 `리뷰 최신` 포함)로 확인합니다.',
    tracks: {
      0: {
        badge: 'Track 0',
        title: 'assay-harness를 쓰지 않습니다',
        summary: '오타, 주석, 포맷처럼 동작이 바뀌지 않는 사소한 변경에는 이 도구를 쓰지 않습니다.',
        evidence: 'assay-harness 산출물이 필요 없습니다. 평소처럼 커밋하고 진행합니다.',
        command: '# Track 0에서는 assay-harness를 실행하지 않습니다',
      },
      1: {
        badge: 'Track 1',
        title: '기본 증거: verify 통과 + 브리프',
        summary: '일반적인 동작 변경에는 깨끗한 커밋에서의 검증 통과와 브리프 한 장이 필요합니다.',
        evidence: '`assay-harness verify` 통과(exit 0) + 접기 위 다섯 답 + 접은 자세한 근거.',
        command: 'assay-harness verify -- <프로젝트 검증 명령>',
      },
      2: {
        badge: 'Track 2',
        title: '위험한 변경: verify + 브리프 + 독립 리뷰',
        summary: '틀리면 손해가 크거나 되돌리기 어려운 변경입니다. 되도록 다른 모델 계열로 읽기 전용 리뷰를 받습니다.',
        evidence:
          '`verify` 통과 + 브리프 + `assay-harness review` (`claude` 또는 `codex`, 되도록 다른 모델 계열; 같은 계열이거나 못 받았으면 브리프에 굵게 표시) + 지적마다 고침/거절/미룸 기록 + `verify` 재실행(`리뷰 최신` 확인).',
        command:
          'assay-harness review --reviewer <claude|codex> --context <notes.md>\nassay-harness verify -- <프로젝트 검증 명령>',
      },
    },
  },
} as const;

export default function TrackPicker({ lang = 'en' }: TrackPickerProps) {
  const [selected, setSelected] = useState<FactorId[]>(['behaviour']);
  const t = COPY[lang];

  const toggle = (id: FactorId) => {
    setSelected((prev) => {
      if (id === 'trivial') {
        return prev.includes('trivial') ? ['behaviour'] : ['trivial'];
      }
      const withoutTrivial = prev.filter((item) => item !== 'trivial');
      if (withoutTrivial.includes(id)) {
        const next = withoutTrivial.filter((item) => item !== id);
        return next.length === 0 ? ['trivial'] : next;
      }
      return [...withoutTrivial, id];
    });
  };

  const hasTrack2 = selected.some((id) => FACTORS.find((f) => f.id === id)?.tier === 2);
  const hasTrack1 = selected.includes('behaviour');
  const isUnsure = selected.includes('unsure');

  let track: 0 | 1 | 2 = 0;
  if (hasTrack2) {
    track = 2;
  } else if (hasTrack1) {
    track = isUnsure ? 2 : 1;
  } else if (isUnsure) {
    track = 1;
  }

  const info = t.tracks[track];
  const badgeClass =
    track === 2 ? 'ah-badge ah-badge--ask' : track === 1 ? 'ah-badge ah-badge--pass' : 'ah-badge ah-badge--neutral';

  return (
    <div className="not-content ah-widget" lang={lang} data-pagefind-ignore="">
      <div className="ah-widget__header">
        <span className="ah-widget__eyebrow">{t.eyebrow}</span>
        <div className="ah-widget__controls">
          <button
            type="button"
            className="ah-btn"
            onClick={() => setSelected(['behaviour'])}
          >
            {t.reset}
          </button>
        </div>
      </div>

      <div className="ah-widget__body">
        <p className="ah-panel__muted">{t.prompt}</p>

        <div className="ah-option-grid" role="group" aria-label={t.prompt}>
          {FACTORS.map((factor) => {
            const active = selected.includes(factor.id);
            const highRisk = factor.tier === 2 || (factor.id === 'unsure' && track === 2);
            return (
              <button
                key={factor.id}
                type="button"
                className="ah-option"
                aria-pressed={active}
                data-risk={highRisk ? 'high' : 'normal'}
                onClick={() => toggle(factor.id)}
              >
                <span className="ah-option__mark" aria-hidden="true">
                  {active ? '✓' : ''}
                </span>
                <span className="ah-option__text">
                  <span className="ah-option__title">{factor.title[lang]}</span>
                  <span className="ah-option__desc">{factor.desc[lang]}</span>
                </span>
              </button>
            );
          })}
        </div>

        <div className="ah-panel" aria-live="polite">
          <div className="ah-panel__top">
            <h4 className="ah-panel__title">{info.title}</h4>
            <span className={badgeClass}>{info.badge}</span>
          </div>
          <p className="ah-panel__copy">{renderInline(info.summary)}</p>
          <dl className="ah-kv-list">
            <div className="ah-kv">
              <dt>{t.evidenceLabel}</dt>
              <dd>{renderInline(info.evidence)}</dd>
            </div>
            <div className="ah-kv">
              <dt>{t.commandsLabel}</dt>
              <dd>
                <code className="ah-code-line">{info.command}</code>
              </dd>
            </div>
            <div className="ah-kv">
              <dt>{t.boundaryLabel}</dt>
              <dd>{renderInline(t.boundaryText)}</dd>
            </div>
          </dl>
        </div>
      </div>
    </div>
  );
}
