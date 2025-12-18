.PHONY: dockers
dockers: elasticsearch opensearch fluentbit

.PHONY: elasticsearch
elasticsearch:
	docker run -d --name elasticsearch -p 9200:9200 -p 9300:9300 -e "discovery.type=single-node" -e "cluster.routing.allocation.disk.threshold_enabled=false" -e ELASTIC_PASSWORD=changeme elasticsearch:9.2.2

.PHONY: opensearch
opensearch:
	docker run -d --name opensearch -p 9201:9200 -p 9600:9600 -e "discovery.type=single-node" -e OPENSEARCH_INITIAL_ADMIN_PASSWORD=strong-P@ssw0rd opensearchproject/opensearch:3.3.2

.PHONY: fluentbit
fluentbit:
	docker run -d --name fluentbit -p 9202:9200 fluent/fluent-bit:4.2.1 -i elasticsearch -p port=9200 -o stdout
	docker ps

.PHONY: cleanup
cleanup:
	docker rm -f elasticsearch opensearch fluentbit

