export type Lang = 'en' | 'ko';

export interface ValueCue {
  tone: 'pass' | 'ask' | 'binary';
  title: string;
  detail: string;
}

export interface LandingCopy {
  lang: Lang;
  meta: {
    title: string;
    description: string;
  };
  nav: {
    homeAria: string;
    primaryAria: string;
    mobileAria: string;
    footerAria: string;
    docs: string;
    quickstart: string;
    commands: string;
    github: string;
    switchLangAria: string;
    themeToggleLight: string;
    themeToggleDark: string;
    skipToContent: string;
  };
  hero: {
    eyebrow: string;
    h1Line1: string;
    h1Line2: string;
    subhead: string;
    ctaDocs: string;
    ctaQuickstart: string;
    cues: ValueCue[];
  };
  footer: {
    releaseMeta: string;
    license: string;
    links: {
      docs: string;
      quickstart: string;
      knownLimits: string;
      llmsTxt: string;
      github: string;
    };
  };
}

export const landingCopy: Record<Lang, LandingCopy> = {
  en: {
    lang: 'en',
    meta: {
      title: 'assay-harness — Check what AI built without reading every line of code',
      description:
        'Whenever your AI finishes a change, get one plain-language summary of what was tested, what needs your decision, and the few spots worth checking.',
    },
    nav: {
      homeAria: 'assay-harness home',
      primaryAria: 'Primary navigation',
      mobileAria: 'Mobile navigation',
      footerAria: 'Footer navigation',
      docs: 'Docs',
      quickstart: 'Quickstart',
      commands: 'Commands',
      github: 'GitHub',
      switchLangAria: 'Language selector',
      themeToggleLight: 'Switch to light theme',
      themeToggleDark: 'Switch to dark theme',
      skipToContent: 'Skip to main content',
    },
    hero: {
      eyebrow: 'Works with Claude Code · Codex · agy',
      h1Line1: 'Check what AI built,',
      h1Line2: 'without reading every line of code.',
      subhead:
        'Whenever your AI finishes a task, get one clear summary of what was tested, what needs your decision, and what to look at.',
      ctaDocs: 'Read the Docs',
      ctaQuickstart: 'Quickstart',
      cues: [
        {
          tone: 'pass',
          title: 'Check results at a glance',
          detail: 'Records whether your checks passed and flags if existing tests were removed.',
        },
        {
          tone: 'ask',
          title: 'Your decisions up front',
          detail: 'Lists hard-to-undo choices separately so AI does not quietly decide for you.',
        },
        {
          tone: 'binary',
          title: 'Only the key places to check',
          detail: 'Highlights at most three important spots instead of every changed line.',
        },
      ],
    },
    footer: {
      releaseMeta: 'v0.1.2 · headers in KO, answers in your language',
      license: 'MIT License',
      links: {
        docs: 'Docs',
        quickstart: 'Quickstart',
        knownLimits: 'Known Limits',
        llmsTxt: '/llms.txt',
        github: 'GitHub',
      },
    },
  },

  ko: {
    lang: 'ko',
    meta: {
      title: 'assay-harness — AI가 끝낸 작업, 코드를 다 몰라도 바로 확인하세요',
      description:
        'AI가 작업을 마칠 때 정말 잘 돌아가는지, 내가 꼭 정해야 할 일은 없는지, 무엇을 확인하면 되는지 쉬운 요약 한 장으로 정리해 줍니다.',
    },
    nav: {
      homeAria: 'assay-harness 홈',
      primaryAria: '주요 탐색',
      mobileAria: '모바일 탐색',
      footerAria: '푸터 탐색',
      docs: '문서',
      quickstart: '빠른 시작',
      commands: '명령',
      github: 'GitHub',
      switchLangAria: '언어 선택',
      themeToggleLight: '라이트 모드로 전환',
      themeToggleDark: '다크 모드로 전환',
      skipToContent: '본문으로 건너뛰기',
    },
    hero: {
      eyebrow: 'Claude Code · Codex · agy 지원',
      h1Line1: 'AI가 끝낸 작업,',
      h1Line2: '코드를 다 몰라도 바로 확인하세요.',
      subhead:
        'AI가 작업을 마칠 때 정말 잘 돌아가는지, 내가 꼭 정해야 할 일은 없는지 쉬운 요약 한 장으로 정리해 줍니다.',
      ctaDocs: '공식 문서 보기',
      ctaQuickstart: '빠른 시작',
      cues: [
        {
          tone: 'pass',
          title: '통과 여부 한눈에 확인',
          detail: '실행한 검사의 통과 여부와 빠진 테스트가 없는지 바로 정리해 줍니다.',
        },
        {
          tone: 'ask',
          title: '내가 정할 일만 따로 모아 표시',
          detail: 'AI가 혼자 정하기 위험한 선택은 따로 빼서 한눈에 물어봅니다.',
        },
        {
          tone: 'binary',
          title: '꼭 볼 부분만 최대 3곳으로 압축',
          detail: '바뀐 내용을 전부 뒤지지 않아도 중요한 변경점만 빠르게 확인할 수 있습니다.',
        },
      ],
    },
    footer: {
      releaseMeta: 'v0.1.2 · 2026-12-02',
      license: 'MIT 라이선스',
      links: {
        docs: '문서',
        quickstart: '빠른 시작',
        knownLimits: '알려진 한계',
        llmsTxt: '/llms.txt',
        github: 'GitHub',
      },
    },
  },
};
