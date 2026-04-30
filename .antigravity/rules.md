# 🤖 AI EXECUTION PROMPT (لـ Antigravity / agent)

```text
You are building a developer tool called "Frank".

Your goal is to implement a local development environment manager built on FrankenPHP.

Core requirements:

1. Environment System
- Support multiple environments per project (local, staging, production)
- Each environment uses separate .env file
- Each environment has isolated database
- Environments must run concurrently

2. Environment Resolution Logic (STRICT ORDER)
- CLI override (--env=)
- project config (.frank.yaml)
- TLD hint mapping (.test/.dev/.prod)
- default = local

IMPORTANT: TLD is only a hint, never authoritative.

3. FrankenPHP Integration
- Use FrankenPHP as runtime engine
- Each environment runs as independent instance
- Support fast reload and worker mode

4. Database Isolation
- Each environment MUST use separate database name
- Auto-provision MySQL database if possible

5. CLI Commands
Implement:
- frank serve
- frank env create/list
- frank switch
- frank install (php, composer, services)
- frank restart

6. Real-time Support
Integrate Mercure for realtime events:
- enable via frank enable realtime
- stream logs and events

7. PHP & Composer Auto Setup
- On first run, automatically install PHP versions
- Install Composer automatically
- Manage PHP version per environment

8. Multi-tenant safety rule
- NEVER interfere with application subdomain routing
- Only manage runtime environment, not request routing logic

9. Output
- CLI tool first (priority)
- Architecture must be modular
- Must support future UI layer

Design should prioritize simplicity, extensibility, and production-grade stability.