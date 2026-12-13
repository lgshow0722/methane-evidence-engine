# Carbon-Aware Kubernetes Platform

> 개인 오픈소스 프로젝트 기획서 | 2027년 1~3월 목표

## 1. 프로젝트 목적

Kubernetes 워크로드의 전력 소비량과 탄소배출량을 추정하고, 리소스 및 실행 시간을 최적화하여 에너지 낭비와 온실가스 배출을 줄인다. 기존 백엔드·분산시스템 경험을 활용하면서 Go, Kubernetes Operator, 에너지 데이터 분석 역량을 확보한다.

## 2. 핵심 기능

- Pod·Node·Namespace별 전력 소비량 추정
- 지역 및 시간대별 전력 탄소집약도 수집
- 워크로드별 탄소배출량 및 전력 비용 추정
- 과다 할당 CPU·메모리와 유휴 리소스 탐지
- 지연 가능한 배치 작업의 저탄소 시간대 실행 추천
- 최적화 전후 에너지·탄소·비용 비교
- 승인 기반 최적화 정책 및 변경 이력 관리

## 3. 아키텍처

```mermaid
flowchart TD
    A[Kubernetes Cluster] --> B[Kepler / Prometheus]
    B --> C[Go 분석 엔진]
    D[탄소집약도 API] --> C
    C --> E[정책 기반 최적화 엔진]
    E --> F[Grafana Dashboard]
    E --> G[승인 기반 Kubernetes Operator]
    G --> A
```

초기에는 읽기 전용 분석과 추천에 집중하고, 자동 변경은 검증 이후 도입한다. AI는 이상 탐지와 추천 설명에 활용하되 정책 검증 및 실행 권한은 결정론적 로직으로 통제한다.

## 4. 기술 스택

| 구성 | 기술 | 역할 |
|---|---|---|
| Backend | Go | 데이터 수집 및 분석 API |
| Controller | controller-runtime / Kubebuilder | Kubernetes Operator |
| Energy metrics | Kepler | 워크로드 에너지 추정 |
| Monitoring | Prometheus, Grafana | 지표 수집 및 시각화 |
| Carbon data | Electricity Maps 또는 대체 공급자 | 전력 탄소집약도 |
| Local environment | kind 또는 k3d | 기능 검증 |
| CI | GitHub Actions | 테스트 및 이미지 빌드 |

## 5. 3개월 로드맵

### 1월 — 전력 측정 MVP

- [ ] Go 프로젝트 및 로컬 Kubernetes 환경 구성
- [ ] Kepler, Prometheus 설치 및 지표 수집 검증
- [ ] CPU 부하 테스트 및 워크로드별 에너지 추정
- [ ] Grafana 기본 대시보드 구축

### 2월 — 탄소배출 분석

- [ ] 탄소집약도 API 연동 및 캐싱
- [ ] 시간 구간별 에너지와 탄소집약도 결합
- [ ] Namespace별 배출량 및 비용 리포트
- [ ] 과다 할당 리소스 탐지 및 추천 API

### 3월 — 최적화 및 공개

- [ ] 지연 가능한 배치의 실행 시간 추천
- [ ] Operator dry-run 및 승인 기반 실행
- [ ] 최적화 전후 반복 벤치마크
- [ ] README, 아키텍처, 재현 절차 작성 및 GitHub 공개

## 6. 측정 및 검증

탄소배출량(gCO₂e) = 구간별 전력 사용량(kWh) × 해당 구간 탄소집약도(gCO₂e/kWh)의 합계.

| 지표 | 검증 기준 |
|---|---|
| 에너지 | 동일 작업량 기준 kWh 비교 |
| 탄소 | 동일 지역·시간대 조건 또는 실제 실행 구간별 추정량 비교 |
| 성능 | 처리량, P95/P99, 오류율 비교 |
| 비용 | 전력 단가 또는 실제 클라우드 과금 기준 구분 |
| 안정성 | 정책 위반, 작업 지연, 롤백 가능 여부 |

Kepler 수치는 하드웨어와 환경에 따라 추정 오차가 발생할 수 있다. 로컬 가상화 환경에서는 실제 전력 센서 접근이 제한될 수 있으므로 가능하면 물리 서버 측정값으로 보정한다. 평균 탄소집약도를 이용한 배출량 추정과 실제 회피 배출량은 구분한다. Pod 리소스 할당량 감소만으로 물리적 전력 절감을 주장하지 않는다.

## 7. 운영 안전장치

- 운영 적용 전 보안·인프라 담당자 승인
- 초기 읽기 전용 RBAC 및 최소 권한 적용
- SLA, HPA, PDB 및 작업 마감 시간 준수
- 자동 변경은 dry-run, 승인, 감사 로그, 롤백을 전제로 수행
- 회사 데이터 및 소스코드는 허가 없이 개인 저장소에 공개하지 않음

## 8. 참고 오픈소스

- [Kepler](https://github.com/sustainable-computing-io/kepler)
- [Carbon Aware SDK](https://github.com/Green-Software-Foundation/carbon-aware-sdk)
- [Scaphandre](https://github.com/hubblo-org/scaphandre)
- [Electricity Maps](https://www.electricitymaps.com/)
- [Karpenter](https://github.com/kubernetes-sigs/karpenter)
- [Kubebuilder](https://book.kubebuilder.io/)

## 9. 확장 방향 및 커리어 가치

AI 데이터센터 전력 최적화, Green FinOps, 스마트그리드, 기업 탄소 측정 플랫폼으로 확장 가능하다. 직접 탄소를 제거하는 기술은 아니며 에너지 효율과 저탄소 전력 활용을 통해 배출 감소에 기여하는 프로젝트다.

첫 번째 목표는 사업화가 아니라 재현 가능한 측정 MVP와 공개 가능한 기술 포트폴리오 확보로 설정한다. API 이용 조건, 오픈소스 호환성 및 실제 절감 효과는 구현 단계에서 검증한다.

## 11. 기술 선정 ADR — 언어 및 도구 중립 원칙

기존 JVM 경력은 선정 조건이 아니다. 생태계, 운영 복잡도, 리소스 소비, 개발 속도, 유지보수성 및 검증 가능성을 기준으로 선택한다. 아래 평가는 정성적이며 실제 벤치마크는 아직 수행하지 않았다.

| 언어 | 강점 | 약점 | 결정 |
|---|---|---|---|
| Go | Kubernetes 공식 클라이언트, controller-runtime, 단일 바이너리 | ML 생태계 상대적 부족 | Core 및 Operator 채택 |
| Rust | 저수준 제어, 메모리 안전성, 효율 | 개발 복잡도 및 상대적으로 작은 K8s 생태계 | 수집기 병목 확인 시 검토 |
| Python | 시계열 분석, ML, OR-Tools | 런타임 및 배포 복잡도 | 예측·최적화 실험 단계에 선택적 도입 |
| Java/Kotlin | 성숙한 서버 생태계, JVM 생산성 | 이 프로젝트에서는 Go 대비 Operator 생태계 이점 부족 | 필수 아님, 요구사항 변경 시 재평가 |
| TypeScript | 웹 UI 생산성 | 저수준 계측에 부적합 | Grafana로 부족할 때 React UI 검토 |

### 단계별 도구 선택

- MVP: Go, Prometheus, Grafana, Kepler(환경 호환성 확인), kind 또는 k3d, GitHub Actions.
- Operator: controller-runtime/Kubebuilder, Helm, 최소 권한 RBAC.
- PostgreSQL: 정책·승인·감사 이력의 영속화가 필요한 시점에 도입. 시계열은 우선 Prometheus에 유지한다.
- Python 및 OR-Tools: 단순 규칙 기반 추천과 비교해 유의미한 개선이 확인될 때 도입한다. AI는 필수 의존성이 아니다.
- OpenTelemetry: 서비스 간 추적 필요 시 추가. Rust/eBPF 자체 수집기는 기존 도구로 해결되지 않는 병목이 확인될 때 검토한다.
- Kafka, 별도 BFF, 마이크로서비스 분리는 초기 범위에서 제외한다.

### 검증 게이트

1. 실제 Linux 노드에서 Kepler 및 하드웨어 계측 지원 여부 확인. macOS 가상화 환경은 기능 테스트용이며 실제 물리 전력 검증용으로 간주하지 않는다.
2. 가능하면 외부 전력계 또는 하드웨어 에너지 카운터로 추정치 교차 검증. 유휴 전력과 공유 자원 배분의 불확실성을 기록한다.
3. 탄소집약도 공급자의 지역별 데이터, 라이선스, 비용, 갱신 주기 및 평균/한계 배출계수 구분을 확인한다.
4. 동일 작업량과 SLO를 기준으로 반복 실험하며 플랫폼 자체 전력 오버헤드도 포함한다.
5. 추천 알고리즘은 규칙 기반을 기준선으로 두고, ML 및 최적화 솔버의 추가 효과가 입증될 때만 운영에 도입한다.

기술 버전은 구현 시점에 공식 지원 정책 및 호환성 매트릭스를 확인해 고정한다. 실측 전에는 탄소 절감 효과를 확정적으로 주장하지 않는다.
