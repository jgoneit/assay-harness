# assay-harness

에이전트가 끝낸 변경을 사람이 **브리프 한 장**으로 60초 안에 믿을지 정하게 돕는 Go 바이너리 1개와 스킬 1개.

- `assay-harness verify -- <cmd>`: 깨끗한 커밋에서 검증 명령을 돌리고, 기계가 확인한 사실(HEAD, 통과 여부, 테스트 변경, 브리프 참조)을 `.assay-harness/brief.md` 맨 위에 쓴다.
- `assay-harness review --reviewer <claude|codex|agy>` (Phase 2, 아직 없음): 위험한 변경에만, 다른 모델이 격리된 스냅샷에서 읽기 전용으로 리뷰한다.

**상태**: Phase 1 진행 중 — `verify`와 브리프 갱신까지 (2026-11-30). Jaekit v1(`ha`, `spar`)을 대신하는 새 제품이다. 라이선스: [MIT](LICENSE).

| 문서 | 내용 |
| --- | --- |
| [docs/design.md](docs/design.md) | 결정 요약, 세 제안의 쟁점과 결정, 기술 스택, 명령 계약, 브리프 형식, 비목표 |
| [docs/workflow.md](docs/workflow.md) | 역할, 단계와 관문, PR 흐름, 검증 명령, 첫 10 작업일, 오너 결정 |
| [AGENTS.md](AGENTS.md) | 이 저장소에서 일하는 에이전트용 규칙 |
