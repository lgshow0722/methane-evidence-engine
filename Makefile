CLUSTER        ?= carbon-aware
KPS_VERSION    ?= 96.2.1
KEPLER_VERSION ?= 0.14.3

.PHONY: build test vet run cluster-up cluster-down monitoring-up kepler-up env-up load-up prom-forward grafana-forward

build:
	go build -o bin/analyzer ./cmd/analyzer

test:
	go test ./...

vet:
	go vet ./...

run: build
	./bin/analyzer --prometheus-url http://localhost:9090

cluster-up:
	kind create cluster --config deploy/kind/cluster.yaml

cluster-down:
	kind delete cluster --name $(CLUSTER)

monitoring-up:
	helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
	helm upgrade --install kps prometheus-community/kube-prometheus-stack --version $(KPS_VERSION) \
		-n monitoring --create-namespace -f deploy/monitoring/values.yaml --wait

kepler-up:
	helm upgrade --install kepler oci://quay.io/sustainable_computing_io/charts/kepler --version $(KEPLER_VERSION) \
		-n kepler --create-namespace -f deploy/kepler/values.yaml --wait

env-up: cluster-up monitoring-up kepler-up

load-up:
	kubectl apply -f deploy/load/cpu-stress.yaml

prom-forward:
	kubectl -n monitoring port-forward svc/kps-kube-prometheus-stack-prometheus 9090:9090

grafana-forward:
	kubectl -n monitoring port-forward svc/kps-grafana 3000:80
