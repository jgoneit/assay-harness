# assay-harness

에이전트가 끝낸 변경을 사람이 **브리프 한 장**으로 60초 안에 믿을지 정하게 돕는 Go 바이너리 1개와 스킬 1개.

- `assay-harness verify -- <cmd>`: 깨끗한 커밋에서 검증 명령을 돌리고, 기계가 확인한 사실(HEAD, 통과 여부, 테스트 변경, 브리프 참조)을 `.assay-harness/brief.md` 맨 위에 쓴다. 테스트는 파일 이름과 폴더로만 가려낸다. 제품 파일 안의 테스트(Rust `#[cfg(test)]` 등)는 `other`로 센다.
- `assay-harness review --reviewer <claude|codex|agy>`: 위험한 변경에만, 다른 모델이 커밋된 HEAD의 읽기 전용 스냅샷에서 리뷰하고 리포트를 `.assay-harness/reviews/`에 쓴다. `verify`의 사실 줄이 그 리뷰가 지금 HEAD 것인지 보여 준다.

**상태**: v0.1.0 — `verify`, 브리프, 스킬, `review` (2026-12-01). 알려진 한계는 [이슈](https://github.com/jgoneit/assay-harness/issues)에 있다. Jaekit v1(`ha`, `spar`)을 대신하는 새 제품이다. 라이선스: [MIT](LICENSE).

## 설치 (macOS·Linux)

1. 바이너리(Go 1.26 이상): `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest`. Go 없이 쓰려면 [Releases](https://github.com/jgoneit/assay-harness/releases)에서 darwin·linux(amd64·arm64) 바이너리를 받아 `SHA256SUMS`로 확인한다
2. 스킬은 쓰는 호스트에 하나씩 설치한다.
   - Claude Code: `claude plugin install assay-harness --marketplace jgoneit/assay-harness`
   - Codex: `codex plugin marketplace add jgoneit/assay-harness --ref main`, 이어서 `codex plugin add assay-harness@assay-harness`
   - agy: `agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin`
3. 브리프는 커밋하지 않는다. `git check-ignore -q .assay-harness/brief.md`가 실패하는 저장소에서는 `.assay-harness/`를 `git rev-parse --git-path info/exclude`가 알려 주는 파일에 넣는다(linked worktree에서도 맞는 경로).

| 문서 | 내용 |
| --- | --- |
| [docs/design.md](docs/design.md) | 결정 요약, 세 제안의 쟁점과 결정, 기술 스택, 명령 계약, 브리프 형식, 비목표 |
| [docs/workflow.md](docs/workflow.md) | 역할, 단계와 관문, PR 흐름, 검증 명령, 첫 10 작업일, 오너 결정 |
| [AGENTS.md](AGENTS.md) | 이 저장소에서 일하는 에이전트용 규칙 |
