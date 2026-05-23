# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Install dependencies
npm install

# Development server (watch mode)
npm run start:dev

# Build
npm run build

# Run unit tests
npm run test

# Run a single test file
npx jest src/app.controller.spec.ts

# Run tests in watch mode
npm run test:watch

# Run e2e tests
npm run test:e2e

# Lint (auto-fix)
npm run lint

# Format
npm run format
```

## Architecture

This is a **NestJS 11** REST API using TypeScript, structured around NestJS's module system.

**Core pattern:** Each feature is organized as a NestJS module containing a controller (routing), service (business logic), and optionally a module file wiring them together. `AppModule` in `src/app.module.ts` is the root module that imports all feature modules.

**Entry point:** `src/main.ts` — bootstraps `AppModule` and listens on `process.env.PORT` (default 3000).

**Test layout:** Unit tests (`.spec.ts`) live alongside their source files in `src/`. E2e tests live in `test/` and use a separate Jest config (`test/jest-e2e.json`). The root Jest config (in `package.json`) only picks up `src/**/*.spec.ts`.

## Code Conventions

- **Prettier:** single quotes, trailing commas everywhere
- **ESLint:** `@typescript-eslint/no-explicit-any` is disabled; floating promises and unsafe arguments are warnings (not errors)
- **TypeScript:** `noImplicitAny` is off; `strictNullChecks` is on; targets ES2023 with `emitDecoratorMetadata` (required for NestJS DI)
- **Module resolution:** `nodenext` — use explicit file extensions when importing local modules if needed
