.PHONY: up down logs debug test test-api test-py typecheck clean

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f api web book-metadata-service

debug:
	docker compose -f docker-compose.yml -f docker-compose.debug.yml up --build

test: test-api test-py typecheck

test-api:
	cd api && go test -v -race ./...

test-py:
	cd book_metadata_service && PYTHONPATH=. python3 -m unittest discover -s tests -v

typecheck:
	cd web && bun run typecheck

clean:
	docker compose down -v --remove-orphans
	@docker compose rm -f 2>/dev/null || true
	@docker system prune -af --filter "label=com.docker.compose.project=book_boy" 2>/dev/null || true
