# Methane Evidence Engine (MEE)

공개 관측 데이터로 메탄 배출량의 불확실성과 관측 공백을 분석하고, 추가 조사 우선순위를 산출하는 연구형 오픈소스 프로젝트.

- 상태: 연구 제안 / 구현 전. 4주 타당성 검증 후 개발 여부를 정한다.
- 기획서: [docs/plan.md](docs/plan.md)
- 기술 스택 결정: [docs/adr/0001-tech-stack.md](docs/adr/0001-tech-stack.md)

## 연구 질문

제한된 관측 예산에서 어떤 시설을 추가 조사해야 배출량 불확실성을 가장 효과적으로 줄일 수 있는가?

초기 대상은 데이터 접근성이 확인된 폐기물 매립지 최대 10곳이다.

## 이 프로젝트가 하지 않는 것

- 메탄을 직접 제거하지 않는다. 현장 조사와 감축 조치의 우선순위를 돕는다.
- 시설의 위법성이나 허위 신고를 판정하지 않는다. 높은 우선순위는 "더 조사할 가치가 있다"는 뜻이다.
- 분석 결과를 실제 온실가스 감축량으로 표기하지 않는다.
- 유효 미검출을 배출량 0 으로 취급하지 않는다.

## 구조

```
src/mee         분석 엔진 패키지
tests           데이터 계약 · 불변식 테스트
docs/plan.md    기획서
docs/adr        설계 결정 기록
```

연구가 진행되면서 `ingestion`, `normalization`, `attribution`, `uncertainty`, `prioritization`, `evaluation`, `reporting` 하위 패키지와 `docs/research.md`, `docs/data-catalog.md` 가 추가된다(기획서 §12).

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

원본 데이터(`data/raw/`)와 API 키는 커밋하지 않는다. 출처별 이용 조건을 확인하기 전까지 공개 가능한 합성 테스트 자료만 저장소에 둔다.
