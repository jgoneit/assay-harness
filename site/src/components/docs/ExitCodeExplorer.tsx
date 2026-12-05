import { useState } from 'react';
import './docs-widgets.css';
import { renderInline } from './inline';

export interface ExitCodeExplorerProps {
  lang?: 'en' | 'ko';
  defaultCommand?: 'verify' | 'review';
}

interface ExitEntry {
  code: number;
  tone: 'pass' | 'ask' | 'fail';
  short: { en: string; ko: string };
  meaning: { en: string; ko: string };
  triggers: { en: string; ko: string };
  sideEffects: { en: string; ko: string };
  action: { en: string; ko: string };
  hookWord?: string;
}

const VERIFY_CODES: ExitEntry[] = [
  {
    code: 0,
    tone: 'pass',
    short: { en: 'Pass', ko: '통과' },
    meaning: { en: 'Passed — exit 0 is the only pass.', ko: '통과 — exit 0만 통과입니다.' },
    triggers: {
      en: 'Clean commit, check command exited 0, and HEAD + work tree were identical before and after the run.',
      ko: '깨끗한 커밋에서 검증 명령이 exit 0으로 끝나고, 실행 전후 HEAD와 작업 트리가 같습니다.',
    },
    sideEffects: {
      en: 'Creates `brief.md` from template or rewrites only `<!-- assay-harness:facts -->`, prints the facts block to stdout, and runs the post-verify hook (`result: "pass"`, `exit_code: 0`).',
      ko: '`brief.md`를 템플릿으로 만들거나 `<!-- assay-harness:facts -->` 블록만 갱신하고, 사실 줄을 stdout에 출력한 뒤 훅을 실행합니다(`result: "pass"`, `exit_code: 0`).',
    },
    action: {
      en: 'Read the facts line, finish or update the brief, and rerun `verify` after editing the brief.',
      ko: '사실 줄을 확인하고 브리프를 작성·수정한 뒤 `verify`를 다시 돌립니다.',
    },
    hookWord: 'pass',
  },
  {
    code: 1,
    tone: 'fail',
    short: { en: 'Check failed', ko: '검증 실패' },
    meaning: { en: 'The check command failed.', ko: '검증 명령이 실패했습니다.' },
    triggers: {
      en: 'The command after `--` exited non-zero or was terminated by a signal, while leaving the repository unchanged.',
      ko: '`--` 뒤 명령이 0이 아닌 코드로 끝나거나 신호로 종료됐고, 저장소는 바뀌지 않았습니다.',
    },
    sideEffects: {
      en: 'Writes the facts block with `검증 **실패**` to `brief.md` and stdout, and runs the post-verify hook (`result: "fail"`, `exit_code: <n>` or `-1` on signal).',
      ko: '`brief.md`와 stdout에 `검증 **실패**` 사실 줄을 쓰고 훅을 실행합니다(`result: "fail"`, 신호 종료면 `exit_code: -1`).',
    },
    action: {
      en: 'Fix the failing check, commit the fix, and rerun `assay-harness verify`.',
      ko: '실패 원인을 고치고 커밋한 뒤 `assay-harness verify`를 다시 돌립니다.',
    },
    hookWord: 'fail',
  },
  {
    code: 2,
    tone: 'ask',
    short: { en: 'Usage / brief', ko: '사용법 · 브리프' },
    meaning: { en: 'Usage or brief error, or the command could not start.', ko: '사용법·브리프 오류, 또는 명령을 시작할 수 없습니다.' },
    triggers: {
      en: 'No command after `--`, invalid flag (including `-h`), executable not found or not runnable, or an existing `brief.md` missing its `<!-- assay-harness:facts -->`…`<!-- /assay-harness:facts -->` marker pair.',
      ko: '`--` 뒤 명령 누락, 잘못된 플래그(`-h` 포함), 실행 파일을 시작할 수 없음, 또는 기존 `brief.md`에 사실 마커 쌍이 없을 때입니다.',
    },
    sideEffects: {
      en: 'Brief is not modified and no facts block is printed. The post-verify hook runs with `result: "usage"` and `exit_code: null` — except when `verify` stops on its own flag usage error before starting.',
      ko: '브리프를 고치지 않고 사실 줄을 출력하지 않습니다. 자기 플래그 사용법 오류만 빼고 훅이 돕니다(`result: "usage"`, `exit_code: null`).',
    },
    action: {
      en: 'Check command syntax (`assay-harness verify -- <cmd>`), ensure the executable is on `PATH`, or restore the facts markers in `brief.md`.',
      ko: '명령 형식(`assay-harness verify -- <cmd>`), 실행 파일 경로, 또는 `brief.md`의 마커 쌍을 확인합니다.',
    },
    hookWord: 'usage',
  },
  {
    code: 3,
    tone: 'ask',
    short: { en: 'Refused', ko: '거부' },
    meaning: { en: 'Refused: uncommitted changes, HEAD or base unreadable, or not a Git repository.', ko: '거부: 커밋하지 않은 변경, HEAD나 기준 커밋 읽기 실패, Git 저장소가 아님.' },
    triggers: {
      en: 'Dirty work tree (including untracked non-ignored files), missing `HEAD`, neither `origin/HEAD` nor `main` shares history with `HEAD` (and no `--base`), or run outside a Git work tree.',
      ko: '커밋하지 않은 변경(추적되지 않은 파일 포함), `HEAD` 없음, `origin/HEAD`·`main`과 공통 조상이 없음(`--base` 미지정), 또는 Git 저장소 밖에서 실행했을 때입니다.',
    },
    sideEffects: {
      en: 'Check command never starts; brief untouched; post-verify hook runs (`result: "refused"`, `exit_code: null`).',
      ko: '검증 명령을 시작하지 않고 브리프도 건드리지 않습니다. 훅은 실행됩니다(`result: "refused"`, `exit_code: null`).',
    },
    action: {
      en: 'Commit all changes (`git add -A && git commit`) or pass `--base <ref>`.',
      ko: '변경을 모두 커밋하거나(`git add -A && git commit`) `--base <ref>`를 지정합니다.',
    },
    hookWord: 'refused',
  },
  {
    code: 4,
    tone: 'fail',
    short: { en: 'Changed / git err', ko: '저장소 변경 · git 오류' },
    meaning: {
      en: 'The run changed the repository, or git failed after HEAD and base were read.',
      ko: '실행이 저장소를 바꿨거나, HEAD와 기준 커밋을 읽은 뒤 git이 실패했습니다.',
    },
    triggers: {
      en: 'The check command wrote, modified, or deleted tracked/untracked files or moved `HEAD`; or `git` could not start or was killed by a signal at any step (only the brief reference check treats a failing lookup as a missing reference instead).',
      ko: '검증 명령이 파일을 만들·고치·지우거나 `HEAD`를 바꿨을 때, 또는 어느 단계에서든 `git`을 시작하지 못했거나 신호로 끝났을 때입니다(브리프 참조 확인만 예외로 없는 참조로 셉니다).',
    },
    sideEffects: {
      en: 'Never passes and does not undo the repository change. Brief untouched; post-verify hook runs (`result: "changed"`).',
      ko: '통과로 치지 않으며 저장소 변경을 되돌리지 않습니다. 브리프는 건드리지 않고 훅이 실행됩니다(`result: "changed"`).',
    },
    action: {
      en: 'Inspect `git status`, fix the command so it writes outputs outside the repo (or to an ignored/temp directory), clean up, and rerun.',
      ko: '`git status`를 확인해 검증 명령이 저장소를 건드리지 않게 고친 뒤 다시 실행합니다.',
    },
    hookWord: 'changed',
  },
];

const REVIEW_CODES: ExitEntry[] = [
  {
    code: 0,
    tone: 'pass',
    short: { en: 'Answered', ko: '리뷰어 응답' },
    meaning: { en: 'At least one reviewer answered (`ok`).', ko: '리뷰어 한 명 이상이 답했습니다(`ok`).' },
    triggers: {
      en: 'Packet built within 256 KiB, read-only snapshot created, original repo stayed identical before and after, and at least one configured reviewer returned a non-empty answer within 10 minutes.',
      ko: '256 KiB 이하 패킷 생성, 읽기 전용 스냅샷 실행, 원본 무변경 확인을 통과하고 최소 1명의 리뷰어가 10분 안에 비어 있지 않은 답을 냈습니다.',
    },
    sideEffects: {
      en: 'Writes `reviews/<first 12 chars of HEAD tree>.md` in the brief folder and prints the report path and each reviewer status to stdout.',
      ko: '브리프 폴더 아래 `reviews/<HEAD tree 앞 12자>.md`를 쓰고 리포트 경로와 리뷰어별 상태를 stdout에 출력합니다.',
    },
    action: {
      en: 'Address each finding (fix, reject, or defer) in the brief, then rerun `assay-harness verify` so the facts line shows `리뷰 최신`.',
      ko: '리포트의 지적마다 고침·거절·미룸을 브리프에 적고, `assay-harness verify`를 다시 돌려 `리뷰 최신`을 갱신합니다.',
    },
  },
  {
    code: 2,
    tone: 'ask',
    short: { en: 'Usage / 256 KiB', ko: '사용법 · 상한 초과' },
    meaning: { en: 'Usage or configuration error, or the packet is over the 256 KiB limit.', ko: '사용법·설정 오류, 또는 패킷이 256 KiB 상한을 넘었습니다.' },
    triggers: {
      en: 'No `--reviewer` and no `reviewers` in `.assay-harness.json`; unknown or duplicate reviewer name; unknown key or broken JSON in `.assay-harness.json`; unreadable `--context` file; or packet > 256 KiB (no model is called; prints top 5 largest files).',
      ko: '리뷰어 미지정, 허용되지 않거나 중복된 리뷰어 이름, `.assay-harness.json`의 모르는 키·깨진 JSON, `--context` 읽기 오류, 또는 패킷 256 KiB 초과(모델을 부르지 않고 큰 파일 상위 5개를 출력).',
    },
    sideEffects: {
      en: 'No reviewer is invoked and no report is written.',
      ko: '리뷰어를 호출하지 않으며 리포트도 쓰지 않습니다.',
    },
    action: {
      en: 'Pass `--reviewer claude` or `--reviewer codex`, fix `.assay-harness.json`, or split the change into smaller commits when over 256 KiB.',
      ko: '`--reviewer claude`·`codex`나 설정 파일을 확인하고, 256 KiB를 넘으면 변경을 나눕니다.',
    },
  },
  {
    code: 3,
    tone: 'ask',
    short: { en: 'Refused', ko: '거부' },
    meaning: { en: 'Not a Git repository, or HEAD or the base cannot be read.', ko: 'Git 저장소가 아니거나 HEAD·기준 커밋을 읽을 수 없습니다.' },
    triggers: {
      en: 'Run outside a Git work tree, unborn `HEAD`, or base resolution fails (`--base` unknown or neither `origin/HEAD` nor `main` shares history with `HEAD`). Note: a dirty work tree warns on stderr and still reviews committed `HEAD`.',
      ko: 'Git 저장소 밖에서 실행했거나 `HEAD`·기준 커밋을 읽지 못할 때입니다. 참고: 작업 트리가 dirty여도 exit 3이 아니라 stderr에 경고하고 커밋된 `HEAD`를 리뷰합니다.',
    },
    sideEffects: {
      en: 'No reviewer is invoked and no report is written.',
      ko: '리뷰어를 호출하지 않으며 리포트도 쓰지 않습니다.',
    },
    action: {
      en: 'Run inside a Git work tree with a valid commit and pass `--base <ref>` if needed.',
      ko: '커밋이 있는 Git 저장소 안에서 실행하고 필요하면 `--base <ref>`를 넘깁니다.',
    },
  },
  {
    code: 4,
    tone: 'fail',
    short: { en: 'Failed / changed', ko: '전원 실패 · 변경' },
    meaning: {
      en: 'Every reviewer failed, the original changed, the snapshot or report could not be written, or git failed after HEAD and base were read.',
      ko: '모든 리뷰어 실패, 원본 변경, 스냅샷·리포트 쓰기 실패, 또는 HEAD와 기준 커밋을 읽은 뒤 git이 실패했습니다.',
    },
    triggers: {
      en: 'All reviewers returned `unavailable` (missing binary, non-zero exit, empty answer, or 10-minute timeout); original HEAD or work tree changed during review (report discarded); snapshot name collision or write error; or `git` failed/killed at any step.',
      ko: '모든 리뷰어가 `unavailable`(실행 파일 없음, 비0 종료, 빈 답, 10분 초과), 리뷰 중 원본 저장소가 바뀜(리포트 폐기), 스냅샷·리포트 쓰기 오류, 또는 어느 단계에서든 `git` 시작 실패·신호 종료.',
    },
    sideEffects: {
      en: 'If all reviewers were unavailable and the original did not change, the report is written with `unavailable` statuses before exiting 4. If the original changed, no report is written.',
      ko: '원본이 바뀌지 않았고 모든 리뷰어만 실패했다면 `unavailable` 상태를 담은 리포트를 쓰고 exit 4로 끝납니다. 원본이 바뀌면 리포트를 쓰지 않습니다.',
    },
    action: {
      en: 'Do not edit or commit files while `review` runs. Check reviewer CLI installation/auth, or disclose the missing review in bold in `실제로 돌린 것`.',
      ko: '리뷰 중에는 파일을 고치거나 커밋하지 마세요. 리뷰어 CLI 상태를 확인하거나, 못 받은 리뷰를 브리프 `실제로 돌린 것`에 굵게 밝힙니다.',
    },
  },
];

const COPY = {
  en: {
    eyebrow: 'Interactive · Exit Code Explorer',
    noExitOne: 'Note: `assay-harness review` uses exit codes 0, 2, 3, and 4 — there is no exit 1.',
    triggersLabel: 'Triggers',
    effectsLabel: 'Brief, report & hook behaviour',
    actionLabel: 'Next step',
    hookWordLabel: 'Post-verify hook `result` word',
  },
  ko: {
    eyebrow: '인터랙티브 · Exit 코드 탐색기',
    noExitOne: '참고: `assay-harness review`는 exit 0, 2, 3, 4만 쓰며 exit 1은 없습니다.',
    triggersLabel: '발생 조건',
    effectsLabel: '브리프 · 리포트 · 훅 동작',
    actionLabel: '다음 할 일',
    hookWordLabel: 'post-verify 훅 `result` 값',
  },
} as const;

export default function ExitCodeExplorer({
  lang = 'en',
  defaultCommand = 'verify',
}: ExitCodeExplorerProps) {
  const [command, setCommand] = useState<'verify' | 'review'>(defaultCommand);
  const [selectedCode, setSelectedCode] = useState<number>(0);
  const t = COPY[lang];

  const entries = command === 'verify' ? VERIFY_CODES : REVIEW_CODES;
  const active = entries.find((entry) => entry.code === selectedCode) ?? entries[0];

  const switchCommand = (next: 'verify' | 'review') => {
    setCommand(next);
    const nextEntries = next === 'verify' ? VERIFY_CODES : REVIEW_CODES;
    if (!nextEntries.some((entry) => entry.code === selectedCode)) {
      setSelectedCode(0);
    }
  };

  return (
    <div className="not-content ah-widget" lang={lang} data-pagefind-ignore="">
      <div className="ah-widget__header">
        <span className="ah-widget__eyebrow">{t.eyebrow}</span>
        <div className="ah-widget__controls" role="tablist" aria-label="Command">
          <button
            type="button"
            role="tab"
            className="ah-btn"
            aria-selected={command === 'verify'}
            onClick={() => switchCommand('verify')}
          >
            verify (0–4)
          </button>
          <button
            type="button"
            role="tab"
            className="ah-btn"
            aria-selected={command === 'review'}
            onClick={() => switchCommand('review')}
          >
            review (0/2/3/4)
          </button>
        </div>
      </div>

      <div className="ah-widget__body">
        <div className="ah-code-strip" role="group" aria-label={`assay-harness ${command} exit codes`}>
          {entries.map((entry) => (
            <button
              key={entry.code}
              type="button"
              className="ah-code-card"
              data-tone={entry.tone}
              aria-pressed={entry.code === active.code}
              onClick={() => setSelectedCode(entry.code)}
            >
              <span className="ah-code-card__num">exit {entry.code}</span>
              <span className="ah-code-card__label">{entry.short[lang]}</span>
            </button>
          ))}
        </div>

        {command === 'review' && <p className="ah-panel__muted">{renderInline(t.noExitOne)}</p>}

        <div className="ah-panel" aria-live="polite">
          <div className="ah-panel__top">
            <h4 className="ah-panel__title">
              <code>assay-harness {command}</code> · exit {active.code}
            </h4>
            <span className={`ah-badge ah-badge--${active.tone}`}>
              {active.hookWord ? `${active.code} · "${active.hookWord}"` : `exit ${active.code}`}
            </span>
          </div>

          <p className="ah-panel__copy">{renderInline(active.meaning[lang])}</p>

          <dl className="ah-kv-list">
            <div className="ah-kv">
              <dt>{t.triggersLabel}</dt>
              <dd>{renderInline(active.triggers[lang])}</dd>
            </div>
            <div className="ah-kv">
              <dt>{t.effectsLabel}</dt>
              <dd>{renderInline(active.sideEffects[lang])}</dd>
            </div>
            {active.hookWord && (
              <div className="ah-kv">
                <dt>{renderInline(t.hookWordLabel)}</dt>
                <dd>
                  <code>{`"result":"${active.hookWord}"`}</code>
                </dd>
              </div>
            )}
            <div className="ah-kv">
              <dt>{t.actionLabel}</dt>
              <dd>{renderInline(active.action[lang])}</dd>
            </div>
          </dl>
        </div>
      </div>
    </div>
  );
}
