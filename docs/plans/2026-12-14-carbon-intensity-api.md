# 탄소집약도 API 연동 및 캐싱 — 2026-12-14

## 기본 정보

- 업무 구분: 신규 개발
- 로드맵: [docs/plan.md](../plan.md) §5 2월 — "탄소집약도 API 연동 및 캐싱"
- 후속 항목(이 문서 범위 밖): "시간 구간별 에너지와 탄소집약도 결합", "Namespace별 배출량 및 비용 리포트"
- 관련 경로: `internal/intensity/`(신규), `internal/intensity/electricitymaps/`(신규), `cmd/analyzer/main.go`, `Makefile`, `README.md`
- 예상 공수: 2~3일 (신규 패키지 2개 + 엔드포인트 1개 + 테스트)

## 배경 / 목적 / 기대 결과

**배경**
- 현재 analyzer 는 Kepler 지표로 Namespace별 에너지(J, kWh)만 계산한다(`internal/energy/namespace.go`).
- 배출량 공식 `gCO2e = Σ kWh × gCO2e/kWh` 은 `internal/carbon` 에 이미 있다. 입력 타입 `carbon.Interval{EnergyKWh, IntensityGPerKWh}` 도 정의돼 있으나, 탄소집약도를 공급하는 곳이 없다.

**목적**
- 지역(zone)·시간 구간별 전력 탄소집약도(gCO2eq/kWh)를 외부 API 에서 가져와 캐싱하고, 다음 단계(에너지와 결합)에서 바로 쓸 수 있는 형태로 제공한다.

**기대 결과**
- `GET /api/v1/carbon/intensity?window=24h` 가 설정된 zone 의 시간별 탄소집약도를 반환한다.
- API 키가 없어도 고정값(static) 공급자로 로컬 개발·CI 가 동작한다.
- 공급자는 인터페이스 뒤에 있어 Electricity Maps 외 공급자로 교체할 수 있다.

**범위**
- 포함: 공급자 인터페이스, Electricity Maps v5 클라이언트, static 공급자, 인메모리 캐시, 조회 엔드포인트, 설정(flag·환경변수), 문서
- 제외: 에너지와의 시간 구간 결합, 배출량 리포트, 예측(forecast) 데이터, 한계 배출계수(marginal), 클러스터 배포 매니페스트

## 공급자 선정

| 후보 | 확인한 내용 | 판단 |
|---|---|---|
| Electricity Maps v5 | 시간별 실측 범위 조회 엔드포인트 있음, `auth-token` 헤더, 응답 단위 `gCO₂eq/kWh`. 개인·비상업용 무료 토큰 있음(아래 "확인 필요" 참고) | **채택** — docs/plan.md 기술 스택과 일치 |
| WattTime v3 | 한계 배출계수(MOER) 중심. 무료 플랜은 한 지역(CAISO_NORTH)으로 제한된다는 서술, `/v3/historical` 은 구독자 전용 | 보류 — 한계 배출계수는 별도 과제 |
| Carbon Aware SDK | WattTime·Electricity Maps 를 감싸는 .NET 기반 SDK/Web API | 제외 — 별도 런타임 추가 대비 이점이 작다 |

### Electricity Maps v5 — 확인한 사실 (공식 문서)

- 기본 URL `https://api.electricitymaps.com/v5`, 인증 헤더 `auth-token: <key>` ([Authorization](https://app.electricitymaps.com/docs/quickstart/authorization))
- 범위 조회: `GET /v5/carbon-intensity/actuals/range` ([Range](https://app.electricitymaps.com/docs/reference/sustainability/carbon-intensity/actuals/range))
  - 필수 `start`, `end` (ISO 8601, 양 끝 포함)
  - 선택 `zone`(예 `KR`), `temporalGranularity`(기본 `hourly`), `disableEstimations`(기본 false)
  - `emissionFactorType` 은 `lifecycle` 만, `flowTraced` 는 `true` 만 허용 — 다른 값은 400
  - 한 요청 최대 범위: `hourly` 10일, `daily` 365일, `15_minutes` 4일, `5_minutes` 3일
- 응답: 최상위 `zone`, `unit`(`gCO₂eq/kWh`), `temporalGranularity`, `data[]`
  - 각 데이터포인트: `datetime`, `value`, `isEstimated`, `estimationMethod`, `updatedAt`, `source`, `isResampled`
  - **데이터가 없는 시각은 `null` 값으로 온다**(v4 는 항목 생략 또는 404) ([Migrating from v4](https://app.electricitymaps.com/docs/guides/migrating-from-v4))
- v4 의 `/history`(최근 24시간)는 v5 에서 `actuals/range` 로 대체됐다.

### 확인 필요 (구현 착수 전, 무료 토큰 발급 후 직접 확인)

- [ ] 무료 토큰으로 `zone=KR` 의 `actuals/range` 가 열리는가 (무료 플랜은 일부 zone·엔드포인트로 제한된다는 서술만 확인됨)
- [ ] 무료 플랜의 호출 한도 (제3자 자료에 하루 50·100건 등 서로 다른 수치 — 공식 수치 미확인)
- [ ] 표기 의무(attribution) 문구와 비상업 조건이 공개 저장소·README 사용에 문제없는가
- 위 항목이 막히면: static 공급자로 계속 진행하고, 공급자 교체는 후속 과제로 넘긴다.

## TODO

☐ **분석**
  - 현재 동작: 에너지 조회만 존재(`internal/energy`), 탄소집약도 입력 없음
  - 무료 토큰 발급 후 위 "확인 필요" 3개 항목 확인, 결과를 이 문서 "진행 내역"에 기록

☐ **설계**
  - `internal/intensity` — 외부 I/O 없는 타입·인터페이스·캐시
    ```go
    // Point 는 한 시간 구간의 탄소집약도다. 값이 없으면 Valid=false.
    type Point struct {
        Start       time.Time // 구간 시작(UTC, 정시)
        GPerKWh     float64
        Valid       bool
        IsEstimated bool
    }
    type Series struct {
        Zone     string
        Provider string // "electricitymaps" | "static"
        Points   []Point
    }
    type Provider interface {
        Hourly(ctx context.Context, start, end time.Time) (Series, error)
    }
    ```
  - `internal/intensity/electricitymaps` — v5 HTTP 클라이언트. 이 API 에 HTTP 를 거는 유일한 패키지
  - `internal/intensity` 의 `Static`(고정값) 공급자와 `Cached` 데코레이터
  - 단위: 필드명에 `GPerKWh` — `carbon.Interval.IntensityGPerKWh` 와 같은 단위·이름 규칙
  - 시간: 모든 경계를 UTC 정시로 내림(`Truncate(time.Hour)`). 끝난 구간만 다룬다 — `start = trunc(now) - window`, `end = trunc(now) - 1h`(API 의 `end` 는 포함). window 24h → Point 24개
  - `null` 처리: `Valid=false` 로 보존한다. 0 으로 채우지 않는다(0 은 "무탄소"로 잘못 읽힌다)
  - 캐시: zone + 정시 단위 키, 인메모리. 최근 48시간 이내 구간은 TTL 1시간(추정값이 실측으로 갱신될 수 있음), 그 이전은 TTL 24시간. 시계는 주입(`now func() time.Time`)해 테스트 가능하게
  - 범위 제한: 이번 과제는 `window` 최대 10일(`hourly` 1회 요청 한도). 그 이상은 400
  - API 계약:
    ```
    GET /api/v1/carbon/intensity?window=24h
    200 {
      "zone": "KR", "provider": "electricitymaps", "unit": "gCO2eq/kWh",
      "emissionFactorType": "lifecycle",
      "points": [{"start": "2026-12-14T00:00:00Z", "gPerKWh": 412.3, "isEstimated": false}, ...]
    }
    ```
    값이 없는 구간은 `"gPerKWh": null`. 400 = 잘못된 window, 502 = 공급자 실패
  - 설정:
    - `--intensity-provider electricitymaps|static` (기본 `static`)
    - `--intensity-zone` (기본 `KR`)
    - `--static-intensity-g-per-kwh` (기본값은 출처를 밝힐 수 있는 공개 평균값으로 정하고 README 에 출처를 적는다 — 근거 없는 수치 금지)
    - 토큰은 **환경변수 `ELECTRICITYMAPS_API_TOKEN` 만**. flag 로 받지 않는다(프로세스 목록 노출 방지). 로그에 출력하지 않는다
    - `electricitymaps` 를 골랐는데 토큰이 없으면 시작 시 즉시 실패

☐ **구현**
  - `internal/intensity/intensity.go` — `Point`, `Series`, `Provider`, 시간 정규화 헬퍼, `ErrInvalidRange`
  - `internal/intensity/static.go` — 고정값 공급자
  - `internal/intensity/cache.go` — `Cached` 데코레이터 (`sync.Mutex`, 주입 시계)
  - `internal/intensity/electricitymaps/client.go`
    - `http.Client{Timeout: 10 * time.Second}`, `context` 전파
    - `GET {base}/carbon-intensity/actuals/range?zone=&start=&end=&temporalGranularity=hourly`
    - `value` 는 `*float64` 로 디코드해 `null` 구분
    - 응답 `unit` 이 `gCO₂eq/kWh` 가 아니면 에러(단위가 조용히 바뀌는 것을 막는다)
    - 401/403 → 인증 에러, 429 → 한도 초과 에러, 그 외 비 2xx → 상태코드 포함 에러. 응답 본문은 일부만 에러에 포함
    - 기본 URL 은 생성자 인자로 받아 테스트에서 `httptest.Server` 로 교체
  - `cmd/analyzer/main.go` — 위 flag/env 파싱, 공급자 조립, `GET /api/v1/carbon/intensity` 핸들러. window 검증은 `energy` 의 패턴을 재사용하거나 공통 헬퍼로 뺀다
  - `Makefile` — `run` 은 static 유지. 실 API 확인용 `run-emaps` 타깃(토큰은 환경변수에서)

☐ **테스트**
  - `electricitymaps`: `httptest.Server` 로 문서의 응답 예시를 고정 데이터로 사용
    - 정상: 시간별 3포인트 → `GPerKWh` 값·`Start` 일치
    - `null` 값 포함 → 해당 Point `Valid=false`
    - `unit` 불일치 → 에러
    - 401·429·500 → 각각 구분된 에러
    - 요청 검증: `auth-token` 헤더, `zone`·`start`·`end`·`temporalGranularity=hourly` 쿼리
    - 타임아웃·컨텍스트 취소
  - `intensity`:
    - 시간 정규화: `10:37` → `10:00`. now=`10:37`, window 24h → `start` 전날 `10:00`, `end` `09:00`, Point 24개
    - `Cached`: 같은 구간 재조회 시 하위 공급자 호출 0회, TTL 경과 후 재호출(주입 시계)
    - window 10일 초과 → `ErrInvalidRange`
  - 손계산 기대값(후속 결합 과제 대비): 1.8e7 J = 5 kWh, 5 kWh × 400 gCO2eq/kWh = 2,000 gCO2e
  - `cmd/analyzer`: 핸들러 테스트 — 400(잘못된 window), 502(공급자 에러), 200 응답 JSON 필드

☐ **검증**
  - `gofmt -l .` 출력 없음, `go vet ./...`, `go build ./...`, `go test -race ./...` 통과 (CI 와 같은 집합 + race)
  - 수동 스모크(사용자 토큰 필요, CI 제외): `ELECTRICITYMAPS_API_TOKEN=… make run-emaps` → `curl 'localhost:8080/api/v1/carbon/intensity?window=24h'`
  - kind 클러스터 실측: 불필요(Prometheus·Kepler 와 무관)
  - 물리 노드: 불필요

☐ **문서**
  - README — 구조에 `internal/intensity` 추가, 새 엔드포인트, flag·환경변수, 토큰 발급 안내, Electricity Maps 표기 문구, static 기본값의 출처
  - docs/plan.md §5 2월 "탄소집약도 API 연동 및 캐싱" 체크 — 구현·검증 완료 후에만

## Check List

☐ 패키지 경계 유지 (carbon 순수 / prom 만 Prometheus HTTP / electricitymaps 만 Electricity Maps HTTP / cmd 배선)
☐ 단위가 이름에 드러남 (`GPerKWh`), 응답 단위 검증
☐ 입력 검증 (window 패턴·최대 10일)
☐ HTTP 타임아웃 · context 전파
☐ 새 외부 의존 없음 (stdlib 만)
☐ 토큰은 환경변수, 로그·에러·저장소에 노출되지 않음
☐ `null` 을 0 으로 채우지 않음
☐ lifecycle 평균 배출계수임을 응답·README 에 명시, 한계 배출계수·회피 배출량과 구분
☐ 추정치를 확정 절감으로 표현하지 않음
☐ 클러스터 변경 없음 (해당 없음)

## 진행 내역

### 2026/12/14
- 작업 문서 작성. Electricity Maps v5 엔드포인트·응답 형식은 공식 문서로 확인. 무료 플랜의 KR 지원·호출 한도는 미확인(토큰 발급 후 확인)
- **보류** — 프로젝트 방향 재검토 중. [CI 에너지 회귀 감지 실현성 실험](2026-12-14-energy-regression-feasibility.md) 결과에 따라 진행 여부를 정한다

## 이슈

- 무료 플랜에서 KR zone 이 막혀 있으면 실 API 연동 검증이 불가 → static 공급자로 진행하고 공급자 교체를 별도 과제로 분리
