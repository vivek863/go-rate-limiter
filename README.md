# High-Performance Distributed Rate Limiter (Go + Redis)

A production-grade, distributed rate-limiting middleware built in **Go**. This project implements a **Sliding Window Log** algorithm using **Atomic Lua Scripting** in **Redis** to provide 100% accuracy in high-concurrency environments.

---

## 🏗️ System Architecture & LLD

This service moves beyond simple "Fixed Window" counters to solve the **Boundary Doubling** problem. By utilizing a rolling window, it ensures that users cannot bypass limits by "bursting" at the edge of a minute.



### Core Components
* **Interceptor (Middleware):** A Go-based HTTP middleware that extracts requester identity (IP) and interfaces with the Redis engine.
* **Logic Engine (Redis + Lua):** Decision logic is offloaded to a Lua script executed atomically within Redis. This eliminates **Race Conditions** (Check-then-Act flaws) that occur when multiple Go instances handle requests for the same user simultaneously.
* **Data Structure (ZSET):** Leverages Redis Sorted Sets for time-series tracking.
    * **Score:** Unix Timestamp (milliseconds).
    * **Member:** `timestamp:UUID` (Ensures every request is a unique entry, preventing data overwrites during microsecond bursts).



---

## 🛠️ Tech Stack
* **Language:** Go (1.21+)
* **Datastore:** Redis / Memurai (Optimized for sub-millisecond lookups)
* **Config Management:** [Viper](https://github.com/spf13/viper) (Handles YAML-based tiered configurations)
* **Concurrency:** Lua Scripting for Database Atomicity & UUIDs for Member Uniqueness

---

## 📂 Project Structure
```text
go-rate-limiter/
├── cmd/api/main.go          # Entry point (Server initialization)
├── configs/config.yaml      # Tiered rate limit definitions
├── internal/
│   ├── config/config.go     # Viper configuration loader
│   ├── middleware/          # HTTP interception logic
│   └── redis/client.go      # Lua script and Redis interaction
└── go.mod                   # Dependency management
```

## 🚀 Getting Started

### 1. Prerequisites
* **Go** installed on your machine.
* **Redis** or **Memurai** running on `localhost:6379`.

### 2. Installation
```bash
go mod tidy
```

### 3. Configuration (configs/config.yaml)
```bashserver:
port: 8080

redis:
  host: "localhost"
  port: 6379

limiter:
  tiers:
    free:
      limit: 10
      window_seconds: 60
    premium:
      limit: 100
      window_seconds: 60
```
* The project supports **Tiered Rate Limiting**. You can define different limits for different user classes (Free, Premium, Internal) without changing code.
## 🧪 Burst Testing & Verification

To verify that the sliding window and UUID-based uniqueness are working correctly, use the following PowerShell script to simulate 15 rapid-fire requests.

**Expected Result (on Free Tier):** 10 Requests Allowed (200 OK), 5 Requests Blocked (429 Too Many Requests).



### PowerShell Test Script:
```powershell
$url = "http://localhost:8080/api/resource"

for ($i=1; $i -le 15; $i++) {
    try {
        # Using ${i} ensures PowerShell parses the variable correctly next to a colon
        $res = Invoke-WebRequest -Uri $url -Method Get -ErrorAction Stop
        Write-Host "Request ${i}: [OK] $($res.Content)" -ForegroundColor Green
    } catch {
        # Catching the 429 status code from the exception
        $code = [int]$_.Exception.Response.StatusCode
        Write-Host "Request ${i}: [BLOCKED] Status Code: ${code}" -ForegroundColor Red
    }
}