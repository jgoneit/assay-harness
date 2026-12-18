# 작업 방식 (v0.3)

`assay-harness` 저장소 자체를 유지보수할 때의 작업 규칙이다. 제품 설계는 [design.md](design.md).

## 1. 원칙

- **코드 0줄 유지**: 이 저장소는 순수 마크다운 스킬 플러그인과 정적 문서 사이트(`site/`)만 관리한다. Go 바이너리나 호스트 훅을 다시 들이지 않는다.
- **한 조각 = 한 브랜치 = 한 PR**: `feat/<slug>` 또는 `fix/<slug>` 브랜치에서 작업하고, `$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md`를 작성해 `gh pr create --body-file`로 제출한다.
- **공개 위생**: `.local/`은 Git 무시 경로이며 커밋·PR·문서에 대화 원문, 로컬 경로, 사용자 이름, 비공개 저장소명을 적지 않는다.

## 2. 검증 명령

```sh
scripts/check.sh
npm --prefix site run verify   # site/ 변경 시
```

`scripts/check.sh`는 CI(`ubuntu-latest`, `macos-latest`)에서 그대로 실행되며 다음을 강제한다.
- 추적 중인 `.go` 파일 및 `go.mod` 0개
- `AGENTS.md` ≤ 80줄, `plugin/skills/assay-harness/SKILL.md` ≤ 80줄, `plugin/skills/architect/SKILL.md` ≤ 35줄, 나머지 선택 스킬 각 ≤ 50줄
- 모든 `SKILL.md`의 유효한 YAML frontmatter(`name`, `description`) 및 은퇴한 바이너리 CLI 호출 부재
- 3개 호스트 플러그인 매니페스트 및 `.claude-plugin/marketplace.json` 버전 일치

## 3. 리뷰와 배포

- 스킬·매니페스트·`scripts/check.sh`·`site/` 보안/빌드 변경(Track 2)은 구현 서사를 제외한 `git diff main..HEAD`와 `AGENTS.md`/`REVIEW.md`를 네이티브 읽기 전용 서브에이전트 1회에 넘겨 검토한 뒤 머지한다.
- 로컬 `agy` 동기화: `./scripts/sync-local.sh && agy plugin validate --strict ~/.gemini/config/plugins/assay-harness`.
- `main` 머지 후 Claude Code·Codex는 각 호스트의 마켓플레이스 업데이트 명령으로 갱신하며, GitHub Pages(`site/`)는 `pages.yml`이 자동 배포한다.
