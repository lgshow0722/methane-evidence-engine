# Carbon-Aware Kubernetes Platform

Kubernetes 워크로드의 전력 소비량·탄소배출량을 추정하고 최적화를 추천하는 개인 오픈소스 프로젝트.
기획서: [docs/plan.md](docs/plan.md)

## 구조

```
cmd/analyzer       읽기 전용 분석 API (/healthz, /api/v1/energy/namespaces?window=1h)
internal/carbon    gCO2e = Σ kWh × gCO2e/kWh
internal/prom      Prometheus instant query 클라이언트 (stdlib)
internal/energy    Kepler 지표 → Namespace별 에너지 집계
deploy/kind        로컬 kind 클러스터 (control-plane 1 + worker 1)
deploy/monitoring  kube-prometheus-stack values
deploy/kepler      Kepler values (로컬은 fake meter)
deploy/load        CPU 부하 워크로드
```

## 로컬 실행

필요 도구: Go, Docker, kind, kubectl, helm.

```sh
make test          # 단위 테스트
make env-up        # kind + Prometheus/Grafana + Kepler
make load-up       # CPU 부하 워크로드
make prom-forward  # 별도 터미널: Prometheus :9090
make run           # analyzer :8080
curl 'localhost:8080/api/v1/energy/namespaces?window=15m'
make cluster-down
```

macOS 의 kind 는 RAPL/hwmon 센서가 없어 Kepler fake meter 를 쓴다. 수치는 기능 검증용이며 실제 전력 검증은 물리 Linux 노드에서 한다.
