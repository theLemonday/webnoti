generate:
	oapi-codegen --config oapi-codegen.yaml api/openapi.yaml
	# cd web && npx openapi-typescript ../../api/openapi.yaml -o src/api/schema.gen.ts

build: generate
	cd web && npm run build
	go build -o bin/server ./cmd/server
