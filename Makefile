.PHONY: install-deploy run-docker-testnet stop-docker-testnet build-docker-testnet run-docker-mainnet stop-docker-mainnet build-docker-mainnet

install-deploy:
	@sudo ln -sf $(CURDIR)/tools/deploy/deploy /usr/local/bin/deploy
	@grep -qF 'tools/deploy/WELCOME.md' ~/.bashrc 2>/dev/null || echo '[ -t 1 ] && cat $(CURDIR)/tools/deploy/WELCOME.md' >> ~/.bashrc
	@echo "Installed: run 'deploy' (SODAX_COMPOSE_FILE=docker-compose-testnet.yml for testnet)"

run-docker-testnet:
	@echo "Starting xcallscan on testnet (dev)"
	@docker compose -f docker-compose-testnet.yml up -d

stop-docker-testnet:
	@echo "Stopping xcallscan on testnet (dev)"
	@docker compose -f docker-compose-testnet.yml down

build-docker-testnet:
	@echo "Building xcallscan on testnet (dev)"
	@docker compose -f docker-compose-testnet.yml build --no-cache

run-docker-mainnet:
	@echo "Starting xcallscan on mainnet (dev)"
	@docker compose -f docker-compose-mainnet.yml up -d

stop-docker-mainnet:
	@echo "Stopping xcallscan on mainnet (dev)"
	@docker compose -f docker-compose-mainnet.yml down

build-docker-mainnet:
	@echo "Building xcallscan on mainnet (dev)"
	@docker compose -f docker-compose-mainnet.yml build --no-cache
