3. TLD Hint (UX Layer Only)
   .test → local hint
   .dev → staging hint
   .prod → production hint

⚠️ TLD is NOT authoritative, only a suggestion.

4. Default fallback → local
   🌍 TLD Hint System

Frank supports domain-based environment hints:

Domain Hint
app.test local
app.dev staging
app.prod production

But final decision is always resolved by config + overrides.

🧱 Multi-Environment Instances

Each environment runs as an isolated instance:

Example:

my-app-local
my-app-staging
my-app-production

Each instance has:

separate port
separate env file
separate database
separate cache namespace
🗄️ Database Isolation

Each environment must use isolated DB:

Example:

myapp_local
myapp_staging
myapp_production

Rules:

No shared DB between environments
Auto-provision DB if enabled
Support MySQL (default)
⚡ FrankenPHP Integration

Frank uses FrankenPHP as runtime engine:

Features:

HTTP/2 + HTTP/3 support
worker mode
per-instance config
fast reload on env change
🔥 Real-time Support (Mercure)

Frank integrates with Mercure:

Enable via:

frank enable realtime

Features:

WebSocket-like pub/sub
live reload events
debugging stream
🧩 Composer + PHP Auto Setup

On first install Frank must:

Install PHP versions automatically
Install Composer automatically
Configure PATH automatically
Setup FrankenPHP binary

Lazy install supported:

frank use php@8.3
⚙️ CLI Commands
Core
frank init
frank serve
frank park
frank link
frank restart
Environments
frank env list
frank env create staging
frank serve --env=production
frank switch staging
Services
frank install redis
frank install mercure
frank install mailhog
🧪 Project Config (.frank.yaml)
name: my-app

php: 8.3

environments:
local:
env_file: .env
db: myapp_local
debug: true

staging:
env_file: .env.staging
db: myapp_staging
debug: false

production:
env_file: .env.production
db: myapp_production
debug: false

realtime:
enabled: true
provider: mercure
🌐 Multi-Tenant Safety Rule

Frank MUST NOT interfere with:

subdomain routing used by applications
SaaS multi-tenant architecture

It only manages runtime environment, not request ownership.

🧠 Key Design Principles
Zero configuration by default
Non-intrusive to frameworks
Fully overrideable behavior
Safe for production-like simulation
Fast environment switching
