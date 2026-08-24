CLUSTER  := csi-dev
IMAGE    := localdir-csi:dev

.PHONY: test run kind-up kind-down build load deploy logs clean

test:
	go test ./... -v

run:
	mkdir -p ./csi ./data
	go run ./cmd/localdir-csi -endpoint=unix:./csi/csi.sock -data-dir=./data

kind-up:
	kind create cluster --name $(CLUSTER)

kind-down:
	kind delete cluster --name $(CLUSTER)

build:
	docker build -t $(IMAGE) .

load: build
	kind load docker-image $(IMAGE) --name $(CLUSTER)

deploy: load
	kubectl apply -f deploy/

logs:
	kubectl logs -l app=localdir-csi -c localdir-csi --tail=100 -f

clean: kind-down
	rm -f deploy/*.generated.yaml

sanity-run:
	mkdir -p ./csi ./data
	go run ./cmd/localdir-csi \
		-endpoint unix://$(CURDIR)/csi/csi.sock \
		-data-dir $(CURDIR)/data

integration-test:
	go test -tags=integration ./test/integration/... -v -timeout 5m
