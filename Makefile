.PHONY: install dev build preview check clean

install:
	bun install

dev:
	bun run dev

build:
	bun run build

preview:
	bun run preview

check:
	bun run check

clean:
	rm -rf .vitepress/dist .vitepress/cache docs/.vitepress/cache
