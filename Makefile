include help.mk

ROOT_DIR := $(dir $(realpath $(firstword $(MAKEFILE_LIST))))
IMAGE_NAME := todomanager
MOCK_IMAGE_NAME := todomanager-mock
IMAGE_VERSION := latest
CHART_DIR := $(ROOT_DIR)charts/$(IMAGE_NAME)
K3D_REGISTRY := localhost:5000
K3D_CLUSTER_CONFIG := $(ROOT_DIR)k3d/clusterconfig.yaml
E2E_VALUES := $(ROOT_DIR)test/e2e/values.e2e.yaml
E2E_MANIFESTS := $(ROOT_DIR)test/e2e/manifests/

.DEFAULT_GOAL := help

.PHONY: tidy
tidy: ## tidy Go module dependencies
	go mod tidy

.PHONY: test
test: ## run unit and integration tests (excludes e2e build tag)
	go test ./...

.PHONY: lint
lint: ## run golangci-lint
	golangci-lint run ./...

.PHONY: build
build: ## compile all binaries
	go build ./...

.PHONY: build-docker
build-docker: ## build both Docker images locally
	@docker build --build-arg CMD=$(IMAGE_NAME) -t $(IMAGE_NAME):$(IMAGE_VERSION) $(ROOT_DIR)
	@docker build --build-arg CMD=mockserver   -t $(MOCK_IMAGE_NAME):$(IMAGE_VERSION) $(ROOT_DIR)

.PHONY: generate-helm-docs
generate-helm-docs: ## regenerate charts/todomanager/README.md from annotated values.yaml
	@docker run --rm --volume "$(ROOT_DIR)charts:/helm-docs" jnorwood/helm-docs:latest

.PHONY: start-cluster
start-cluster:
	@k3d cluster create --config $(K3D_CLUSTER_CONFIG)

.PHONY: push-k3d
push-k3d: ## build and push both Docker images to the local k3d registry
	@docker build --build-arg CMD=$(IMAGE_NAME) -t $(IMAGE_NAME):$(IMAGE_VERSION) $(ROOT_DIR)
	@docker tag $(IMAGE_NAME):$(IMAGE_VERSION) $(K3D_REGISTRY)/$(IMAGE_NAME):$(IMAGE_VERSION)
	@docker push $(K3D_REGISTRY)/$(IMAGE_NAME):$(IMAGE_VERSION)
	@docker build --build-arg CMD=mockserver -t $(MOCK_IMAGE_NAME):$(IMAGE_VERSION) $(ROOT_DIR)
	@docker tag $(MOCK_IMAGE_NAME):$(IMAGE_VERSION) $(K3D_REGISTRY)/$(MOCK_IMAGE_NAME):$(IMAGE_VERSION)
	@docker push $(K3D_REGISTRY)/$(MOCK_IMAGE_NAME):$(IMAGE_VERSION)

.PHONY: start-k3d
start-k3d: start-cluster push-k3d ## create k3d cluster, deploy mock, and install chart for E2E
	@kubectl apply -f $(E2E_MANIFESTS)
	@helm upgrade --install $(IMAGE_NAME) $(CHART_DIR) -f $(E2E_VALUES)

.PHONY: stop-k3d
stop-k3d: ## delete the k3d cluster
	@k3d cluster delete --config $(K3D_CLUSTER_CONFIG)

.PHONY: restart-k3d
restart-k3d: stop-k3d start-k3d ## restart the k3d cluster from scratch

.PHONY: e2e
e2e: start-k3d ## run full E2E: deploy to k3d, trigger job, assert results
	@echo "Waiting for mock server to be ready..."
	@kubectl rollout status deployment/todoist-mock --timeout=60s
	@echo "Starting port-forward for mock assertions..."
	@kubectl port-forward svc/todoist-mock 8081:8080 &
	@sleep 2
	@echo "Triggering CronJob manually..."
	@kubectl create job --from=cronjob/$(IMAGE_NAME) $(IMAGE_NAME)-e2e
	@kubectl wait --for=condition=complete job/$(IMAGE_NAME)-e2e --timeout=120s
	@echo "Running E2E assertions..."
	@MOCK_URL=http://localhost:8081 go test -tags e2e -v $(ROOT_DIR)test/e2e/...
	@pkill -f "kubectl port-forward svc/todoist-mock" || true
