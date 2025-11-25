.PHONY: generate-api generate clean-api

clean-api:
	rm -f internal/api/api.gen.go

generate-api:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.5.1 \
		--config=./tools/oapi-codegen.yml \
		openapi.yml

generate: generate-api