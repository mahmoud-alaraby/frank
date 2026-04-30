# Frank Dev Environment (Spec)

## 🚀 Overview

Frank is a local development orchestration tool built on top of FrankenPHP.

It provides:
- Zero-config project serving
- Multi-environment runtime per project
- PHP version management
- Database isolation per environment
- Real-time support via Mercure
- CLI + UI control layer

---

## 🧠 Core Concept

Instead of switching `.env` manually or duplicating projects, Frank introduces:

### 👉 Environment Context System

Each project can run multiple isolated contexts:

- local (development)
- staging
- production

Each context has:
- separate `.env` file
- separate database
- separate runtime config
- independent debug settings

---

## 🌐 Environment Resolution System

Frank resolves environment using layered priority:

### 1. CLI Override (Highest Priority)
```bash
frank serve my-app --env=staging