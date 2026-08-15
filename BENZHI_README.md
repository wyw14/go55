# Feature rollout

This repository provides a runnable Go component for feature rollout, including domain values, storage, policy, lifecycle, export, and batch processing.

## Build and verify

```bash
docker buildx build --platform linux/amd64 -f benzhi.Dockerfile -t rollout:amd64 --load .
docker buildx build --platform linux/arm64 -f benzhi.Dockerfile -t rollout:arm64 --load .
docker run --rm --platform linux/amd64 rollout:amd64 bash -c "go build ./... && go test ./... && go vet ./..."
```

Run the demo with `go run ./cmd/demo`.
