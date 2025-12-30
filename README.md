# rate-limiter-middleware

###  Protecting APIs from traffic spikes with Go Middleware

This project implements a **Fixed-Window Rate Limiting** middleware in Go. It ensures service availability by restricting the number of requests a client (identified by IP) can make within a specific time window. Designed to demonstrate concurrency patterns (`sync.Mutex`), thread safety, and memory management in a high-throughput environment.

---

## 🚀 Key Features

* **Concurrency Safe:** Uses `sync.Mutex` to safely handle concurrent read/write operations to the in-memory store, preventing race conditions.
* **Plug-and-Play Middleware:** Designed as a reusable `http.Handler` wrapper, allowing it to easily protect any HTTP endpoint or router.
* **Automatic Cleanup:** Includes a background Goroutine to purge stale visitor data, preventing memory leaks over long-running sessions.
* **Zero External Dependencies:** Built entirely with the Go Standard Library (`net/http`, `sync`, `time`) to demonstrate core language mastery.

---

##  Technical Implementation

### The Logic

The limiter uses the **Fixed Window Counter** algorithm:

1. **Identify:** Tracks users based on their IP address (`RemoteAddr`).
2. **Count:** Each request increments a counter associated with that IP.
3. **Reset:** If the time window (e.g., 1 minute) expires, the counter resets.
4. **Block:** If requests > 5 within the window, the server returns `429 Too Many Requests`.

### The Architecture

* **Storage:** An in-memory `map[string]*Visitor` stores request counts and timestamps.
* **Synchronization:** A `sync.Mutex` locks the map during reads and writes to ensure thread safety across multiple goroutines.
* **Memory Management:** A cleanup routine runs every minute to remove IPs that haven't been seen recently, optimizing memory usage.

---

##  Installation & Usage

1. **Clone the repository**
```bash
git clone https://github.com/Anchalrawat/rate-limiter-middleware.git

cd rate-limiter-middleware

```


2. **Run the server**
```bash
go run main.go

```
*The server will start on `http://localhost:8080*`

3. **Test the Rate Limiter**
You can use `curl` to simulate traffic. The limit is set to **5 requests per minute**.
Run this loop in your terminal to fire 10 requests rapidly:
```bash
for i in {1..10}; do curl -i http://localhost:8080/; echo; done

```


**Expected Output:**
* Requests 1–5: `200 OK` (Welcome to Mercari! Request successful.)
* Requests 6–10: `429 Too Many Requests`



---

##  Project Structure

```text
smart-rate-api/
├── main.go           # Entry point, Middleware logic, and HTTP server
├── main_test.go      # Unit tests for concurrency and limit logic
├── README.md         # Documentation
└── go.mod            # Module definition

```

---

##  What I Learned

* **Concurrency in Go:** How to use Mutexes to prevent `concurrent map writes` panics.
* **Middleware Patterns:** How to write Go middleware that intercepts requests before they reach the final handler.
* **Goroutines:** Implementing background workers for memory cleanup.
* **HTTP Status Codes:** Proper handling of `429` errors for API reliability.

---

##  Future Improvements

* **Redis Integration:** Move storage from in-memory maps to Redis to support distributed rate limiting across multiple server instances.
* **Token Bucket Algorithm:** Implement a smoother rate-limiting algorithm to handle traffic bursts more effectively.
* **Configurable Rules:** Allow different limits for different API routes or user tiers.

---

## 📄 License

MIT License

---

