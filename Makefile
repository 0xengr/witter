# ─────────────────────────────────────────────────────────────────────────────
#  witter · developer tasks
# ─────────────────────────────────────────────────────────────────────────────

# Local development. The API reads DATABASE_URL from the environment.
DATABASE_URL ?= postgres://witter:witter@localhost:5432/witter?sslmode=disable&connect_timeout=5
export DATABASE_URL

# Postgres inside docker compose (service name, not container name — works
# even if compose prefixes the container differently).
PG_SERVICE ?= postgres
PG_USER    ?= witter
PG_DB      ?= witter

.DEFAULT_GOAL := help

# Palette
RESET  := \033[0m
BOLD   := \033[1m
DIM    := \033[2m
BLUE   := \033[34m
CYAN   := \033[36m
GREEN  := \033[32m
RED    := \033[31m

# A tiny braille spinner — the animation in this Makefile.
FRAMES := ⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏

# Run a command while twirling a spinner. The command's output is held back
# and printed only after the spinner is cleared, so they never collide on
# the same terminal line. Usage: $(call spin, <shell command>)
define spin
	@( \
	  twirl() { while :; do for f in $(FRAMES); do printf '\r  %s  ' "$$f"; sleep 0.08; done; done; }; \
	  twirl & pid=$$!; \
	  out=$$( { $(strip $(1)); } 2>&1 ); rc=$$?; \
	  kill $$pid 2>/dev/null; wait $$pid 2>/dev/null; \
	  printf '\r\033[2K'; \
	  [ -n "$$out" ] && printf '%s\n' "$$out"; \
	  exit $$rc \
	)
endef

.PHONY: help up down run test bruno db-shell db-tables db-read db-q

help: ## Show this help
	@printf '\n  $(BOLD)witter$(RESET)  $(DIM)· developer tasks$(RESET)\n\n'
	@grep -hE '^[a-zA-Z_][a-zA-Z0-9_-]*:.*## ' $(MAKEFILE_LIST) | sort | while IFS= read -r line; do \
	  target=$${line%%:*}; desc=$${line#*## }; \
	  printf '  $(CYAN)%-10s$(RESET) %s\n' "$$target" "$$desc"; \
	done
	@printf '\n  $(DIM)Run $(CYAN)make <target>$(DIM) to begin.$(RESET)\n\n'

up: ## Start postgres and wait until healthy
	@printf '\n  $(BOLD)$(BLUE)▸ up$(RESET)  $(DIM)starting postgres$(RESET)\n'
	$(call spin, docker compose up -d --wait)
	@printf '  $(GREEN)✔$(RESET) postgres is healthy\n'

down: ## Stop postgres (data stays in the volume)
	@printf '\n  $(BOLD)$(BLUE)▸ down$(RESET)  $(DIM)stopping postgres$(RESET)\n'
	$(call spin, docker compose down)
	@printf '  $(GREEN)✔$(RESET) postgres stopped\n'

db-shell: ## Open an interactive psql shell inside the postgres container
	@printf '\n  $(BOLD)$(BLUE)▸ db-shell$(RESET)  $(DIM)opening psql$(RESET)\n'
	docker compose exec $(PG_SERVICE) psql -U $(PG_USER) -d $(PG_DB)

db-tables: ## List all tables in the database
	@printf '\n  $(BOLD)$(BLUE)▸ db-tables$(RESET)  $(DIM)listing tables$(RESET)\n'
	$(call spin, docker compose exec -T $(PG_SERVICE) psql -U $(PG_USER) -d $(PG_DB) -c '\dt+')

db-read: ## Read every row from users and posts
	@printf '\n  $(BOLD)$(BLUE)▸ db-read$(RESET)  $(DIM)selecting all rows$(RESET)\n'
	$(call spin, docker compose exec -T $(PG_SERVICE) psql -U $(PG_USER) -d $(PG_DB) -c 'TABLE users;' -c 'TABLE posts;')

db-q: ## Run arbitrary SQL: make db-q q="SELECT * FROM users;"
	@printf '\n  $(BOLD)$(BLUE)▸ db-q$(RESET)  $(DIM)$(if $(q),running query,set q="SELECT ...")$(RESET)\n'
	$(call spin, docker compose exec -T $(PG_SERVICE) psql -U $(PG_USER) -d $(PG_DB) -c "$(if $(q),$(q),SELECT 1;)")

run: ## Build the API into bin/ and run it
	@printf '\n  $(BOLD)$(BLUE)▸ run$(RESET)  $(DIM)building API$(RESET)\n'
	$(call spin, mkdir -p bin && go build -o bin/api ./cmd/api)
	@printf '  $(GREEN)✔$(RESET) built $(BOLD)bin/api$(RESET)\n'
	@printf '  $(DIM)→ starting server…$(RESET)\n\n'
	./bin/api

test: ## Run the test suite with the race detector
	@printf '\n  $(BOLD)$(BLUE)▸ test$(RESET)  $(DIM)go test -race ./...$(RESET)\n'
	$(call spin, go test -race ./...)
	@printf '  $(GREEN)✔$(RESET) all tests passed\n'

bruno: ## Run the Bruno API collection (needs @usebruno/cli)
	@printf '\n  $(BOLD)$(BLUE)▸ bruno$(RESET)  $(DIM)bru run bruno$(RESET)\n'
	bru run bruno
