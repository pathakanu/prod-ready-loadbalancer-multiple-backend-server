# Go Round-Robin Load Balancer

This project is a simple, production-ready HTTP load balancer written in Go. It distributes incoming requests across multiple backend servers using a round-robin scheduling algorithm. It also includes a health check mechanism to ensure requests are only forwarded to healthy backends.

## Features

- **Round-Robin Load Balancing**: Distributes traffic evenly across backend servers.
- **Health Checks**: Periodically checks the health of backend servers and stops sending traffic to unhealthy ones.
- **Reverse Proxy**: Forwards client requests to the appropriate backend server.
- **Custom Headers**: Adds `X-Forwarded-By` and `X-LoadBalancer` headers to requests and responses.

## Getting Started

### Prerequisites

- Go (version 1.15 or later)

### Running the Load Balancer

1.  **Clone the repository (or download the source code).**

2.  **Run the application:**

    ```sh
    go run main.go
    ```

    The load balancer will start and listen on port `8000`.

    ```
    Load balancer running on :8000
    ```

### How to Use

Once the load balancer is running, you can send HTTP requests to `http://localhost:8000`. The load balancer will forward these requests to one of the configured backend servers.

You can use a tool like `curl` to test it:

```sh
curl http://localhost:8000
```

Each time you run this command, the request will be forwarded to the next backend in the list (facebook.com or bing.com in the default configuration).

### Configuration

To change the backend servers, you can modify the `targets` slice in the `main` function of `main.go`:

```go
// main.go

func main() {
	// Update this list with your backend servers
	targets := []string{
		"http://your-backend-server-1.com",
		"http://your-backend-server-2.com",
		"http://your-backend-server-3.com",
	}

    // ... rest of the main function
}
```

The health check interval can also be configured by changing the duration passed to `lb.healthCheck` in the `main` function.

```go
// main.go

func main() {
    // ...
    
	// start health checks in background
	// Default is 10 seconds
	go lb.healthCheck(10 * time.Second)

    // ...
}
```
