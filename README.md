# Korea Energy Optimizer

한국형 재생에너지 최적화 엔진. 제주도 재생에너지 출력제어 문제를 첫 번째 연구 대상으로 삼는 개인 오픈소스 프로젝트.

- 상태: 초기 기획 / 가설 검증 전. 아직 최적화 결과가 없다.
- 기획서: [docs/plan.md](docs/plan.md)
- 기술 스택 결정: [docs/adr/0001-tech-stack.md](docs/adr/0001-tech-stack.md)

## 연구 질문

제주 지역의 기상·발전·수요 데이터를 활용해 ESS 충·방전을 최적화하면, 기존 운영 방식보다 재생에너지 출력제어를 얼마나 줄일 수 있는가?

이 프로젝트의 결과는 오프라인 시뮬레이션이다. 실제 계통 효과나 실제 탄소 감축 실적이 아니다.

## 구조

```
src/energy_optimizer   최적화 엔진 패키지
tests                  단위 · 불변식 테스트
docs/plan.md           기획서
docs/adr               설계 결정 기록
```

로드맵이 진행되면서 `ingestion`, `models`, `optimization`, `simulation`, `evaluation` 하위 패키지가 추가된다(기획서 §9).

## 개발

필요 도구: [uv](https://docs.astral.sh/uv/). Python 3.14 는 uv 가 설치한다.

```sh
uv sync                      # 가상환경과 의존성 설치
uv run pytest                # 테스트
uv run ruff format           # 포맷
uv run ruff check            # 린트
uv run mypy                  # 타입 검사
```

## 데이터

원본 데이터(`data/raw/`)는 출처별 이용 조건을 확인하기 전까지 커밋하지 않는다. 공개 가능한 샘플만 `data/` 에 둔다.
